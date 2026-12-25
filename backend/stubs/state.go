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

	Deck Stack[Card] `json:"deck"`
	Draw [5]OpCard   `json:"draw"`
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

// CalculateWinner returns the player with the best hand who hasn't folded.
// It needs the full state (not a refined view). On an exact tie the first such player is returned.
func (s *GameState) CalculateWinner() *Player {
	var winner *Player
	best := HandValue(-1)

	for i := range s.Players {
		player := &s.Players[i]
		if player.Folded {
			continue
		}
		if value := Evaluate(s.cardsFor(*player)); value > best {
			winner, best = player, value
		}
	}
	return winner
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

	//delete all hands not belonging to the player
	for i := range s.Players {
		if view.Players[i].Name != player.Name {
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
	currentPlayer := s.Players[s.TurnIndex.Get()]

	switch turn.MoveType {

	case CHECK:
		//a check is valid if we have not folded and have matched the highest bet
		if currentPlayer.Folded {
			return false
		}
		return s.MaxBet() == currentPlayer.Bet

	case FOLD:
		//fold is valid if the player has not yet folded
		return !currentPlayer.Folded

	case MATCH:
		//match is valid if the player has not folded and they have enough money
		if currentPlayer.Folded {
			return false
		}
		neededMoney := s.MaxBet() - currentPlayer.Bet
		if neededMoney < 0 {
			return false
		}
		if neededMoney > currentPlayer.Bank {
			return false
		}
		return true

	case RAISE:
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
		matchMoney := s.MaxBet() - currentPlayer.Bet
		if matchMoney > turn.MoveData.RaiseAmount {
			return false
		}
		return true
	}

	//shouldn't get here
	return false
}
