package osat

import "slices"

// The search: decisions in preference order, unit propagation with two watched
// literals, and chronological backtracking.
//
// Literals are plain codes here: 2*variable for the positive literal and one
// more for the negative, so code^1 is the negation.

type found int

const (
	foundSat found = iota
	foundUnsat
	foundLimit
)

const (
	valTrue  int8 = 1
	valFalse int8 = -1
	valUnset int8 = 0
)

type decision struct {
	// mark is the length of the trail before the decision was made.
	mark int
	code int
	// position is where in the order the decision's variable is.
	position int
	reversed bool
}

type searcher struct {
	// clauses of two or more distinct literals. The first two are watched.
	clauses [][]int
	// watches holds, for each literal code, the clauses watching it.
	watches [][]int
	// values holds a value for each variable.
	values []int8
	// trail is the assigned literals, oldest first.
	trail []int
	// head: trail entries before this have been propagated.
	head int
}

func (s *searcher) value(code int) int8 {
	value := s.values[code>>1]
	if code&1 == 1 {
		return -value
	}
	return value
}

// assign makes code true. It must be unassigned.
func (s *searcher) assign(code int) {
	s.values[code>>1] = valTrue - 2*int8(code&1)
	s.trail = append(s.trail, code)
}

func (s *searcher) undoTo(mark int) {
	for _, code := range s.trail[mark:] {
		s.values[code>>1] = valUnset
	}
	s.trail = s.trail[:mark]
	s.head = mark
}

// propagate assigns everything the trail forces. It reports a conflict.
func (s *searcher) propagate() bool {
	for s.head < len(s.trail) {
		falsified := s.trail[s.head] ^ 1
		s.head++

		// Clauses that stop watching falsified are dropped from its list by
		// compacting it in place; kept is the length of the result. A clause
		// never moves to this same list, so appending to the others is safe.
		watching := s.watches[falsified]
		kept := 0
		conflict := false
	clauses:
		for next := 0; next < len(watching); next++ {
			index := watching[next]
			clause := s.clauses[index]
			if clause[0] == falsified {
				clause[0], clause[1] = clause[1], clause[0]
			}
			if s.value(clause[0]) == valTrue {
				watching[kept] = index
				kept++
				continue
			}
			for k := 2; k < len(clause); k++ {
				if s.value(clause[k]) != valFalse {
					clause[1], clause[k] = clause[k], clause[1]
					s.watches[clause[1]] = append(s.watches[clause[1]], index)
					continue clauses
				}
			}
			watching[kept] = index
			kept++
			if s.value(clause[0]) == valFalse {
				conflict = true
				kept += copy(watching[kept:], watching[next+1:])
				break
			}
			s.assign(clause[0])
		}
		s.watches[falsified] = watching[:kept]
		if conflict {
			return true
		}
	}
	return false
}

// search looks for the best model of the clauses not marked in skip, in order,
// which must list every variable exactly once. A nil skip keeps every clause.
func search(numVars int, clauses [][]Lit, skip []bool, order []Lit, maxDecisions *uint64) (found, Model, Stats) {
	s := &searcher{
		watches: make([][]int, numVars*2),
		values:  make([]int8, numVars),
	}
	var stats Stats

	conflict := false
	for index, clause := range clauses {
		if skip != nil && skip[index] {
			continue
		}
		codes := make([]int, len(clause))
		for i, lit := range clause {
			codes[i] = lit.code()
		}
		slices.Sort(codes)
		codes = slices.Compact(codes)
		// Sorted, a literal and its negation are neighbours.
		both := false
		for i := 1; i < len(codes); i++ {
			both = both || codes[i-1]^1 == codes[i]
		}
		if both {
			continue
		}
		switch len(codes) {
		case 0:
			conflict = true
		case 1:
			switch s.value(codes[0]) {
			case valUnset:
				s.assign(codes[0])
			case valFalse:
				conflict = true
			}
		default:
			at := len(s.clauses)
			s.watches[codes[0]] = append(s.watches[codes[0]], at)
			s.watches[codes[1]] = append(s.watches[codes[1]], at)
			s.clauses = append(s.clauses, codes)
		}
	}
	conflict = conflict || s.propagate()

	var decisions []decision
	position := 0
	for {
		if conflict {
			stats.Conflicts++
			// Back to the most recent decision that has not been reversed.
			for len(decisions) > 0 && decisions[len(decisions)-1].reversed {
				decisions = decisions[:len(decisions)-1]
			}
			if len(decisions) == 0 {
				return foundUnsat, nil, stats
			}
			last := &decisions[len(decisions)-1]
			s.undoTo(last.mark)
			last.code ^= 1
			last.reversed = true
			s.assign(last.code)
			position = last.position + 1
			conflict = s.propagate()
			continue
		}

		// Everything before position in the order is assigned.
		for position < len(order) && s.values[order[position].v] != valUnset {
			position++
		}
		if position == len(order) {
			model := make(Model, numVars)
			for index, value := range s.values {
				model[index] = value == valTrue
			}
			return foundSat, model, stats
		}
		if maxDecisions != nil && *maxDecisions == stats.Decisions {
			return foundLimit, nil, stats
		}
		stats.Decisions++
		code := order[position].code()
		decisions = append(decisions, decision{mark: len(s.trail), code: code, position: position})
		s.assign(code)
		position++
		conflict = s.propagate()
	}
}
