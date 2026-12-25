package stubs

import "slices"

// StartHand resets the table, moves the dealer, deals cards and posts the blinds
func (s *GameState) StartHand() {
	s.Deck = NewDeck()
	s.Draw = [5]OpCard{}
	s.HandOver, s.Showdown, s.Result = false, false, ""

	for i := range s.Players {
		p := &s.Players[i]
		p.Bet, p.TotalBet, p.Acted = 0, 0, false
		p.Out = p.Bank == 0
		p.Folded = p.Out //treat busted players as folded
		p.Hand = [2]Card{}
		if !p.Out {
			p.Hand = [2]Card{s.Deck.Pop(), s.Deck.Pop()}
		}
	}

	seated := func(p Player) bool { return !p.Out }
	dealer := s.seatAfter(s.DealerIndex.value, seated)
	small := s.seatAfter(dealer, seated)
	//heads up, the dealer posts the small blind
	if s.seatAfter(small, seated) == dealer {
		small = dealer
	}
	big := s.seatAfter(small, seated)

	s.DealerIndex.value = dealer
	s.SmallBlindIndex.value = small
	s.BigBlindIndex.value = big

	s.Players[small].addBet(min(SmallBlind, s.Players[small].Bank))
	s.Players[big].addBet(min(BigBlind, s.Players[big].Bank))
	s.CurrentBet = BigBlind

	//play starts to the left of the big blind
	s.TurnIndex.value = big
	s.progress()
}

// Advance returns the state after a move. The move must already be validated.
func (s *GameState) Advance(turn Turn) GameState {
	next := *s
	next.Players = slices.Clone(s.Players)
	next.Deck = slices.Clone(s.Deck)
	player := &next.Players[next.TurnIndex.Get()]

	switch turn.MoveType {
	case FOLD:
		player.Folded = true
	case CHECK:
	case MATCH:
		player.addBet(min(next.CurrentBet-player.Bet, player.Bank))
	case RAISE:
		player.addBet(turn.MoveData.RaiseAmount)
		if player.Bet > next.CurrentBet {
			next.CurrentBet = player.Bet
			//everyone else has to respond to the raise
			for i := range next.Players {
				next.Players[i].Acted = false
			}
		}
	}
	player.Acted = true

	next.progress()
	return next
}

// progress works out what happens next: another turn, more cards, or the end of the hand
func (s *GameState) progress() {
	//everyone else folded
	if len(s.stillIn()) == 1 {
		s.settle()
		return
	}

	//a loop, because if nobody can bet we deal straight through to the showdown
	for s.bettingDone() {
		if s.Draw[4] != nil {
			s.Showdown = true
			s.settle()
			return
		}
		s.dealStreet()
	}

	s.TurnIndex.value = s.seatAfter(s.TurnIndex.value, Player.canAct)
}

// bettingDone reports whether the current betting round is finished
func (s *GameState) bettingDone() bool {
	var able []Player
	highest := 0
	for _, p := range s.Players {
		highest = max(highest, p.Bet)
		if p.canAct() {
			able = append(able, p)
		}
	}

	//a lone player with chips only has to act if they haven't covered the others
	if len(able) == 1 {
		return able[0].Bet >= highest
	}

	for _, p := range able {
		if !p.Acted || p.Bet < s.CurrentBet {
			return false
		}
	}
	return true
}

// dealStreet deals the flop, turn or river and starts a new betting round
func (s *GameState) dealStreet() {
	dealt := 0
	for dealt < len(s.Draw) && s.Draw[dealt] != nil {
		dealt++
	}
	count := 1
	if dealt == 0 {
		count = 3 //the flop
	}
	for i := dealt; i < dealt+count; i++ {
		card := s.Deck.Pop()
		s.Draw[i] = &card
	}

	s.CurrentBet = 0
	for i := range s.Players {
		s.Players[i].Bet, s.Players[i].Acted = 0, false
	}
	//play restarts to the left of the dealer
	s.TurnIndex.value = s.DealerIndex.value
}
