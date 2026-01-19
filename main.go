package main

import (
	"fmt"
	"net/http"
)

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "hello")
}

func main() {
	fmt.Println("running server at 8080")

	http.HandleFunc("/hello", HelloHandler)
	http.ListenAndServe(":8080", nil)

}
