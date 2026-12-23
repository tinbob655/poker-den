package stubs

import "slices"

type GameState struct {
	Players CircularArray[Player] `json:"players"`

	TurnIndex       int `json:"turnIndex"`
	BigBlindIndex   int `json:"bigBlindIndex"`
	SmallBlindIndex int `json:"smallBlindIndex"`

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

func (s *GameState) Advance(turn Turn) GameState {
	//TODO: IMPLEMENT ME
	return GameState{
		Players:         nil,
		TurnIndex:       0,
		BigBlindIndex:   0,
		SmallBlindIndex: 0,
		Deck:            nil,
		Draw:            [5]OpCard{},
	}
}

func (s *GameState) CalculateWinner() *Player {
	//TODO: IMPLEMENT ME
	return nil
}

func (s *GameState) RefineViewToPlayer(player *Player) GameState {
	view := s
	view.Deck = []Card{}
	view.Players = slices.Clone(s.Players)
	for i := 1; i < len(view.Players); i++ {
		view.Players[i].Hand = [2]Card{}
	}
	return *view
}
