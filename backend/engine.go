package main

import (
	"backend/bot"
	"backend/stubs"
	"math/rand"
)

type Engine struct {
	state     stubs.GameState
	botEngine bot.Bot
}

func buildEngine(initialPlayers []stubs.Player) *Engine {

	//create default game state
	playerCount := len(initialPlayers)
	state := stubs.GameState{
		Players:         initialPlayers,
		TurnIndex:       stubs.CircularIndex{},
		BigBlindIndex:   stubs.NewCircularIndex(playerCount),
		SmallBlindIndex: stubs.NewCircularIndex(playerCount),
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

	return &Engine{
		state:     state,
		botEngine: &bot.MonteCarloBot{},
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
		if matchMoney < turn.MoveData.RaiseAmount {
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
