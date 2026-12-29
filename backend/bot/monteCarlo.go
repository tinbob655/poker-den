package bot

import (
	"backend/stubs"
	"math"
	"math/rand"
	"runtime"
	"slices"
	"sync"
	"time"
)

type MonteCarloBot struct {
	ThinkTime time.Duration
}

type node struct {
	visits          int
	sum, sumSq      float64
	value, variance float64
	mine            bool
	probs           []float64
	children        []*node
}

type option struct {
	turn stubs.Turn
	prob float64
}

// optimal values are derived from research paper here: https://lirias.kuleuven.be/retrieve/c11d5e6c-f9e8-498b-8560-87d5e9e15201
const (
	exploration    = 2.0
	minChildVisits = 30
	minMaxVisits   = 200
	defaultThink   = time.Second * 2
)

// Turn searches for as long as the think time allows and then returns optimal move
func (m *MonteCarloBot) Turn(information stubs.GameState) stubs.Turn {
	me := information.TurnIndex.Get()
	moves := options(&information)

	//forced move
	if len(moves) == 1 {
		return moves[0].turn
	}

	think := m.ThinkTime
	if think <= 0 {
		think = defaultThink
	}

	//delegate work to separate worker goroutines
	workerNum := runtime.NumCPU()
	unseen := unseenCards(information.Players[me].Hand, information.Draw)
	results := make(chan *node, workerNum)
	wg := &sync.WaitGroup{}

	for range workerNum {
		wg.Go(func() {
			worker(information, unseen, me, think, results)
		})
	}

	wg.Wait()
	close(results)

	//collect work from workers & merge it
	roots := make([]*node, 0, workerNum)
	for root := range results {
		roots = append(roots, root)
	}
	merged := merge(roots, moves)

	//select best move
	best, bestValue := moves[0].turn, math.Inf(-1)
	for i, child := range merged.children {
		if child != nil && child.value > bestValue {
			best, bestValue = moves[i].turn, child.value
		}
	}

	return best
}

// worker does sample on its own tree
func worker(
	information stubs.GameState,
	unseen stubs.Stack[stubs.Card],
	me int,
	think time.Duration,
	res chan<- *node) {

	root := &node{}
	start := time.Now()
	for i := 0; i%64 != 0 || time.Since(start) < think; i++ {
		state := determine(information, unseen)
		sample(root, state, me)
	}
	res <- root
}

// merge takes a series of trees and merges them
func merge(roots []*node, moves []option) *node {
	root := &node{
		children: make([]*node, len(moves)),
		probs:    make([]float64, len(moves)),
	}

	for i, move := range moves {
		root.probs[i] = move.prob

		child := &node{}

		for _, r := range roots {
			if r.children[i] == nil {
				continue
			}

			c := r.children[i]

			child.visits += c.visits
			child.sum += c.sum
			child.sumSq += c.sumSq
		}

		if child.visits > 0 {
			child.value = child.sum / float64(child.visits)

			if child.visits > 1 {
				n := float64(child.visits)
				child.variance = max(
					(child.sumSq-n*child.value*child.value)/(n*(n-1)),
					0,
				)
			}
			root.children[i] = child
		}
	}
	return root
}

// sample runs one set of Monte Carlo selection -> expansion -> simulation -> backpropagation
func sample(n *node, state stubs.GameState, me int) float64 {
	var reward float64

	//if the hand is over, the reward is just the score of the current state
	if state.HandOver {
		reward = score(state, me)
	} else {

		//we have moves we can play. Create a series of child nodes
		moves := options(&state)
		if n.children == nil {
			n.mine = state.TurnIndex.Get() == me
			n.children = make([]*node, len(moves))
			n.probs = make([]float64, len(moves))
			for j, o := range moves {
				n.probs[j] = o.prob
			}
		}

		// SELECTION
		var i int
		if n.mine {

			//if it is our turn we can just choose the node with maximum reward
			i = n.selectChild()
		} else {

			//we don't know what our opponent will do
			i = pick(moves)
		}
		next := step(state, moves[i].turn, me)

		if child := n.children[i]; child != nil {
			reward = sample(child, next, me)
		} else {
			// EXPANSION, then SIMULATION from the new node
			child = &node{}
			n.children[i] = child
			reward = rollout(next, me)
			child.update(reward)
		}
	}

	n.update(reward) // BACKPROPAGATION
	return reward
}

// score takes a game state and evaluates how good it is for the bot
func score(state stubs.GameState, me int) float64 {
	return float64(state.Players[me].Bank)
}

// rollout plays the hand to the end using the opponent model, storing nothing
func rollout(state stubs.GameState, me int) float64 {
	if state.HandOver {
		return score(state, me)
	}
	moves := options(&state)
	return rollout(step(state, moves[pick(moves)].turn, me), me)
}

// chooses the best child node based on probability optimisation
func (n *node) selectChild() int {
	fewest, fewestVisits := -1, minChildVisits
	best, bestScore := 0, math.Inf(-1)
	for i, c := range n.children {
		if c == nil {
			return i
		}
		if c.visits < fewestVisits {
			fewest, fewestVisits = i, c.visits
		}
		if s := c.value + exploration*math.Sqrt(c.variance); s > bestScore {
			best, bestScore = i, s
		}
	}
	if fewest >= 0 {
		return fewest
	}
	return best
}

// update records a result and recalculates estimate of node based on updated children
func (n *node) update(reward float64) {
	n.visits++
	n.sum += reward
	n.sumSq += reward * reward

	totalVisits, totalProb := 0, 0.0
	for i, c := range n.children {
		if c != nil {
			totalVisits += c.visits
			totalProb += n.probs[i]
		}
	}

	switch {
	case totalVisits == 0:
		//leaf node
		count := float64(n.visits)
		n.value = n.sum / count
		if n.visits > 1 {
			n.variance = max(n.sumSq-count*n.value*n.value, 0) / (count * (count - 1))
		}

	case n.mine && n.visits >= minMaxVisits:
		//distribution of maximum
		first := true
		for _, c := range n.children {
			if c == nil {
				continue
			}
			if first {
				n.value, n.variance, first = c.value, c.variance, false
			} else {
				n.value, n.variance = maxOfNormals(n.value, n.variance, c.value, c.variance)
			}
		}

	default:
		//opponent nodes or node with too few samples
		n.value, n.variance = 0, 0
		for i, c := range n.children {
			if c == nil {
				continue
			}
			w := float64(c.visits) / float64(totalVisits)
			if !n.mine {
				w = n.probs[i] / totalProb
			}
			n.value += w * c.value
			n.variance += w * w * c.variance
		}
	}
}

// maxOfNormals approximates max(X, Y) if X and Y each follow a normal dist
func maxOfNormals(m1, v1, m2, v2 float64) (mean, variance float64) {
	theta := math.Sqrt(v1 + v2)

	//low standard deviation gives high confidence
	if theta < 1e-9 {
		if m1 >= m2 {
			return m1, v1
		}
		return m2, v2
	}

	a := (m1 - m2) / theta
	cdf := 0.5 * math.Erfc(-a/math.Sqrt2)
	pdf := math.Exp(-a*a/2) / math.Sqrt(2*math.Pi)

	mean = m1*cdf + m2*(1-cdf) + theta*pdf
	second := (m1*m1+v1)*cdf + (m2*m2+v2)*(1-cdf) + (m1+m2)*theta*pdf

	return mean, max(second-mean*mean, 0)
}

// options lists the moves possible for a turn paired with odds
func options(s *stubs.GameState) []option {
	seat := s.TurnIndex.Get()
	player := s.Players[seat]
	owed := max(s.CurrentBet-player.Bet, 0)

	pot, canRespond := 0, false
	for i, p := range s.Players {
		pot += p.TotalBet
		if i != seat && !p.Folded && p.Bank > 0 {
			canRespond = true
		}
	}

	var moves []option
	fold, raise := 0.0, 0.0
	if canRespond && player.Bank > owed {
		raise = 0.25
	}
	passive := stubs.CHECK
	if owed > 0 {
		passive = stubs.MATCH

		//the bigger the bet, the most likely people are to fold
		fold = min(1.5*float64(owed)/float64(pot+owed), 0.85)
		raise = min(raise, 0.1*(1-fold))
		moves = append(moves, option{stubs.Turn{MoveType: stubs.FOLD}, fold})
	}
	moves = append(moves, option{stubs.Turn{MoveType: passive}, 1 - fold - raise})
	if raise == 0 {
		return moves
	}

	//common bet sizes
	sizes := [...]int{stubs.BigBlind, (pot + owed) / 2, pot + owed, player.Bank}
	shares := [...]float64{0.35, 0.35, 0.25, 0.05}
	last := 0
	for i, size := range sizes {
		amount := min(owed+max(size, stubs.BigBlind), player.Bank)
		if amount <= last {
			j := slices.IndexFunc(moves, func(o option) bool {
				return o.turn.MoveData != nil && o.turn.MoveData.RaiseAmount == last
			})
			moves[j].prob += raise * shares[i]
			continue
		}
		last = amount
		turn := stubs.Turn{MoveType: stubs.RAISE, MoveData: &stubs.RaiseMove{RaiseAmount: amount}}
		moves = append(moves, option{turn, raise * shares[i]})
	}
	return moves
}

// pick simulates a chance node
func pick(moves []option) int {
	r := rand.Float64()
	for i, o := range moves {
		if r -= o.prob; r < 0 {
			return i
		}
	}
	return len(moves) - 1
}

// unseenCards is the deck without the cards we know about
func unseenCards(hand [2]stubs.Card, draw [5]stubs.OpCard) stubs.Stack[stubs.Card] {
	seen := []stubs.Card{hand[0], hand[1]}
	for _, card := range draw {
		if card != nil {
			seen = append(seen, *card)
		}
	}

	deck := stubs.NewDeck()
	unseen := stubs.Stack[stubs.Card]{}
	for !deck.IsEmpty() {
		if card := deck.Pop(); !slices.Contains(seen, card) {
			unseen.Push(card)
		}
	}
	return unseen
}

// determine gives the state a random deck
func determine(s stubs.GameState, unseen []stubs.Card) stubs.GameState {
	s.Players = slices.Clone(s.Players)
	deck := slices.Clone(unseen)
	rand.Shuffle(len(deck), func(i, j int) {
		deck[i], deck[j] = deck[j], deck[i]
	})
	s.Deck = deck
	return s
}

// applies a move using the GameState.Advance() method
func step(s stubs.GameState, turn stubs.Turn, me int) stubs.GameState {
	next := s.Advance(turn)
	if !next.Showdown {
		return next
	}

	dealOpponents(s.Players, next, me)
	return s.Advance(turn) //will settle the board
}

// deals hands to players
func dealOpponents(players []stubs.Player, end stubs.GameState, me int) {
	unseen := unseenCards(players[me].Hand, end.Draw)
	cards := make([]stubs.Card, 2, 7)
	for _, c := range end.Draw {
		cards = append(cards, *c)
	}

	for seat, p := range end.Players {
		if seat == me || p.Folded {
			continue
		}
		tries := 1 + min(p.TotalBet/(5*stubs.BigBlind), 3)
		bestI, bestJ, best := 0, 1, stubs.HandValue(-1)
		for range tries {
			i := rand.Intn(len(unseen))
			j := rand.Intn(len(unseen) - 1)
			if j >= i {
				j++
			}
			cards[0], cards[1] = unseen[i], unseen[j]
			if v := stubs.Evaluate(cards); v > best {
				bestI, bestJ, best = i, j, v
			}
		}
		players[seat].Hand = [2]stubs.Card{unseen[bestI], unseen[bestJ]}
		unseen = slices.Delete(unseen, max(bestI, bestJ), max(bestI, bestJ)+1)
		unseen = slices.Delete(unseen, min(bestI, bestJ), min(bestI, bestJ)+1)
	}
}
