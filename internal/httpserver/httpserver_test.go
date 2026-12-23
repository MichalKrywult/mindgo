package httpserver

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/MichalKrywult/mindgo/internal/domain"
)

type mockProvider struct {
	// get entries method
	entries []domain.MoodEntry

	//add entry method
	addErr error

	// get entry by id method
	entryToReturn     domain.MoodEntry
	entryFound        bool
	receivedID        int
	getEntryByIDcalls int

	// edit entry by id method
	editErr           error
	editReceivedID    int
	editReceivedEntry domain.MoodEntry
	editByIDcalls     int
}

func (m *mockProvider) GetEntryByID(id int) (domain.MoodEntry, bool) {

	m.receivedID = id
	m.getEntryByIDcalls++

	return m.entryToReturn, m.entryFound
}

func (m mockProvider) GetEntries() []domain.MoodEntry {
	return m.entries
}

func (m *mockProvider) AddEntry(addEntry domain.MoodEntry) (domain.MoodEntry, error) {
	if m.addErr != nil {
		return domain.MoodEntry{}, m.addErr
	}

	addEntry.ID = 99 // simulate provider assigning an ID
	m.entries = append(m.entries, addEntry)

	return addEntry, nil
}

func (m *mockProvider) EditEntryByID(id int, newEntry domain.MoodEntry) error {

	m.editByIDcalls++
	m.editReceivedID = id
	m.editReceivedEntry = newEntry

	return m.editErr
}

func TestRouting(t *testing.T) {
	tests := []struct {
		name         string
		method       string
		url          string
		body         string
		expectedCode int
	}{
		{
			name:         "unknown path",
			url:          "/unknown",
			method:       http.MethodGet,
			expectedCode: http.StatusNotFound,
		},
		{
			name:         "default path",
			url:          "/",
			method:       http.MethodGet,
			expectedCode: http.StatusOK,
		},
		{
			name:         "entries path, correct Get method",
			url:          "/api/entries",
			method:       http.MethodGet,
			expectedCode: http.StatusOK,
		},
		{
			name:         "entries path, wrong method",
			url:          "/api/entries",
			method:       http.MethodPut,
			expectedCode: http.StatusMethodNotAllowed,
		},
		{
			name:         "create entry path, Post method",
			url:          "/api/entries",
			method:       http.MethodPost,
			expectedCode: http.StatusCreated,
			body:         `{"mood":5}`,
		},
		{
			name:         "get entry path, get method",
			url:          "/api/entries",
			method:       http.MethodGet,
			expectedCode: http.StatusOK,
			body:         `{"id":1}`,
		}, {
			name:         "get entry path, wrong put method",
			url:          "/api/entries",
			method:       http.MethodPut,
			expectedCode: http.StatusMethodNotAllowed,
			body:         `{"id":1}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := NewHTTPServer(&mockProvider{})

			req, err := http.NewRequest(tt.method, tt.url, strings.NewReader(tt.body))
			if err != nil {
				t.Fatal("creating request failed")
			}

			rec := httptest.NewRecorder()       // pretends to be a receiver
			server.routes().ServeHTTP(rec, req) // let the mux choose correct path

			if rec.Code != tt.expectedCode {
				t.Errorf("expected status %v, got %v", tt.expectedCode, rec.Code)
			}
		})
	}
}

func TestGreetUser(t *testing.T) {

	server := NewHTTPServer(&mockProvider{})

	req, err := http.NewRequest(http.MethodGet, "/", nil) // no body
	if err != nil {
		t.Fatal("creating request failed")
	}

	rec := httptest.NewRecorder() // pretends to be a receiver
	server.greetUser(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status %v, got %v", http.StatusOK, rec.Code)
	}

	if rec.Header().Get("Content-Type") != "text/plain; charset=utf-8" {
		t.Errorf("expected %v, got %v", "text/plain; charset=utf-8", rec.Header().Get("Content-Type"))
	}

	if rec.Body.String() != "Hello from Mindgo!\n" {
		t.Errorf("expected %v, got %v", "Hello from Mindgo!\n", rec.Body.String())
	}
}

func TestGetEntries(t *testing.T) {

	tests := []struct {
		name            string
		expectedEntries []domain.MoodEntry
	}{
		{
			name:            "no entries",
			expectedEntries: []domain.MoodEntry{},
		},
		{
			name:            "one entry",
			expectedEntries: []domain.MoodEntry{{ID: 1, Mood: 1}},
		},
		{
			name:            "multiple entries",
			expectedEntries: []domain.MoodEntry{{ID: 1, Mood: 1}, {ID: 2, Mood: 2}, {ID: 3, Mood: 3}, {ID: 4, Mood: 4}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			server := NewHTTPServer(&mockProvider{entries: tt.expectedEntries})

			req, err := http.NewRequest(http.MethodGet, "/api/entries", nil)
			if err != nil {
				t.Fatal("creating request failed")
			}

			rec := httptest.NewRecorder() // pretends to be a receiver
			server.getEntries(rec, req)

			if rec.Code != http.StatusOK {
				t.Errorf("expected status %v, got %v", http.StatusOK, rec.Code)
			}

			if rec.Header().Get("Content-Type") != "application/json; charset=utf-8" {
				t.Errorf("expected %v, got %v", "application/json; charset=utf-8", rec.Header().Get("Content-Type"))
			}

			var entries []domain.MoodEntry
			err = json.NewDecoder(rec.Body).Decode(&entries)
			if err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			if !reflect.DeepEqual(entries, tt.expectedEntries) {
				t.Errorf("expected %v, got %v", tt.expectedEntries, entries)
			}

		})
	}
}

func TestCreateEntry(t *testing.T) {
	date, err := time.Parse("2006-01-02 15:04", "2026-11-27 14:30")
	if err != nil {
		t.Fatal("error preparing date")
	}

	expectedAddErr := errors.New("failed to add entry")

	tests := []struct {
		name            string
		body            string
		addErr          error
		expectedCode    int
		expectedEntries []domain.MoodEntry
	}{
		{
			name: "successful entry creation",
			body: `{"mood": 5, "date": "2026-11-27 14:30"}`,
			expectedEntries: []domain.MoodEntry{
				{ID: 99, Mood: 5, Date: date, Tags: []string{}},
			},
			expectedCode: http.StatusCreated,
		},
		{
			name:         "invalid request body",
			body:         `invalid json`,
			expectedCode: http.StatusBadRequest,
		},
		{
			name:         "invalid date format",
			body:         `{"mood": 5, "date": "27-11-2026"}`,
			expectedCode: http.StatusBadRequest,
		},
		{
			name:         "missing mood",
			body:         `{"date": "2026-11-27 14:30"}`,
			expectedCode: http.StatusBadRequest,
		},
		{
			name:         "mood out of range",
			body:         `{"mood": 9999,"date": "2026-11-27 14:30"}`,
			expectedCode: http.StatusBadRequest,
		},
		{
			name:         "provider error",
			body:         `{"mood": 5, "date": "2026-11-27 14:30"}`,
			addErr:       expectedAddErr,
			expectedCode: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockProvider{addErr: tt.addErr}
			server := NewHTTPServer(mock)

			req, err := http.NewRequest(http.MethodPost, "/api/entries", strings.NewReader(tt.body))
			if err != nil {
				t.Fatal("creating request failed")
			}

			rec := httptest.NewRecorder()
			server.createEntry(rec, req)

			if rec.Code != tt.expectedCode {
				t.Errorf("expected status %v, got %v", tt.expectedCode, rec.Code)
			}

			if len(mock.entries) != len(tt.expectedEntries) {
				t.Fatalf("expected %d entries, got %d", len(tt.expectedEntries), len(mock.entries))
			}

			if !reflect.DeepEqual(mock.entries, tt.expectedEntries) {
				t.Errorf("expected entries %v, got %v", tt.expectedEntries, mock.entries)
			}

			if tt.expectedCode == http.StatusCreated {
				if contentType := rec.Header().Get("Content-Type"); contentType != "application/json; charset=utf-8" {
					t.Errorf("expected Content-Type application/json; charset=utf-8, got %v", contentType)
				}

				var response domain.MoodEntry
				if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
					t.Fatalf("invalid response JSON: %v", err)
				}

				if !reflect.DeepEqual(response, tt.expectedEntries[0]) {
					t.Errorf("expected response %+v, got %+v", tt.expectedEntries[0], response)
				}
			}
		})
	}
}

func TestGetEntryByID(t *testing.T) {
	tests := []struct {
		name   string
		pathID string

		entryToReturn domain.MoodEntry
		entryFound    bool

		expectedCode  int
		expectedEntry domain.MoodEntry

		expectedReceivedID int
		expectedCalls      int
	}{
		{
			name:               "successful entry retrieval",
			pathID:             "42",
			entryToReturn:      domain.MoodEntry{ID: 42, Mood: 5},
			entryFound:         true,
			expectedCode:       http.StatusOK,
			expectedEntry:      domain.MoodEntry{ID: 42, Mood: 5},
			expectedReceivedID: 42,
			expectedCalls:      1,
		},
		{
			name:               "entry not found",
			pathID:             "99",
			entryFound:         false,
			expectedCode:       http.StatusNotFound,
			expectedReceivedID: 99,
			expectedCalls:      1,
		},
		{
			name:               "invalid entry ID - non-numeric",
			pathID:             "abc",
			entryFound:         false,
			expectedCode:       http.StatusBadRequest,
			expectedReceivedID: 0,
			expectedCalls:      0,
		},
		{
			name:               "invalid entry ID - negative",
			pathID:             "-1",
			entryFound:         false,
			expectedCode:       http.StatusBadRequest,
			expectedReceivedID: 0,
			expectedCalls:      0,
		},
		{
			name:               "invalid entry ID - zero",
			pathID:             "0",
			entryFound:         false,
			expectedCode:       http.StatusBadRequest,
			expectedReceivedID: 0,
			expectedCalls:      0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			provider := &mockProvider{entryToReturn: tt.entryToReturn, entryFound: tt.entryFound}

			server := NewHTTPServer(provider)

			req := httptest.NewRequest(http.MethodGet, "/api/entries/"+tt.pathID, nil)

			req.SetPathValue("id", tt.pathID)

			rec := httptest.NewRecorder()
			server.getEntryByID(rec, req)

			if rec.Code != tt.expectedCode {
				t.Errorf("expected status %v, got %v", tt.expectedCode, rec.Code)
			}

			if tt.expectedCode == http.StatusOK {

				if rec.Header().Get("Content-Type") != "application/json; charset=utf-8" {
					t.Errorf("expected %v, got %v", "application/json; charset=utf-8", rec.Header().Get("Content-Type"))
				}

				var entry domain.MoodEntry
				err := json.NewDecoder(rec.Body).Decode(&entry)
				if err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if !reflect.DeepEqual(entry, tt.expectedEntry) {
					t.Errorf("expected %v, got %v", tt.expectedEntry, entry)
				}

				if provider.receivedID != tt.expectedReceivedID {
					t.Errorf("expected received ID %v, got %v",
						tt.expectedReceivedID, provider.receivedID)
				}

				if provider.getEntryByIDcalls != tt.expectedCalls {
					t.Errorf("expected %v calls, got %v",
						tt.expectedCalls, provider.getEntryByIDcalls)
				}
			}
		})
	}
}
