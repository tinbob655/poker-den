package main

import (
	"backend/bot"
	"backend/stubs"
	"math/rand"
	"slices"
	"time"
)

type Engine struct {
	state      stubs.GameState
	updates    chan Update
	humanTurns chan stubs.Turn
	nextHands  chan struct{}
	botEngine  bot.Bot
}

type Update struct {
	State           stubs.GameState
	HandDescription string
	Error           string //will be set if a move was rejected
}

func buildEngine(initialPlayerCount int) *Engine {

	//create default game state
	state := stubs.GameState{
		Players:         []stubs.Player{},
		TurnIndex:       stubs.NewCircularIndex(initialPlayerCount),
		BigBlindIndex:   stubs.NewCircularIndex(initialPlayerCount),
		SmallBlindIndex: stubs.NewCircularIndex(initialPlayerCount),
		DealerIndex:     stubs.NewCircularIndex(initialPlayerCount),
	}
	//start on the last seat, so the first hand moves the dealer to seat 0
	state.DealerIndex.Decrement()

	//add players
	names := []string{"Clive", "Adam", "Dave", "Pete", "John", "Eddie", "Arthur", "Steve", "Joe"}
	for i := range initialPlayerCount {
		name := "You"
		if i != 0 {
			index := rand.Intn(len(names))
			name = names[index]
			names = slices.Delete(names, index, index+1)
		}
		state.Players = append(state.Players, stubs.Player{Name: name, Bank: stubs.StartingBank})
	}

	state.StartHand()

	return &Engine{
		state:      state,
		updates:    make(chan Update),
		humanTurns: make(chan stubs.Turn),
		nextHands:  make(chan struct{}),
		botEngine:  &bot.MonteCarloBot{},
	}
}

func (e *Engine) play() {
	defer close(e.updates)

	e.publishState()
	botTimer := e.startBotTimer()

	for {
		select {

		//human turn received by WebSocket
		case turn, ok := <-e.humanTurns:
			if !ok {
				return
			}
			if e.state.TurnIndex.Get() != 0 || !e.state.IsValidTurn(turn) {
				e.updates <- Update{Error: "Invalid move"}
				continue
			}
			e.state = e.state.Advance(turn)

		//the human wants the next hand
		case <-e.nextHands:
			if !e.state.HandOver || e.state.GameOver {
				continue
			}
			e.state.StartHand()

		//bot turn received
		case <-botTimer:
			e.state = e.state.Advance(e.botTurn())
		}

		e.publishState()
		botTimer = e.startBotTimer()
	}
}

func (e *Engine) startBotTimer() <-chan time.Time {
	if e.state.HandOver || e.state.TurnIndex.Get() == 0 {
		return nil // a nil channel never fires
	}
	return time.After(800 * time.Millisecond)
}

func (e *Engine) publishState() {
	e.updates <- Update{
		State:           e.state.RefineViewToPlayer(&e.state.Players[0]),
		HandDescription: e.state.DescribeHumanHand(),
	}
}

// botTurn sends the current bot only the information it is allowed and returns a legal move
func (e *Engine) botTurn() stubs.Turn {
	currentPlayer := &e.state.Players[e.state.TurnIndex.Get()]
	turn := e.botEngine.Turn(e.state.RefineViewToPlayer(currentPlayer))

	//never trust a bot: fall back to check, then fold
	if !e.state.IsValidTurn(turn) {
		turn = stubs.Turn{MoveType: stubs.CHECK}
		if !e.state.IsValidTurn(turn) {
			turn.MoveType = stubs.FOLD
		}
	}
	return turn
}
