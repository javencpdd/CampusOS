package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/term"

	"github.com/campusos/CampusOS/internal/domains/identity"
	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
)

func firstPassword(stdin io.Reader, stderr io.Writer, fromPipe bool) ([]byte, error) {
	invalid := errors.New("read one line containing 12 or more characters, up to 72 UTF-8 bytes")
	if fromPipe {
		raw, err := io.ReadAll(io.LimitReader(stdin, 75))
		if err != nil || len(raw) >= 75 {
			clear(raw)
			return nil, invalid
		}
		line := bytes.TrimSuffix(bytes.TrimSuffix(raw, []byte("\n")), []byte("\r"))
		if len(line) == 0 || len(line) > 72 || bytes.ContainsAny(line, "\r\n\x00") {
			clear(raw)
			return nil, invalid
		}
		return line, nil
	}
	terminal, ok := stdin.(*os.File)
	if !ok || !term.IsTerminal(int(terminal.Fd())) {
		return nil, errors.New("use a terminal or --password-stdin with a private input stream")
	}
	read := func(prompt string) ([]byte, error) {
		fmt.Fprint(stderr, prompt)
		b, err := term.ReadPassword(int(terminal.Fd()))
		fmt.Fprintln(stderr)
		return b, err
	}
	first, err := read("New administrator password: ")
	if err != nil {
		clear(first)
		return nil, invalid
	}
	second, err := read("Repeat password: ")
	defer clear(second)
	if err != nil || !bytes.Equal(first, second) {
		clear(first)
		return nil, errors.New("passwords did not match")
	}
	return first, nil
}

func runInstanceAdmin(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("admin-init", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	login := flags.String("login", "", "")
	display := flags.String("name", "", "")
	stream := flags.Bool("password-stdin", false, "")
	if err := flags.Parse(args); err != nil || flags.NArg() != 0 || *login == "" || *display == "" {
		fmt.Fprintln(stderr, "usage: campusosctl instance admin-init --login LOGIN --name NAME [--password-stdin]")
		return 2
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	password, err := firstPassword(stdin, stderr, *stream)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	defer clear(password)
	parent, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	ctx, stop := context.WithTimeout(parent, cfg.StartTimeout)
	defer stop()
	pool, err := bootstrap.OpenWriter(ctx, cfg)
	if err != nil {
		fmt.Fprintln(stderr, "cannot connect to the modular database")
		return 1
	}
	defer pool.Close()
	if _, err = bootstrap.Check(ctx, pool); err != nil {
		fmt.Fprintln(stderr, "verify the modular database with instance status before admin-init")
		return 1
	}
	_, err = identity.New(db.New(pool)).BootstrapAdmin(ctx, api.SignUp{Login: *login, DisplayName: *display, Password: string(password)})
	switch {
	case errors.Is(err, api.ErrConflict):
		fmt.Fprintln(stderr, "an administrator already exists; initialization will not change any credentials")
	case errors.Is(err, api.ErrInvalid):
		fmt.Fprintln(stderr, "invalid login, name or password")
	case err != nil:
		fmt.Fprintln(stderr, "could not initialize administrator; verify database and account state")
	default:
		fmt.Fprintln(stdout, "modular administrator initialized")
		return 0
	}
	return 1
}
