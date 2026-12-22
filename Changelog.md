# Changelog

Notable changes to osat-go, newest first. Versions follow [semantic versioning](https://semver.org);
while the version is 0.x, a minor release may change the API.

## v0.3.0 - 2026-12-22

This follows the rules of osat v0.2.0, in which a core is found another way, and may be another
core.

- The clauses that cannot hold together are found by dividing the clauses in two, again and
  again, and looking where they are. It was done by leaving out one clause at a time, which took
  one search for each clause of the problem.
- A problem with more than one core may now give a different one. Either way no clause of it
  could be left out. The new way keeps the clauses that were added first where it has a choice.
- A model, the counts of decisions and conflicts, and whether a problem has a model at all are
  as they were.

## v0.2.0 - 2026-12-21

This release changes the API. It follows the rules of osat v0.1.1, which are those of v0.1.0. The
solver and its results are unchanged, and the module still has no dependencies.

- The error code type and its constants are renamed to the convention the other libraries follow:
  `ErrorCode` is now `Code`, `UnknownVariable` is `CodeUnknownVariable`, and `DuplicatePreference`
  is `CodeDuplicatePreference`.
- An error can be matched by its code: `errors.Is(err, osat.CodeUnknownVariable)`.
- `CodeOf(err)` returns the code of an error, also when it is wrapped.
- `(*Error).ErrorCode()` returns the code as a string. It is the method the shared tooling in
  [pelz-go](https://github.com/platform-engineering-labs/pelz-go) reads a code through.

## v0.1.0 - 2026-12-19

The first release: the Go implementation of [osat](https://github.com/platform-engineering-labs/osat),
a SAT solver for package dependency resolution, as a library with no dependencies. It follows the
rules of osat v0.1.0 and passes the same test vectors, so it returns the same result for the same
input, including the counts of decisions and conflicts.

- A problem is variables, clauses and an ordered list of preferred literals. The result is the one
  satisfying assignment that is best in that order: earlier preferences always win over later ones,
  and a variable with no preference is false unless something needs it to be true.
- When nothing satisfies the clauses, the result is a core: the clauses that cannot hold together,
  with none that could be left out.
- An optional limit on the number of decisions a search may make.
