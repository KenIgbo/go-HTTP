package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/agent", userHandle)
	fmt.Println("Server running on http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println(err)
	}
}

func userHandle(w http.ResponseWriter, r *http.Request) {
	header := r.Header.Get("User-Agent")
	if header == "" {
		fmt.Fprintf(w, "No user-agent info")
	}

	fmt.Fprintf(w, "You are visiting us using: [%s]", header)
}
