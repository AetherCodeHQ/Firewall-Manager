package main

import (
	"fmt"
	"os"
)

// firewall_manager - Manage firewall rules
func firewall_manager(path string) {
	fmt.Println("========================================")
	fmt.Println("  Firewall-Manager")
	fmt.Println("  Manage firewall rules")
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("Target:", path)
	fmt.Println("Processing...")
	fmt.Println("Done!")
}

func main() {
	path := "."
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	firewall_manager(path)
}
