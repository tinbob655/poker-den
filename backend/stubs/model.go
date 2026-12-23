package stubs

type Rank int

const (
	TWO   Rank = 2
	THREE Rank = 3
	FOUR  Rank = 4
	FIVE  Rank = 5
	SIX   Rank = 6
	SEVEN Rank = 7
	EIGHT Rank = 8
	NINE  Rank = 9
	TEN   Rank = 10
	JACK  Rank = 11
	QUEEN Rank = 12
	KING  Rank = 13
	ACE   Rank = 14
)

type Suit string

const (
	DIAMONDS Suit = "DIAMONDS"
	HEARTS   Suit = "HEARTS"
	SPADES   Suit = "SPADES"
	CLUBS    Suit = "CLUBS"
)

var Suits = []Suit{
	DIAMONDS,
	HEARTS,
	SPADES,
	CLUBS,
}

type Card struct {
	Rank Rank `json:"rank"`
	Suit Suit `json:"suit"`
}

type OpCard *Card
