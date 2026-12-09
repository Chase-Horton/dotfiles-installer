package ini

import "testing"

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
		{"crlf kept", "[wsl2]\r\nmemory=8GB\r\n",
			"[wsl2]\r\nmemory=8GB\r\n\r\n[interop]\r\nappendWindowsPath=false\r\n", true},
	}
	for _, c := range cases {
		got, changed := SetOption(c.in, "interop", "appendWindowsPath", "false")
		if got != c.want || changed != c.changed {
			t.Errorf("%s:\n got %q (%v)\nwant %q (%v)", c.name, got, changed, c.want, c.changed)
		}
	}
}

func TestSetAll(t *testing.T) {
	opts := []Option{{"wsl2", "networkingMode", "mirrored"}, {"experimental", "autoMemoryReclaim", "gradual"}}
	got, changed := SetAll("[wsl2]\nnetworkingMode=mirrored\n", opts)
	want := "[wsl2]\nnetworkingMode=mirrored\n\n[experimental]\nautoMemoryReclaim=gradual\n"
	if got != want || len(changed) != 1 || changed[0].Key != "autoMemoryReclaim" {
		t.Errorf("got %q %v", got, changed)
	}
}
