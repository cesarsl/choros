//go:build !go1.27

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Exact byte-for-byte drift checks run on Go 1.27 (matching ci.yml), because
// Go's stdlib Unicode/strconv.Quote tables differ across major versions and
// alter escaping in internal/namedata/data_gen.go.
func checkGeneratedMatch(t *testing.T, outRoot, _ string, files []string) {
	t.Helper()
	for _, rel := range files {
		info, err := os.Stat(filepath.Join(outRoot, rel))
		if err != nil {
			t.Errorf("stat generated %s: %v", rel, err)
			continue
		}
		if info.Size() == 0 {
			t.Errorf("generated %s is empty", rel)
		}
	}
}
