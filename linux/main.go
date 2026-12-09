package main

import (
	"fmt"
	"log"
	//"github.com/chase-horton/dotfiles/linux/internal/pkgmgr"
	"github.com/chase-horton/dotfiles/linux/internal/platform"
)

func main() {
	OS, err := platform.Detect()
	if err != nil {
		log.Fatal("failed to read config: %w", err)
	}
	fmt.Println(OS.ID)
	fmt.Println(OS.Like)
	fmt.Println(OS.WSL)

}
