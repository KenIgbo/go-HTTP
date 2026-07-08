package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/dashboard", apiHandle)
	fmt.Println("Server running on http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println(err)
	}
}

func apiHandle(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("X-API-Key")

	if key != "secret123" {
		http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
	}
	fmt.Fprintf(w, "Welcome")
}
