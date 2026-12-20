package tracker

import (
	"errors"
	"fmt"
	"sync"

	"github.com/MichalKrywult/mindgo/internal/domain"
	"github.com/MichalKrywult/mindgo/internal/storage"
)

func (tracker *MoodTracker) save() error {
	if err := tracker.Save(tracker.entries); err != nil {
		return fmt.Errorf("unexpected error occurred when saving to file: %w", err)
	}
	return nil
}

// MoodTracker manages mood entries and their persistence
//
// Synchronization:
// Exported methods accessing shared state are responsible for acquiring
// and releasing the mutex.
// Internal helper methods accessing shared state assume that
// the appropriate lock is already held by the caller (exported func)
type MoodTracker struct {
	entries []domain.MoodEntry
	entryID int
	storage.Storage
	mu sync.Mutex
}

type backupMoodTracker struct {
	entries []domain.MoodEntry
	entryID int
}

func NewMoodTracker(storage storage.Storage) (*MoodTracker, error) {
	// read data from the file
	entries, err := storage.Load()
	if err != nil {
		return nil, err
	}

	// search for max id in data that is being loaded
	maxID := 0
	for _, e := range entries {
		if e.ID > maxID {
			maxID = e.ID
		}
	}

	// return pointer to the created struct
	return &MoodTracker{
		entries: entries,
		entryID: maxID,
		Storage: storage,
	}, nil
}

func (tracker *MoodTracker) createTrackerBackup() backupMoodTracker {
	backupEntries := domain.CloneEntries(tracker.entries)
	backupEntryID := tracker.entryID
	return backupMoodTracker{entries: backupEntries, entryID: backupEntryID}
}

func (tracker *MoodTracker) restoreTrackerFromBackup(backup backupMoodTracker) {
	tracker.entries = domain.CloneEntries(backup.entries)
	tracker.entryID = backup.entryID
}

func (tracker *MoodTracker) findIndexByID(ID int) (int, error) {
	for i, entry := range tracker.entries {
		if entry.ID == ID {
			return i, nil
		}
	}

	return 0, errors.New("invalid ID")
}

func (tracker *MoodTracker) GetEntries() []domain.MoodEntry {
	tracker.mu.Lock()
	defer tracker.mu.Unlock()

	entries := domain.CloneEntries(tracker.entries)

	return entries
}

func (tracker *MoodTracker) GetEntryByID(id int) (domain.MoodEntry, bool) {
	tracker.mu.Lock()
	defer tracker.mu.Unlock()

	for _, entry := range tracker.entries {
		if entry.ID == id {
			return domain.CloneEntry(entry), true
		}
	}

	return domain.MoodEntry{}, false
}

func (tracker *MoodTracker) AddEntry(entry domain.MoodEntry) (domain.MoodEntry, error) {
	tracker.mu.Lock()
	defer tracker.mu.Unlock()

	backup := tracker.createTrackerBackup()

	tracker.entryID++

	entry.ID = tracker.entryID

	storedEntry := domain.CloneEntry(entry)   // seperate clone of the entry in the storage
	returnedEntry := domain.CloneEntry(entry) // and the one that is returned

	tracker.entries = append(tracker.entries, storedEntry)

	err := tracker.save()
	if err != nil {
		tracker.restoreTrackerFromBackup(backup)
		return domain.MoodEntry{}, err
	}

	return returnedEntry, nil
}

func (tracker *MoodTracker) EditEntryByID(ID int, newEntry domain.MoodEntry) error {
	tracker.mu.Lock()
	defer tracker.mu.Unlock()

	newEntry = domain.CloneEntry(newEntry)

	index, err := tracker.findIndexByID(ID)
	if err != nil {
		return err
	}

	backup := tracker.createTrackerBackup()

	oldEntry := tracker.entries[index]
	newEntry.ID = oldEntry.ID
	tracker.entries[index] = newEntry

	err = tracker.save()
	if err != nil {
		tracker.restoreTrackerFromBackup(backup)
		return err
	}

	return nil
}

func (tracker *MoodTracker) RemoveEntryByID(ID int) error {
	tracker.mu.Lock()
	defer tracker.mu.Unlock()

	index, err := tracker.findIndexByID(ID)
	if err != nil {
		return err
	}

	backup := tracker.createTrackerBackup()
	tracker.entries = append(tracker.entries[:index], tracker.entries[index+1:]...)

	err = tracker.save()
	if err != nil {
		tracker.restoreTrackerFromBackup(backup)
		return err
	}

	return nil
}

func (tracker *MoodTracker) RemoveAllEntries() error {
	tracker.mu.Lock()
	defer tracker.mu.Unlock()

	backup := tracker.createTrackerBackup()

	clear(tracker.entries)
	tracker.entries = tracker.entries[:0]

	if err := tracker.save(); err != nil {
		tracker.restoreTrackerFromBackup(backup)
		return err
	}

	return nil
}
