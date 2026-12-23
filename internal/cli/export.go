package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/catnet-io/engine/pkg/exporter"
	"github.com/catnet-io/engine/pkg/results"
)

var exportCmd = &cobra.Command{
	Use:   "export [input.json]",
	Short: "Export a previous scan result to a different format",
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) != 1 {
			return NewExitError(ExitCodeInputError, "requires exactly 1 input file argument (e.g. catnet export results.json -f csv)")
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		exportOutput, _ := cmd.Flags().GetString("output")
		inputFile := filepath.Clean(args[0])
		data, err := os.ReadFile(inputFile)
		if err != nil {
			return NewExitError(ExitCodeInputError, "Failed to read input file: %v", err)
		}

		var report results.ScanReport
		if err := json.Unmarshal(data, &report); err != nil {
			return NewExitError(ExitCodeInputError, "Failed to parse JSON: %v", err)
		}

		if report.SchemaVersion != "" {
			majorStr, _, _ := strings.Cut(report.SchemaVersion, ".")
			major, err := strconv.Atoi(majorStr)
			if err != nil || major < 1 || major > 2 {
				fmt.Fprintf(os.Stderr, "[WARN] Unknown schema version '%s'. Export might skip unknown fields.\n", report.SchemaVersion)
			}
		}

		fVal, _ := cmd.Flags().GetString("format")

		var outBytes []byte
		switch fVal {
		case "json":
			outBytes, err = exporter.ExportJSON(&report)
		case "csv":
			outBytes, err = exporter.ExportCSV(&report)
		case "xml":
			outBytes, err = exporter.ExportXML(&report)
		default:
			return NewExitError(ExitCodeInputError, "Unsupported export format: %s", fVal)
		}

		if err != nil {
			return NewExitError(ExitCodeRuntimeError, "Failed to export %s: %v", fVal, err)
		}

		if exportOutput != "" {
			if err := os.WriteFile(exportOutput, outBytes, 0600); err != nil {
				return NewExitError(ExitCodeRuntimeError, "Failed to write output file: %v", err)
			}
		} else {
			if _, err := fmt.Fprintln(cmd.OutOrStdout(), string(outBytes)); err != nil {
				return NewExitError(ExitCodeRuntimeError, "Failed to write output: %v", err)
			}
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(exportCmd)
	exportCmd.Flags().StringP("format", "f", "", "Output format: json, csv, xml (required)")
	if err := exportCmd.MarkFlagRequired("format"); err != nil {
		panic(err)
	}
	exportCmd.Flags().StringP("output", "o", "", "Write output to file (default: stdout)")
}
