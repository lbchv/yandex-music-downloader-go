package fsutil

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestTempPathUsesHashOfBaseName(t *testing.T) {
	first := TempPath(filepath.Join("music", "a", "song.m4a"))
	second := TempPath(filepath.Join("other", "song.m4a"))
	if filepath.Base(first) != filepath.Base(second) {
		t.Fatalf("temp names differ for the same base: %q vs %q", first, second)
	}
	if !strings.HasPrefix(filepath.Base(first), ".yandex-music-downloader.") || !strings.HasSuffix(first, ".tmp") {
		t.Fatalf("unexpected temp path: %q", first)
	}
}

func TestTempPathGolden(t *testing.T) {
	want := filepath.Join("music", ".yandex-music-downloader.9fbdd2b3d48801ef1c929615500ca6748d83f4b8095d14d7326d17ae4c3d288e.tmp")
	if got := TempPath(filepath.Join("music", "song.m4a")); got != want {
		t.Fatalf("TempPath() = %q, want %q", got, want)
	}
}

func TestWriteAtomicRenamesAndReplaces(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "song.mp3")
	if err := os.WriteFile(target, []byte("old"), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := WriteAtomic(target, []byte("new"), nil); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "new" {
		t.Fatalf("data = %q", data)
	}
	if _, err := os.Stat(TempPath(target)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("temporary file still exists: %v", err)
	}
}

func TestWriteAtomicHookFailureRemovesTemp(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "song.mp3")
	hookErr := errors.New("hook failed")
	err := WriteAtomic(target, []byte("data"), func(tmpPath string) error {
		if _, statErr := os.Stat(tmpPath); statErr != nil {
			t.Fatalf("temp file missing in hook: %v", statErr)
		}
		return hookErr
	})
	if !errors.Is(err, hookErr) {
		t.Fatalf("err = %v, want %v", err, hookErr)
	}
	if _, statErr := os.Stat(target); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("target should not exist, stat err = %v", statErr)
	}
	if _, statErr := os.Stat(TempPath(target)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("temp file should be removed, stat err = %v", statErr)
	}
}

func TestWriteAtomicRestoresTempMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix permissions are not available on windows")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "song.mp3")
	tmp := TempPath(target)
	if err := os.WriteFile(tmp, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(tmp, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteAtomic(target, []byte("new"), func(path string) error {
		return os.Chmod(path, 0o600)
	}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o644 {
		t.Fatalf("mode = %o, want 644", info.Mode().Perm())
	}
}

func TestIsFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0o666); err != nil {
		t.Fatal(err)
	}
	if !IsFile(file) {
		t.Fatal("IsFile(file) = false")
	}
	if IsFile(dir) {
		t.Fatal("IsFile(dir) = true")
	}
	if IsFile(filepath.Join(dir, "missing")) {
		t.Fatal("IsFile(missing) = true")
	}
}
