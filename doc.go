// Package osat is a SAT solver for package dependency resolution.
//
// It returns one solution, chosen by a caller-supplied preference order. This
// is the Go implementation. The rules that define the result are specified in
// the Rust implementation's crate documentation, and both implementations pass
// the same test vectors (testdata/vectors), so both return the same result for
// the same input.
//
// # Use
//
//	problem := osat.NewProblem()
//	app, lib1, lib2 := problem.NewVar(), problem.NewVar(), problem.NewVar()
//
//	problem.AddClause(app.Positive())                                  // install app
//	problem.AddClause(app.Negative(), lib1.Positive(), lib2.Positive()) // app needs lib
//	problem.AddClause(lib1.Negative(), lib2.Negative())                // one version of lib
//
//	// Avoid the oldest version first, so the newest is the one that is left.
//	problem.Prefer(lib1.Negative())
//	problem.Prefer(lib2.Negative())
//
//	report, err := problem.Solve()
//
// The solver knows nothing about packages. The caller turns packages,
// requirements and policy into variables, clauses and a preference order, and
// reads the answer back.
//
// # The rules, in short
//
// A clause is satisfied when at least one of its literals is true. The
// preference order lists every variable once: the preferred literals as given,
// then every variable without a preference in index order, preferring false.
// Among the assignments that satisfy every clause, the result is the one that
// makes the first literal of the order true if any satisfying assignment does,
// then the second if any that agrees on the first does, and so on.
//
// When no assignment satisfies the clauses, the result is a set of clauses
// that cannot be satisfied together: starting from every clause, each clause
// in turn is left out for good if the rest still cannot be satisfied.
//
// # Errors
//
// A problem that cannot be solved as given is an *[Error] with a [Code]. The
// codes are shared with the Rust implementation.
//
//	if errors.Is(err, osat.CodeUnknownVariable) { ... }
package osat
