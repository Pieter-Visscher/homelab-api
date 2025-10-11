package main

import (
//  "encoding/json"
  "log"
  "net/http"

	"homelab/handlers"
)



func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/talos/", handlers.TalosHandler)
	log.Println("Starting server on :8080.....")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
