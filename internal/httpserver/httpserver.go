package httpserver

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/MichalKrywult/mindgo/internal/domain"
)

type HTTPServer struct {
	provider entryProvider
}

type entryProvider interface {
	GetEntries() []domain.MoodEntry
	AddEntry(domain.MoodEntry) (domain.MoodEntry, error)
	GetEntryByID(id int) (domain.MoodEntry, bool)
	EditEntryByID(id int, newEntry domain.MoodEntry) error
}

func NewHTTPServer(provider entryProvider) *HTTPServer {
	return &HTTPServer{provider: provider}
}

func (server *HTTPServer) Run() error {

	fmt.Println("Server works!")
	return http.ListenAndServe(":8080", server.routes())
}

func (server *HTTPServer) routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", server.greetUser)
	mux.HandleFunc("GET /api/entries", server.getEntries)
	mux.HandleFunc("POST /api/entries", server.createEntry)
	mux.HandleFunc("GET /api/entries/{id}", server.getEntryByID)

	return mux
}

func (server *HTTPServer) greetUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	fmt.Fprintln(w, "Hello from Mindgo!")
}

type createEntryRequest struct {
	Mood *int     `json:"mood"` // pointer so it can be compared to nil
	Note string   `json:"note"`
	Tags []string `json:"tags"`
	Date string   `json:"date"`
}

func (server *HTTPServer) createEntry(w http.ResponseWriter, r *http.Request) {
	var request createEntryRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	err := decoder.Decode(&request)
	if err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	var extra any
	err = decoder.Decode(&extra)
	if err != io.EOF { // second decoding checks whether request was not valid (was there any garbage?)
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if request.Mood == nil {
		http.Error(w, "mood value is obligatory", http.StatusBadRequest)
		return
	}

	var date time.Time
	if request.Date == "" {
		date = time.Now()
	} else {
		date, err = time.Parse("2006-01-02 15:04", request.Date)
		if err != nil {
			http.Error(w, "Invalid date", http.StatusBadRequest)
			return
		}
	}

	entry, err := domain.NewMoodEntry(*request.Mood, date, request.Note, request.Tags)
	if err != nil {
		http.Error(w, "something went wrong", http.StatusBadRequest)
		return
	}

	createdEntry, err := server.provider.AddEntry(entry)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	jsonData, err := json.Marshal(createdEntry) //preprare the data before sending
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)

	_, err = w.Write(jsonData)
	if err != nil {
		return // the data wasnt returned correctly - unlucky. the header was already sent.
	}
}

func (server *HTTPServer) getEntries(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	entries := server.provider.GetEntries()
	err := json.NewEncoder(w).Encode(entries)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func (server *HTTPServer) getEntryByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid entry ID", http.StatusBadRequest)
		return
	}

	if id < 1 {
		http.Error(w, "entry ID is invalid", http.StatusBadRequest)
		return
	}

	entry, found := server.provider.GetEntryByID(id)
	if !found {
		http.Error(w, "entry not found", http.StatusNotFound)
		return
	}

	jsonData, err := json.Marshal(entry) //preprare the data before sending
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	_, err = w.Write(jsonData)
	if err != nil {
		return // the data wasnt returned correctly - unlucky. the header was already sent.
	}
}
