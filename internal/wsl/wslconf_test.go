package wsl

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigure(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("writes through sudo tee when not root")
	}
	t.Setenv("HOME", t.TempDir()) // backups land in a fake home
	ConfPath = filepath.Join(t.TempDir(), "wsl.conf")
	os.WriteFile(ConfPath, []byte("[user]\ndefault=me\n"), 0o644)

	res, err := Configure()
	if err != nil || len(res.Changed) != len(Options()) || res.Backup == "" {
		t.Fatalf("first run: %+v %v", res, err)
	}
	got, _ := os.ReadFile(ConfPath)
	if !strings.HasPrefix(string(got), "[user]\ndefault=me\n\n[interop]\nappendWindowsPath=false\n") {
		t.Errorf("file = %q", got)
	}
	if b, _ := os.ReadFile(res.Backup); string(b) != "[user]\ndefault=me\n" {
		t.Errorf("backup = %q", b)
	}
	if res, err := Configure(); err != nil || len(res.Changed) != 0 {
		t.Errorf("second run should change nothing: %+v %v", res, err)
	}
}
