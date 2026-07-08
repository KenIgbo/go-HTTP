package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/legacy", legacyHandle)
	http.HandleFunc("/v2", newHandle)
	fmt.Println("Server running on http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println(err)
	}
}

func legacyHandle(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/v2", http.StatusMovedPermanently)
}

func newHandle(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to version 2")
}
