# go-analyzer-no-result-read-on-failure

A Go analyzer that reports code that reads a call's other results after the call reported a failure through a non-nil error or a false ok.

## What it reports

A call whose last result is an `error` or a `bool` (its ok), and the comma-ok forms of a map lookup, a type assertion and a channel receive, may fail. Their other results are guarded: each read of one must sit where the failure is known not to have happened, so that every path from the operation to the read crosses the success edge of a branch on its error or ok (the true edge of `err == nil` or `ok`, the false edge of `err != nil` or `!ok`).

It reports a guarded result read:

- **inside the failure branch**: `if err != nil { log(v) }`, `if !ok { use(v) }`;
- **before the check**: `v, err := f(); use(v); if err != nil { … }`;
- **after a failure branch that falls through**: `if err != nil { log(err) }; use(v)`;
- **in the else of a success check**: `if err == nil { … } else { use(v) }`;
- **returned beside the error**: `if err != nil { return v, err }`, `return v, err` with no check, or `return f()`, which forwards them the same way;
- **stored anywhere but a local variable before the check**: `s.v, err = f()`;
- **through a closure** that reads it, where the closure is called, deferred or passed on where the failure may have happened.

A read is any use: passing the value, selecting a field or calling a method on it, comparing or converting it. A result held in a local variable is read wherever the variable is read before it is assigned again, in test files and generic code too.

These pass:

- `if err != nil { return T{}, err }; use(v)`, and a failure branch that ends in `panic`, `os.Exit`, `runtime.Goexit`, `log`'s `Fatal` and `Panic` functions and methods, or `testing`'s `Fatal`, `Fatalf`, `FailNow`, `Skip`, `Skipf` and `SkipNow`;
- `if err == nil { use(v) }`, `if v, ok := m[k]; ok { use(v) }`, `if ok && v.X > 0`, `if err != nil || v.X == 0 { return … }`;
- a `switch` whose case on the error leaves, and an early `continue` or `break` in a loop;
- a type switch's variable read in its case, `switch u := v.(type) { case [2]any: use(u[0]) }`;
- a result replaced before it is read: by a later call that succeeds, or by a value of your own in the failure branch (`if err != nil { v = fallback }`);
- a result assigned to `_`, or never used;
- `return f()` where `f` returns only an error;
- a call whose error is dropped, `v, _ := f()`, which is errcheck's to report.

### A bool that isn't an ok

A last result of the built-in `bool` is always an ok. Project code whose last bool means something else, such as whether a call changed anything, declares a named bool type for it (`type Changed bool`), which isn't treated as an ok.

The standard library's functions and methods whose docs say their other results are meaningful when the bool is false are exempt:

- `strings` and `bytes`: `Cut`, `CutLast`, `CutPrefix` and `CutSuffix`, which return `s` when nothing is found;
- `(*sync.Map).LoadOrStore`, whose `actual` is the value it stored when `loaded` is false;
- `go/constant.Float32Val` and `Float64Val`, and `(*big.Rat).Float32`, `Float64` and `FloatPrec`, whose bool says whether the value is exact;
- `(*regexp.Regexp).LiteralPrefix` and `(*syntax.Prog).Prefix`, whose bool says whether the prefix is the whole match;
- `runtime.BlockProfile`, `GoroutineProfile`, `MemProfile`, `MutexProfile` and `ThreadCreateProfile`, which return the size the buffer needs when it is too small;
- `(*runtime.Frames).Next`, whose `more` is about the next call, not this one;
- `slices.BinarySearch`, `slices.BinarySearchFunc` and `sort.Find`, which return where the target would go when it isn't found;
- `go/types.LookupFieldOrMethod` and `go/types.MissingMethod`, whose bool describes the other results;
- `reflect.Select`, whose `chosen` is meaningful whether or not the receive got a value.

### The io contract

The io docs say to handle the byte count before the error, so the count may be read anywhere from:

- a method, on any receiver, with one of the signatures `Read([]byte) (int, error)`, `ReadAt([]byte, int64) (int, error)`, `Write([]byte) (int, error)`, `WriteString(string) (int, error)` and `WriteAt([]byte, int64) (int, error)`, since its implementations follow the contract;
- the functions `io.ReadFull`, `io.ReadAtLeast`, `io.Copy`, `io.CopyN`, `io.CopyBuffer` and `io.WriteString`.

### What it doesn't follow

It recognises a check only where the branch tests the error or ok itself, compared with `nil`, `true` or `false`, or negated. A check through a helper (`if failed(err)`), or on an error that a loop has merged with earlier values (`for { v, err = f(); if err == nil { break } }; if err != nil { return }; use(v)`), isn't seen, so the read after it is reported.

## Running

```sh
go get -tool github.com/ianflanagan1/go-analyzer-no-result-read-on-failure/cmd/go-analyzer-no-result-read-on-failure
go tool go-analyzer-no-result-read-on-failure ./...
```

- **The pattern `./...`** reads the module's own packages. Dependencies aren't bound by these rules, so leave them out: `all` would report their code too.
- **Test files** are read by default, since a test that reads a failed result checks the wrong thing; `-test=false` leaves them out.

It reads one build: the platform and build tags it runs with. Run it once for each build the program has.

It exits with status 3 when it reports anything.

## Developing

Run `devbox run -- task setup` once after cloning: it turns on the git
pre-commit hook in `.githooks/`. Before each commit the hook runs `task
pre-commit`, which applies the fixers (formatting, imports, `go mod tidy`),
then runs vet, golangci-lint, the custom analyzers and the unit tests, as
[go-preset-ianf-strict-2](https://github.com/ianflanagan1/go-preset-ianf-strict-2)
gives them, and adds the fixers' changes to the commit. Stage everything
first (`git add -A`): the hook refuses a commit that leaves changes unstaged
or files untracked. `devbox run -- task check` is CI's version: it changes
nothing, and fails where a fixer would change a file. `devbox run --
task --list` lists the rest.

To run parallel Claude Code sessions, each in its own worktree, start each with
`task agent:start` from the repository root. That needs the agent-worktrees
repository checked out at `~/projects/go/agent-worktrees`; the other tasks work
without it.
