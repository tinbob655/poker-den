package main

import (
	"backend/stubs"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func serveGame(res http.ResponseWriter, req *http.Request) {
	conn, err := websocket.Accept(res, req, &websocket.AcceptOptions{
		OriginPatterns: []string{"localhost:3000"},
	})
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	defer conn.CloseNow()

	ctx, cancel := context.WithCancel(req.Context())
	defer cancel()

	//wait for the start signal
	players, err := readStart(ctx, conn)
	if err != nil {
		fmt.Println("Connection closed before start: ", err.Error())
		return
	}

	engine := buildEngine(players)
	go engine.play()
	go readTurns(ctx, conn, engine.humanTurns, engine.nextHands)
	writeUpdates(ctx, conn, engine.updates)
}

// reads incoming messages down the socket forever
func readMessage(ctx context.Context, conn *websocket.Conn) (stubs.ClientMessage, error) {
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return stubs.ClientMessage{}, err
		}

		var msg stubs.ClientMessage
		if err := json.Unmarshal(data, &msg); err == nil {
			return msg, nil
		}
		if err := writeError(ctx, conn, "Invalid message"); err != nil {
			return stubs.ClientMessage{}, err
		}
	}
}

// sends an error down the socket
func writeError(ctx context.Context, conn *websocket.Conn, message string) error {
	return wsjson.Write(ctx, conn, stubs.ErrorMessage{Type: stubs.ERROR, Error: message})
}

// handles receipt of the start signal
func readStart(ctx context.Context, conn *websocket.Conn) (int, error) {
	for {
		msg, err := readMessage(ctx, conn)
		if err != nil {
			return 0, err
		}

		//there are only enough bot names for 10 players max
		if msg.Type == stubs.START && msg.Players >= 2 && msg.Players <= 10 {
			return msg.Players, nil
		}
		if err := writeError(ctx, conn, "Invalid start game request"); err != nil {
			return 0, err
		}
	}
}

// keeps sending human moves to the engine forever
func readTurns(ctx context.Context, conn *websocket.Conn, turns chan<- stubs.Turn, nextHands chan<- struct{}) {
	defer close(turns) //tells engine to stop

	for {
		msg, err := readMessage(ctx, conn)
		if err != nil {
			fmt.Println("Game ended: ", err.Error())
			return
		}
		switch {
		case msg.Type == stubs.TURN && msg.Turn != nil:
			turns <- *msg.Turn
		case msg.Type == stubs.NEXT:
			nextHands <- struct{}{}
		}
	}
}

// sends updates from the engine to the client forever
func writeUpdates(ctx context.Context, conn *websocket.Conn, updates <-chan Update) {
	for u := range updates {
		var msg any = &stubs.StateMessage{Type: stubs.STATE, State: u.State, HandDescription: u.HandDescription}
		if u.Error != "" {
			msg = stubs.ErrorMessage{Type: stubs.ERROR, Error: u.Error}
		}
		if err := wsjson.Write(ctx, conn, msg); err != nil {
			fmt.Println(err.Error())
			conn.CloseNow()
			//keep looping so the engine doesn't block
		}
	}
}
