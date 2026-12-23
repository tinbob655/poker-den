package main

import (
	"fmt"
	"net/http"

	"github.com/rs/cors"
)

var start = make(chan struct{})

func main() {

	//create server with cors
	mux := http.NewServeMux()
	handler := cors.New(cors.Options{
		AllowedOrigins: []string{
			"http://localhost:3000",
		},
		AllowedMethods: []string{
			"GET", "POST", "PUT", "PATCH", "DELETE",
		},
		AllowedHeaders: []string{
			"Content-Type",
		},
	}).Handler(mux)

	//api mappings
	mux.HandleFunc("POST /api/start", startGame)

	//WebSocket mapping
	mux.HandleFunc("GET /api/ws", serveGame)

	if err := http.ListenAndServe("localhost:8080", handler); err != nil {
		fmt.Println(err.Error())
	}
}

func startGame(res http.ResponseWriter, req *http.Request) {
	select {
	case start <- struct{}{}:
		res.WriteHeader(http.StatusNoContent)
	default:
		http.Error(res, "Not ready to start", http.StatusConflict)
	}
}
