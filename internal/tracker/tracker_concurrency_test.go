package tracker

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/MichalKrywult/mindgo/internal/domain"
	"github.com/MichalKrywult/mindgo/internal/storage"
)

func TestConcurrentAddEntry(t *testing.T) {
	tracker, err := NewMoodTracker(&storage.MockStorage{})
	if err != nil {
		t.Fatalf("failed to create tracker: %v", err)
	}

	const iterations = 100
	var wg sync.WaitGroup

	for i := 0; i < iterations; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			entry := domain.MoodEntry{
				Mood: i%10 + 1,
				Date: time.Now(),
				Note: fmt.Sprintf("Test %d", i),
				Tags: []string{"test"},
			}

			if err := tracker.AddEntry(entry); err != nil {
				t.Errorf("failed to add entry: %v", err)
			}
		}(i)
		//anonymous function,
		// func(i int) {
		// 	 fmt.Println(i)
		// }(i)
		//is equal to:
		// myFunction := func(number int) {
		// 	 fmt.Println(number)
		// {
		// myFunction(i)
	}

	wg.Wait()

	entries := tracker.GetEntries()

	if len(entries) != iterations {
		t.Errorf("expected %d entries, got %d", iterations, len(entries))
	}

	seenIDs := make(map[int]bool)

	for _, entry := range entries {
		// Check ID range
		if entry.ID < 1 || entry.ID > iterations {
			t.Errorf("ID %d is outside expected range 1-%d", entry.ID, iterations)
			continue
		}

		// Check duplicate IDs
		if seenIDs[entry.ID] {
			t.Errorf("duplicate ID detected: %d", entry.ID)
		}

		seenIDs[entry.ID] = true
	}

	// Check if every ID was seen
	for id := 1; id <= iterations; id++ {
		if !seenIDs[id] {
			t.Errorf("ID %d was not seen", id)
		}
	}
}

func TestConcurrentAddAndGetEntries(t *testing.T) {

	tracker, err := NewMoodTracker(&storage.MockStorage{})
	if err != nil {
		t.Fatalf("failed to create tracker: %v", err)
	}

	const iterations = 100
	var wg sync.WaitGroup

	for i := 0; i < iterations; i++ {
		wg.Add(2)

		go func(i int) {
			defer wg.Done()

			entry := domain.MoodEntry{
				Mood: i%10 + 1,
				Date: time.Now(),
				Note: fmt.Sprintf("Test %d", i),
				Tags: []string{"test"},
			}

			if err := tracker.AddEntry(entry); err != nil {
				t.Errorf("failed to add entry: %v", err)
			}
		}(i)

		go func() {
			defer wg.Done()

			entries := tracker.GetEntries()
			seenIDs := make(map[int]bool)

			if len(entries) > iterations {
				t.Errorf("too many entries, got %d while the max value is: %d", len(entries), iterations)
			}

			for _, entry := range entries {
				// Check ID range
				if entry.ID < 1 || entry.ID > iterations {
					t.Errorf("ID %d is outside expected range 1-%d", entry.ID, iterations)
					continue
				}

				if entry.Mood < domain.MinMoodValue || entry.Mood > domain.MaxMoodValue {
					t.Errorf("Entrys %d Mood is outside of expected range: 1- 10, got %d instead", entry.ID, entry.Mood)
					continue
				}

				// Check duplicate IDs
				if seenIDs[entry.ID] {
					t.Errorf("duplicate ID detected: %d", entry.ID)
				}

				seenIDs[entry.ID] = true
			}
		}()
		//anonymous function,
		// func(i int) {
		// 	 fmt.Println(i)
		// }(i)
		//is equal to:
		// myFunction := func(number int) {
		// 	 fmt.Println(number)
		// {
		// myFunction(i)
	}

	wg.Wait()

	entries := tracker.GetEntries()

	if len(entries) != iterations {
		t.Errorf("expected %d entries, got %d", iterations, len(entries))
	}

	seenIDs := make(map[int]bool)

	for _, entry := range entries {
		// Check ID range
		if entry.ID < 1 || entry.ID > iterations {
			t.Errorf("ID %d is outside expected range 1-%d", entry.ID, iterations)
			continue
		}

		// Check duplicate IDs
		if seenIDs[entry.ID] {
			t.Errorf("duplicate ID detected: %d", entry.ID)
		}

		seenIDs[entry.ID] = true
	}

	// Check if every ID was seen
	for id := 1; id <= iterations; id++ {
		if !seenIDs[id] {
			t.Errorf("ID %d was not seen", id)
		}
	}
}


func TestConcurrentEditEntry(t *testing.T) {
	tracker, err := NewMoodTracker(&storage.MockStorage{})
	if err != nil {
		t.Fatalf("failed to create tracker: %v", err)
	}

	const iterations = 100

	for i := 0; i < iterations; i++ {
		entry := domain.MoodEntry{
			Mood: i%10 + 1,
			Date: time.Now(),
			Note: fmt.Sprintf("Original %d", i),
			Tags: []string{"original"},
		}

		if err := tracker.AddEntry(entry); err != nil {
			t.Fatalf("failed to add entry: %v", err)
		}
	}

	var wg sync.WaitGroup

	for i := 0; i < iterations; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			newEntry := domain.MoodEntry{
				Mood: (i+1)%10 + 1,
				Date: time.Now(),
				Note: fmt.Sprintf("Edited %d", i),
				Tags: []string{"edited"},
			}

			if err := tracker.EditEntryByID(i+1, newEntry); err != nil {
				t.Errorf("failed to edit entry with ID %d: %v", i+1, err)
			}
		}(i)
	}

	wg.Wait()

	entries := tracker.GetEntries()

	if len(entries) != iterations {
		t.Fatalf("expected %d entries, got %d", iterations, len(entries))
	}

	seenIDs := make(map[int]bool)

	for _, entry := range entries {
		// Check ID range
		if entry.ID < 1 || entry.ID > iterations {
			t.Errorf("ID %d is outside expected range 1-%d", entry.ID, iterations)
			continue
		}

		// Check duplicate IDs
		if seenIDs[entry.ID] {
			t.Errorf("duplicate ID detected: %d", entry.ID)
		}

		seenIDs[entry.ID] = true

		// Check if entry was edited
		expectedNote := fmt.Sprintf("Edited %d", entry.ID-1)

		if entry.Note != expectedNote {
			t.Errorf("entry ID %d: expected note %q, got %q",
				entry.ID, expectedNote, entry.Note)
		}

		if len(entry.Tags) != 1 || entry.Tags[0] != "edited" {
			t.Errorf("entry ID %d: expected tags [edited], got %v",
				entry.ID, entry.Tags)
		}
	}

	// Check if every ID was seen
	for id := 1; id <= iterations; id++ {
		if !seenIDs[id] {
			t.Errorf("ID %d was not seen", id)
		}
	}
}
