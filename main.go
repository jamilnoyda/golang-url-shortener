package main

import (
	"fmt"
	"net/http"
	"sync"
)

type URL struct {
	ID       string `json:id `
	ShortURL string `json:short_url`
}
type UserStore struct {
	mu   sync.RWMutex
	urls map[string]*URL
}

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "hello")
}

func main() {
	fmt.Println("running server at 8080")

	http.HandleFunc("/hello", HelloHandler)
	http.ListenAndServe(":8080", nil)

}
