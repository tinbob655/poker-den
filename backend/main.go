package main

import (
	"fmt"
	"net/http"
)

// just sets up the WebSocket
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", serveGame)

	if err := http.ListenAndServe("localhost:8080", mux); err != nil {
		fmt.Println(err.Error())
	}
}
