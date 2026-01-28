package main

import (
	"fmt"
	"log"
	"net/http"
)

func submitHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	story := r.FormValue("story")

	fmt.Println("New Story Received:")
	fmt.Println(story)
	fmt.Println("---------------")

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Story received safely. Thank you."))
}

func main() {
	http.HandleFunc("/submit", submitHandler)

	fmt.Println("Go server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
