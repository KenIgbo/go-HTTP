package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {
	http.HandleFunc("/count", countHandle)
	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func countHandle(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		fmt.Fprintln(w, "Send a POST request with text to count words")
		return
	}

	if r.Method == http.MethodPost {
		body, _ := io.ReadAll(r.Body)
		lent := len(string(body))
		fmt.Fprintf(w, "%d", lent)
		return
	}
}
