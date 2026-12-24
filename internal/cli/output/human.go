package output

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"github.com/catnet-io/engine/pkg/engine"
)

type HumanOutput struct {
	mu      sync.Mutex
	noColor bool
	quiet   bool
	writer  *tabwriter.Writer
	out     io.Writer
	errOut  io.Writer
	start   time.Time
}

// NewHumanOutput writes the result table to out. Colors are used only when out
// is a terminal that shows them and the NO_COLOR variable is not set.
func NewHumanOutput(out io.Writer, noColor, quiet bool) *HumanOutput {
	noColor = noColor || os.Getenv("NO_COLOR") != "" || !supportsColor(out)

	return newHumanOutputWithWriters(out, os.Stderr, noColor, quiet)
}

func supportsColor(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0 && enableColor(f)
}

func newHumanOutputWithWriters(out, errOut io.Writer, noColor, quiet bool) *HumanOutput {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	return &HumanOutput{
		noColor: noColor,
		quiet:   quiet,
		writer:  w,
		out:     out,
		errOut:  errOut,
	}
}

func (h *HumanOutput) HandleEvent(event engine.ScanEvent, total int) {
	h.mu.Lock()
	defer h.mu.Unlock()

	switch event.Type {
	case engine.EventLifecycleStart:
		h.start = time.Now()
		if !h.quiet {
			fmt.Fprintf(h.errOut, "Scanning %d hosts...\n\n", total)
			fmt.Fprintln(h.writer, "  IP\tHOSTNAME\tMAC\tSTATUS\tPORTS")
			_ = h.writer.Flush()
		}
	case engine.EventProgress:
		if !h.quiet {
			fmt.Fprintf(h.errOut, "\rProgress: %.1f%%", event.Progress*100)
		}
	case engine.EventResult:
		if event.Device == nil {
			return
		}

		status := "DEAD"
		colorStart := ""
		colorEnd := ""

		if event.Device.IsAlive {
			status = "ALIVE"
			if !h.noColor {
				colorStart = "\033[32m"
				colorEnd = "\033[0m"
			}
		} else {
			if !h.noColor {
				colorStart = "\033[90m"
				colorEnd = "\033[0m"
			}
		}

		mac := event.Device.MAC
		if mac == "" {
			mac = "\u2014"
		}
		hostname := event.Device.Hostname
		if hostname == "" {
			hostname = "\u2014"
		}

		ports := "\u2014"
		if len(event.Device.OpenPorts) > 0 {
			var pStrs []string
			for _, p := range event.Device.OpenPorts {
				pStrs = append(pStrs, fmt.Sprintf("%d", p))
			}
			ports = strings.Join(pStrs, ", ")
		}

		if !h.quiet {
			fmt.Fprint(h.errOut, "\r                                        \r")
		}

		fmt.Fprintf(h.writer, "  %s\t%s\t%s\t%s%s%s\t%s\n",
			event.Device.IP, hostname, mac, colorStart, status, colorEnd, ports)
		_ = h.writer.Flush()

	case engine.EventLifecycleComplete:
		if !h.quiet {
			fmt.Fprintf(h.errOut, "\n\nScan complete in %s\n", time.Since(h.start).Round(10*time.Millisecond))
		}
	case engine.EventLifecycleCancel:
		fmt.Fprintf(h.errOut, "\n[CANCELLED] %s\n", event.Message)
	case engine.EventWarning:
		fmt.Fprintf(h.errOut, "\n[WARN] %s\n", event.Message)
	}
}
