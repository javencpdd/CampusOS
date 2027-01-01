package main

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/campusos/CampusOS/internal/platform/version"
	"github.com/campusos/CampusOS/migrations/modular"
	"github.com/campusos/CampusOS/tools/architecture/policy"
)

type release struct {
	Format      int      `json:"format"`
	Application string   `json:"application"`
	Revision    string   `json:"revision"`
	BaseCommit  string   `json:"baseCommit"`
	Modified    bool     `json:"modifiedInputs"`
	Tools       versions `json:"tools"`
	PostgreSQL  int      `json:"postgresqlMajor"`
	Schema      int      `json:"migration"`
	Components  []string `json:"dependencies"`
}

func (b builder) run(dir, program string, args ...string) error {
	cmd := b.command(dir, program, args...)
	cmd.Stdout = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w", program, args[0], err)
	}
	return nil
}

func (b builder) binaries(src, live, revision string) error {
	for _, pkg := range policy.SiteCommands() {
		output := filepath.Join(live, "bin", path.Base(pkg))
		flags := "-s -w -X " + policy.Host + "internal/platform/version.Revision=" + revision
		if err := b.run(src, "go", "build", "-trimpath", "-mod=readonly", "-buildvcs=false", "-ldflags", flags, "-o", output, "./"+pkg); err != nil {
			return err
		}
		if err := os.Chmod(output, 0755); err != nil {
			return err
		}
	}
	ctl := filepath.Join(live, "bin", "campusosctl")
	reported, err := b.output(live, ctl, "version", "--revision")
	if err != nil || reported != revision {
		return errors.New("release revision missing from CLI")
	}
	reported, err = b.output(live, ctl, "version")
	if err != nil || reported != version.Display {
		return errors.New("release version mismatch")
	}
	return nil
}

// A gzip sidecar is an alternate representation of an allowed application
// chunk. It is never a standalone input or an arbitrary file to publish.
func webAsset(file string, files []string) bool {
	if file == "index.html" || file == "favicon.svg" {
		return true
	}
	if path.Dir(file) != "assets" || !valid(file) {
		return false
	}
	raw := strings.TrimSuffix(file, ".gz")
	if raw != file {
		if _, ok := slices.BinarySearch(files, raw); !ok {
			return false
		}
	}
	return path.Ext(raw) == ".js" || path.Ext(raw) == ".css"
}

func (b builder) frontend(src, live string) error {
	apps := filepath.Join(src, "apps")
	args := []string{"install", "--frozen-lockfile", "--ignore-scripts"}
	if b.offline {
		args = append(args, "--offline")
	}
	if err := b.run(apps, "pnpm", args...); err != nil {
		return err
	}
	for _, name := range []string{"web", "admin"} {
		if err := b.run(apps, "pnpm", "--filter", "@campusos/"+name, "build"); err != nil {
			return err
		}
		dist := filepath.Join(apps, name, "dist")
		files, err := inventory(dist)
		if err != nil {
			return err
		}
		for _, file := range files {
			if !webAsset(file, files) {
				return fmt.Errorf("unexpected public file %s/%s", name, file)
			}
			if err = copyFile(dist, file, live, name+"/"+file, 0644); err != nil {
				return err
			}
		}
		if _, err = describe(live, name+"/index.html"); err != nil {
			return err
		}
	}
	return nil
}

func (b builder) metadata(src, live, revision string, in inputs) error {
	r := release{Format: 1, Application: version.Display, Revision: revision, BaseCommit: in.BaseCommit,
		Modified: in.Modified, Tools: in.Tools, PostgreSQL: 16}
	steps, err := modular.Chain()
	if err != nil {
		return err
	}
	var paths []string
	for _, e := range in.Files {
		paths = append(paths, e.Path)
		if strings.HasPrefix(e.Path, "migrations/modular/") && path.Ext(e.Path) == ".sql" {
			if r.Schema >= len(steps) || steps[r.Schema].Name != path.Base(e.Path) || steps[r.Schema].Checksum != e.SHA256 {
				return errors.New("migration source differs from embedded chain")
			}
			r.Schema++
			if err := copyFile(src, e.Path, live, "migrations/"+path.Base(e.Path), 0644); err != nil {
				return err
			}
		}
	}
	after, err := catalog(src, paths)
	if err != nil {
		return err
	}
	if r.Schema != len(steps) || !slices.Equal(in.Files, after) {
		return errors.New("release inputs changed during build")
	}
	for _, file := range append([]string{"LICENSE"}, descriptions...) {
		if err := copyFile(src, file, live, path.Base(file), 0644); err != nil {
			return err
		}
	}
	for _, file := range deployment {
		if err := copyFile(src, file, live, file, 0644); err != nil {
			return err
		}
	}
	dirs, err := b.dependencies(src)
	if err != nil {
		return err
	}
	names, licenses, err := notices(dirs)
	if err != nil {
		return err
	}
	r.Components = names
	if err = write(live, "THIRD_PARTY.txt", licenses); err != nil {
		return err
	}
	data, err := canonical(r)
	if err != nil {
		return err
	}
	return write(live, "release.json", data)
}

func (b builder) assemble(src, dist, revision string, in inputs) (string, error) {
	live := filepath.Join(dist, "runtime")
	if err := os.MkdirAll(live, 0755); err != nil {
		return "", err
	}
	if err := archive(src, filepath.Join(dist, sourceTar), "source"); err != nil {
		return "", err
	}
	if err := b.binaries(src, live, revision); err != nil {
		return "", err
	}
	if err := b.frontend(src, live); err != nil {
		return "", err
	}
	if err := b.metadata(src, live, revision, in); err != nil {
		return "", err
	}
	names, err := inventory(live)
	if err != nil {
		return "", err
	}
	if _, err = checksums(live, inner, names); err != nil {
		return "", err
	}
	if err = archive(live, filepath.Join(dist, runtimeTar), "campusos"); err != nil {
		return "", err
	}
	checksum, err := checksums(dist, outer, []string{runtimeTar, sourceTar, "runtime/" + inner})
	if err != nil {
		return "", err
	}
	return checksum, verify(dist, checksum)
}
