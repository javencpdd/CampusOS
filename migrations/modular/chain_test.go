package modular

import (
	"testing"
	"testing/fstest"
)

func TestChainRejectsGapsDuplicatesAndEmptyFiles(t *testing.T) {
	for _, files := range []fstest.MapFS{
		{},
		{"000001_empty.sql": {Data: []byte(" ")}},
		{"000002_late.sql": {Data: []byte("SELECT 1")}},
		{"000001_one.sql": {Data: []byte("SELECT 1")}, "000001_two.sql": {Data: []byte("SELECT 2")}},
	} {
		if _, err := readChain(files); err == nil {
			t.Fatalf("accepted invalid migration chain: %v", files)
		}
	}
}
