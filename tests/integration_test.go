package tests

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/catnet-io/catnet/internal/cli"
)

type safeBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *safeBuffer) Write(p []byte) (n int, err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *safeBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

var binaryPath string

func TestMain(m *testing.M) {
	os.Exit(testMain(m))
}

func testMain(m *testing.M) int {
	// Build the binary
	tmpDir, err := os.MkdirTemp("", "catnet-test")
	if err != nil {
		return 1
	}
	defer os.RemoveAll(tmpDir)

	var targetBin string
	if runtime.GOOS == "windows" {
		targetBin = filepath.Join(tmpDir, "catnet.exe")
	} else {
		targetBin = filepath.Join(tmpDir, "catnet")
	}

	absPath, err := filepath.Abs(filepath.Clean(targetBin))
	if err != nil {
		return 1
	}
	binaryPath = absPath

	// #nosec G204 -- go build command with test binary path in test setup
	cmd := exec.Command("go", "build", "-o", binaryPath, "../cmd/catnet")
	if err := cmd.Run(); err != nil {
		return 1
	}

	return m.Run()
}

func execBinary(args ...string) *exec.Cmd {
	// #nosec G204
	return exec.Command(binaryPath, args...) // nosemgrep
}

func startTestServer(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to start test server: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			conn.Close()
		}
	}()
	t.Cleanup(func() { ln.Close() })
	return port
}

func TestScanOutputJSON(t *testing.T) {
	port := startTestServer(t)
	portStr := fmt.Sprintf("%d", port)

	cmd := execBinary("scan", "127.0.0.1", "--format", "json", "--quiet", "--ports", portStr)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Expected nil error, got %v: %s", err, out)
	}

	var data map[string]interface{}
	if err := json.Unmarshal(out, &data); err != nil {
		t.Fatalf("Output is not valid JSON: %v\nOutput was: %s", err, out)
	}

	if ver, ok := data["schemaVersion"].(string); !ok || ver != "2.0.0" {
		t.Errorf("Expected schemaVersion 2.0.0, got %v", ver)
	}
	if alive, ok := data["alive"].(float64); !ok || alive != 1 {
		t.Errorf("Expected 1 alive host, got %v", alive)
	}
}

func TestScanAutoTarget(t *testing.T) {
	cmd := execBinary("scan", "auto", "--no-ports", "--ping-timeout", "10")
	var stderr safeBuffer
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		t.Fatalf("Failed to start scan auto: %v", err)
	}

	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()

	select {
	case <-time.After(3 * time.Second):
		_ = cmd.Process.Kill()
	case <-done:
	}

	if !strings.Contains(stderr.String(), "Auto-detected") {
		t.Errorf("Expected stderr to contain 'Auto-detected', got: %s", stderr.String())
	}
}

func TestScanCancelledByContext(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Signal testing is unreliable on Windows")
	}
	cmd := execBinary("scan", "10.0.0.1-10.0.255.255", "--ping-timeout", "1000")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		t.Fatalf("Failed to start: %v", err)
	}

	// Trigger a background cancel
	go func() {
		time.Sleep(1 * time.Second)
		_ = cmd.Process.Signal(os.Interrupt)
	}()

	err := cmd.Wait()

	if err == nil {
		t.Fatalf("Expected error due to cancellation")
	}

	if exitErr, ok := err.(*exec.ExitError); ok {
		if exitErr.ExitCode() != cli.ExitCodeInterrupted {
			t.Errorf("Expected ExitCodeInterrupted (%d), got %v\nStderr: %s", cli.ExitCodeInterrupted, exitErr.ExitCode(), stderr.String())
		}
	} else {
		t.Errorf("Expected ExitError, got %v\nStderr: %s", err, stderr.String())
	}
}

func TestScanInvalidTarget(t *testing.T) {
	cmd := execBinary("scan", "not-a-valid-ip")
	err := cmd.Run()
	if err == nil {
		t.Fatalf("Expected error for invalid target")
	}

	if exitErr, ok := err.(*exec.ExitError); ok {
		if exitErr.ExitCode() != cli.ExitCodeInputError {
			t.Errorf("Expected ExitCodeInputError (%d), got %v", cli.ExitCodeInputError, exitErr.ExitCode())
		}
	} else {
		t.Errorf("Expected ExitError, got %v", err)
	}
}

func TestExportXMLFromJSON(t *testing.T) {
	tmpDir := t.TempDir()
	jsonPath := filepath.Join(tmpDir, "input.json")

	jsonBytes, err := os.ReadFile("../testdata/expected_output.json")
	if err != nil {
		t.Fatalf("Failed to read testdata: %v", err)
	}
	if err := os.WriteFile(jsonPath, jsonBytes, 0600); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}

	cmd := execBinary("export", jsonPath, "--format", "xml")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Expected nil error, got %v: %s", err, out)
	}

	if !bytes.Contains(out, []byte("<results>")) {
		t.Errorf("XML output missing root element, got: %s", out)
	}
	if !bytes.Contains(out, []byte("<ip>127.0.0.1</ip>")) {
		t.Errorf("XML output missing device IP, got: %s", out)
	}
	if !bytes.Contains(out, []byte("<status>Alive</status>")) {
		t.Errorf("XML output missing status element, got: %s", out)
	}
}

func TestExportCSVFromJSON(t *testing.T) {
	tmpDir := t.TempDir()
	jsonPath := filepath.Join(tmpDir, "input.json")

	jsonBytes, err := os.ReadFile("../testdata/expected_output.json")
	if err != nil {
		t.Fatalf("Failed to read testdata: %v", err)
	}
	if err := os.WriteFile(jsonPath, jsonBytes, 0600); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}

	// Output reads only stdout: redirects and pipes must receive the data.
	cmd := execBinary("export", jsonPath, "--format", "csv")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("Expected nil error, got %v: %s", err, out)
	}

	if !bytes.Contains(out, []byte("IP,Hostname,MAC,Status")) {
		t.Errorf("CSV output missing header, got: %s", out)
	}
}

func TestExportInvalidInputFile(t *testing.T) {
	cmd := execBinary("export", "/nonexistent/path/input.json", "--format", "json")
	err := cmd.Run()
	if err == nil {
		t.Fatalf("Expected error for non-existent input file")
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		if exitErr.ExitCode() != cli.ExitCodeInputError {
			t.Errorf("Expected ExitCodeInputError (%d), got %v", cli.ExitCodeInputError, exitErr.ExitCode())
		}
	}
}

func TestExportInvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	badPath := filepath.Join(tmpDir, "bad.json")
	if err := os.WriteFile(badPath, []byte("{invalid json}"), 0600); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}

	cmd := execBinary("export", badPath, "--format", "json")
	err := cmd.Run()
	if err == nil {
		t.Fatalf("Expected error for invalid JSON")
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		if exitErr.ExitCode() != cli.ExitCodeInputError {
			t.Errorf("Expected ExitCodeInputError (%d), got %v", cli.ExitCodeInputError, exitErr.ExitCode())
		}
	}
}

func TestExportUnsupportedFormat(t *testing.T) {
	tmpDir := t.TempDir()
	jsonPath := filepath.Join(tmpDir, "input.json")
	jsonBytes, err := os.ReadFile("../testdata/expected_output.json")
	if err != nil {
		t.Fatalf("Failed to read testdata: %v", err)
	}
	if err := os.WriteFile(jsonPath, jsonBytes, 0600); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}

	cmd := execBinary("export", jsonPath, "--format", "invalid")
	err = cmd.Run()
	if err == nil {
		t.Fatalf("Expected error for unsupported format")
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		if exitErr.ExitCode() != cli.ExitCodeInputError {
			t.Errorf("Expected ExitCodeInputError (%d), got %v", cli.ExitCodeInputError, exitErr.ExitCode())
		}
	}
}

func TestExportSchemaVersionWarning(t *testing.T) {
	tmpDir := t.TempDir()
	jsonPath := filepath.Join(tmpDir, "input.json")
	jsonBytes, err := os.ReadFile("../testdata/expected_output.json")
	if err != nil {
		t.Fatalf("Failed to read testdata: %v", err)
	}
	badVersion := string(jsonBytes)
	badVersion = strings.ReplaceAll(badVersion, "\"2.0.0\"", "\"99.0.0\"")
	if err := os.WriteFile(jsonPath, []byte(badVersion), 0600); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}

	cmd := execBinary("export", jsonPath, "--format", "csv")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Expected nil error, got %v: %s", err, out)
	}
	if !bytes.Contains(out, []byte("IP,Hostname,MAC,Status")) {
		t.Errorf("CSV output missing header, got: %s", out)
	}
}

func TestVersionOutput(t *testing.T) {
	cmd := execBinary("version")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Expected nil error, got %v: %s", err, out)
	}

	if !bytes.Contains(out, []byte("catnet")) {
		t.Errorf("Expected version output to contain 'catnet', got: %s", out)
	}
}

func exitCode(t *testing.T, err error) int {
	t.Helper()
	var exitErr *exec.ExitError
	if err == nil {
		return cli.ExitCodeSuccess
	}
	if !errors.As(err, &exitErr) {
		t.Fatalf("Expected ExitError, got %v", err)
	}
	return exitErr.ExitCode()
}

func TestScanOutputFile(t *testing.T) {
	for _, format := range []string{"human", "json"} {
		t.Run(format, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "result")
			out, err := execBinary("scan", "127.0.0.1", "--no-ports", "-q", "--format", format, "-o", path).Output()
			if err != nil {
				t.Fatalf("scan failed: %v", err)
			}
			if len(out) != 0 {
				t.Errorf("Expected empty stdout, got: %s", out)
			}
			data, err := fs.ReadFile(os.DirFS(dir), "result")
			if err != nil {
				t.Fatalf("Output file was not written: %v", err)
			}
			if !bytes.Contains(data, []byte("127.0.0.1")) {
				t.Errorf("Output file has no result: %s", data)
			}
		})
	}
}

func TestScanOutputFileInvalidPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "result")
	err := execBinary("scan", "127.0.0.1", "-o", path).Run()
	if code := exitCode(t, err); code != cli.ExitCodeInputError {
		t.Errorf("Exit code = %d, want %d", code, cli.ExitCodeInputError)
	}
}

func TestScanInvalidValues(t *testing.T) {
	for _, args := range [][]string{
		{"-p", "99999"},
		{"-p", "0"},
		{"-p=-5"},
		{"-t", "0"},
		{"-t", "257"},
		{"--ping-timeout", "0"},
		{"--port-timeout", "10001"},
		{"--skip-discovery", "--no-ports"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			err := execBinary(append([]string{"scan", "127.0.0.1"}, args...)...).Run()
			if code := exitCode(t, err); code != cli.ExitCodeInputError {
				t.Errorf("Exit code = %d, want %d", code, cli.ExitCodeInputError)
			}
		})
	}
}

// Without discovery, only an open port proves that a host is up.
func TestScanSkipDiscovery(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to listen: %v", err)
	}
	port := fmt.Sprint(ln.Addr().(*net.TCPAddr).Port)

	alive := func() bool {
		t.Helper()
		out, err := execBinary("scan", "127.0.0.1", "--skip-discovery", "-p", port, "-q", "--format", "json").Output()
		if err != nil {
			t.Fatalf("scan failed: %v", err)
		}
		var report struct {
			Alive int `json:"alive"`
		}
		if err := json.Unmarshal(out, &report); err != nil {
			t.Fatalf("Invalid JSON: %v", err)
		}
		return report.Alive == 1
	}

	if !alive() {
		t.Error("Expected a host with an open port to be alive")
	}
	if err := ln.Close(); err != nil {
		t.Fatalf("Failed to close the port: %v", err)
	}
	if alive() {
		t.Error("Expected a host without open ports not to be alive when discovery is skipped")
	}
}

func TestInterruptedScanKeepsResults(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Signal testing is unreliable on Windows")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "partial.json")
	// The first target answers at once, and the others keep the scan running.
	cmd := execBinary("scan", "127.0.0.1,10.0.0.0/16", "--no-ports", "-q", "-t", "1",
		"--ping-timeout", "10000", "--format", "json", "-o", path)
	if err := cmd.Start(); err != nil {
		t.Fatalf("Failed to start: %v", err)
	}
	time.Sleep(time.Second)
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatalf("Failed to interrupt: %v", err)
	}
	if code := exitCode(t, cmd.Wait()); code != cli.ExitCodeInterrupted {
		t.Errorf("Exit code = %d, want %d", code, cli.ExitCodeInterrupted)
	}

	data, err := fs.ReadFile(os.DirFS(dir), "partial.json")
	if err != nil {
		t.Fatalf("Partial results were not written: %v", err)
	}
	var report struct {
		Incomplete bool `json:"incomplete"`
		Devices    []struct {
			IP string `json:"ip"`
		} `json:"devices"`
	}
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatalf("Partial results are not valid JSON: %v", err)
	}
	if !report.Incomplete {
		t.Error("Expected the report to be marked as incomplete")
	}
	if len(report.Devices) == 0 || report.Devices[0].IP != "127.0.0.1" {
		t.Errorf("Expected the first host in the partial report, got %+v", report.Devices)
	}
}
