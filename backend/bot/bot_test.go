package bot

import (
	"backend/stubs"
	"fmt"
	"math"
	"math/rand"
	"slices"
	"testing"
	"time"
)

func TestMax(t *testing.T) {
	m, v := maxOfNormals(10, 4, 11, 9)
	var sum, sq float64
	const n = 1_000_000

	for range n {
		x := max(10+2*rand.NormFloat64(), 11+3*rand.NormFloat64())
		sum += x
		sq += x * x
	}
	mean := sum / n
	t.Log(m, v, "simulated", mean, sq/n-mean*mean)

	if math.Abs(m-mean) > .02 || math.Abs(v-(sq/n-mean*mean)) > .05 {
		t.Fatal("wrong")
	}
}

func TestLegal(t *testing.T) {
	b := &MonteCarloBot{ThinkTime: time.Millisecond}

	for n := 2; n <= 6; n++ {
		s := table(n)
		for h := 0; h < 25 && !s.GameOver; h++ {
			for !s.HandOver {
				turn := b.Turn(view(&s))
				if !s.IsValidTurn(turn) {
					t.Fatal("illegal", turn)
				}
				s = s.Advance(turn)
			}
			total := 0
			for _, p := range s.Players {
				total += p.Bank
			}
			if total != n*stubs.StartingBank {
				t.Fatal("chips", total)
			}
			if !s.GameOver {
				s.StartHand()
			}
		}
	}
}

func TestAllIn(t *testing.T) {
	for _, hand := range [][2]stubs.Card{
		{{Rank: 14, Suit: stubs.SPADES}, {Rank: 14, Suit: stubs.HEARTS}},
		{{Rank: 7, Suit: stubs.SPADES}, {Rank: 2, Suit: stubs.HEARTS}},
	} {
		s := table(2)
		p := s.Players[s.TurnIndex.Get()]
		s = s.Advance(stubs.Turn{MoveType: stubs.RAISE, MoveData: &stubs.RaiseMove{RaiseAmount: p.Bank}})
		s.Players[s.TurnIndex.Get()].Hand = hand
		t.Log(hand[0].Rank, hand[1].Rank, (&MonteCarloBot{}).Turn(view(&s)).MoveType)
	}
}

func TestVersusCaller(t *testing.T) {
	versus(t, "always call", func(s stubs.GameState) stubs.Turn {
		if s.CurrentBet > s.Players[s.TurnIndex.Get()].Bet {
			return stubs.Turn{MoveType: stubs.MATCH}
		}
		return stubs.Turn{MoveType: stubs.CHECK}
	})
}

func TestVersusModel(t *testing.T) {
	versus(t, "random model players", func(s stubs.GameState) stubs.Turn {
		m := options(&s)
		return m[pick(m)].turn
	})
}

// =============== HELPERS ==================

func table(n int) stubs.GameState {
	s := stubs.GameState{TurnIndex: stubs.NewCircularIndex(n), DealerIndex: stubs.NewCircularIndex(n)}
	for i := range n {
		s.Players = append(s.Players, stubs.Player{Name: fmt.Sprint(i), Bank: stubs.StartingBank})
	}
	s.StartHand()
	return s
}

func view(s *stubs.GameState) stubs.GameState {
	return s.RefineViewToPlayer(&s.Players[s.TurnIndex.Get()])
}

func versus(t *testing.T, name string, other func(state stubs.GameState) stubs.Turn) {
	b := MonteCarloBot{ThinkTime: 20 * time.Millisecond}
	const pairs = 300
	var sum, sq float64

	for range pairs {
		deal := table(2)
		result := 0.0
		for seat := range 2 {
			s := deal
			s.Players = slices.Clone(deal.Players)
			for !s.HandOver {
				var turn stubs.Turn
				if s.TurnIndex.Get() == seat {
					turn = b.Turn(view(&s))
				} else {
					turn = other(view(&s))
				}
				s = s.Advance(turn)
			}
			result += float64(s.Players[seat].Bank-stubs.StartingBank) / stubs.BigBlind / 2
		}
		sum += result
		sq += result * result
	}
	mean := sum / pairs
	t.Logf("vs %s: %+.2f big blinds/hand (standard error %.2f)", name, mean, math.Sqrt((sq/pairs-mean*mean)/pairs))
}
