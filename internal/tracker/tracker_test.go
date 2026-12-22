package tracker

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/MichalKrywult/mindgo/internal/domain"
	"github.com/MichalKrywult/mindgo/internal/testutil"
)

func TestAddEntry(t *testing.T) {
	tracker, err := NewMoodTracker(&testutil.MockStorage{})
	if err != nil {
		t.Fatalf("failed to create tracker: %v", err)
	}

	now := time.Now()
	entry := domain.MoodEntry{Mood: 2, Date: now, Note: "Test", Tags: []string{"test1", "test2"}}

	got, err := tracker.AddEntry(entry)
	if err != nil {
		t.Fatalf("unexpected error when adding entry: %v", err)
	}

	if got.ID != 1 {
		t.Errorf("expected ID to be 1, got %d", got.ID)
	}

	if got.Mood != entry.Mood {
		t.Errorf("expected mood to be %d, got %d", entry.Mood, got.Mood)
	}

	if !got.Date.Equal(entry.Date) {
		t.Errorf("expected date to be %v, got %v", entry.Date, got.Date)
	}

	if got.Note != entry.Note {
		t.Errorf("expected note to be %q, got %q", entry.Note, got.Note)
	}

	if !reflect.DeepEqual(got.Tags, entry.Tags) {
		t.Errorf("expected tags to be %v, got %v", entry.Tags, got.Tags)
	}

	if len(tracker.entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(tracker.entries))
	}

	if !reflect.DeepEqual(got, tracker.entries[0]) {
		t.Errorf("expected returned entry to match stored entry, got %+v, want %+v", got, tracker.entries[0])
	}
}

func TestAddEntryDoesNotShareReturnedTags(t *testing.T) {
	tracker, err := NewMoodTracker(&testutil.MockStorage{})
	if err != nil {
		t.Fatalf("failed to create tracker: %v", err)
	}

	now := time.Now()
	entry := domain.MoodEntry{Mood: 2, Date: now, Note: "Test", Tags: []string{"original", "test2"}}

	got, err := tracker.AddEntry(entry)
	if err != nil {
		t.Fatalf("unexpected error when adding entry: %v", err)
	}

	entry.Tags[0] = "modified input"

	entries := tracker.GetEntries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}

	if entries[0].Tags[0] != "original" {
		t.Errorf("expected tag to be %q, got %q", "original", entries[0].Tags[0])
	}

	got.Tags[0] = "modified returned"

	entries = tracker.GetEntries()

	if entries[0].Tags[0] != "original" {
		t.Errorf("expected stored tag to remain %q, got %q", "original", entries[0].Tags[0])
	}
}

func TestAddEntryStorageError(t *testing.T) {
	expectedErr := errors.New("simulated write failure")
	tracker, err := NewMoodTracker(&testutil.MockStorage{SaveErr: expectedErr})
	if err != nil {
		t.Fatalf("failed to create tracker: %v", err)
	}

	now := time.Now()
	entry := domain.MoodEntry{Mood: 2, Date: now, Note: "Test", Tags: []string{"test1", "test2"}}

	got, err := tracker.AddEntry(entry)
	if err == nil {
		t.Fatalf("expected an error when adding an entry")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if !reflect.DeepEqual(got, domain.MoodEntry{}) {
		t.Errorf("expected empty MoodEntry, got %+v", got)
	}

	if len(tracker.entries) != 0 {
		t.Errorf("expected tracker to be empty, got %d entries instead", len(tracker.entries))
	}

	if tracker.entryID != 0 {
		t.Errorf("expected entryID to be 0, got %d instead", tracker.entryID)
	}
}

func TestGetEntryByID(t *testing.T) {
	tests := []struct {
		name           string
		initialEntries []domain.MoodEntry
		searchedID     int
		expectedEntry  domain.MoodEntry
		expectedBool   bool
	}{
		{
			name:           "empty tracker",
			initialEntries: []domain.MoodEntry{},
			searchedID:     1,
			expectedEntry:  domain.MoodEntry{},
			expectedBool:   false,
		},
		{
			name: "find first entry",
			initialEntries: []domain.MoodEntry{
				{ID: 1, Mood: 5, Tags: []string{}},
				{ID: 3, Mood: 3, Tags: []string{}},
				{ID: 5, Mood: 4, Tags: []string{}},
			},
			searchedID:    1,
			expectedEntry: domain.MoodEntry{ID: 1, Mood: 5, Tags: []string{}},
			expectedBool:  true,
		},
		{
			name: "find middle entry",
			initialEntries: []domain.MoodEntry{
				{ID: 1, Mood: 5, Tags: []string{}},
				{ID: 3, Mood: 3, Tags: []string{}},
				{ID: 5, Mood: 4, Tags: []string{}},
			},
			searchedID:    3,
			expectedEntry: domain.MoodEntry{ID: 3, Mood: 3, Tags: []string{}},
			expectedBool:  true,
		},
		{
			name: "find last entry",
			initialEntries: []domain.MoodEntry{
				{ID: 1, Mood: 5, Tags: []string{}},
				{ID: 3, Mood: 3, Tags: []string{}},
				{ID: 5, Mood: 4, Tags: []string{}},
			},
			searchedID:    5,
			expectedEntry: domain.MoodEntry{ID: 5, Mood: 4, Tags: []string{}},
			expectedBool:  true,
		},
		{
			name: "false for missing ID between existing entries",
			initialEntries: []domain.MoodEntry{
				{ID: 1, Mood: 5, Tags: []string{}},
				{ID: 3, Mood: 3, Tags: []string{}},
				{ID: 5, Mood: 4, Tags: []string{}},
			},
			searchedID:    2,
			expectedEntry: domain.MoodEntry{},
			expectedBool:  false,
		},
		{
			name: "return false for non-existent ID",
			initialEntries: []domain.MoodEntry{
				{ID: 1, Mood: 5, Tags: []string{}},
				{ID: 3, Mood: 3, Tags: []string{}},
				{ID: 5, Mood: 4, Tags: []string{}},
			},
			searchedID:    99,
			expectedEntry: domain.MoodEntry{},
			expectedBool:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStorage := &testutil.MockStorage{}

			err := mockStorage.Save(tt.initialEntries)
			if err != nil {
				t.Fatalf("failed to save initial entries: %v", err)
			}

			tracker, err := NewMoodTracker(mockStorage)
			if err != nil {
				t.Fatalf("failed to create tracker: %v", err)
			}

			gotEntry, gotBool := tracker.GetEntryByID(tt.searchedID)
			if gotBool != tt.expectedBool {
				t.Fatalf("bool value mismatch, expected %t, got %t", tt.expectedBool, gotBool)
			}

			if !reflect.DeepEqual(tt.expectedEntry, gotEntry) {
				t.Errorf("received wrong entry, expected %v, got %v", tt.expectedEntry, gotEntry)
			}
		})
	}
}

func TestGetEntryByIDReturnsIndependentCopy(t *testing.T) {

	initialEntry := []domain.MoodEntry{
		{ID: 1, Mood: 5, Tags: []string{"happy", "relaxed"}},
	}

	mockStorage := &testutil.MockStorage{}

	err := mockStorage.Save(initialEntry)
	if err != nil {
		t.Fatalf("failed to save initial entries: %v", err)
	}

	tracker, err := NewMoodTracker(mockStorage)
	if err != nil {
		t.Fatalf("failed to create tracker: %v", err)
	}

	gotEntry, gotBool := tracker.GetEntryByID(1)
	if gotBool != true {
		t.Fatalf("bool value mismatch, expected %t, got %t", true, gotBool)
	}

	gotEntry.Tags[0] = "sad"

	if tracker.entries[0].Tags[0] != "happy" {
		t.Errorf("modification of tag affected original entry, expected %q, got %q", "happy", tracker.entries[0].Tags[0])
	}
}

func TestGetEntries(t *testing.T) {
	tracker, err := NewMoodTracker(&testutil.MockStorage{})
	if err != nil {
		t.Fatalf("failed to create tracker: %v", err)
	}

	entry := domain.MoodEntry{Mood: 2, Date: time.Now(), Note: "Test", Tags: []string{"test", "test2"}}

	_, err = tracker.AddEntry(entry)
	if err != nil {
		t.Fatalf("unexpected error when adding entry: %v", err)
	}

	_, err = tracker.AddEntry(entry)
	if err != nil {
		t.Fatalf("unexpected error when adding entry: %v", err)
	}

	data := tracker.GetEntries()

	if len(data) != len(tracker.entries) {
		t.Errorf("expected %d entries, got %d", len(tracker.entries), len(data))
	}

	if data[0].ID != 1 || data[1].ID != 2 {
		t.Error("entry IDs are invalid")
	}

	data[0].Mood = 99
	data[0].Tags[0] = "test3"

	if tracker.entries[0].Mood == 99 {
		t.Error("modifying returned entries changed the tracker state (mood)")
	}

	if tracker.entries[0].Tags[0] != "test" {
		t.Error("modifying returned entries changed the tracker state (tags)")
	}
}

func TestEditEntryByID(t *testing.T) {
	tests := []struct {
		name            string
		ID              int
		entry           domain.MoodEntry
		initialEntries  []domain.MoodEntry
		expectedEntries []domain.MoodEntry
		expectedError   bool
	}{
		{
			name:            "edit negative ID",
			initialEntries:  []domain.MoodEntry{},
			ID:              -1,
			entry:           domain.MoodEntry{Mood: 2, Note: "Test", Tags: []string{"test1", "test2"}},
			expectedEntries: []domain.MoodEntry{},
			expectedError:   true,
		},
		{
			name:            "edit empty tracker",
			initialEntries:  []domain.MoodEntry{},
			ID:              1,
			entry:           domain.MoodEntry{Mood: 2, Note: "Test", Tags: []string{"test1", "test2"}},
			expectedEntries: []domain.MoodEntry{},
			expectedError:   true,
		},
		{
			name: "edit valid ID",
			initialEntries: []domain.MoodEntry{
				{ID: 1, Mood: 3, Note: "First", Tags: []string{"tag1"}},
				{ID: 2, Mood: 4, Note: "Original", Tags: []string{"test3", "test4"}},
				{ID: 3, Mood: 2, Note: "Third", Tags: []string{"tag3"}},
				{ID: 4, Mood: 5, Note: "Fourth", Tags: []string{"tag4"}},
			},
			ID: 2,
			entry: domain.MoodEntry{
				Mood: 5,
				Note: "Updated",
				Tags: []string{"test1", "test2"},
			},
			expectedEntries: []domain.MoodEntry{
				{ID: 1, Mood: 3, Note: "First", Tags: []string{"tag1"}},
				{ID: 2, Mood: 5, Note: "Updated", Tags: []string{"test1", "test2"}},
				{ID: 3, Mood: 2, Note: "Third", Tags: []string{"tag3"}},
				{ID: 4, Mood: 5, Note: "Fourth", Tags: []string{"tag4"}},
			},
			expectedError: false,
		},
		{
			name: "edit nonexistent ID in non-empty tracker",
			initialEntries: []domain.MoodEntry{
				{ID: 1, Mood: 3, Note: "First", Tags: []string{"tag1"}},
				{ID: 2, Mood: 4, Note: "Second", Tags: []string{"tag2"}},
				{ID: 3, Mood: 2, Note: "Third", Tags: []string{"tag3"}},
				{ID: 4, Mood: 5, Note: "Fourth", Tags: []string{"tag4"}},
			},
			ID: 999,
			entry: domain.MoodEntry{
				Mood: 5,
				Note: "Updated",
				Tags: []string{"test1", "test2"},
			},
			expectedEntries: []domain.MoodEntry{
				{ID: 1, Mood: 3, Note: "First", Tags: []string{"tag1"}},
				{ID: 2, Mood: 4, Note: "Second", Tags: []string{"tag2"}},
				{ID: 3, Mood: 2, Note: "Third", Tags: []string{"tag3"}},
				{ID: 4, Mood: 5, Note: "Fourth", Tags: []string{"tag4"}},
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStorage := &testutil.MockStorage{}

			err := mockStorage.Save(tt.initialEntries)
			if err != nil {
				t.Fatalf("failed to save initial entries: %v", err)
			}

			tracker, err := NewMoodTracker(mockStorage)
			if err != nil {
				t.Fatalf("failed to create tracker: %v", err)
			}

			err = tracker.EditEntryByID(tt.ID, tt.entry)

			if tt.expectedError {
				if !errors.Is(err, domain.ErrEntryNotFound) {
					t.Errorf("expected ErrEntryNotFound, got %v", err)
				}
			} else {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
			}

			if !reflect.DeepEqual(tracker.GetEntries(), tt.expectedEntries) {
				t.Errorf("expected entries to be %+v, got %+v", tt.expectedEntries, tracker.GetEntries())
			}
		})
	}
}

func TestEditEntryDoesNotShareInputTags(t *testing.T) {
	tracker, err := NewMoodTracker(&testutil.MockStorage{})
	if err != nil {
		t.Fatalf("failed to create tracker: %v", err)
	}

	now := time.Now()
	entry := domain.MoodEntry{Mood: 2, Date: now, Note: "old", Tags: []string{"original", "test1"}}

	_, err = tracker.AddEntry(entry)
	if err != nil {
		t.Fatalf("unexpected error when adding entry: %v", err)
	}

	entry2 := domain.MoodEntry{Mood: 2, Date: now, Note: "new", Tags: []string{"modified", "test2"}}

	err = tracker.EditEntryByID(1, entry2)
	if err != nil {
		t.Fatalf("unexpected error when editing entry: %v", err)
	}

	entry2.Tags[0] = "failed"

	entries := tracker.GetEntries()
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}

	if entries[0].Tags[0] != "modified" {
		t.Errorf("expected tag to be %q, got %s", "modified", tracker.entries[0].Tags[0])
	}
}

func TestEditEntryStorageError(t *testing.T) {

	mock := &testutil.MockStorage{}
	tracker, err := NewMoodTracker(mock)
	if err != nil {
		t.Fatalf("failed to create tracker: %v", err)
	}

	now := time.Now()
	entry := domain.MoodEntry{Mood: 2, Date: now, Note: "old", Tags: []string{"original", "test1"}}
	entry2 := domain.MoodEntry{Mood: 8, Date: now, Note: "old", Tags: []string{"original", "test2"}}

	_, err = tracker.AddEntry(entry)
	if err != nil {
		t.Fatalf("unexpected error when adding entry: %v", err)
	}

	_, err = tracker.AddEntry(entry2)
	if err != nil {
		t.Fatalf("unexpected error when adding entry: %v", err)
	}

	oldEntries := tracker.GetEntries()
	oldID := tracker.entryID

	expectedErr := errors.New("simulated write failure")
	mock.SaveErr = expectedErr

	newEntry := domain.MoodEntry{Mood: 9, Date: now, Note: "new", Tags: []string{"modified", "test3"}}
	err = tracker.EditEntryByID(2, newEntry)
	if !errors.Is(err, expectedErr) {
		t.Errorf("unexpected error when editing entry, expected: %v, got: %v instead", expectedErr, err)
	}

	actualEntries := tracker.GetEntries()
	if !reflect.DeepEqual(actualEntries, oldEntries) {
		t.Errorf("loaded data mismatch:\nwant: %+v\ngot:  %+v", oldEntries, actualEntries)
	}

	if oldID != tracker.entryID {
		t.Errorf("loaded entryID value mismatch, expected: %d got: %d instead", oldID, tracker.entryID)
	}
}

func TestRemoveEntryByID(t *testing.T) {

	tests := []struct {
		name            string
		ID              int
		initialEntries  []domain.MoodEntry
		expectedEntries []domain.MoodEntry
		expectedError   bool
	}{
		{
			name: "remove entry",
			ID:   1,
			initialEntries: []domain.MoodEntry{
				{ID: 1, Mood: 2, Note: "Feeling good", Tags: []string{"happy"}},
				{ID: 2, Mood: 4, Note: "Feeling tired", Tags: []string{"tired"}},
			},
			expectedEntries: []domain.MoodEntry{
				{ID: 2, Mood: 4, Note: "Feeling tired", Tags: []string{"tired"}},
			},
			expectedError: false,
		},
		{
			name: "remove non-existing entry",
			ID:   999,
			initialEntries: []domain.MoodEntry{
				{ID: 1, Mood: 2, Note: "Feeling good", Tags: []string{"happy"}},
				{ID: 2, Mood: 4, Note: "Feeling tired", Tags: []string{"tired"}},
			},
			expectedEntries: []domain.MoodEntry{
				{ID: 1, Mood: 2, Note: "Feeling good", Tags: []string{"happy"}},
				{ID: 2, Mood: 4, Note: "Feeling tired", Tags: []string{"tired"}},
			},
			expectedError: true,
		},
		{
			name:            "remove entry from empty list",
			ID:              1,
			initialEntries:  []domain.MoodEntry{},
			expectedEntries: []domain.MoodEntry{},
			expectedError:   true,
		},
		{
			name: "remove middle entry",
			ID:   2,
			initialEntries: []domain.MoodEntry{
				{ID: 1, Mood: 1, Note: "Feeling sad", Tags: []string{"sad"}},
				{ID: 2, Mood: 3, Note: "Feeling okay", Tags: []string{"neutral"}},
				{ID: 3, Mood: 5, Note: "Feeling great", Tags: []string{"happy", "energetic"}},
			},
			expectedEntries: []domain.MoodEntry{
				{ID: 1, Mood: 1, Note: "Feeling sad", Tags: []string{"sad"}},
				{ID: 3, Mood: 5, Note: "Feeling great", Tags: []string{"happy", "energetic"}},
			},
			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStorage := &testutil.MockStorage{}

			err := mockStorage.Save(tt.initialEntries)
			if err != nil {
				t.Fatalf("failed to save initial entries: %v", err)
			}

			tracker, err := NewMoodTracker(mockStorage)
			if err != nil {
				t.Fatalf("failed to create tracker: %v", err)
			}

			err = tracker.RemoveEntryByID(tt.ID)

			if tt.expectedError {
				if !errors.Is(err, domain.ErrEntryNotFound) {
					t.Errorf("expected ErrEntryNotFound, got %v", err)
				}
			} else {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
			}

			if !reflect.DeepEqual(tracker.GetEntries(), tt.expectedEntries) {
				t.Errorf("expected entries to be %+v, got %+v", tt.expectedEntries, tracker.GetEntries())
			}
		})
	}
}

func TestCreatingTrackerBackup(t *testing.T) {
	tracker, err := NewMoodTracker(&testutil.MockStorage{})
	if err != nil {
		t.Fatalf("failed to create tracker: %v", err)
	}

	entry := domain.MoodEntry{Mood: 8, Note: "Test", Tags: []string{"test1", "test2"}}
	entry2 := domain.MoodEntry{Mood: 2, Note: "Test2", Tags: []string{"test3", "test4"}}

	_, err = tracker.AddEntry(entry)
	if err != nil {
		t.Fatalf("unexpected error when adding entry: %v", err)
	}

	backup := tracker.createTrackerBackup()

	tracker.entries[0].Tags[0] = "new"
	if backup.entries[0].Tags[0] != "test1" {
		t.Errorf("modifying original changed backup, expected Tag %s, got %s", "test1", backup.entries[0].Tags[0])
	}

	err = tracker.EditEntryByID(1, entry2)
	if err != nil {
		t.Fatalf("unexpected error when editing entry: %v", err)
	}

	_, err = tracker.AddEntry(entry2)
	if err != nil {
		t.Fatalf("unexpected error when adding entry: %v", err)
	}

	if backup.entries[0].Mood != 8 {
		t.Errorf("expected mood %d, got %d", 8, backup.entries[0].Mood)
	}

	if backup.entries[0].Note != "Test" {
		t.Errorf("expected note %q, got %q", "Test", backup.entries[0].Note)
	}

	if backup.entryID != 1 {
		t.Errorf("expected entryID %d, got %d", 1, backup.entryID)
	}

	entry.Tags[0] = "new2"
	if backup.entries[0].Tags[0] != "test1" {
		t.Errorf("modifying original changed backup, expected Tag %s, got %s", "test1", backup.entries[0].Tags[0])
	}
}

func TestRestoringTrackerBackup(t *testing.T) {
	tracker, err := NewMoodTracker(&testutil.MockStorage{})
	if err != nil {
		t.Fatalf("failed to create tracker: %v", err)
	}

	entry := domain.MoodEntry{Mood: 8, Note: "Test", Tags: []string{"test1", "test2"}}
	entry2 := domain.MoodEntry{Mood: 2, Note: "Test2", Tags: []string{"test3", "test4"}}

	_, err = tracker.AddEntry(entry)
	if err != nil {
		t.Fatalf("unexpected error when adding entry: %v", err)
	}

	backup := tracker.createTrackerBackup()

	err = tracker.EditEntryByID(1, entry2)
	if err != nil {
		t.Fatalf("unexpected error when editing entry: %v", err)
	}

	_, err = tracker.AddEntry(entry2)
	if err != nil {
		t.Fatalf("unexpected error when adding entry: %v", err)
	}

	tracker.restoreTrackerFromBackup(backup)

	if len(tracker.entries) != 1 {
		t.Errorf("expected entries length %d, got %d", 1, len(tracker.entries))
	}

	if tracker.entries[0].Mood != 8 {
		t.Errorf("expected mood %d, got %d", 8, tracker.entries[0].Mood)
	}

	if tracker.entries[0].Note != "Test" {
		t.Errorf("expected note %q, got %q", "Test", tracker.entries[0].Note)
	}

	if tracker.entryID != 1 {
		t.Errorf("expected entryID %d, got %d", 1, tracker.entryID)
	}

	if !reflect.DeepEqual(tracker.entries[0].Tags, entry.Tags) {
		t.Errorf("expected tags %v, got %v", entry.Tags, tracker.entries[0].Tags)
	}

	backup.entries[0].Tags[0] = "modified"
	if tracker.entries[0].Tags[0] != "test1" {
		t.Errorf("original was changed via backup, expected: %q got: %q instead", "test1", tracker.entries[0].Tags[0])
	}
}

func TestRemoveAllEntries(t *testing.T) {
	tracker, err := NewMoodTracker(&testutil.MockStorage{})
	if err != nil {
		t.Fatalf("failed to create tracker: %v", err)
	}

	entries := []domain.MoodEntry{
		{Mood: 8, Note: "A", Tags: []string{"test1", "test2"}},
		{Mood: 5, Note: "B", Tags: []string{"test1", "test2"}},
		{Mood: 1, Note: "C", Tags: []string{"test1", "test2"}}}

	tracker.entries = entries

	err = tracker.RemoveAllEntries()
	if err != nil {
		t.Errorf("failed to remove all entries: %v", err)
	}

	if len(tracker.entries) != 0 {
		t.Errorf("length of tracker.entries is not equal to 0")
	}
}

func TestRemoveEntryStorageError(t *testing.T) {

	mock := &testutil.MockStorage{}
	tracker, err := NewMoodTracker(mock)
	if err != nil {
		t.Fatalf("failed to create tracker: %v", err)
	}

	now := time.Now()
	entry := domain.MoodEntry{Mood: 2, Date: now, Note: "old", Tags: []string{"original", "test1"}}
	entry2 := domain.MoodEntry{Mood: 8, Date: now, Note: "old", Tags: []string{"original", "test2"}}
	entry3 := domain.MoodEntry{Mood: 9, Date: now, Note: "old", Tags: []string{"original", "test3"}}

	_, err = tracker.AddEntry(entry)
	if err != nil {
		t.Fatalf("unexpected error when adding entry: %v", err)
	}

	entry, err = tracker.AddEntry(entry2)
	if err != nil {
		t.Fatalf("unexpected error when adding entry: %v", err)
	}

	_, err = tracker.AddEntry(entry3)
	if err != nil {
		t.Fatalf("unexpected error when adding entry: %v", err)
	}

	oldEntries := tracker.GetEntries()
	oldID := tracker.entryID

	expectedErr := errors.New("simulated write failure")
	mock.SaveErr = expectedErr

	err = tracker.RemoveEntryByID(2)
	if !errors.Is(err, expectedErr) {
		t.Errorf("unexpected error when removing entry, expected: %v, got: %v instead", expectedErr, err)
	}

	actualEntries := tracker.GetEntries()
	if !reflect.DeepEqual(actualEntries, oldEntries) {
		t.Errorf("loaded data mismatch:\nwant: %+v\ngot:  %+v", oldEntries, actualEntries)
	}

	if oldID != tracker.entryID {
		t.Errorf("loaded entryID value mismatch, expected: %d got: %d instead", oldID, tracker.entryID)
	}
}

func TestRemoveAllEntriesStorageError(t *testing.T) {

	mock := &testutil.MockStorage{}
	tracker, err := NewMoodTracker(mock)
	if err != nil {
		t.Fatalf("failed to create tracker: %v", err)
	}

	now := time.Now()
	entry := domain.MoodEntry{Mood: 2, Date: now, Note: "old", Tags: []string{"original", "test1"}}
	entry2 := domain.MoodEntry{Mood: 8, Date: now, Note: "old", Tags: []string{"original", "test2"}}

	_, err = tracker.AddEntry(entry)
	if err != nil {
		t.Fatalf("unexpected error when adding entry: %v", err)
	}

	_, err = tracker.AddEntry(entry2)
	if err != nil {
		t.Fatalf("unexpected error when adding entry: %v", err)
	}

	oldEntries := tracker.GetEntries()
	oldID := tracker.entryID

	expectedErr := errors.New("simulated write failure")
	mock.SaveErr = expectedErr

	err = tracker.RemoveAllEntries()
	if !errors.Is(err, expectedErr) {
		t.Errorf("unexpected error when removing all entries, expected: %v, got: %v instead", expectedErr, err)
	}

	actualEntries := tracker.GetEntries()
	if !reflect.DeepEqual(actualEntries, oldEntries) {
		t.Errorf("loaded data mismatch:\nwant: %+v\ngot:  %+v", oldEntries, actualEntries)
	}

	if oldID != tracker.entryID {
		t.Errorf("loaded entryID value mismatch, expected: %d got: %d instead", oldID, tracker.entryID)
	}
}
