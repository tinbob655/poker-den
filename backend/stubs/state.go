package stubs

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
