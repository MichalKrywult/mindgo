package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/MichalKrywult/mindgo/internal/domain"
	"github.com/MichalKrywult/mindgo/internal/testutil"
)

func TestFileStorage_SaveAndLoad(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test_moods.json")

	storage := &FileStorage{Filename: filePath}

	entries := []domain.MoodEntry{
		{
			ID:   1,
			Mood: 5,
			Note: "Test",
			Tags: []string{"work", "important", "go"},
		},
		{
			ID:   2,
			Mood: 3,
			Note: "Sport",
			Tags: []string{"gym", "cycling"},
		},
	}

	if err := storage.Save(entries); err != nil {
		t.Fatalf("unexpected save error: %v", err)
	}

	loaded, err := storage.Load()
	if err != nil {
		t.Fatalf("unexpected load error: %v", err)
	}

	if !reflect.DeepEqual(entries, loaded) {
		t.Errorf("loaded data mismatch:\nwant: %+v\ngot:  %+v", entries, loaded)
	}
}

func TestFileStorage_SaveReplacesExistingFile(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := "test_moods.json"
	fullPath := filepath.Join(tmpDir, filePath)

	date := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

	fs := FileStorage{Filename: fullPath}
	oldEntries := []domain.MoodEntry{{ID: 1, Mood: 5, Note: "Old", Date: date}, {ID: 2, Mood: 2, Note: "Old", Date: date}}

	err := fs.Save(oldEntries)
	if err != nil {
		t.Fatalf("unexpected save error: %v", err)
	}

	newEntries := []domain.MoodEntry{{ID: 3, Mood: 8, Note: "New", Date: date}, {ID: 4, Mood: 9, Note: "New", Date: date}}
	err = fs.Save(newEntries)
	if err != nil {
		t.Fatalf("unexpected save error: %v", err)
	}

	loadedEntries, err := fs.Load()
	if err != nil {
		t.Fatalf("unexpected load error: %v", err)
	}

	if !reflect.DeepEqual(newEntries, loadedEntries) {
		t.Errorf("loaded data mismatch:\nwant: %+v\ngot:  %+v", newEntries, loadedEntries)
	}

	files, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("failed to read temporary directory: %v", err)
	}

	if len(files) != 1 {
		t.Fatalf("expected 1 file in temporary directory, got %d", len(files))
	}

	if files[0].Name() != filePath {
		t.Errorf("expected file %q to remain, got %q", filePath, files[0].Name())
	}
}

func TestFileStorage_SaveRenameFailure(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := "test_moods.json"
	fullPath := filepath.Join(tmpDir, filePath)

	// create a directory instead of a file to force os.Rename to fail
	err := os.Mkdir(fullPath, 0755)
	if err != nil {
		t.Fatalf("failed to create directory: %v", err)
	}

	entries := []domain.MoodEntry{
		{ID: 1, Mood: 5, Note: "New", Date: time.Now()},
	}

	fs := FileStorage{Filename: fullPath}

	err = fs.Save(entries)
	if err == nil {
		t.Fatal("expected rename error, got nil")
	}

	// verify that the error comes from the rename operation
	var linkErr *os.LinkError
	if !errors.As(err, &linkErr) {
		t.Fatalf("expected *os.LinkError, got %T: %v", err, err)
	}

	if linkErr.Op != "rename" {
		t.Errorf("expected operation %q, got %q", "rename", linkErr.Op)
	}

	if linkErr.New != fullPath {
		t.Errorf("expected destination path %q, got %q", fullPath, linkErr.New)
	}

	// erify that the original dir exists
	info, err := os.Stat(fullPath)
	if err != nil {
		t.Fatalf("expected original directory to remain: %v", err)
	}

	if !info.IsDir() {
		t.Fatal("expected original destination to remain a directory")
	}

	files, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("failed to read temporary directory: %v", err)
	}

	if len(files) != 1 {
		t.Fatalf("expected 1 entry in temporary directory, got %d", len(files))
	}

	if files[0].Name() != filePath {
		t.Errorf("expected %q to remain, got %q", filePath, files[0].Name())
	}
}

func TestFileStorage_LoadNonExistentFile(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "non_existent.json")

	storage := &FileStorage{Filename: filePath}

	entries, err := storage.Load()
	if err != nil {
		t.Fatalf("expected no error for non-existent file, got: %v", err)
	}

	if len(entries) != 0 {
		t.Errorf("expected empty slice, got %d entries", len(entries))
	}
}

func TestFileStorage_LoadCorruptedFile(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "invalid.json")

	err := os.WriteFile(filePath, []byte("not json"), 0644)
	if err != nil {
		t.Fatal(err)
	}

	storage := &FileStorage{Filename: filePath}

	_, err = storage.Load()

	if err == nil {
		t.Fatal("expected error for invalid json format")
	}

}

func TestFileStorage_LoadEmptyFile(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "empty.json")

	err := os.WriteFile(filePath, []byte(""), 0644)
	if err != nil {
		t.Fatal(err)
	}

	storage := &FileStorage{Filename: filePath}

	entries, err := storage.Load()

	if err != nil {
		t.Fatalf("expected nil, got %v", err)
	}

	if len(entries) != 0 {
		t.Fatalf("expected 0, got %v", len(entries))
	}

}

func TestMockStorage_SaveCopiesEntries(t *testing.T) {
	storage := &testutil.MockStorage{}
	entries := []domain.MoodEntry{
		{
			Mood: 5,
			Note: "Old",
			Tags: []string{"test1", "test2"},
		},
	}

	err := storage.Save(entries)
	if err != nil {
		t.Fatalf("unexpected save error: %v", err)
	}

	entries[0].Mood = 4
	entries[0].Note = "New"
	entries[0].Tags[0] = "changed"

	loaded, err := storage.Load()
	if err != nil {
		t.Fatalf("unexpected load error: %v", err)
	}

	if loaded[0].Mood != 5 {
		t.Errorf("storage was modified through original slice (Mood value)")
	}

	if loaded[0].Note != "Old" {
		t.Errorf("storage was modified through original slice (Note)")
	}

	if loaded[0].Tags[0] != "test1" {
		t.Errorf("storage was modified through original slice (Tags)")
	}
}
func TestMockStorage_LoadCopiesEntries(t *testing.T) {
	storage := &testutil.MockStorage{}
	entries := []domain.MoodEntry{{Mood: 5, Note: "Old"}}

	err := storage.Save(entries)
	if err != nil {
		t.Fatalf("unexpected save error: %v", err)
	}

	loaded, err := storage.Load()
	if err != nil {
		t.Fatalf("unexpected load error: %v", err)
	}

	loaded[0].Mood = 4
	loaded[0].Note = "New"

	loadedAgain, err := storage.Load()
	if err != nil {
		t.Fatalf("unexpected load error: %v", err)
	}

	if loadedAgain[0].Mood != 5 {
		t.Errorf("expected mood: %v, got %d", entries[0].Mood, loadedAgain[0].Mood)
	}

	if loadedAgain[0].Note != "Old" {
		t.Errorf("expected note %q, got %q", entries[0].Note, loadedAgain[0].Note)
	}
}

func TestFileStorage_SavePreservesOriginalOnFailure(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := "test_moods.json"
	fullPath := filepath.Join(tmpDir, filePath)

	oldEntries := []domain.MoodEntry{{ID: 1, Mood: 5, Note: "Old", Date: time.Now()}, {ID: 2, Mood: 2, Note: "Old", Date: time.Now()}}
	oldData, err := json.Marshal(oldEntries)
	if err != nil {
		t.Fatalf("failed to marshal entries: %v", err)
	}

	err = os.WriteFile(fullPath, oldData, 0644)
	if err != nil {
		t.Fatalf("failed to write entries to file: %v", err)
	}

	newEntries := []domain.MoodEntry{{ID: 3, Mood: 8, Note: "New", Date: time.Now()}, {ID: 4, Mood: 9, Note: "New", Date: time.Now()}}
	expectedErr := errors.New("simulated write failure")

	failingWrite := func(name string, data []byte, perm os.FileMode) error {
		f, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, perm)
		// open file | create if doesnt exist | if exists, clear it
		if err != nil {
			return err
		}
		defer f.Close()

		half := len(data) / 2
		if _, err := f.Write(data[:half]); err != nil {
			return err
		}

		return expectedErr
	}

	fs := FileStorage{Filename: fullPath, writeFile: failingWrite}
	err = fs.Save(newEntries)
	if !errors.Is(err, expectedErr) {
		t.Errorf("expected err: %v, got: %v", expectedErr, err)
	}

	newData, err := os.ReadFile(fullPath)
	if err != nil {
		t.Fatalf("failed to read file: %v", err)
	}

	if !bytes.Equal(oldData, newData) {
		t.Fatalf("original file was modified despite save failure")
	}

	files, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("failed to read temporary directory: %v", err)
	}

	if len(files) != 1 {
		t.Fatalf("expected 1 file in temporary directory, got %d", len(files))
	}

	if files[0].Name() != filePath {
		t.Errorf("expected file %q to remain, got %q", filePath, files[0].Name())
	}
}
