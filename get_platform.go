package main

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strings"
)

func getLinuxDistro() (string, error) {
	if runtime.GOOS != "linux" {
		return "", fmt.Errorf("not running on Linux (current OS: %s)", runtime.GOOS)
	}

	file, err := os.Open("/etc/os-release")
	if err != nil {
		return "", err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		// Look for the exact distribution ID
		if strings.HasPrefix(line, "ID=") {
			id := strings.TrimPrefix(line, "ID=")
			return strings.Trim(id, `"`), nil
		}
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return "unknown", nil
}
