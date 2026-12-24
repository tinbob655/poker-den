package main

import (
	"backend/bot"
	"backend/stubs"
	"math/rand"
	"slices"
	"time"
)

type Engine struct {
	state        stubs.GameState
	stateUpdates chan stubs.GameState
	humanTurns   chan stubs.Turn
	botEngine    bot.Bot
}

func buildEngine(initialPlayerCount int) *Engine {

	//create default game state
	state := stubs.GameState{
		Players:         []stubs.Player{},
		TurnIndex:       stubs.CircularIndex{},
		BigBlindIndex:   stubs.NewCircularIndex(initialPlayerCount),
		SmallBlindIndex: stubs.NewCircularIndex(initialPlayerCount),
		Deck:            []stubs.Card{},
		Draw:            [5]stubs.OpCard{},
	}

	//add players
	names := []string{"Clive", "Adam", "Dave", "Pete", "John", "Eddie", "Arthur", "Steve", "Joe"}
	for i := range initialPlayerCount {
		var name string
		if i == 0 {
			name = "Human"
		} else {
			index := rand.Intn(len(names))
			name = names[index]
			names = slices.Delete(names, index, index+1)
		}
		player := stubs.Player{
			Name:   name,
			Hand:   [2]stubs.Card{},
			Bank:   1000,
			Bet:    0,
			Folded: false,
		}
		state.Players = append(state.Players, player)
	}

	//build the deck
	for _, suit := range stubs.Suits {
		for rank := stubs.TWO; rank <= stubs.ACE; rank++ {
			state.Deck = append(state.Deck, stubs.Card{
				Rank: rank,
				Suit: suit,
			})
		}
	}
	rand.Shuffle(len(state.Deck), func(i, j int) {
		state.Deck[i], state.Deck[j] = state.Deck[j], state.Deck[i]
	})

	return &Engine{
		state:        state,
		stateUpdates: make(chan stubs.GameState),
		humanTurns:   make(chan stubs.Turn),
		botEngine:    &bot.MonteCarloBot{},
	}
}

func (e *Engine) play() {

	//game loop
	for {
		var turn stubs.Turn
		if e.state.TurnIndex.Get() == 0 {

			//human plays
			//wait to receive human move
			turn = <-e.humanTurns
		} else {

			//bots play
			time.Sleep(800 * time.Millisecond)
			turn = e.botTurn()
		}
		e.state = e.state.Advance(turn)
	}
}

func (e *Engine) botTurn() stubs.Turn {
	currentPlayer := &e.state.Players[e.state.TurnIndex.Get()]
	refinedState := e.state.RefineViewToPlayer(currentPlayer)
	return e.botEngine.Turn(refinedState)
}

func (e *Engine) isValidTurn(turn stubs.Turn) bool {
	currentPlayer := e.state.Players[e.state.TurnIndex.Get()]

	switch turn.MoveType {

	case stubs.CHECK:
		//a check is valid if we have not folded and have the same bet as previous player
		if currentPlayer.Folded {
			return false
		}
		return e.state.Players[e.state.TurnIndex.DecrementSafe()].Bet == currentPlayer.Bet

	case stubs.FOLD:
		//fold is valid if the player has not yet folded
		return !currentPlayer.Folded

	case stubs.MATCH:
		//match is valid if the player has not folded and they have enough money
		if currentPlayer.Folded {
			return false
		}
		neededMoney := e.state.Players[e.state.TurnIndex.DecrementSafe()].Bet - currentPlayer.Bet
		if neededMoney < 0 {
			return false
		}
		if neededMoney > currentPlayer.Bank {
			return false
		}
		return true

	case stubs.RAISE:
		//raise is valid if we have enough money and we at least match
		if currentPlayer.Folded {
			return false
		}
		if turn.MoveData == nil || turn.MoveData.RaiseAmount <= 0 {
			return false
		}
		if turn.MoveData.RaiseAmount > currentPlayer.Bank {
			return false
		}
		matchMoney := e.state.Players[e.state.TurnIndex.DecrementSafe()].Bet - currentPlayer.Bet
		if matchMoney > turn.MoveData.RaiseAmount {
			return false
		}
		return true
	}

	//shouldn't get here
	return false
}

func (e *Engine) isPotResolved() bool {
	bet := e.state.Players[0].Bet
	for _, p := range e.state.Players {
		if p.Bet != bet {
			return false
		}
	}
	return true
}
