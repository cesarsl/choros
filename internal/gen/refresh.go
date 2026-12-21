package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

func snapshotDir(root string) string {
	return filepath.Join(root, "internal", "gen", "data")
}

// Keep temporary files on the same filesystem as their destinations.
func stageRefresh(root string) (string, error) {
	stage, err := os.MkdirTemp(root, ".choros-refresh-*")
	if err != nil {
		return "", err
	}
	if err := os.CopyFS(snapshotDir(stage), os.DirFS(snapshotDir(root))); err != nil {
		os.RemoveAll(stage)
		return "", err
	}
	return stage, nil
}

// Only publish changed files. Save originals outside the staging tree so
// they survive cleanup if the filesystem also fails during rollback.
func publishRefresh(root, stage string) error {
	backup, err := os.MkdirTemp(root, ".choros-backup-*")
	if err != nil {
		return err
	}
	type change struct{ dest, original string }
	var changes []change
	err = fs.WalkDir(os.DirFS(stage), ".", func(rel string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		src, dest := filepath.Join(stage, rel), filepath.Join(root, rel)
		c := change{dest: dest}
		info, err := os.Lstat(dest)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if err == nil {
			if !info.Mode().IsRegular() {
				return fmt.Errorf("refusing to replace non-regular file %s", dest)
			}
			before, err := os.ReadFile(dest)
			if err != nil {
				return err
			}
			after, err := os.ReadFile(src)
			if err != nil {
				return err
			}
			if bytes.Equal(before, after) {
				return nil
			}
			c.original = filepath.Join(backup, rel)
			if err := os.MkdirAll(filepath.Dir(c.original), 0755); err != nil {
				return err
			}
			if err := os.Rename(dest, c.original); err != nil {
				return err
			}
		}
		if err := os.Rename(src, dest); err != nil {
			if c.original != "" {
				changes = append(changes, c)
			}
			return err
		}
		changes = append(changes, c)
		return nil
	})
	if err != nil {
		var rollback error
		for _, c := range slices.Backward(changes) {
			if c.original == "" {
				rollback = errors.Join(rollback, os.Remove(c.dest))
			} else {
				rollback = errors.Join(rollback, os.Rename(c.original, c.dest))
			}
		}
		if rollback != nil {
			return errors.Join(err, fmt.Errorf("rollback failed, originals retained in %s: %w", backup, rollback))
		}
	}
	return errors.Join(err, os.RemoveAll(backup))
}
