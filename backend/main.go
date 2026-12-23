package main

import (
	"backend/stubs"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/rs/cors"
)

func main() {

	//create the engine
	engine := buildEngine()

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

	//start game loop
	engine.gameLoop()

	//method mappings
	mux.HandleFunc("GET /api/state", engine.sendState)
	mux.HandleFunc("POST /api/move", engine.humanMove)

	err := http.ListenAndServe("localhost:8080", handler)
	if err != nil {
		fmt.Println(err.Error())
	}
}

func (e *Engine) sendState(res http.ResponseWriter, req *http.Request) {
	res.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(res).Encode(e.state)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(res, "Could not get game state", http.StatusInternalServerError)
	}
}

func (e *Engine) humanMove(res http.ResponseWriter, req *http.Request) {
	res.Header().Set("Content-Type", "application/json")

	//if it's not the user's turn, they cannot move
	if e.state.TurnIndex != 0 {
		fmt.Println("Human tried to move when it was not their turn")
		http.Error(res, "Not your turn", http.StatusLocked)
		return
	}

	var turn stubs.Turn
	err := json.NewDecoder(req.Body).Decode(&turn)
	if err != nil {
		fmt.Println("Invalid move received: ", err.Error())
		http.Error(res, "Invalid request", http.StatusBadRequest)
		return
	}

	//validate the move
	valid := e.isValidTurn(turn)
	if !valid {
		http.Error(res, "Invalid move", http.StatusBadRequest)
		return
	}

	//move was valid & it's the player's turn. Send move to engine
	e.humanTurns <- turn
}
