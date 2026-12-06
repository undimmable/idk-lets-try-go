package main

import (
	"fmt"
	"log"
	"net/http"
)

func handleIndex(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "Hello, world!")
}

func main() {
    http.HandleFunc("/", handleIndex)

	fmt.Println("server is listening on 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
