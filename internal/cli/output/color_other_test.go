//go:build !windows

package output

import (
	"os"
	"testing"
)

// The null device is a character device, like a terminal.
func TestColorFollowsEnvironment(t *testing.T) {
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()

	tests := []struct {
		name, noColor, term string
		wantColor           bool
	}{
		{"terminal", "", "xterm", true},
		{"NO_COLOR", "1", "xterm", false},
		{"terminal without colors", "", "dumb", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("NO_COLOR", tt.noColor)
			t.Setenv("TERM", tt.term)
			if got := !NewHumanOutput(null, false, true).noColor; got != tt.wantColor {
				t.Errorf("color = %v, want %v", got, tt.wantColor)
			}
		})
	}
}
