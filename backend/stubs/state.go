package stubs

type GameState struct {
	Players []Player `json:"players"`

	TurnIndex       float64 `json:"turnIndex"`
	BigBlindIndex   float64 `json:"bigBlindIndex"`
	SmallBlindIndex float64 `json:"smallBlindIndex"`

	Deck []Card    `json:"deck"`
	Draw [5]OpCard `json:"draw"`
}

type Player struct {
	Name   string  `json:"name"`
	Hand   [2]Card `json:"hand"`
	Bank   float64 `json:"bank"`
	Bet    float64 `json:"bet"`
	Folded bool    `json:"folded"`
}
