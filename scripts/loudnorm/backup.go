package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// manifestName is the file in the backup folder that remembers our outputs.
const manifestName = "manifest.json"

// manifest maps a media-relative clip path to the SHA-256 of the file this
// script last wrote there. A match means the clip on disk is our output and
// its backup is the true original.
type manifest struct {
	path    string
	Outputs map[string]string `json:"outputs"`
}

func loadManifest(backupDir string) (*manifest, error) {
	m := &manifest{path: filepath.Join(backupDir, manifestName), Outputs: map[string]string{}}
	raw, err := os.ReadFile(m.path)
	if errors.Is(err, fs.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return nil, fmt.Errorf("manifest: %w", err)
	}
	if err := json.Unmarshal(raw, m); err != nil {
		return nil, fmt.Errorf("manifest %s: %w", m.path, err)
	}
	if m.Outputs == nil {
		m.Outputs = map[string]string{}
	}
	return m, nil
}

// record stores the hash of the file just written and saves the manifest.
func (m *manifest) record(rel, path string) error {
	sum, err := fileHash(path)
	if err != nil {
		return fmt.Errorf("manifest: %w", err)
	}
	m.Outputs[rel] = sum
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("manifest: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(m.path), 0o755); err != nil {
		return fmt.Errorf("manifest: %w", err)
	}
	tmp := m.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return fmt.Errorf("manifest: %w", err)
	}
	if err := os.Rename(tmp, m.path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("manifest: %w", err)
	}
	return nil
}

// sourcePlan says which file to encode from and what to do with the backup.
type sourcePlan struct {
	// src is the file ffmpeg reads.
	src string
	// backup is where this clip's original lives.
	backup string
	// fromBackup is true when src is the backup, not the clip on disk.
	fromBackup bool
	// refreshBackup copies the clip on disk to backup before it is replaced.
	refreshBackup bool
}

// planSource picks the encode source for one clip.
//
//  1. The clip is our last output and a backup exists: encode from the backup.
//  2. The clip changed since our last output (a new file with the same name):
//     it is the new original, so it replaces the backup.
//  3. No record: first run for this clip. A backup without a record (from an
//     older run) is kept as is, since we cannot tell which file is the original.
func planSource(o options, rel, path string) (sourcePlan, error) {
	p := sourcePlan{src: path, backup: filepath.Join(o.backup, filepath.FromSlash(rel))}
	_, err := os.Stat(p.backup)
	hasBackup := err == nil
	recorded, known := o.manifest.Outputs[rel]
	if !known {
		p.refreshBackup = !hasBackup
		return p, nil
	}
	cur, err := fileHash(path)
	if err != nil {
		return p, err
	}
	if cur == recorded && hasBackup {
		p.src = p.backup
		p.fromBackup = true
		return p, nil
	}
	p.refreshBackup = true
	return p, nil
}

func fileHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// copyFile copies src over dst, creating parent folders.
func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}
