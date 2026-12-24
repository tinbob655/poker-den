package main

import (
	"backend/stubs"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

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

	messages := make(chan []byte)
	go readSocket(ctx, cancel, conn, messages)

	//wait until frontend sends start signal
	var initialPlayerCount int
	select {
	case initialPlayerCount = <-start:
	case <-ctx.Done():
		return
	}

	if err := buildEngine(initialPlayerCount).play(ctx, conn, messages); err != nil {
		fmt.Println("Game ended: ", err.Error())
	}
}

func readSocket(ctx context.Context, cancel context.CancelFunc, conn *websocket.Conn, messages chan<- []byte) {
	defer cancel()
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		select {
		case messages <- data:
		case <-ctx.Done():
			return
		}
	}
}

func (e *Engine) play(ctx context.Context, conn *websocket.Conn, messages <-chan []byte) error {
	for {
		if err := wsjson.Write(ctx, conn, e.state.RefineViewToPlayer(&e.state.Players[0])); err != nil {
			return err
		}

		var turn stubs.Turn
		if e.state.TurnIndex.Get() == 0 {

			//human plays
			var err error
			if turn, err = e.readHumanTurn(ctx, conn, messages); err != nil {
				return err
			}
		} else {

			//bots play
			time.Sleep(800 * time.Millisecond)
			turn = e.botTurn()
		}
		e.state.Advance(turn)
	}
}

func (e *Engine) readHumanTurn(ctx context.Context, conn *websocket.Conn, messages <-chan []byte) (stubs.Turn, error) {
	for {
		var data []byte
		select {
		case data = <-messages:
		case <-ctx.Done():
			return stubs.Turn{}, ctx.Err()
		}

		var turn stubs.Turn
		if json.Unmarshal(data, &turn) == nil && e.isValidTurn(turn) {
			return turn, nil
		}
		if err := wsjson.Write(ctx, conn, stubs.ErrorResponse{Error: "Invalid move"}); err != nil {
			return stubs.Turn{}, err
		}
	}
}
