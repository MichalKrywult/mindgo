package domain

import (
	"reflect"
	"testing"
	"time"
)

func TestNewMoodEntryDoesNotShareTags(t *testing.T) {
	tags := []string{"test1", "test2"}

	entry, err := NewMoodEntry(2, time.Now(), "Test", tags)
	if err != nil {
		t.Fatalf("error when creating entry: %v", err)
	}

	tags[0] = "test3"

	if entry.Tags[0] != "test1" {
		t.Errorf("entry tags changed: got %q, want %q", entry.Tags[0], "test1")
	}
}

func TestNewMoodEntry(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name     string
		mood     int
		note     string
		tags     []string
		wantErr  bool
		wantMood int
		wantNote string
		wantTags []string
	}{
		{
			name:     "valid mood",
			mood:     5,
			note:     "Test note",
			tags:     []string{"test"},
			wantMood: 5,
			wantNote: "Test note",
			wantTags: []string{"test"},
		},
		{
			name:    "mood below minimum",
			mood:    0,
			note:    "Test",
			wantErr: true,
		},
		{
			name:    "mood above maximum",
			mood:    11,
			note:    "Test",
			wantErr: true,
		},
		{
			name:    "negative mood",
			mood:    -1,
			note:    "Test",
			wantErr: true,
		},
		{
			name:    "duplicate tags",
			mood:    5,
			note:    "Test",
			tags:    []string{"test", "test"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, err := NewMoodEntry(tt.mood, now, tt.note, tt.tags)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if entry.Mood != tt.wantMood {
				t.Errorf("got mood %d, want %d", entry.Mood, tt.wantMood)
			}

			if entry.Note != tt.wantNote {
				t.Errorf("got note %q, want %q", entry.Note, tt.wantNote)
			}

			if len(entry.Tags) != len(tt.wantTags) {
				t.Fatalf("got tags %v, want %v", entry.Tags, tt.wantTags)
			}

			for i, tag := range tt.wantTags {
				if entry.Tags[i] != tag {
					t.Errorf("got tag %q at index %d, want %q", entry.Tags[i], i, tag)
				}
			}
		})
	}
}

func TestMoodEntryClone(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name     string
		wantMood int
		wantNote string
		wantTags []string
	}{
		{
			name:     "valid mood",
			wantMood: 5,
			wantNote: "Test note",
			wantTags: []string{"test"},
		},
		{
			name:     "empty tags",
			wantMood: 5,
			wantNote: "Test note",
			wantTags: []string{},
		},
		{
			name:     "nil tags",
			wantMood: 5,
			wantNote: "Test note",
			wantTags: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, err := NewMoodEntry(tt.wantMood, now, tt.wantNote, tt.wantTags)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			clonedEntry := CloneEntry(entry)

			if clonedEntry.Mood != tt.wantMood {
				t.Errorf("got mood %d, want %d", entry.Mood, tt.wantMood)
			}

			if clonedEntry.Note != tt.wantNote {
				t.Errorf("got note %q, want %q", entry.Note, tt.wantNote)
			}

			if len(clonedEntry.Tags) != len(tt.wantTags) {
				t.Fatalf("got tags %v, want %v", entry.Tags, tt.wantTags)
			}

			for i, tag := range tt.wantTags {
				if clonedEntry.Tags[i] != tag {
					t.Errorf("got tag %q at index %d, want %q", entry.Tags[i], i, tag)
				}
			}
		})
	}
}

func TestMoodEntryCloneIndependence(t *testing.T) {
	entry, err := NewMoodEntry(5, time.Now(), "original", []string{"work", "health"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	clonedEntry := CloneEntry(entry)

	clonedEntry.Mood = 10
	clonedEntry.Note = "modified"
	clonedEntry.Tags[0] = "modified"

	if entry.Mood != 5 {
		t.Errorf("original mood changed to %d, want 5", entry.Mood)
	}

	if entry.Note != "original" {
		t.Errorf("original note changed to %q, want %q", entry.Note, "original")
	}

	if entry.Tags[0] != "work" {
		t.Errorf("original tag changed to %q, want %q", entry.Tags[0], "work")
	}
}

func TestMoodEntriesClone(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name    string
		entries []MoodEntry
		want    []MoodEntry
	}{
		{
			name: "single entry",
			entries: func() []MoodEntry {
				entry, _ := NewMoodEntry(5, now, "Test note", []string{"test"})
				return []MoodEntry{entry}
			}(),
			want: func() []MoodEntry {
				entry, _ := NewMoodEntry(5, now, "Test note", []string{"test"})
				return []MoodEntry{entry}
			}(),
		},
		{
			name:    "empty entries",
			entries: []MoodEntry{},
			want:    []MoodEntry{},
		},
		{
			name:    "nil entries",
			entries: nil,
			want:    []MoodEntry{},
		},
		{
			name: "multiple entries",
			entries: func() []MoodEntry {
				first, _ := NewMoodEntry(5, now, "First note", []string{"first"})
				second, _ := NewMoodEntry(3, now, "Second note", []string{"second"})
				third, _ := NewMoodEntry(1, now, "Third note", nil)

				return []MoodEntry{first, second, third}
			}(),
			want: func() []MoodEntry {
				first, _ := NewMoodEntry(5, now, "First note", []string{"first"})
				second, _ := NewMoodEntry(3, now, "Second note", []string{"second"})
				third, _ := NewMoodEntry(1, now, "Third note", nil)

				return []MoodEntry{first, second, third}
			}(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clonedEntries := CloneEntries(tt.entries)

			if len(clonedEntries) != len(tt.want) {
				t.Fatalf("got %d entries, want %d", len(clonedEntries), len(tt.want))
			}

			for i, clonedEntry := range clonedEntries {
				want := tt.want[i]

				if clonedEntry.Mood != want.Mood {
					t.Errorf("entry %d: got mood %d, want %d", i, clonedEntry.Mood, want.Mood)
				}

				if !clonedEntry.Date.Equal(want.Date) {
					t.Errorf("entry %d: got date %v, want %v", i, clonedEntry.Date, want.Date)
				}

				if clonedEntry.Note != want.Note {
					t.Errorf("entry %d: got note %q, want %q", i, clonedEntry.Note, want.Note)
				}

				if !reflect.DeepEqual(clonedEntry.Tags, want.Tags) {
					t.Errorf("entry %d: got tags %v, want %v", i, clonedEntry.Tags, want.Tags)
				}
			}
		})
	}
}

func TestMoodEntriesCloneIndependence(t *testing.T) {
	now := time.Now()

	entry, err := NewMoodEntry(5, now, "Test note", []string{"original"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	entries := []MoodEntry{entry}
	clonedEntries := CloneEntries(entries)

	clonedEntries[0].Tags[0] = "modified"

	if entries[0].Tags[0] != "original" {
		t.Error("modifying cloned tags should not affect original entry")
	}
}
