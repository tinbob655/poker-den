package stubs

import (
	"log"
	"math/rand"
	"slices"
)

const (
	SmallBlind   = 10
	BigBlind     = 20
	StartingBank = 1000
)

type GameState struct {
	Players []Player `json:"players"`

	TurnIndex       CircularIndex `json:"turnIndex"`
	BigBlindIndex   CircularIndex `json:"bigBlindIndex"`
	SmallBlindIndex CircularIndex `json:"smallBlindIndex"`
	DealerIndex     CircularIndex `json:"-"`

	Deck Stack[Card] `json:"deck"`
	Draw [5]OpCard   `json:"draw"`

	CurrentBet int    `json:"currentBet"` //what you need to have bet this round to stay in
	HandOver   bool   `json:"handOver"`
	GameOver   bool   `json:"gameOver"`
	Result     string `json:"result"`
	Showdown   bool   `json:"-"` //true when cards should be revealed
}

type Player struct {
	Name     string  `json:"name"`
	Hand     [2]Card `json:"hand"`
	Bank     int     `json:"bank"`
	Bet      int     `json:"bet"`      //this betting round
	TotalBet int     `json:"totalBet"` //this whole hand
	Folded   bool    `json:"folded"`
	Out      bool    `json:"out"` //has no chips left, so is no longer dealt in
	Acted    bool    `json:"-"`   //has had a turn since the last raise
}

func (p *Player) addBet(amount int) {
	if p.Bank < amount {
		log.Fatal("Invalid raise amount")
	}
	p.Bet += amount
	p.TotalBet += amount
	p.Bank -= amount
}

// canAct reports whether a player can still make decisions this hand
func (p Player) canAct() bool {
	return !p.Folded && p.Bank > 0
}

// NewDeck returns a shuffled deck
func NewDeck() Stack[Card] {
	deck := Stack[Card]{}
	for _, suit := range Suits {
		for rank := TWO; rank <= ACE; rank++ {
			deck.Push(Card{Rank: rank, Suit: suit})
		}
	}
	rand.Shuffle(len(deck), func(i, j int) {
		deck[i], deck[j] = deck[j], deck[i]
	})
	return deck
}

// seatAfter returns the first seat clockwise of from whose player passes the test
func (s *GameState) seatAfter(from int, test func(Player) bool) int {
	for i := 1; i <= len(s.Players); i++ {
		seat := (from + i) % len(s.Players)
		if test(s.Players[seat]) {
			return seat
		}
	}
	return from
}

// cardsFor gives a player's hand along with any community cards dealt so far
func (s *GameState) cardsFor(player Player) []Card {
	cards := []Card{player.Hand[0], player.Hand[1]}
	for _, card := range s.Draw {
		if card != nil {
			cards = append(cards, *card)
		}
	}
	return cards
}

func (s *GameState) RefineViewToPlayer(player *Player) GameState {
	view := *s
	view.Deck = []Card{}
	view.Players = slices.Clone(s.Players)

	//hide other hands, unless they are being shown down
	for i, p := range s.Players {
		if p.Name != player.Name && !(s.Showdown && !p.Folded) {
			view.Players[i].Hand = [2]Card{}
		}
	}
	return view
}

func (s *GameState) DescribeHumanHand() string {
	//the human is always player 0
	return Evaluate(s.cardsFor(s.Players[0])).Describe()
}

func (s *GameState) IsValidTurn(turn Turn) bool {
	player := s.Players[s.TurnIndex.Get()]
	if s.HandOver || !player.canAct() {
		return false
	}
	owed := s.CurrentBet - player.Bet

	switch turn.MoveType {
	case CHECK:
		return owed <= 0
	case FOLD:
		return true
	case MATCH:
		return owed > 0 //going all in for less is allowed
	case RAISE:
		if turn.MoveData == nil {
			return false
		}
		amount := turn.MoveData.RaiseAmount
		return amount > max(owed, 0) && amount <= player.Bank
	}
	return false
}
