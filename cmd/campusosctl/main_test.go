package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/campusos/CampusOS/internal/platform/version"
)

func TestModularEntrypoint(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
		want string
	}{
		{nil, 2, "instance init"},
		{[]string{"version", "--short"}, 0, version.Number},
		{[]string{"version", "--revision"}, 0, version.Revision},
		{[]string{"help"}, 0, "admin-init"},
		{[]string{"instance"}, 2, "instance init"},
		{[]string{"plugin", "private-input"}, 2, "instance init"},
		{[]string{"database-backup"}, 2, "instance init"},
		{[]string{"recovery"}, 2, "instance init"},
	} {
		var stdout, stderr bytes.Buffer
		code := run(tc.args, &stdout, &stderr)
		got := stdout.String() + stderr.String()
		if code != tc.code || (code == 0) != (stderr.Len() == 0) || !strings.Contains(got, tc.want) || strings.Contains(got, "private-input") || strings.Contains(got, "database-backup") {
			t.Errorf("args=%q code=%d output=%q", tc.args, code, got)
		}
	}
}
