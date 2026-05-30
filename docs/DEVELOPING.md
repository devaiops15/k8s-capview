# Developing capview — a Go guide for people who don't know Go

You're a senior SRE/Platform engineer who knows Python and PowerShell. This doc
teaches you *just enough* Go, anchored to **this codebase**, to confidently
modify, test, and build it. It assumes nothing about Go syntax.

Mental model up front: **Go is statically typed and compiled** (like a stricter,
faster Python that catches type errors before it runs). There's no interpreter
and no `pip install` at runtime — everything is compiled into one binary.

---

## 0. The 60-second Go survival kit

| Concept | Python analogy | In this repo |
|---|---|---|
| **Package** | a module/folder with `__init__.py` | every folder under `internal/` is one package |
| **`import`** | `import` | top of each `.go` file |
| **Module** | a `pyproject.toml`/venv | `go.mod` — declares deps + Go version |
| **`func`** | `def` | everywhere |
| **`struct`** | a `@dataclass` | `PodResource`, `NodeResource`, `Snapshot` |
| **Method** | a method on a class | `func (p PodResource) MemGapMi()` |
| **`:=`** | `x = ...` (infers type) | `snap := ...` |
| **`var x int64`** | type hint with no value | struct fields |
| **Exported name** | `public` | **Capitalised** = visible outside the package; lowercase = private |
| **`error` return** | exceptions | Go returns errors as values: `val, err := f()` |
| **slice `[]T`** | `list` | `[]PodResource` |
| **map `map[K]V`** | `dict` | `map[string]int64` |
| **goroutine** | a thread/async task | the TUI polls the cluster on one |

**The one habit to internalise:** Go functions return errors instead of raising.
You'll see this pattern constantly:

```go
snap, err := c.Snapshot(ctx)   // two return values
if err != nil {                // check it immediately
    return snap, err           // pass it up
}
```

That `if err != nil` is Go's `try/except`. There is no `try`.

---

## 1. Set up your tools (one time)

1. **Install Go 1.23+** — see [SETUP.md](SETUP.md) §1 (do *not* use apt's 1.18).
2. **Editor:** VS Code + the official **Go extension** (`golang.go`). It gives
   you autocomplete, jump-to-definition, inline errors, and runs `gofmt` on save.
   This is the single biggest quality-of-life win — install it.
3. Verify:
   ```bash
   go version          # go1.23.x
   cd k8s-capview
   go build ./...      # compiles everything; silence = success
   ```

---

## 2. How this program is wired (read this before editing)

Data flows in one direction. Follow it once and the codebase makes sense:

```
main.go                 parse flags → resolve which cluster → build collector → start UI
   │
   ▼
internal/config         turns flags/env/~/.capview.yaml into a target (kubeconfig+context)
   │
   ▼
internal/collector      talks to the cluster (READ ONLY) → returns a Snapshot struct
   │   model.go         the data shapes: PodResource, NodeResource, Snapshot + the math
   │   collector.go     the actual client-go calls + reconciliation
   ▼
internal/ui             Bubble Tea TUI renders the Snapshot
       model.go         state + the refresh loop + keypress handling
       views.go         the 4 data tabs (Nodes/Pods/Gap/Totals)
       about.go         the About tab
       format.go        colours, bars, number formatting
```

**Key idea — the Snapshot is the contract.** The collector produces a
`Snapshot` (a plain struct full of numbers). The UI only ever *reads* that
struct. So:

- Changing **what data** is shown → edit `collector/`.
- Changing **how it looks** → edit `ui/`.

They don't tangle. That's deliberate.

### The Bubble Tea loop (the part that feels un-Pythonic)

The TUI follows the **Elm architecture**: three methods on the `Model` struct.

```go
Init()   → kick off the first work (poll the cluster + start a 5s timer)
Update() → react to messages (a keypress, a timer tick, a finished poll)
View()   → turn the current state into the string on screen
```

You never call these yourself — Bubble Tea calls them. A "message" arrives
(`tickMsg`, `snapshotMsg`, a key), `Update` returns a *new* state, `View`
redraws. To add behaviour, you handle a new message in `Update`. See
[`internal/ui/model.go`](../internal/ui/model.go).

---

## 3. Make your first change (guided)

Let's change the auto-refresh from 5 seconds to 10. This touches one line and
teaches the build/run loop.

1. Open [`internal/ui/model.go`](../internal/ui/model.go).
2. Find:
   ```go
   const refreshInterval = 5 * time.Second
   ```
3. Change `5` to `10`.
4. Rebuild and run:
   ```bash
   go build ./...        # must succeed with no output
   go run ./cmd/capview
   ```

That's the whole loop: **edit → `go build ./...` → `go run`**. If `go build`
prints errors, it tells you the file and line — fix and repeat.

### A slightly bigger change: add a column

Say you want the Pods table to also show the CPU *limit*. The data already
exists (`PodResource.CPULimitM`), so this is pure UI:

1. In [`internal/ui/views.go`](../internal/ui/views.go), `viewPods()`, find the
   `cols := []col{...}` list and add `{"CPUlim", 7}`.
2. In the matching `dataRow(cols, ...)` call, add `fmtCPU(p.CPULimitM)` in the
   same position.
3. `go build ./... && go run ./cmd/capview`.

The pattern — *column header list + value list must line up* — is how every
table here works.

---

## 4. Testing (the safe way to change logic)

Go has testing built in — no framework to install. A test file ends in
`_test.go`, sits next to the code, and `go test` finds it.

The **pure functions** in this repo (no cluster needed) are perfect to test:
`MemGapMi`, `Totals`, `pct`, `fmtMem`. Here's a real, runnable test. Create
this file:

**`internal/collector/model_test.go`**
```go
package collector

import "testing"

// Table-driven test — the idiomatic Go style. Each row is one case.
func TestMemGapMi(t *testing.T) {
    cases := []struct {
        name    string
        req     int64
        used    int64 // -1 means "no metrics"
        wantGap int64
    }{
        {"idle reservation", 2048, 512, 1536}, // reserves 2Gi, uses 512Mi → 1.5Gi idle
        {"over budget", 256, 400, -144},       // uses more than it reserves
        {"no metrics yields zero", 2048, -1, 0},
    }
    for _, c := range cases {
        t.Run(c.name, func(t *testing.T) {
            p := PodResource{MemReqMi: c.req, MemUsedMi: c.used}
            got := p.MemGapMi()
            if got != c.wantGap {
                t.Errorf("MemGapMi() = %d, want %d", got, c.wantGap)
            }
        })
    }
}
```

Run it:
```bash
go test ./internal/collector/      # just this package
go test ./...                      # everything
go test -v ./...                   # verbose: shows each case
```

**Read the output like this:** `ok` = passed; `FAIL` plus your `t.Errorf`
message = the assertion that broke, with got-vs-want. That `got != want { Errorf }`
is Go's `assert`.

> Why these functions? They're *pure* — same input, same output, no cluster, no
> clock, no I/O. Pure functions are where bugs hide and where tests pay off most.
> The cluster-touching code in `collector.go` would need a fake Kubernetes
> client to test — a later step, not your first one.

---

## 5. Everyday commands (your cheat sheet)

```bash
go build ./...            # compile everything (no run). Silence = OK.
go run ./cmd/capview  # build + run the app
go test ./...             # run all tests
go vet ./...              # static analysis: catches likely bugs go build misses
gofmt -w .                # auto-format all files (the Go extension does this on save)
go mod tidy               # sync go.mod/go.sum after adding/removing an import
go build -o ~/capview ./cmd/capview   # produce a named binary
```

**`./...`** means "this package and everything under it, recursively."

### When you add a new dependency

1. `import` it in your `.go` file (e.g. `import "github.com/foo/bar"`).
2. Run `go mod tidy` — it downloads it and records the exact version in
   `go.mod`/`go.sum`. (This is the only step that needs internet; it does *not*
   touch your cluster.)

---

## 6. Common errors and what they mean

| Message | Cause | Fix |
|---|---|---|
| `declared and not used` | you made a variable but never read it | use it, or delete it. Go forbids unused locals. |
| `imported and not used` | an import with no usage | remove the import line (or let the Go extension do it) |
| `undefined: Foo` | typo, or `Foo` is lowercase (private) in another package | check capitalisation/spelling |
| `cannot use x (type A) as type B` | type mismatch | convert explicitly, e.g. `int64(x)` |
| `missing return` | a code path doesn't return | add the return |
| `go: updates to go.mod needed` | you imported something new | run `go mod tidy` |

Go's compiler errors are blunt but precise: they name the **file:line**. Trust them.

---

## 7. Where to make specific changes (map)

| I want to… | Edit | Look for |
|---|---|---|
| Change refresh interval | `ui/model.go` | `refreshInterval` |
| Add/remove a table column | `ui/views.go` | the `cols := []col{...}` + matching `dataRow` |
| Change colours / thresholds | `ui/format.go` | `colGreen/colAmber/colRed`, `colorForPct` |
| Change what counts as "the gap" | `collector/model.go` | `MemGapMi`, `CPUGapM` |
| Read a new field from pods/nodes | `collector/collector.go` | `Snapshot()` + add a field to `model.go` |
| Add a flag | `cmd/capview/main.go` | the `flag.StringVar(...)` block + `usage` text |
| Change cluster-selection logic | `config/config.go` | `Resolve()` |
| Edit the About tab text | `ui/about.go` | `viewAbout()` |

---

## 8. Style rules Go enforces for you

- **`gofmt` is non-negotiable** — formatting isn't a debate in Go; the tool
  decides. Save in VS Code (with the Go extension) and it's done. Tabs, not
  spaces; that's just Go.
- **Exported = capitalised.** `Snapshot` is public, `sumContainers` is private.
  To expose something to another package, capitalise it.
- **Errors are returned, not raised.** Always `if err != nil` right after a call.
- **Comments on exported names** start with the name: `// Snapshot performs…`.

---

## 9. Official Go learning resources

Start at the top; each is high-quality and free.

**First contact (do these in order):**
- **A Tour of Go** — interactive, in-browser, ~2 hours. The canonical starting
  point. → https://go.dev/tour/
- **How to Write Go Code** — modules, packages, build/test workflow (mirrors §5
  here). → https://go.dev/doc/code
- **Effective Go** — how Go *wants* to be written; idioms you'll see in this
  repo. → https://go.dev/doc/effective_go

**Reference (keep these open while coding):**
- **Standard library docs** → https://pkg.go.dev/std
- **Language spec** (precise, terse) → https://go.dev/ref/spec
- **Go by Example** — copy-pasteable snippets per concept → https://gobyexample.com/

**Testing:**
- **`testing` package docs** → https://pkg.go.dev/testing
- **Add a Test** (official tutorial) → https://go.dev/doc/tutorial/add-a-test

**The libraries this project uses:**
- **client-go examples** → https://github.com/kubernetes/client-go/tree/master/examples
- **Bubble Tea tutorial** → https://github.com/charmbracelet/bubbletea/tree/master/tutorials
- **Lip Gloss** (styling) → https://github.com/charmbracelet/lipgloss

**For your background specifically:**
- **Go for Pythonistas mindset** — the official FAQ explains the *why* behind
  Go's choices (no exceptions, explicit errors, etc.) → https://go.dev/doc/faq
- **Effective Go's "Errors" section** is the one to read twice; error handling
  is the biggest shift from Python. → https://go.dev/doc/effective_go#errors

---

## 10. A suggested first week

1. Do **A Tour of Go** (links above) — don't skip, it's the fastest path.
2. Make the §3 refresh-interval change. Build, run.
3. Add the CPU-limit column (§3). Build, run.
4. Create the test file in §4. Run `go test ./...`. Make it fail on purpose
   (change a `want` number) to see a failure, then fix it.
5. Read **Effective Go → Errors**. Then re-read `collector.go`'s `Snapshot()`
   and notice every `if err != nil`.

By the end you'll be able to read and safely modify this whole codebase.
