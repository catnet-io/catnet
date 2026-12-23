package output

import (
	"os"
	"syscall"
	"testing"
)

func TestEnableColorTurnsOnVirtualTerminal(t *testing.T) {
	console, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if err != nil {
		// Services have no console. A new one behaves like the classic console.
		if ret, _, callErr := syscall.NewLazyDLL("kernel32.dll").NewProc("AllocConsole").Call(); ret == 0 {
			t.Skipf("no console on this machine: %v", callErr)
		}
		if console, err = os.OpenFile("CONOUT$", os.O_RDWR, 0); err != nil {
			t.Fatal(err)
		}
	}
	defer console.Close()

	handle := syscall.Handle(console.Fd())
	var before uint32
	if err := syscall.GetConsoleMode(handle, &before); err != nil {
		t.Fatal(err)
	}
	defer setConsoleMode.Call(uintptr(handle), uintptr(before))
	setConsoleMode.Call(uintptr(handle), uintptr(before&^enableVirtualTerminalProcessing))

	if !enableColor(console) {
		t.Fatal("enableColor() = false on a console")
	}
	var after uint32
	if err := syscall.GetConsoleMode(handle, &after); err != nil {
		t.Fatal(err)
	}
	if after&enableVirtualTerminalProcessing == 0 {
		t.Errorf("console mode = %#x, color codes would be printed as text", after)
	}
	t.Logf("console mode: %#x, then %#x", before, after)
}

func TestEnableColorRefusesOtherFiles(t *testing.T) {
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	if enableColor(null) {
		t.Error("enableColor() = true for a file that is not a console")
	}
}
