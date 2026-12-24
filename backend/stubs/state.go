package stubs

import (
	"log"
	"slices"
)

type GameState struct {
	Players []Player `json:"players"`

	TurnIndex       CircularIndex `json:"turnIndex"`
	BigBlindIndex   CircularIndex `json:"bigBlindIndex"`
	SmallBlindIndex CircularIndex `json:"smallBlindIndex"`

	Deck []Card    `json:"deck"`
	Draw [5]OpCard `json:"draw"`
}

type Player struct {
	Name   string  `json:"name"`
	Hand   [2]Card `json:"hand"`
	Bank   int     `json:"bank"`
	Bet    int     `json:"bet"`
	Folded bool    `json:"folded"`
}

func (p *Player) addBet(amount int) {
	if p.Bank < amount {
		log.Fatal("Invalid raise amount")
		return
	}
	p.Bet += amount
	p.Bank -= amount
}

func (s *GameState) MaxBet() int {
	maxBet := 0
	for _, p := range s.Players {
		maxBet = max(p.Bet, maxBet)
	}
	return maxBet
}

func (s *GameState) Advance(turn Turn) GameState {
	//do not validate move here, assume already validated

	newState := *s
	currentPlayer := &newState.Players[newState.TurnIndex.Get()]

	switch turn.MoveType {
	case FOLD:
		currentPlayer.Folded = true
	case CHECK:
	case MATCH:
		amount := newState.MaxBet() - currentPlayer.Bet
		currentPlayer.addBet(amount)
	case RAISE:
		currentPlayer.addBet(turn.MoveData.RaiseAmount)
	}

	//work out how far to increment the turn
	for {
		newState.TurnIndex.Increment()
		nextPlayer := newState.Players[newState.TurnIndex.Get()]

		if !(nextPlayer.Folded) || !(nextPlayer.Bank > 0) {
			break
		}
	}

	return newState
}

func (s *GameState) CalculateWinner() *Player {
	//TODO: IMPLEMENT ME
	return nil
}

func (s *GameState) RefineViewToPlayer(player *Player) GameState {
	view := *s
	view.Deck = []Card{}
	view.Players = slices.Clone(s.Players)

	//delete all hands not belonging to the player
	for i := range s.Players {
		if view.Players[i].Name != player.Name {
			view.Players[i].Hand = [2]Card{}
		}
	}
	return view
}

func (s *GameState) DescribeHumanHand() string {
	//TODO: IMPLEMENT ME
	return "Human hand"
}
