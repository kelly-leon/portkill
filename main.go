package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/kelly-leon/portkill/internal/finder"
)

func main() {
	listFlag := flag.Bool("list", false, "List all active listening ports")
	flag.Parse()

	if *listFlag {
		finder.ListPorts()
		return
	}

	if flag.NArg() < 1 {
		fmt.Println("Usage: portkill <port>")
		fmt.Println("       portkill --list")
		os.Exit(1)
	}

	port, err := strconv.Atoi(flag.Arg(0))
	if err != nil {
		fmt.Printf("❌ Invalid port: %s\n", flag.Arg(0))
		os.Exit(1)
	}

	fmt.Printf("🔍 Searching for process on port %d...\n", port)
	if err := finder.KillPort(port); err != nil {
		fmt.Printf("❌ %v\n", err)
		os.Exit(1)
	}
}
