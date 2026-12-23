package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/catnet-io/engine/pkg/engine"
	"github.com/catnet-io/engine/pkg/results"
)

type JSONOutput struct {
	quiet  bool
	errOut io.Writer
}

func NewJSONOutput(quiet bool) *JSONOutput {
	return &JSONOutput{quiet: quiet, errOut: os.Stderr}
}

func (j *JSONOutput) HandleEvent(event engine.ScanEvent, total int) {
	switch event.Type {
	case engine.EventLifecycleStart:
		if !j.quiet {
			fmt.Fprintf(j.errOut, "Scanning %d hosts...\n", total)
		}
	case engine.EventProgress:
		if !j.quiet {
			fmt.Fprintf(j.errOut, "\rProgress: %.1f%%", event.Progress*100)
		}
	case engine.EventLifecycleComplete:
		if !j.quiet {
			fmt.Fprintln(j.errOut, "\nScan complete.")
		}
	case engine.EventLifecycleCancel:
		fmt.Fprintf(j.errOut, "\n[CANCELLED] %s\n", event.Message)
	case engine.EventWarning:
		fmt.Fprintf(j.errOut, "\n[WARN] %s\n", event.Message)
	}
}

// WriteJSON writes the report as indented JSON. A report from a scan that did
// not finish has the field "incomplete" set to true.
func WriteJSON(w io.Writer, report *results.ScanReport, incomplete bool) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(struct {
		*results.ScanReport
		Incomplete bool `json:"incomplete,omitempty"`
	}{report, incomplete})
}
