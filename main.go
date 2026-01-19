package main

import (
	"encoding/json"
	"fmt"

	"net/http"
	"sync"
)

type URL struct {
	ID       string `json:id`
	ShortURL string `json:short_url`
}
type UserStore struct {
	mu   sync.RWMutex
	urls map[string]*URL
}

type ShortenRequest struct {
	URL string `json:"url"`
}

func Index(w http.ResponseWriter, r *http.Request) {

	fmt.Fprintln(w, "Home page")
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

}

func main() {
	fmt.Println("running server at 8080")

	http.HandleFunc("/", Index)
	http.HandleFunc("/create-shorten", shortenHandler)
	http.ListenAndServe(":8080", nil)

}
