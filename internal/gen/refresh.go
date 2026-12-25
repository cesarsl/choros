package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	refreshJournalName = ".choros-refresh-transaction.json"
)

type refreshEntry struct {
	Path        string `json:"path"`
	HadOriginal bool   `json:"had_original"`
}

type refreshJournal struct {
	Backup string         `json:"backup"`
	Files  []refreshEntry `json:"files"`
}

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
	if err := os.CopyFS(filepath.Join(stage, "internal", "sites"), os.DirFS(filepath.Join(root, "internal", "sites"))); err != nil {
		os.RemoveAll(stage)
		return "", err
	}
	return stage, nil
}

// publishRefresh journals every changed path before publishing. A later
// generator invocation rolls back an unfinished transaction from the journal.
func publishRefresh(root, stage string) error {
	var files []refreshEntry
	err := fs.WalkDir(os.DirFS(stage), ".", func(rel string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		rel = filepath.FromSlash(rel) // WalkDir uses slashes on every OS.
		src, dest := filepath.Join(stage, rel), filepath.Join(root, rel)
		srcInfo, err := os.Lstat(src)
		if err != nil {
			return err
		}
		if !srcInfo.Mode().IsRegular() {
			return fmt.Errorf("refusing to publish non-regular file %s", src)
		}
		destInfo, statErr := os.Lstat(dest)
		hadOriginal := statErr == nil
		if statErr != nil && !os.IsNotExist(statErr) {
			return statErr
		}
		if hadOriginal && !destInfo.Mode().IsRegular() {
			return fmt.Errorf("refusing to replace non-regular file %s", dest)
		}
		var before []byte
		if hadOriginal {
			before, err = os.ReadFile(dest)
			if err != nil {
				return err
			}
		}
		after, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		if hadOriginal && bytes.Equal(before, after) {
			return nil
		}
		files = append(files, refreshEntry{Path: rel, HadOriginal: hadOriginal})
		return nil
	})
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return nil
	}

	backup, err := os.MkdirTemp(root, ".choros-backup-*")
	if err != nil {
		return err
	}
	backupName := filepath.Base(backup)
	for _, file := range files {
		if !file.HadOriginal {
			continue
		}
		if err := copyRefreshOriginal(root, backupName, file.Path); err != nil {
			return errors.Join(err, os.RemoveAll(backup))
		}
	}
	journal := refreshJournal{Backup: backupName, Files: files}
	if err := createRefreshJournal(root, journal); err != nil {
		return errors.Join(err, os.RemoveAll(backup))
	}

	for _, file := range files {
		src, dest := filepath.Join(stage, file.Path), filepath.Join(root, file.Path)
		if file.HadOriginal {
			displaced := filepath.Join(backup, "displaced", file.Path)
			if err := os.MkdirAll(filepath.Dir(displaced), 0o755); err != nil {
				return errors.Join(err, recoverRefresh(root))
			}
			if err := os.Rename(dest, displaced); err != nil {
				return errors.Join(err, recoverRefresh(root))
			}
		}
		if err := os.Rename(src, dest); err != nil {
			return errors.Join(err, recoverRefresh(root))
		}
	}
	return finishRefresh(root, journal.Backup)
}

// recoverRefresh restores originals after an interrupted publication.
func recoverRefresh(root string) error {
	journalPath := filepath.Join(root, refreshJournalName)
	data, err := os.ReadFile(journalPath)
	if os.IsNotExist(err) {
		return cleanupOrphanRefreshArtifacts(root)
	}
	if err != nil {
		return err
	}
	var journal refreshJournal
	if err := json.Unmarshal(data, &journal); err != nil {
		return fmt.Errorf("read interrupted refresh journal %s: %w", journalPath, err)
	}
	backup, err := refreshBackupPath(root, journal.Backup)
	if err != nil {
		return err
	}
	if err := rollbackRefresh(root, backup, journal.Files); err != nil {
		return fmt.Errorf("recover interrupted refresh from %s: %w", backup, err)
	}
	return finishRefresh(root, journal.Backup)
}

func rollbackRefresh(root, backup string, files []refreshEntry) error {
	var rollbackErr error
	for _, file := range slices.Backward(files) {
		if !validRefreshPath(file.Path) {
			rollbackErr = errors.Join(rollbackErr, fmt.Errorf("invalid path in refresh journal: %q", file.Path))
			continue
		}
		dest := filepath.Join(root, file.Path)
		if file.HadOriginal {
			rollbackErr = errors.Join(rollbackErr, restoreRefreshOriginal(backup, file.Path, dest))
			continue
		}
		if err := removeRefreshFile(dest); err != nil {
			rollbackErr = errors.Join(rollbackErr, err)
		}
	}
	return rollbackErr
}

func copyRefreshOriginal(root, backup, rel string) error {
	if !validRefreshPath(rel) {
		return fmt.Errorf("invalid refresh path: %q", rel)
	}
	src := filepath.Join(root, rel)
	dest := filepath.Join(root, backup, "originals", rel)
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("refusing to back up non-regular file %s", src)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, in)
	if copyErr == nil {
		copyErr = out.Chmod(info.Mode().Perm())
	}
	if copyErr == nil {
		copyErr = out.Sync()
	}
	closeErr := out.Close()
	return errors.Join(copyErr, closeErr)
}

func restoreRefreshOriginal(backup, rel, dest string) error {
	src := filepath.Join(backup, "originals", rel)
	info, err := os.Lstat(src)
	if err != nil {
		return fmt.Errorf("read original backup %s: %w", src, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("original backup is not a regular file: %s", src)
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.CreateTemp(filepath.Dir(dest), ".choros-restore-*")
	if err != nil {
		return err
	}
	tmp := out.Name()
	defer os.Remove(tmp)
	_, copyErr := io.Copy(out, in)
	if copyErr == nil {
		copyErr = out.Chmod(info.Mode().Perm())
	}
	if copyErr == nil {
		copyErr = out.Sync()
	}
	closeErr := out.Close()
	if err := errors.Join(copyErr, closeErr); err != nil {
		return err
	}
	if err := os.Rename(tmp, dest); err == nil {
		return nil
	} else {
		if removeErr := removeRefreshFile(dest); removeErr != nil {
			return errors.Join(err, removeErr)
		}
		if retryErr := os.Rename(tmp, dest); retryErr != nil {
			return errors.Join(err, retryErr)
		}
		return nil
	}
}

func createRefreshJournal(root string, journal refreshJournal) error {
	data, err := json.Marshal(journal)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(root, ".choros-journal-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	journalPath := filepath.Join(root, refreshJournalName)
	if err := os.Link(tmpName, journalPath); err != nil {
		return err
	}
	_ = os.Remove(tmpName)
	return nil
}

func removeRefreshFile(path string) error {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("refusing to remove non-regular refresh output %s", path)
	}
	return os.Remove(path)
}

func refreshBackupPath(root, name string) (string, error) {
	if filepath.Base(name) != name || !strings.HasPrefix(name, ".choros-backup-") {
		return "", fmt.Errorf("invalid refresh backup path %q", name)
	}
	return filepath.Join(root, name), nil
}

func validRefreshPath(path string) bool {
	if path == "" || filepath.IsAbs(path) || filepath.Clean(path) != path || path == "." || path == ".." {
		return false
	}
	return !strings.HasPrefix(path, ".."+string(filepath.Separator))
}

func finishRefresh(root, backup string) error {
	backupPath, err := refreshBackupPath(root, backup)
	if err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(root, refreshJournalName)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return errors.Join(os.RemoveAll(backupPath), cleanupOrphanRefreshArtifacts(root))
}

func cleanupOrphanRefreshArtifacts(root string) error {
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	var cleanupErr error
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasPrefix(name, ".choros-backup-") &&
			!strings.HasPrefix(name, ".choros-journal-") &&
			!strings.HasPrefix(name, ".choros-refresh-") {
			continue
		}
		if err := os.RemoveAll(filepath.Join(root, name)); err != nil {
			cleanupErr = errors.Join(cleanupErr, err)
		}
	}
	return cleanupErr
}
