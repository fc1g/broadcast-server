package main

import (
	"errors"
	"fmt"
	"os"
)

const (
	cmdStart   = "start"
	cmdConnect = "connect"
)

var errUsage = errors.New("usage: broadcast-server <start|connect>")

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, errUsage) {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 {
		return errUsage
	}

	switch args[0] {
	case cmdStart:
		fmt.Println(cmdStart)
	case cmdConnect:
		fmt.Println(cmdConnect)
	default:
		return errUsage
	}

	return nil
}
