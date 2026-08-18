// Package main is the entry point for the devbridge CLI client.
//
// The CLI connects to a devbridged server and manages tunnels:
// create, list, delete, and connect local ports to remote endpoints.
package main

import (
	"flag"
	"fmt"
	"os"
)

const version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "connect":
		cmdConnect(os.Args[2:])
	case "list":
		cmdList(os.Args[2:])
	case "version":
		fmt.Printf("devbridge %s\n", version)
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`devbridge — developer tunnel client

Usage:
  devbridge <command> [flags]

Commands:
  connect   Connect a local port to a remote tunnel
  list      List active tunnels
  version   Print version
  help      Show this help message

Example:
  devbridge connect --server ws://localhost:13000 --port 8080`)
}

func cmdConnect(args []string) {
	fs := flag.NewFlagSet("connect", flag.ExitOnError)
	server := fs.String("server", "ws://localhost:13000", "devbridged server URL")
	port := fs.Int("port", 8080, "local port to tunnel")
	fs.Parse(args)

	fmt.Printf("Connecting to %s, tunneling local port %d...\n", *server, *port)
	// TODO(#3): implement WebSocket connection to devbridged
	fmt.Println("Not yet implemented. See issue #3.")
}

func cmdList(args []string) {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	server := fs.String("server", "ws://localhost:13000", "devbridged server URL")
	fs.Parse(args)

	fmt.Printf("Querying tunnels from %s...\n", *server)
	// TODO(#4): implement tunnel list query
	fmt.Println("Not yet implemented. See issue #4.")
}
