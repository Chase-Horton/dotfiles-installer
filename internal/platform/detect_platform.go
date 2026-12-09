package platform

import (
	"bufio"
	"os"
	"runtime"
	"slices"
	"strings"
)

type OS struct {
	ID   string // arch, ubuntu, windows etc.
	Like string // debian, etc.
	WSL  bool   // running in wsl
}

func (o OS) Is(id string) bool { // true for the distro or anything based on it
	return o.ID == id || slices.Contains(strings.Fields(o.Like), id)
}

func Detect() (OS, error) {
	if runtime.GOOS == "windows" {
		return OS{ID: "windows"}, nil
	}
	f, err := os.Open("/etc/os-release")
	if err != nil {
		return OS{}, err
	}
	defer f.Close()

	vals := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if k, v, ok := strings.Cut(sc.Text(), "="); ok {
			vals[k] = strings.Trim(v, `"`) // values may be quoted
		}
	}
	if err := sc.Err(); err != nil {
		return OS{}, err
	}

	ver, _ := os.ReadFile("/proc/version")
	wsl := strings.Contains(strings.ToLower(string(ver)), "microsoft") // WSL kernels say "microsoft"
	return OS{ID: vals["ID"], Like: vals["ID_LIKE"], WSL: wsl}, nil
}
