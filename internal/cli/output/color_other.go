//go:build !windows

package output

import "os"

// enableColor reports whether the terminal understands color codes.
func enableColor(*os.File) bool {
	return os.Getenv("TERM") != "dumb"
}
