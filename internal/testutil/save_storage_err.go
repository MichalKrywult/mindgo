package testutil

import (
	"fmt"

	"github.com/MichalKrywult/mindgo/internal/domain"
)

type SaveErrorStorage struct{}

func (s *SaveErrorStorage) Save([]domain.MoodEntry) error {
	return fmt.Errorf("save error")
}

func (s *SaveErrorStorage) Load() ([]domain.MoodEntry, error) {
	return []domain.MoodEntry{}, nil
}
