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
	pidFlag := flag.Int("pid", 0, "Kill a process by PID")
	nameFlag := flag.String("name", "", "Kill processes by name")
	flag.Parse()

	actions := 0
	if *listFlag {
		actions++
	}
	if *pidFlag != 0 {
		actions++
	}
	if *nameFlag != "" {
		actions++
	}
	if flag.NArg() > 0 {
		actions++
	}
	if actions != 1 {
		printUsage()
		os.Exit(1)
	}

	if *listFlag {
		if err := finder.ListPorts(); err != nil {
			fmt.Printf("❌ %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *pidFlag != 0 {
		if *pidFlag < 1 {
			fmt.Println("❌ PID must be a positive integer")
			os.Exit(1)
		}
		if err := finder.KillPID(*pidFlag); err != nil {
			fmt.Printf("❌ %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✅ Killed process with PID %d\n", *pidFlag)
		return
	}

	if *nameFlag != "" {
		if err := finder.KillName(*nameFlag); err != nil {
			fmt.Printf("❌ %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✅ Killed process(es) named %s\n", *nameFlag)
		return
	}

	port, err := strconv.Atoi(flag.Arg(0))
	if err != nil || port < 1 || port > 65535 {
		fmt.Printf("❌ Invalid port: %s\n", flag.Arg(0))
		os.Exit(1)
	}

	fmt.Printf("🔍 Searching for process on port %d...\n", port)
	if err := finder.KillPort(port); err != nil {
		fmt.Printf("❌ %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("Usage: portkill <port>")
	fmt.Println("       portkill --list")
	fmt.Println("       portkill --pid <pid>")
	fmt.Println("       portkill --name <name>")
}
