package main

import (
	"backend/stubs"
	"context"
	"encoding/json"
	"fmt"
	"log"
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

	ctx := req.Context()

	//wait for the start signal
	players, err := readStart(ctx, conn)
	if err != nil {
		fmt.Println("Connection closed before start: ", err.Error())
		return
	}

	if err := buildEngine(players).listen(ctx, conn); err != nil {
		fmt.Println("Game ended: ", err.Error())
	}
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

// sends a state down the socket
func writeState(ctx context.Context, conn *websocket.Conn, newState stubs.GameState) error {
	return wsjson.Write(ctx, conn, stubs.StateMessage{
		Type:            stubs.STATE,
		State:           newState.RefineViewToPlayer(&newState.Players[0]),
		HandDescription: newState.DescribeHumanHand(),
	})
}

func (e *Engine) listen(ctx context.Context, conn *websocket.Conn) error {
	for {
		newState := <-e.stateUpdates //sit and wait until the engine sends us a move, then send it to the frontend
		if err := writeState(ctx, conn, newState); err != nil {
			return err
		}
	}
}

// reads human turns and sends them to the engine forever
func (e *Engine) readHumanTurn(ctx context.Context, conn *websocket.Conn) {
	for {
		msg, err := readMessage(ctx, conn)
		if err != nil {
			fmt.Println(err.Error())
			err := writeError(ctx, conn, "Invalid request")
			if err != nil {
				log.Fatal("WebSocket connection degraded")
				return
			}
		}

		if msg.Type == stubs.TURN && msg.Turn != nil {

			if !e.isValidTurn(*msg.Turn) {
				err := writeError(ctx, conn, "Invalid move")
				if err != nil {
					log.Fatal("Web socket connection degraded")
					return
				}
			} else {
				e.humanTurns <- *msg.Turn
			}
		}
	}
}
