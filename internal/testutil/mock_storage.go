package testutil

import "github.com/MichalKrywult/mindgo/internal/domain"

// MockStorage pretends to be real storage for tests
// it remembers last state of storage
type MockStorage struct {
	entries []domain.MoodEntry
	SaveErr error
}

func (m *MockStorage) Save(entries []domain.MoodEntry) error {

	if m.SaveErr != nil {
		return m.SaveErr
	}

	m.entries = make([]domain.MoodEntry, len(entries))

	for i, entry := range entries {
		m.entries[i] = entry

		m.entries[i].Tags = make([]string, len(entry.Tags))
		copy(m.entries[i].Tags, entry.Tags)
	}

	return nil
}

func (m *MockStorage) Load() ([]domain.MoodEntry, error) {
	entries := make([]domain.MoodEntry, len(m.entries))

	for i, entry := range m.entries {
		entries[i] = entry

		entries[i].Tags = make([]string, len(m.entries[i].Tags))
		copy(entries[i].Tags, m.entries[i].Tags)
	}

	return entries, nil
}
