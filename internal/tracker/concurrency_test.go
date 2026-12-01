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

	const goroutines = 100
	var wg sync.WaitGroup

	for i := 0; i < goroutines; i++ {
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

	if len(entries) != goroutines {
		t.Errorf("expected %d entries, got %d", goroutines, len(tracker.entries))
	}

	seenIDs := make(map[int]bool)
	
    for _, entry := range entries {
        // Check ID range
        if entry.ID < 1 || entry.ID > goroutines {
            t.Errorf("ID %d is outside expected range 1-%d", entry.ID, goroutines)
            continue
        }

        // Check duplicate IDs
        if seenIDs[entry.ID] {
            t.Errorf("duplicate ID detected: %d", entry.ID)
        }

        seenIDs[entry.ID] = true
    }

    // Check if every ID was seen
    for id := 1; id <= goroutines; id++ {
        if !seenIDs[id] {
            t.Errorf("ID %d was not seen", id)
        }
    }
}

