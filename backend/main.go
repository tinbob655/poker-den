package main

import (
	"backend/DTO"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/rs/cors"
)

var start = make(chan int)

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
	mux.HandleFunc("GET /api/describeHand", describeHand)

	//WebSocket mapping
	mux.HandleFunc("GET /api/ws", serveGame)

	if err := http.ListenAndServe("localhost:8080", handler); err != nil {
		fmt.Println(err.Error())
	}
}

func startGame(res http.ResponseWriter, req *http.Request) {

	//retrieve the player data the user sent
	var body DTO.StartGameRequest
	err := json.NewDecoder(req.Body).Decode(&body)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(res, "Invalid start game request", http.StatusBadRequest)
		return
	}
	if body.Players <= 1 {
		fmt.Println("User tried to start game with invalid players")
		http.Error(res, "Invalid player count", http.StatusBadRequest)
		return
	}

	//send the start signal
	select {
	case start <- body.Players:
		res.WriteHeader(http.StatusNoContent)
	default:
		http.Error(res, "Not ready to start", http.StatusConflict)
	}
}

func describeHand(res http.ResponseWriter, req *http.Request) {
	res.Header().Set("Content-Type", "text/plain")
	fmt.Fprint(res, "Human hand")
}
