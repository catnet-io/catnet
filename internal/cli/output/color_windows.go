package output

import (
	"os"
	"syscall"
)

// enableVirtualTerminalProcessing makes the classic Windows console interpret
// color codes instead of printing them.
const enableVirtualTerminalProcessing = 0x0004

var setConsoleMode = syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode")

// enableColor turns on color codes in the console and reports whether it accepted
// them. Consoles older than Windows 10 do not.
func enableColor(f *os.File) bool {
	handle := syscall.Handle(f.Fd())
	var mode uint32
	if err := syscall.GetConsoleMode(handle, &mode); err != nil {
		return false
	}
	if mode&enableVirtualTerminalProcessing != 0 {
		return true
	}
	ret, _, _ := setConsoleMode.Call(uintptr(handle), uintptr(mode|enableVirtualTerminalProcessing))
	return ret != 0
}
