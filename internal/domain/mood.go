package domain

import (
	"errors"
	"time"
)

const (
	MinMoodValue = 1
	MaxMoodValue = 10
)

type MoodEntry struct {
	ID   int       `json:"id"`
	Mood int       `json:"mood"`
	Date time.Time `json:"date"`
	Note string    `json:"note"`
	Tags []string  `json:"tags"`
}

func NewMoodEntry(mood int, date time.Time, note string, tags []string) (MoodEntry, error) {
	if mood < MinMoodValue || mood > MaxMoodValue {
		return MoodEntry{}, errors.New("invalid Mood range")
	}

	if date.IsZero() {
		return MoodEntry{}, errors.New("date cannot be zero")
	}

	seen := make(map[string]bool, len(tags))
	for _, tag := range tags {
		if seen[tag] == true {
			return MoodEntry{}, errors.New("duplicate tags are not allowed")
		}
		seen[tag] = true
	}

	copyTags := make([]string, len(tags))
	copy(copyTags, tags)

	moodEntry := MoodEntry{Mood: mood, Date: date, Note: note, Tags: copyTags}
	return moodEntry, nil
}

func CloneEntry(entry MoodEntry) MoodEntry {
	clonedEntry := entry

	clonedEntry.Tags = make([]string, len(entry.Tags))
	copy(clonedEntry.Tags, entry.Tags)

	return clonedEntry
}

func CloneEntries(entries []MoodEntry) []MoodEntry {

	clonedEntries := make([]MoodEntry, len(entries))
	for i, entry := range entries {
		clonedEntries[i] = CloneEntry(entry)
	}

	return clonedEntries
}
