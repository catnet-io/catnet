package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/catnet-io/catnet/internal/cli/output"
	"github.com/catnet-io/engine/pkg/coreerr"
	"github.com/catnet-io/engine/pkg/engine"
	"github.com/catnet-io/engine/pkg/targets"
)

var scanCmd = &cobra.Command{
	Use:   "scan [targets]",
	Short: "Scan a network range for live hosts",
	Args:  cobra.ArbitraryArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		format, _ := cmd.Flags().GetString("format")
		scanQuiet, _ := cmd.Flags().GetBool("quiet")
		noColor, _ := cmd.Flags().GetBool("no-color")
		scanOutput, _ := cmd.Flags().GetString("output")
		scanNoPorts, _ := cmd.Flags().GetBool("no-ports")

		if len(args) == 0 {
			args = []string{"auto"}
		}

		var allIPs []string
		var autoDetectedCount int
		hasAuto := false
		seenArgs := make(map[string]bool)
		seenIPs := make(map[string]bool)

		for _, arg := range args {
			parts := strings.Split(arg, ",")
			for _, part := range parts {
				part = strings.TrimSpace(part)
				if part == "" {
					continue
				}
				normalizedPart := strings.ToLower(part)
				if seenArgs[normalizedPart] {
					continue
				}
				seenArgs[normalizedPart] = true

				if strings.EqualFold(part, "auto") {
					hasAuto = true
				}
				ips, err := targets.ParseRange(part)
				if err != nil {
					return NewExitError(ExitCodeInputError, "Invalid target '%s': %v", part, err)
				}
				if strings.EqualFold(part, "auto") {
					autoDetectedCount += len(ips)
				}
				for _, ip := range ips {
					if !seenIPs[ip] {
						seenIPs[ip] = true
						allIPs = append(allIPs, ip)
					}
				}
			}
		}

		if len(allIPs) == 0 {
			return NewExitError(ExitCodeInputError, "No valid targets provided.")
		}

		if hasAuto && !scanQuiet {
			cmd.PrintErrf("Auto-detected %d target host(s) on local network subnets.\n", autoDetectedCount)
		}

		cfg := engine.DefaultConfig()
		cfg.SkipDiscovery, _ = cmd.Flags().GetBool("skip-discovery")

		if scanNoPorts {
			if cfg.SkipDiscovery {
				return NewExitError(ExitCodeInputError, "--skip-discovery needs ports to test: remove --no-ports.")
			}
			cfg.DefaultPorts = []int{}
		} else if cmd.Flags().Changed("ports") {
			cfg.DefaultPorts, _ = cmd.Flags().GetIntSlice("ports")
		}

		cfg.MaxThreads, _ = cmd.Flags().GetInt("threads")
		cfg.PingTimeoutMs, _ = cmd.Flags().GetInt("ping-timeout")
		cfg.PortTimeoutMs, _ = cmd.Flags().GetInt("port-timeout")
		if err := validateScanConfig(cfg); err != nil {
			return err
		}

		ctx, cancel := WithCancelOnSignal(cmd.Context())
		defer cancel()

		if format != "json" && format != "human" {
			return NewExitError(ExitCodeInputError, "Unsupported format '%s'. Use 'json' or 'human'.", format)
		}

		// Open the file before scanning, so that a bad path fails at once.
		out := cmd.OutOrStdout()
		if scanOutput != "" {
			file, err := os.OpenFile(filepath.Clean(scanOutput), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
			if err != nil {
				return NewExitError(ExitCodeInputError, "Failed to open output file: %v", err)
			}
			defer file.Close()
			out = file
		}

		var handler interface {
			HandleEvent(event engine.ScanEvent, total int)
		}
		if format == "json" {
			handler = output.NewJSONOutput(scanQuiet)
		} else {
			handler = output.NewHumanOutput(out, noColor, scanQuiet)
		}

		//nolint:staticcheck // engine.StartScan is deprecated but intentionally used per AGENTS.md
		report, scanErr := engine.StartScan(ctx, allIPs, cfg, func(e engine.ScanEvent) {
			handler.HandleEvent(e, len(allIPs))
		})

		// An interrupted scan still returns the hosts found so far.
		if format == "json" && report != nil {
			if err := output.WriteJSON(out, report, scanErr != nil); err != nil {
				return NewExitError(ExitCodeRuntimeError, "Failed to write JSON: %v", err)
			}
		}

		if scanErr != nil {
			if errors.Is(scanErr, coreerr.ErrCancelled) {
				return NewExitError(ExitCodeInterrupted, "Scan cancelled, results are incomplete")
			}
			return NewExitError(ExitCodeRuntimeError, "Scan failed, results are incomplete: %v", scanErr)
		}
		return nil
	},
}

const (
	maxPort      = 65535
	maxTimeoutMs = 10000
)

// validateScanConfig rejects values that the engine would otherwise replace.
func validateScanConfig(cfg engine.ScanConfig) error {
	for _, port := range cfg.DefaultPorts {
		if port < 1 || port > maxPort {
			return NewExitError(ExitCodeInputError, "Invalid port %d: use a number from 1 to %d.", port, maxPort)
		}
	}
	for _, v := range []struct {
		flag       string
		value, max int
	}{
		{"--threads", cfg.MaxThreads, engine.MaxAllowedThreads},
		{"--ping-timeout", cfg.PingTimeoutMs, maxTimeoutMs},
		{"--port-timeout", cfg.PortTimeoutMs, maxTimeoutMs},
	} {
		if v.value < 1 || v.value > v.max {
			return NewExitError(ExitCodeInputError, "Invalid value %d for %s: use a number from 1 to %d.", v.value, v.flag, v.max)
		}
	}
	return nil
}

func init() {
	rootCmd.AddCommand(scanCmd)
	scanCmd.Flags().IntSliceP("ports", "p", []int{22, 80, 443, 139, 445, 3389}, "Ports to scan")
	scanCmd.Flags().IntP("threads", "t", 64, "Concurrent hosts, from 1 to 256")
	scanCmd.Flags().Int("ping-timeout", 1000, "Ping timeout in milliseconds")
	scanCmd.Flags().Int("port-timeout", 500, "Port timeout in milliseconds")
	scanCmd.Flags().StringP("output", "o", "", "Write results to file instead of stdout")
	scanCmd.Flags().BoolP("quiet", "q", false, "Suppress progress output")
	scanCmd.Flags().Bool("no-ports", false, "Skip port scanning entirely")
	scanCmd.Flags().Bool("skip-discovery", false, "Test the ports of every target, even if it does not seem to be up")
	scanCmd.Flags().String("format", "human", "Output format: json, human")
}
