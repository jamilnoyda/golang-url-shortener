package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"net/http"
	"sync"
)

type URL struct {
	ID          string    `json:"id"`
	ShortURL    string    `json:"short_url"`
	OriginalURL string    `json:"original_url"`
	CreatedAt   time.Time `json:"created_at"`
}
type Store struct {
	mu   sync.RWMutex
	urls map[string]*URL
}

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	ShortURL    string `json:"short_url"`
	ShortCode   string `json:"short_code"`
	OriginalURL string `json:"original_url"`
}

var store = &Store{
	urls: make(map[string]*URL),
}

func (s *Store) saveURL(url *URL) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.urls[url.ShortURL] = url
}

// getURL retrieves a URL by short code
func (s *Store) getURL(shortCode string) (*URL, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	url, exists := s.urls[shortCode]
	return url, exists
}

func generateShortCode(url string) string {
	hash := sha256.Sum256([]byte(url + time.Now().String()))
	encoded := base64.URLEncoding.EncodeToString(hash[:])
	return encoded[:8]
}

// get short url
func Index(w http.ResponseWriter, r *http.Request) {

	shortCode := strings.TrimPrefix(r.URL.Path, "/")
	if shortCode == "" {
		http.Error(w, "Short code is required", http.StatusBadRequest)
		return
	}

	url, exists := store.getURL(shortCode)
	if !exists {
		http.Error(w, "URL not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(url)
	w.WriteHeader(http.StatusCreated)

}
func shortenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprintln(w, "url page")

	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if req.URL == "" {
		http.Error(w, "URL is required", http.StatusBadRequest)
		return
	}

	if !strings.HasPrefix(req.URL, "http://") && !strings.HasPrefix(req.URL, "https://") {
		http.Error(w, "URL must start with http:// or https://", http.StatusBadRequest)
		return
	}

	short := generateShortCode(req.URL)
	url := &URL{
		ID:          short,
		ShortURL:    short,
		OriginalURL: req.URL,
		CreatedAt:   time.Now(),
	}
	store.saveURL(url)
	baseURL := "http://localhost:8080"
	response := ShortenResponse{
		ShortURL:    baseURL + "/" + short,
		ShortCode:   short,
		OriginalURL: req.URL,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)

}

func main() {
	fmt.Println("running server at 8080")

	http.HandleFunc("/", Index)
	http.HandleFunc("/create-shorten", shortenHandler)
	http.ListenAndServe(":8080", nil)

}
