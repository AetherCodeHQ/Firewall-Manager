package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type rule struct {
	action  string // allow/deny
	proto   string
	port    int
	src     string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: firewall-manager <rules.txt> [list|check <port>]")
		os.Exit(1)
	}
	rules := loadRules(os.Args[1])
	cmd := "list"
	if len(os.Args) > 2 {
		cmd = os.Args[2]
	}
	switch cmd {
	case "list":
		for i, r := range rules {
			fmt.Printf("[%d] %s %s port %d from %s\n", i, r.action, r.proto, r.port, r.src)
		}
		fmt.Printf("\n%d rules\n", len(rules))
	case "check":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "need port")
			os.Exit(1)
		}
		port, _ := strconv.Atoi(os.Args[3])
		for _, r := range rules {
			if r.port == port || r.port == 0 {
				fmt.Printf("port %d: %s (%s from %s)\n", port, r.action, r.proto, r.src)
				if r.action == "deny" {
					os.Exit(1)
				}
				return
			}
		}
		fmt.Printf("port %d: no rule (default allow)\n", port)
	}
}

func loadRules(path string) []rule {
	var rules []rule
	data, _ := os.ReadFile(path)
	for _, line := range strings.Split(string(data), "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		parts := strings.Fields(t)
		if len(parts) >= 4 {
			port, _ := strconv.Atoi(parts[2])
			rules = append(rules, rule{parts[0], parts[1], port, parts[3]})
		}
	}
	return rules
}
