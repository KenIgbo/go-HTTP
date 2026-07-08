package main

import (
	"fmt"
	"net/http"
	"strconv"
)

func main() {
	http.HandleFunc("/calculate", mathHandle)
	fmt.Println("Server running on http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println(err)
	}
}

func mathHandle(w http.ResponseWriter, r *http.Request) {
	op := r.URL.Query().Get("op")
	a := r.URL.Query().Get("a")
	b := r.URL.Query().Get("b")

	aInt, err := strconv.Atoi(a)
	if err != nil {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}

	bInt, err := strconv.Atoi(b)
	if err != nil {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}

	switch op {
	case "add":
		fmt.Fprintf(w, "Result: %d", aInt+bInt)
	case "subtract":
		fmt.Fprintf(w, "Result: %d", aInt-bInt)
	case "multiply":
		fmt.Fprintf(w, "Result: %d", aInt*bInt)
	default:
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
	}
}
