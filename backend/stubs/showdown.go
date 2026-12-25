package stubs

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// stillIn returns the seats of everyone who hasn't folded
func (s *GameState) stillIn() []int {
	var seats []int
	for i, p := range s.Players {
		if !p.Folded {
			seats = append(seats, i)
		}
	}
	return seats
}

// bestHands returns whichever of the seats hold the strongest hand (more than one on a tie)
func (s *GameState) bestHands(seats []int) []int {
	if len(seats) == 1 {
		return seats
	}
	var winners []int
	best := HandValue(-1)
	for _, seat := range seats {
		value := Evaluate(s.cardsFor(s.Players[seat]))
		if value > best {
			best, winners = value, []int{seat}
		} else if value == best {
			winners = append(winners, seat)
		}
	}
	return winners
}

// settle pays out the main pot and any side pots, then ends the hand
func (s *GameState) settle() {
	s.HandOver = true

	//each different all in amount marks the edge of a pot
	var levels []int
	for _, p := range s.Players {
		if !p.Folded {
			levels = append(levels, p.TotalBet)
		}
	}
	slices.Sort(levels)
	levels = slices.Compact(levels)

	won := make([]int, len(s.Players))
	previous := 0
	for n, level := range levels {
		top := level
		if n == len(levels)-1 {
			top = math.MaxInt //sweep up any extra chips from folded players
		}

		pot, contributors := 0, 0
		var eligible []int
		//start left of the dealer so odd chips go there first
		for i := 1; i <= len(s.Players); i++ {
			seat := (s.DealerIndex.value + i) % len(s.Players)
			p := s.Players[seat]
			if chips := min(p.TotalBet, top) - previous; chips > 0 {
				pot += chips
				contributors++
			}
			if !p.Folded && p.TotalBet >= level {
				eligible = append(eligible, seat)
			}
		}

		winners := s.bestHands(eligible)
		for i, seat := range winners {
			share := pot / len(winners)
			if i < pot%len(winners) {
				share++
			}
			s.Players[seat].Bank += share

			//don't announce a player just getting their own unmatched chips back
			if !(contributors == 1 && s.Players[seat].TotalBet > previous) {
				won[seat] += share
			}
		}
		previous = level
	}

	s.Result = s.describeResult(won)

	//the game ends when you're broke, or you're the only one who isn't
	withChips := 0
	for _, p := range s.Players {
		if p.Bank > 0 {
			withChips++
		}
	}
	s.GameOver = s.Players[0].Bank == 0 || withChips == 1
}

// describeResult turns the winnings into a message, e.g. "Dave wins 240 (Pair of Kings)"
func (s *GameState) describeResult(won []int) string {
	var lines []string
	for seat, amount := range won {
		if amount == 0 {
			continue
		}
		verb := "wins"
		if seat == 0 {
			verb = "win"
		}
		line := fmt.Sprintf("%s %s %d", s.Players[seat].Name, verb, amount)
		if s.Showdown {
			line += " (" + Evaluate(s.cardsFor(s.Players[seat])).Describe() + ")"
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, ", ")
}
