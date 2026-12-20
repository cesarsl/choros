//go:build go1.27

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func checkGeneratedMatch(t *testing.T, outRoot, repoRoot string, files []string) {
	t.Helper()
	for _, rel := range files {
		want, err := os.ReadFile(filepath.Join(repoRoot, rel))
		if err != nil {
			t.Errorf("read checked-in %s: %v", rel, err)
			continue
		}
		got, err := os.ReadFile(filepath.Join(outRoot, rel))
		if err != nil {
			t.Errorf("read generated %s: %v", rel, err)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("generated %s differs from checked-in file", rel)
		}
	}
}
