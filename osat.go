package osat

import (
	"errors"
	"fmt"
	"sort"
)

// Var is a variable of a [Problem], numbered from zero. It belongs to a
// problem only if the problem has more variables than its value.
type Var uint32

// Positive returns the literal that is true when the variable is true.
func (v Var) Positive() Lit { return Lit{v: v} }

// Negative returns the literal that is true when the variable is false.
func (v Var) Negative() Lit { return Lit{v: v, negated: true} }

// Lit returns the literal that is true when the variable has the given value.
func (v Var) Lit(value bool) Lit { return Lit{v: v, negated: !value} }

// Lit is a variable or its negation.
type Lit struct {
	v       Var
	negated bool
}

// Var returns the literal's variable.
func (l Lit) Var() Var { return l.v }

// Negated reports whether the literal is true when its variable is false.
func (l Lit) Negated() bool { return l.negated }

// Not returns the literal of the same variable with the other polarity.
func (l Lit) Not() Lit { return Lit{v: l.v, negated: !l.negated} }

// LitFromDimacs returns the literal for a nonzero integer as DIMACS and the
// test vectors write it: n is variable n-1, and -n its negation. It reports
// false for zero or a variable index that does not fit.
func LitFromDimacs(n int64) (Lit, bool) {
	abs := uint64(n)
	if n < 0 {
		abs = -abs
	}
	if abs == 0 || abs-1 > 1<<32-1 {
		return Lit{}, false
	}
	return Var(abs - 1).Lit(n > 0), true
}

// Dimacs is the inverse of [LitFromDimacs].
func (l Lit) Dimacs() int64 {
	n := int64(l.v) + 1
	if l.negated {
		return -n
	}
	return n
}

func (l Lit) code() int {
	code := int(l.v) * 2
	if l.negated {
		code++
	}
	return code
}

// Problem is clauses over a set of variables, and the order of preference
// between the assignments that satisfy them. The zero value is an empty
// problem.
type Problem struct {
	numVars     uint32
	clauses     [][]Lit
	preferences []Lit
}

// NewProblem returns a problem with no variables.
func NewProblem() *Problem { return &Problem{} }

// NewProblemWithVars returns a problem that starts with variables 0 to
// numVars-1.
func NewProblemWithVars(numVars uint32) *Problem { return &Problem{numVars: numVars} }

// NewVar adds a variable. It panics if the problem already has the most
// variables it can hold.
func (p *Problem) NewVar() Var {
	if p.numVars == 1<<32-1 {
		panic("osat: too many variables")
	}
	v := Var(p.numVars)
	p.numVars++
	return v
}

// NumVars returns the number of variables.
func (p *Problem) NumVars() uint32 { return p.numVars }

// AddClause adds a clause and returns its index, which is how a [Core] refers
// to it. Indexes count up from zero in the order clauses are added.
func (p *Problem) AddClause(literals ...Lit) int {
	p.clauses = append(p.clauses, append([]Lit(nil), literals...))
	return len(p.clauses) - 1
}

// Prefer adds a literal to the end of the preference order: every preference
// added before it matters more.
func (p *Problem) Prefer(literal Lit) {
	p.preferences = append(p.preferences, literal)
}

// Limits bounds the work a solve may do. The zero value is no limit.
type Limits struct {
	// MaxDecisions is the most decisions one search may make. Nil is no
	// limit.
	MaxDecisions *uint64
}

// MaxDecisions returns limits that allow one search at most n decisions.
func MaxDecisions(n uint64) Limits { return Limits{MaxDecisions: &n} }

// Result says what a solve found.
type Result int

const (
	// Sat: the report holds the best satisfying assignment in the
	// preference order.
	Sat Result = iota + 1
	// Unsat: no assignment satisfies every clause, and the report holds a
	// core.
	Unsat
	// Limit: the search reached [Limits.MaxDecisions] before finding out.
	Limit
)

func (r Result) String() string {
	switch r {
	case Sat:
		return "sat"
	case Unsat:
		return "unsat"
	case Limit:
		return "limit"
	}
	return fmt.Sprintf("Result(%d)", int(r))
}

// Report is what a solve found, and how much work the search for it did.
type Report struct {
	Result Result
	// Model is set when Result is Sat.
	Model Model
	// Core is set when Result is Unsat.
	Core *Core
	// Stats is the work of the search over the whole problem. Searches made
	// to reduce a core are not counted.
	Stats Stats
}

// Stats counts the work of a search.
type Stats struct {
	Decisions uint64
	Conflicts uint64
}

// Model is a value for every variable of the problem, by index.
type Model []bool

// Value returns the value of a variable. It panics if the variable is not one
// of the problem that was solved.
func (m Model) Value(v Var) bool { return m[v] }

// Satisfies reports whether the literal is true in the model.
func (m Model) Satisfies(l Lit) bool { return m[l.v] != l.negated }

// Core is clauses that cannot all be satisfied together.
type Core struct {
	// Clauses holds clause indexes as [Problem.AddClause] returned them,
	// ascending.
	Clauses []int
	// Minimal reports whether leaving any one clause out makes the rest
	// satisfiable. It is only false when a search made to reduce the core
	// hit the limit.
	Minimal bool
}

// Code is a stable, machine-readable name for a kind of failure. Messages are
// for people and may change; codes are what the test vectors and other
// implementations are held to.
type Code string

// The codes shared with every other implementation of osat.
const (
	// CodeUnknownVariable: a clause or preference names a variable the
	// problem does not have.
	CodeUnknownVariable Code = "unknown-variable"
	// CodeDuplicatePreference: a variable has more than one preference.
	CodeDuplicatePreference Code = "duplicate-preference"
)

// Error is a problem that cannot be solved as given.
//
// Compare kinds with errors.Is against a bare code, or read the code with
// [CodeOf]:
//
//	if errors.Is(err, osat.CodeUnknownVariable) { ... }
type Error struct {
	Code Code
	// Var is the variable the problem is with.
	Var Var
}

func (e *Error) Error() string {
	switch e.Code {
	case CodeUnknownVariable:
		return fmt.Sprintf("osat: variable %d is not in the problem", e.Var)
	case CodeDuplicatePreference:
		return fmt.Sprintf("osat: variable %d has more than one preference", e.Var)
	}
	return "osat: " + string(e.Code)
}

// Is reports whether target is the same code, so that
// errors.Is(err, osat.CodeUnknownVariable) works.
func (e *Error) Is(target error) bool {
	if c, ok := target.(Code); ok {
		return e.Code == c
	}
	return false
}

// ErrorCode returns the code as a string. It is the method shared tooling
// reads a code through, whatever module the error comes from.
func (e *Error) ErrorCode() string { return string(e.Code) }

// Error lets a Code be used as an errors.Is target.
func (c Code) Error() string { return string(c) }

// CodeOf returns the code of the first *Error in err's chain, or "" if there is none.
func CodeOf(err error) Code {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

// Solve solves without a limit.
func (p *Problem) Solve() (*Report, error) { return p.SolveWith(Limits{}) }

// SolveWith solves within the given limits. The only errors are of type
// [*Error].
func (p *Problem) SolveWith(limits Limits) (*Report, error) {
	order, err := p.order()
	if err != nil {
		return nil, err
	}
	numVars := int(p.numVars)

	found, values, stats := search(numVars, p.clauses, nil, order, limits.MaxDecisions)
	report := &Report{Stats: stats}
	switch found {
	case foundSat:
		report.Result, report.Model = Sat, values
	case foundLimit:
		report.Result = Limit
	case foundUnsat:
		report.Result, report.Core = Unsat, p.core(order, limits.MaxDecisions)
	}
	return report, nil
}

// order validates the problem and returns the full preference order.
func (p *Problem) order() ([]Lit, error) {
	for _, clause := range p.clauses {
		for _, lit := range clause {
			if uint32(lit.v) >= p.numVars {
				return nil, &Error{Code: CodeUnknownVariable, Var: lit.v}
			}
		}
	}

	listed := make([]bool, p.numVars)
	order := make([]Lit, 0, p.numVars)
	for _, lit := range p.preferences {
		if uint32(lit.v) >= p.numVars {
			return nil, &Error{Code: CodeUnknownVariable, Var: lit.v}
		}
		if listed[lit.v] {
			return nil, &Error{Code: CodeDuplicatePreference, Var: lit.v}
		}
		listed[lit.v] = true
		order = append(order, lit)
	}
	for index, done := range listed {
		if !done {
			order = append(order, Var(index).Negative())
		}
	}
	return order, nil
}

// core is only called once the whole problem is known to have no model. It
// finds the clauses that cannot hold together by dividing them: see "The
// core" in the rules of osat.
func (p *Problem) core(order []Lit, max *uint64) *Core {
	finder := &finder{problem: p, order: order, max: max, minimal: true}
	every := make([]int, len(p.clauses))
	for index := range every {
		every[index] = index
	}
	clauses := finder.find(nil, false, every)
	sort.Ints(clauses)
	return &Core{Clauses: clauses, Minimal: finder.minimal}
}

type finder struct {
	problem *Problem
	order   []Lit
	max     *uint64
	minimal bool
}

// unsat reports whether the clauses at indexes have no model. A search that
// is stopped at the limit has not shown that.
func (f *finder) unsat(indexes []int) bool {
	skip := make([]bool, len(f.problem.clauses))
	for index := range skip {
		skip[index] = true
	}
	for _, index := range indexes {
		skip[index] = false
	}
	switch found, _, _ := search(int(f.problem.numVars), f.problem.clauses, skip, f.order, f.max); found {
	case foundUnsat:
		return true
	case foundLimit:
		f.minimal = false
	}
	return false
}

// find returns the clauses of among that are needed for given and among to
// have no model, which they do not. With check, given is searched first.
func (f *finder) find(given []int, check bool, among []int) []int {
	if check && f.unsat(given) {
		return []int{}
	}
	if len(among) == 1 {
		return []int{among[0]}
	}
	first, rest := among[:len(among)/2], among[len(among)/2:]
	ofRest := f.find(join(given, first), true, rest)
	needed := f.find(join(given, ofRest), len(ofRest) != 0, first)
	return append(needed, ofRest...)
}

// join returns a and then b, in a slice of its own.
func join(a, b []int) []int {
	out := make([]int, 0, len(a)+len(b))
	return append(append(out, a...), b...)
}
