package osat_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"testing"

	osat "github.com/platform-engineering-labs/osat-go"
)

// The vectors are shared with the Rust implementation, which generates them.
// Both must give the same outcome for every case.

// Literals are nonzero integers: n is variable n-1 and -n its negation.
type solveCase struct {
	Name         string    `json:"name"`
	Vars         uint32    `json:"vars"`
	Clauses      [][]int64 `json:"clauses"`
	Prefer       []int64   `json:"prefer"`
	MaxDecisions *uint64   `json:"max_decisions"`
	Expect       expect    `json:"expect"`
}

type expect struct {
	// Result is sat, unsat, limit or invalid.
	Result string `json:"result"`
	// Model, for sat: one literal per variable, in index order.
	Model []int64 `json:"model,omitempty"`
	// Core, for unsat: clause indexes, ascending.
	Core    []int   `json:"core,omitempty"`
	Minimal *bool   `json:"minimal,omitempty"`
	Error   *string `json:"error,omitempty"`
	// Decisions and Conflicts, for everything but invalid.
	Decisions *uint64 `json:"decisions,omitempty"`
	Conflicts *uint64 `json:"conflicts,omitempty"`
}

func lits(t *testing.T, ns []int64) []osat.Lit {
	out := make([]osat.Lit, len(ns))
	for i, n := range ns {
		lit, ok := osat.LitFromDimacs(n)
		if !ok {
			t.Fatalf("bad literal %d", n)
		}
		out[i] = lit
	}
	return out
}

func (c *solveCase) run(t *testing.T) expect {
	problem := osat.NewProblemWithVars(c.Vars)
	for _, clause := range c.Clauses {
		problem.AddClause(lits(t, clause)...)
	}
	for _, lit := range lits(t, c.Prefer) {
		problem.Prefer(lit)
	}

	report, err := problem.SolveWith(osat.Limits{MaxDecisions: c.MaxDecisions})
	if err != nil {
		code := string(osat.CodeOf(err))
		return expect{Result: "invalid", Error: &code}
	}
	got := expect{
		Result:    report.Result.String(),
		Decisions: &report.Stats.Decisions,
		Conflicts: &report.Stats.Conflicts,
	}
	switch report.Result {
	case osat.Sat:
		got.Model = []int64{}
		for index, value := range report.Model {
			got.Model = append(got.Model, osat.Var(index).Lit(value).Dimacs())
		}
	case osat.Unsat:
		got.Core = report.Core.Clauses
		got.Minimal = &report.Core.Minimal
	}
	return got
}

func describe(e expect) string {
	text, _ := json.Marshal(e)
	return string(text)
}

func TestSolveVectors(t *testing.T) {
	data, err := os.ReadFile("testdata/vectors/solve.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []solveCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 180 {
		t.Fatalf("only %d cases: the vector file looks truncated", len(cases))
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			// Compared as JSON, so an empty list and an absent one are the
			// same thing, as they are in the file.
			got, want := describe(c.run(t)), describe(c.Expect)
			if got != want {
				t.Errorf("got  %s\nwant %s", got, want)
			}
		})
	}
}

func TestDimacsRoundTrip(t *testing.T) {
	for _, n := range []int64{1, -1, 2, -7, 1 << 32, -(1 << 32)} {
		lit, ok := osat.LitFromDimacs(n)
		if !ok || lit.Dimacs() != n {
			t.Errorf("%d: got %d, %v", n, lit.Dimacs(), ok)
		}
	}
	for _, n := range []int64{0, 1<<32 + 1, -(1<<32 + 1), -1 << 63} {
		if _, ok := osat.LitFromDimacs(n); ok {
			t.Errorf("%d: accepted", n)
		}
	}
	lit, _ := osat.LitFromDimacs(-3)
	if lit.Var() != 2 || !lit.Negated() || !reflect.DeepEqual(lit.Not(), lit.Var().Positive()) {
		t.Errorf("-3: got %+v", lit)
	}
}

func TestErrorsMatchByCode(t *testing.T) {
	problem := osat.NewProblemWithVars(1)
	problem.AddClause(osat.Var(5).Positive())
	_, err := problem.Solve()
	if !errors.Is(err, osat.CodeUnknownVariable) {
		t.Errorf("not matched by its code: %v", err)
	}
	if errors.Is(err, osat.CodeDuplicatePreference) {
		t.Error("matched by another code")
	}
	wrapped := fmt.Errorf("resolving: %w", err)
	if osat.CodeOf(wrapped) != osat.CodeUnknownVariable {
		t.Errorf("the code is lost when wrapped: %v", wrapped)
	}
	// the method shared tooling reads a code through
	var coder interface{ ErrorCode() string }
	if !errors.As(wrapped, &coder) || coder.ErrorCode() != "unknown-variable" {
		t.Errorf("no ErrorCode on %v", wrapped)
	}
	if osat.CodeOf(errors.New("something else")) != "" {
		t.Error("a code for an error that has none")
	}
}

func Example() {
	problem := osat.NewProblem()
	app, lib1, lib2 := problem.NewVar(), problem.NewVar(), problem.NewVar()

	problem.AddClause(app.Positive())                                   // install app
	problem.AddClause(app.Negative(), lib1.Positive(), lib2.Positive()) // app needs lib
	problem.AddClause(lib1.Negative(), lib2.Negative())                 // one version of lib

	// Avoid the oldest version first, so the newest is the one that is left.
	problem.Prefer(lib1.Negative())
	problem.Prefer(lib2.Negative())

	report, err := problem.Solve()
	if err != nil {
		panic(err)
	}
	fmt.Println(report.Result, report.Model.Value(lib1), report.Model.Value(lib2))

	// With both versions ruled out there is no solution, and the core names
	// the clauses that cannot hold together.
	problem.AddClause(lib1.Negative())
	problem.AddClause(lib2.Negative())
	report, _ = problem.Solve()
	fmt.Println(report.Result, report.Core.Clauses)

	// Output:
	// sat false true
	// unsat [0 1 3 4]
}
