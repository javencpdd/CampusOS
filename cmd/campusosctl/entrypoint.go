package main

import (
	"fmt"
	"io"
	"os"

	platformversion "github.com/campusos/CampusOS/internal/platform/version"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func runVersion(args []string, stdout, stderr io.Writer) int {
	if len(args) > 1 || (len(args) == 1 && args[0] != "--short") {
		fmt.Fprintln(stderr, "usage: campusosctl version [--short]")
		return 2
	}
	if len(args) == 1 {
		fmt.Fprintln(stdout, platformversion.Number)
		return 0
	}
	fmt.Fprintln(stdout, platformversion.Display)
	return 0
}
