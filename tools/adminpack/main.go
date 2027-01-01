// Command adminpack checks, signs and verifies .cosadmin packages offline.
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"

	sdk "github.com/campusos/CampusOS/sdk/admin-plugins"
)

const keyEnv = "CAMPUSOS_ADMIN_EXTENSION_KEYS"

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(args []string, out io.Writer) error {
	switch {
	case len(args) == 3 && args[0] == "keygen":
		if !sdk.Name(args[1]) {
			return sdk.ErrManifest
		}
		pub, key, err := ed25519.GenerateKey(nil)
		if err != nil {
			return err
		}
		if err = write(args[2], key.Seed()); err != nil {
			return err
		}
		_, err = fmt.Fprintf(out, "%s=%s=%s\n", keyEnv, args[1], base64.StdEncoding.EncodeToString(pub))
		return err
	case len(args) == 2 && args[0] == "preview":
		return preview(args[1], out)
	case len(args) == 2 && args[0] == "check":
		data, err := read(args[1], sdk.MaxPayload)
		if err != nil {
			return err
		}
		m, err := sdk.Parse(data)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, m.Publisher, m.ID, m.Version, m.Capability, len(m.Rules))
		return err
	case len(args) == 4 && args[0] == "pack":
		seed, err := read(args[1], ed25519.SeedSize)
		if err != nil || len(seed) != ed25519.SeedSize {
			return errors.New("expected a private adminpack seed")
		}
		data, err := read(args[2], sdk.MaxPayload)
		if err != nil {
			return err
		}
		b, err := sdk.Sign(data, ed25519.NewKeyFromSeed(seed))
		if err != nil {
			return err
		}
		return write(args[3], b)
	case len(args) == 2 && args[0] == "verify":
		p, err := trusted(args[1])
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, p.Manifest.Publisher, p.Manifest.ID, p.Manifest.Version, p.Digest)
		return err
	}
	return errors.New("adminpack keygen PUBLISHER PRIVATE | check MANIFEST | preview MANIFEST_OR_PACKAGE | pack PRIVATE MANIFEST OUTPUT.cosadmin | verify FILE.cosadmin")
}
func read(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if len(b) > int(limit) {
		return nil, errors.New("input too large")
	}
	return b, err
}
func write(path string, b []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	return errors.Join(err, f.Close())
}
