package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MichalKrywult/mindgo/internal/domain"
)

type Storage interface {
	Save([]domain.MoodEntry) error
	Load() ([]domain.MoodEntry, error)
}

type FileStorage struct {
	Filename  string
	writeFile func(string, []byte, os.FileMode) error
}

func (fs *FileStorage) Save(entries []domain.MoodEntry) error {

	// data, err := json.Marshal(entries) would write everything in one line
	// while technically correct, it's unreadable for humans
	data, err := json.MarshalIndent(entries, "", "  ") // writes data readable to humans
	if err != nil {
		return fmt.Errorf("failed to marshal entries: %w", err)
	}

	dir := filepath.Dir(fs.Filename)
	tempFile, err := os.CreateTemp(dir, "moods_*.json")
	if err != nil {
		return fmt.Errorf("failed to create temporary file: %w", err)
	}

	tempPath := tempFile.Name()
	defer os.Remove(tempPath)

	err = tempFile.Close()
	if err != nil {
		return fmt.Errorf("failed to close temporary file: %w", err)
	}

	writeFile := fs.writeFile // by default, use os.WriteFile. for easy testing it can be overwritten by test functions (own writeFile field in FileStorage struct)
	if writeFile == nil {
		writeFile = os.WriteFile
	}

	if err := writeFile(tempPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file %s: %w", tempPath, err)
	}

	if err := os.Rename(tempPath, fs.Filename); err != nil {
		return fmt.Errorf("failed to rename moods file: %w", err)
	}

	return nil
}

func (fs *FileStorage) Load() ([]domain.MoodEntry, error) {
	data, err := os.ReadFile(fs.Filename)
	if err != nil {
		if os.IsNotExist(err) {
			return []domain.MoodEntry{}, nil
		}
		return nil, fmt.Errorf("failed to read file %s: %w", fs.Filename, err)
	}

	if len(data) == 0 {
		return []domain.MoodEntry{}, nil
	}

	var entries []domain.MoodEntry

	err = json.Unmarshal(data, &entries)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal entries from %s: %w", fs.Filename, err)
	}

	return entries, nil
}
