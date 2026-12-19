# osat-go

The Go implementation of [osat](https://github.com/platform-engineering-labs/osat), a SAT solver for
package dependency resolution. It follows the Rust implementation and returns the same solution for
the same input.

- The rules that define the result are in the Rust crate's documentation; [doc.go](doc.go) has them
  in short.
- [testdata/vectors](testdata/vectors) holds the cases both implementations have to agree on. The
  Rust side generates the file; this copy must be identical to it.

## Use

```go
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
	return err // the problem names a variable it does not have, or prefers one twice
}
switch report.Result {
case osat.Sat:
	fmt.Println(report.Model.Value(lib2)) // true
case osat.Unsat:
	fmt.Println("these clauses cannot hold together:", report.Core.Clauses)
}
```

The solver knows nothing about packages. The caller turns packages, requirements and policy into
variables, clauses and a preference order, and reads the answer back:

- A preference is a literal the caller would like to be true. Earlier preferences always win over
  later ones, and a variable with no preference is false unless something needs it to be true.
- When there is no solution, the result is a set of clauses that cannot hold together, as the indexes
  `AddClause` returned.
- `SolveWith(osat.MaxDecisions(n))` limits the number of decisions, for callers that would sooner
  give up than wait on a hard problem.

## Test vectors

After the vectors change on the Rust side, copy them over and run the tests:

```
cp ../osat/testdata/vectors/solve.json testdata/vectors/
go test ./...
```

## License

Apache-2.0. See [LICENSE](LICENSE).
