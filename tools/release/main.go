// Command release exports only inputs for the modular distribution. It
// works from the repository or from a separately verified source export.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "release:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	usage := errors.New("usage: release (export|build) [--out DIRECTORY] [--offline] [--require-clean] [--frozen REVISION] or release verify --checksum SHA256 DIRECTORY")
	if len(args) > 0 && args[0] == "verify" {
		if len(args) != 4 || args[1] != "--checksum" {
			return usage
		}
		if err := verify(args[3], args[2]); err != nil {
			return err
		}
		fmt.Fprintln(out, "release verified")
		return nil
	}
	if len(args) == 0 || (args[0] != "export" && args[0] != "build") {
		return usage
	}
	flags := flag.NewFlagSet("release", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	offline := flags.Bool("offline", false, "use local Go and pnpm stores only")
	defaultDir := "build/modular-inputs"
	if args[0] == "build" {
		defaultDir = "build/modular-releases"
	}
	base := flags.String("out", defaultDir, "parent directory for the versioned export")
	frozen := flags.String("frozen", "", "expected inputs.json digest in a previously exported tree")
	clean := flags.Bool("require-clean", false, "require all build inputs to match HEAD")
	if flags.Parse(args[1:]) != nil || flags.NArg() != 0 || *base == "" {
		return usage
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	b := newBuilder(ctx, *offline)
	var in inputs
	if *frozen == "" {
		in, err = b.checkout(root)
	} else {
		in, err = b.frozen(root, *frozen)
	}
	if err != nil {
		return err
	}
	if *clean && in.Modified {
		return errors.New("build inputs differ from the recorded Git base")
	}
	dir, err := filepath.Abs(*base)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	temp, err := os.MkdirTemp(dir, ".assembling-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	src := filepath.Join(temp, "source")
	revision, err := b.export(root, src, in)
	if err != nil {
		return err
	}
	dest := filepath.Join(dir, revision)
	if _, err = os.Lstat(dest); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("destination already exists or unavailable: %s", dest)
	}
	result := src
	var checksum string
	if args[0] == "build" {
		result = filepath.Join(temp, "dist")
		checksum, err = b.assemble(src, result, revision, in)
		if err != nil {
			return err
		}
	}
	if err = os.Rename(result, dest); err != nil {
		return err
	}
	if checksum != "" {
		fmt.Fprintln(out, "checksum="+checksum)
	}
	fmt.Fprintf(out, "inputs=%d modified=%t revision=%s\n%s\n", len(in.Files), in.Modified, revision, dest)
	return nil
}
