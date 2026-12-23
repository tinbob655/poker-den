package main

import (
	"backend/stubs"
	"math/rand"
)

type Engine struct {
	state      stubs.GameState
	humanTurns chan stubs.Turn
}

func buildEngine() *Engine {

	//create default game state
	state := stubs.GameState{
		Players:         stubs.CircularArray[stubs.Player]{},
		TurnIndex:       0,
		BigBlindIndex:   0,
		SmallBlindIndex: 0,
		Deck:            []stubs.Card{},
		Draw:            [5]stubs.OpCard{},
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

	//make an engine & return
	engine := &Engine{
		state:      state,
		humanTurns: make(chan stubs.Turn),
	}
	return engine
}

func (e *Engine) gameLoop() {
	//TODO: IMPLEMENT ME
}

func (e *Engine) isValidTurn(turn stubs.Turn) bool {
	currentPlayer := e.state.Players.Data[e.state.TurnIndex]

	switch turn.MoveType {

	case stubs.CHECK:
		//a check is valid if we have not folded and have the same bet as previous player
		if currentPlayer.Folded {
			return false
		}
		return e.state.Players.Prev(e.state.TurnIndex).Bet == currentPlayer.Bet

	case stubs.FOLD:
		//fold is valid if the player has not yet folded
		return !currentPlayer.Folded

	case stubs.MATCH:
		//match is valid if the player has not folded and they have enough money
		if currentPlayer.Folded {
			return false
		}
		neededMoney := e.state.Players.Prev(e.state.TurnIndex).Bet - currentPlayer.Bet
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
		if turn.MoveData.RaiseAmount <= 0 {
			return false
		}
		if turn.MoveData.RaiseAmount > float64(currentPlayer.Bank) {
			return false
		}
		matchMoney := e.state.Players.Prev(e.state.TurnIndex).Bet - currentPlayer.Bet
		if float64(matchMoney) < turn.MoveData.RaiseAmount {
			return false
		}
		return true
	}

	//shouldn't get here
	return false
}

func (e *Engine) isPotResolved() bool {
	bet := e.state.Players.Data[0].Bet
	for _, p := range e.state.Players.Data {
		if p.Bet != bet {
			return false
		}
	}
	return true
}
