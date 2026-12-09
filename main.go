package main

import "fmt"

func main() {
	distro, err := getLinuxDistro()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	switch distro {
	case "arch":
		fmt.Println("Running on Arch Linux")
	case "ubuntu":
		fmt.Println("Running on Ubuntu")
	default:
		fmt.Printf("Running on another Linux distro: %s\n", distro)
	}
}
