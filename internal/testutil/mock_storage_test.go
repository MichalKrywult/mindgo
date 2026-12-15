package testutil

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/MichalKrywult/mindgo/internal/domain"
)

func TestMockStorage_SavePreservesDataOnFailure(t *testing.T) {

	mock := MockStorage{}

	oldEntries := []domain.MoodEntry{
		{ID: 1, Mood: 5, Note: "Old", Date: time.Now(), Tags: []string{"tag1", "tag2"}},
		{ID: 2, Mood: 2, Note: "Old", Date: time.Now(), Tags: []string{"tag3", "tag4"}},
	}

	err := mock.Save(oldEntries)
	if err != nil {
		t.Fatalf("failed to write entries to the mock: %v", err)
	}

	expectedErr := errors.New("simulated write failure")
	mock.SaveErr = expectedErr

	newEntries := []domain.MoodEntry{{ID: 3, Mood: 8, Note: "New", Date: time.Now()}, {ID: 4, Mood: 9, Note: "New", Date: time.Now()}}

	err = mock.Save(newEntries)
	if !errors.Is(err, expectedErr) {
		t.Errorf("entries were written to the mock, despite expected failure: %v, got: %v instead", expectedErr, err)
	}

	data, err := mock.Load()
	if err != nil {
		t.Fatalf("failed to load data from the mock: %v", err)
	}

	if !reflect.DeepEqual(data, oldEntries) {
		t.Errorf("storage data mismatch:\nwant: %+v\ngot:  %+v", oldEntries, data)
	}
}
