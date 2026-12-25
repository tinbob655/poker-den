package stubs

import (
	"math/bits"
	"slices"
)

// HandValue represents the strength of a poker hand. Smaller number is worse hand
// The category sits in the top bits, then five 4-bit ranks to break ties.
type HandValue int

const (
	HighCard HandValue = iota
	OnePair
	TwoPair
	ThreeOfAKind
	Straight
	Flush
	FullHouse
	FourOfAKind
	StraightFlush
)

const categoryShift = 20

// Evaluate values the best hand that can be made from 2 to 7 cards
func Evaluate(cards []Card) HandValue {
	var counts [ACE + 1]int
	var all uint //bit n is set if we hold rank n
	for _, c := range cards {
		counts[c.Rank]++
		all |= 1 << c.Rank
	}

	var flush uint //ranks of the flush suit if relevant
	for _, suit := range Suits {
		var mask uint
		for _, c := range cards {
			if c.Suit == suit {
				mask |= 1 << c.Rank
			}
		}
		if bits.OnesCount(mask) >= 5 {
			flush = mask
		}
	}

	//group the repeated ranks with the highest first
	var quads Rank
	var trips, pairs []Rank
	for r := ACE; r >= TWO; r-- {
		switch counts[r] {
		case 4:
			quads = r
		case 3:
			trips = append(trips, r)
		case 2:
			pairs = append(pairs, r)
		}
	}

	//check from the best category down to the worst
	if high := straightHigh(flush); high > 0 {
		return handValue(StraightFlush, high)
	}
	if quads > 0 {
		return handValue(FourOfAKind, append([]Rank{quads}, topRanks(all&^(1<<quads), 1)...)...)
	}
	if len(trips) > 0 && len(trips)+len(pairs) > 1 {
		//a second set of trips can be used as the pair
		rest := slices.Concat(trips[1:], pairs)
		return handValue(FullHouse, trips[0], slices.Max(rest))
	}
	if flush > 0 {
		return handValue(Flush, topRanks(flush, 5)...)
	}
	if high := straightHigh(all); high > 0 {
		return handValue(Straight, high)
	}
	if len(trips) > 0 {
		return handValue(ThreeOfAKind, append(trips[:1], topRanks(all&^(1<<trips[0]), 2)...)...)
	}
	if len(pairs) > 1 {
		kicker := topRanks(all&^(1<<pairs[0])&^(1<<pairs[1]), 1)
		return handValue(TwoPair, append(pairs[:2], kicker...)...)
	}
	if len(pairs) == 1 {
		return handValue(OnePair, append(pairs, topRanks(all&^(1<<pairs[0]), 3)...)...)
	}
	return handValue(HighCard, topRanks(all, 5)...)
}

// Describe turns a hand value into words for the
// e.g. "A pair of kings"
func (v HandValue) Describe() string {
	first := Rank(v >> 16 & 0xF)
	second := Rank(v >> 12 & 0xF)

	switch v >> categoryShift {
	case StraightFlush:
		if first == ACE {
			return "Royal flush"
		}
		return "Straight flush, " + first.name() + " high"
	case FourOfAKind:
		return "Four " + first.plural()
	case FullHouse:
		return "Full house, " + first.plural() + " over " + second.plural()
	case Flush:
		return "Flush, " + first.name() + " high"
	case Straight:
		return "Straight, " + first.name() + " high"
	case ThreeOfAKind:
		return "Three " + first.plural()
	case TwoPair:
		return "Two pair, " + first.plural() + " and " + second.plural()
	case OnePair:
		return "Pair of " + first.plural()
	default:
		return first.name() + " high"
	}
}

var rankNames = [...]string{"", "", "Two", "Three", "Four", "Five", "Six", "Seven",
	"Eight", "Nine", "Ten", "Jack", "Queen", "King", "Ace"}

func (r Rank) name() string {
	return rankNames[r]
}

func (r Rank) plural() string {
	if r == SIX {
		return "Sixes"
	}
	return r.name() + "s"
}

// handValue packs a category and up to five tie-breaking ranks into one number
func handValue(category HandValue, ranks ...Rank) HandValue {
	v := category
	for i := range 5 {
		v <<= 4
		if i < len(ranks) {
			v |= HandValue(ranks[i])
		}
	}
	return v
}

// straightHigh returns the top card of the best straight in the mask, or 0 if there isn't one
func straightHigh(mask uint) Rank {
	if mask&(1<<ACE) != 0 {
		mask |= 1 << 1 //an ace can also play low
	}
	for high := ACE; high >= FIVE; high-- {
		run := uint(0b11111) << (high - 4)
		if mask&run == run {
			return high
		}
	}
	return 0
}

// topRanks returns up to n of the highest ranks in the mask
func topRanks(mask uint, n int) []Rank {
	ranks := make([]Rank, 0, n)
	for r := ACE; r >= TWO && len(ranks) < n; r-- {
		if mask&(1<<r) != 0 {
			ranks = append(ranks, r)
		}
	}
	return ranks
}
