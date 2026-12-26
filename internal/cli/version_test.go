package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersionCmdOutput(t *testing.T) {
	t.Cleanup(func() {
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
		rootCmd.SetArgs(nil)
	})

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"version"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatalf("Unexpected error executing version command: %v", err)
	}

	outStr := buf.String()
	if !strings.Contains(outStr, "engine/") {
		t.Errorf("Expected version output to contain 'engine/', got: %s", outStr)
		}
}

func executeRootForVersionTest(t *testing.T, args ...string) (string, error) {
		t.Helper()
		shortVersion = false
		for _, name := range []string{"help", "version"} {
			if flag := rootCmd.Flags().Lookup(name); flag != nil {
				_ = flag.Value.Set("false")
				flag.Changed = false
			}
		}
		var buf bytes.Buffer
		rootCmd.SetOut(&buf)
		rootCmd.SetErr(&buf)
		rootCmd.SetArgs(args)
		err := rootCmd.Execute()
		return buf.String(), err
}

func TestRootVersionFlag(t *testing.T) {
		originalVersion := Version
		Version = "9.9.9-test"
		t.Cleanup(func() {
			Version = originalVersion
			shortVersion = false
			rootCmd.SetOut(nil)
			rootCmd.SetErr(nil)
			rootCmd.SetArgs(nil)
		})

		subcommand, err := executeRootForVersionTest(t, "version")
		if err != nil {
			t.Fatalf("Unexpected error executing version command: %v", err)
		}
		if !strings.Contains(subcommand, "catnet/9.9.9-test ") {
			t.Errorf("Expected version output to contain sentinel version, got: %s", subcommand)
		}

		for _, flag := range []string{"--version", "-v"} {
			out, err := executeRootForVersionTest(t, flag)
			if err != nil {
				t.Fatalf("Unexpected error executing %s: %v", flag, err)
			}
			if out != subcommand {
				t.Errorf("Expected %s output %q to match version subcommand %q", flag, out, subcommand)
			}
		}

		help, err := executeRootForVersionTest(t, "--help")
		if err != nil {
			t.Fatalf("Unexpected error executing --help: %v", err)
		}
		if !strings.Contains(help, "-v, --version") {
			t.Errorf("Expected help to list -v, --version, got: %s", help)
		}

		for _, args := range [][]string{{"scan", "--version"}, {"--bogus"}} {
			if _, err := executeRootForVersionTest(t, args...); err == nil {
				t.Errorf("Expected error executing %v", args)
			}
		}
}
