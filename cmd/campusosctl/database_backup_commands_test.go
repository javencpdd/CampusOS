package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestDatabaseBackupCLIRequiresExplicitOfflineRestoreAndFixedAction(t *testing.T) {
	for _, args := range [][]string{{}, {"restore", "--archive", "owned.tar", "--database", "owned"}, {"restore", "--archive", "owned.tar", "--confirm-offline"}, {"extract", "--archive", "owned.tar"}, {"unknown", "--archive", "owned.tar"}, {"verify", "--archive", "owned.tar", "unexpected"}} {
		var out, errout bytes.Buffer
		if code := run(append([]string{"database-backup"}, args...), &out, &errout); code != 2 {
			t.Fatal("unsafe/incomplete CLI request accepted", args, code)
		}
	}
	var out, errout bytes.Buffer
	if code := run([]string{"database-backup", "verify", "--archive", "does-not-exist-owned-fixture"}, &out, &errout); code != 1 || strings.Contains(errout.String(), "does-not-exist-owned-fixture") {
		t.Fatal("private path/error leaked", code, errout.String())
	}
}
