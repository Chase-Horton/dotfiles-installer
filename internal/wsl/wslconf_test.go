package wsl

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSetOption(t *testing.T) {
	cases := []struct {
		name, in, want string
		changed        bool
	}{
		{"empty file", "", "[interop]\nappendWindowsPath=false\n", true},
		{"other section", "[boot]\nsystemd=true\n",
			"[boot]\nsystemd=true\n\n[interop]\nappendWindowsPath=false\n", true},
		{"section without key", "[interop]\nenabled=true\n\n[boot]\nsystemd=true\n",
			"[interop]\nenabled=true\nappendWindowsPath=false\n\n[boot]\nsystemd=true\n", true},
		{"key set to true", "[Interop]\n  AppendWindowsPath = true\n[boot]\nsystemd=true\n",
			"[Interop]\nappendWindowsPath=false\n[boot]\nsystemd=true\n", true},
		{"already false", "[interop]\nappendWindowsPath = false\n",
			"[interop]\nappendWindowsPath = false\n", false},
		{"commented key ignored", "[interop]\n# appendWindowsPath=false\n",
			"[interop]\n# appendWindowsPath=false\nappendWindowsPath=false\n", true},
		{"same key in other section", "[boot]\nappendWindowsPath=false\n",
			"[boot]\nappendWindowsPath=false\n\n[interop]\nappendWindowsPath=false\n", true},
	}
	for _, c := range cases {
		got, changed := SetOption(c.in, "interop", "appendWindowsPath", "false")
		if got != c.want || changed != c.changed {
			t.Errorf("%s:\n got %q (%v)\nwant %q (%v)", c.name, got, changed, c.want, c.changed)
		}
	}
}

func TestDisableWindowsPath(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("writes through sudo tee when not root")
	}
	t.Setenv("HOME", t.TempDir()) // backups land in a fake home
	ConfPath = filepath.Join(t.TempDir(), "wsl.conf")
	os.WriteFile(ConfPath, []byte("[boot]\nsystemd=true\n"), 0o644)

	res, err := DisableWindowsPath()
	if err != nil || !res.Changed || res.Backup == "" {
		t.Fatalf("first run: %+v %v", res, err)
	}
	got, _ := os.ReadFile(ConfPath)
	if want := "[boot]\nsystemd=true\n\n[interop]\nappendWindowsPath=false\n"; string(got) != want {
		t.Errorf("file = %q, want %q", got, want)
	}
	if b, _ := os.ReadFile(res.Backup); string(b) != "[boot]\nsystemd=true\n" {
		t.Errorf("backup = %q", b)
	}
	if res, err := DisableWindowsPath(); err != nil || res.Changed {
		t.Errorf("second run should change nothing: %+v %v", res, err)
	}
}
