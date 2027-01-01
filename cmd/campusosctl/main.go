package main

import (
	"fmt"
	"io"

	"github.com/campusos/CampusOS/internal/platform/version"
)

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "instance":
			return runInstance(args[1:], stdout, stderr)
		case "version":
			if len(args) == 2 && args[1] == "--revision" {
				fmt.Fprintln(stdout, version.Revision)
				return 0
			}
			return runVersion(args[1:], stdout, stderr)
		case "help", "-h", "--help":
			if len(args) == 1 {
				printUsage(stdout)
				return 0
			}
		}
	}
	printUsage(stderr)
	return 2
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "usage: campusosctl version [--short|--revision]")
	fmt.Fprintln(w, "       campusosctl instance "+instanceUsage)
}
