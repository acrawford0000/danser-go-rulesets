package skin

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/wieku/danser-go/app/settings"
	"github.com/wieku/danser-go/framework/env"
	"github.com/wieku/danser-go/framework/files"
)

func openSkinFiles(name string) (*files.FileMap, error) {
	if id, found := strings.CutPrefix(name, "lazer:"); found {
		lib, err := settings.General.LazerLibrary()
		if err != nil {
			return nil, err
		}
		if entry := lib.Skin(id); entry != nil {
			return entry.Media(), nil
		}
		return nil, fmt.Errorf("skin %s was not found in the osu!lazer library", id)
	}
	filename := name
	if !filepath.IsAbs(filename) {
		filename = filepath.Join(settings.General.GetSkinsDir(), filename)
	}
	info, err := os.Stat(filename)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return files.NewFileMap(filename)
	}
	if !strings.EqualFold(filepath.Ext(filename), ".osk") {
		return nil, fmt.Errorf("expected a skin folder or .osk file")
	}
	directory, err := unpackSkin(filename, filepath.Join(env.DataDir(), "cache", "skin-archives"))
	if err != nil {
		return nil, err
	}
	return files.NewFileMap(directory)
}

// Publish a complete directory atomically so multiple renders can share it.
func unpackSkin(filename, cache string) (string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	size, err := io.Copy(hash, file)
	if err != nil {
		return "", err
	}
	directory := filepath.Join(cache, hex.EncodeToString(hash.Sum(nil)))
	if info, err := os.Stat(directory); err == nil && info.IsDir() {
		return directory, nil
	}
	archive, err := zip.NewReader(file, size)
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(cache, 0700); err != nil {
		return "", err
	}
	staging, err := os.MkdirTemp(cache, "import-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(staging)
	if err = extractSkin(archive, staging); err != nil {
		return "", err
	}
	if err = os.Rename(staging, directory); err != nil {
		if info, statErr := os.Stat(directory); statErr != nil || !info.IsDir() {
			return "", err
		}
	}
	return directory, nil
}

func extractSkin(archive *zip.Reader, directory string) error {
	const maxSkinBytes = 1 << 30
	var total uint64
	root, err := os.OpenRoot(directory)
	if err != nil {
		return err
	}
	defer root.Close()
	for _, entry := range archive.File {
		name := strings.TrimSuffix(strings.ReplaceAll(entry.Name, "\\", "/"), "/")
		if !filepath.IsLocal(filepath.FromSlash(name)) || path.Clean(name) != name || strings.ContainsRune(name, ':') {
			return fmt.Errorf("invalid skin archive path %q", entry.Name)
		}
		if entry.FileInfo().IsDir() {
			if err = root.MkdirAll(filepath.FromSlash(name), 0700); err != nil {
				return err
			}
			continue
		}
		if !entry.Mode().IsRegular() || entry.UncompressedSize64 > maxSkinBytes-total {
			return fmt.Errorf("unsupported skin archive entry %q", entry.Name)
		}
		total += entry.UncompressedSize64
		if err = root.MkdirAll(filepath.FromSlash(path.Dir(name)), 0700); err != nil {
			return err
		}
		if err = extractSkinFile(root, filepath.FromSlash(name), entry); err != nil {
			return err
		}
	}
	return nil
}

func extractSkinFile(root *os.Root, name string, entry *zip.File) error {
	input, err := entry.Open()
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(output, input)
	closeErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}
