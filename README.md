# toulmin

<p align="center">
  <img src="images/toulmin.webp" alt="toulmin" width="100%">
</p>

[![version](https://img.shields.io/badge/version-0.9.1-blue)](https://github.com/park-jun-woo/toulmin/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow)](https://opensource.org/licenses/MIT)

**Stop nesting if-else. Declare rules, declare relationships.**

A rule engine for TypeScript, Python, Go, and C. Rules are functions. Exceptions are graph edges. No DSL. No sidecar. No new language.

### TypeScript

```typescript
const isAuthenticated = (ctx, specs) => [ctx.get("user") != null, null]
const isIPBlocked     = (ctx, specs) => [blockedIPs.has(ctx.get("ip")), null]
const isInternalIP    = (ctx, specs) => [ctx.get("ip")?.startsWith("10."), null]
const isRateLimited   = (ctx, specs) => [/* ... */]
const isPremiumUser   = (ctx, specs) => [/* ... */]
const isIncidentMode  = (ctx, specs) => [/* ... */]

const g = new Graph("api:access")
const auth    = g.rule(isAuthenticated)
const blocked = g.counter(isIPBlocked)
const exempt  = g.except(isInternalIP)
blocked.attacks(auth)
exempt.attacks(blocked)

const limited  = g.counter(isRateLimited)    // Tuesday: rate limiting
limited.attacks(auth)
const premium  = g.except(isPremiumUser)     // Wednesday: premium bypass
premium.attacks(limited)
const incident = g.counter(isIncidentMode)   // Thursday: incident override
incident.attacks(premium)

const results = g.evaluate(newContext())
// results[0].verdict > 0: allow
```

### Python (planned)

```python
g = Graph("api:access")
auth    = g.rule(is_authenticated)
blocked = g.counter(is_ip_blocked)
exempt  = g.except_(is_internal_ip)
blocked.attacks(auth)
exempt.attacks(blocked)

results = g.evaluate(MapContext())
```

### Go

```go
g := toulmin.NewGraph("api:access")
auth    := g.Rule(isAuthenticated)
blocked := g.Counter(isIPBlocked)
exempt  := g.Except(isInternalIP)
blocked.Attacks(auth)
exempt.Attacks(blocked)

results, _ := g.Evaluate(ctx)
```

### C

```c
rc_graph *g = rc_graph_create("api:access");
rc_rule *auth    = rc_graph_rule(g, is_authenticated, NULL);
rc_rule *blocked = rc_graph_counter(g, is_ip_blocked, NULL);
rc_rule *exempt  = rc_graph_except(g, is_internal_ip, NULL);
rc_rule_attacks(blocked, auth);
rc_rule_attacks(exempt, blocked);

rc_results *res = NULL;
rc_graph_evaluate(g, ctx, NULL, &res);   // res[0].verdict > 0: allow
```

Requirements evolve. Each day: 2 lines added, nothing else changes. Now the same evolution with if-else:

```go
// Monday
func isAuthenticated(ctx Context, specs Specs) (bool, any) {
    req, _ := ctx.Get("req")
    return req.(*Req).User != nil, nil
}

// Thursday — 4 levels deep
if user != nil {
    if blockedIPs[ip] {
        if strings.HasPrefix(ip, "10.") { allow = true }
    } else if isRateLimited(ip) {
        if isPremium(user) {
            if !incidentMode { allow = true }  // losing track
        }
    } else { allow = true }
}
```

Each day: 2 lines added, nothing else changes. Now the same evolution with if-else:

```go
// Monday
if user != nil {
    if blockedIPs[ip] {
        if strings.HasPrefix(ip, "10.") {
            allow = true
        }
    } else {
        allow = true
    }
}

// Tuesday: "add rate limiting" — where does it go?
if user != nil {
    if blockedIPs[ip] {
        if strings.HasPrefix(ip, "10.") {
            allow = true
        }
    } else if isRateLimited(ip) {
        allow = false
    } else {
        allow = true
    }
}

// Wednesday: "premium users bypass rate limit"
if user != nil {
    if blockedIPs[ip] {
        if strings.HasPrefix(ip, "10.") {
            allow = true
        }
    } else if isRateLimited(ip) {
        if isPremium(user) {       // 3 levels deep
            allow = true
        }
    } else {
        allow = true
    }
}

// Thursday: "but not during incident response"
if user != nil {
    if blockedIPs[ip] {
        if strings.HasPrefix(ip, "10.") {
            allow = true
        }
    } else if isRateLimited(ip) {
        if isPremium(user) {
            if !incidentMode {     // 4 levels, losing track
                allow = true
            }
        }
    } else {
        allow = true
    }
}
```

toulmin: **2 lines per requirement, structure never changes.** if-else: **restructure everything, every time.**

## Install

```bash
npm install rulecat          # TypeScript
pip install rulecat          # Python (planned)
go get github.com/park-jun-woo/toulmin/go/pkg/toulmin  # Go
make -C c build              # C — vendor the c/ dir, or `make -C c install` (see c/README.md)
```

## Core Concepts

### Rules are functions

```typescript
// TypeScript — number v in [-1, +1], or boolean (true → +1, false → -1)
const fn: RuleFunc = (ctx, specs) => [number | boolean, unknown]

// Python — float v in [-1, +1], or bool (True → +1, False → -1)
def fn(ctx: Context, specs: list[Spec]) -> tuple[float | bool, Any]: ...

// Go
func fn(ctx Context, specs Specs) (float64, any) // graded: v in [-1, +1]
func fn(ctx Context, specs Specs) (bool, any)    // still accepted: true → +1, false → -1

// C
bool rc_rule_func(...);     /* register with rc_graph_rule / _counter / _except */
rc_verdict_func(... double *out_verdict); /* register with rc_graph_rule_verdict / _counter_verdict / _except_verdict */
```

- `ctx` = context with get/set for per-request facts (user, IP, context)
- `specs` = fixed criteria at graph declaration via `.with()` / `.with_spec()` / `.With()` (threshold, role name, config)
- Returns `(judgment, evidence)`. Evidence is any domain-specific type.

```typescript
const isInRole: RuleFunc = (ctx, specs) => {
    const user = ctx.get("user")
    if (!user) return [false, null]
    const role = (specs[0] as RoleSpec).role
    return [user.role === role, user.role]
}
```

### Defeats Graph

Three node types, two edge kinds:

| Node | Role |
|---|---|
| **Rule** | Claim — can be attacked |
| **Counter** | Counter-claim — attacks a rule (has own conclusion) |
| **Except** | Exception — attacks only (no own conclusion) |

```go
g := toulmin.NewGraph("voting")
auth     := g.Rule(isAdult)
criminal := g.Counter(hasCriminalRecord)
expunged := g.Except(isExpunged)
criminal.Attacks(auth)      // criminal record attacks adult
expunged.Attacks(criminal)  // expungement neutralizes criminal record
```

**Except is the differentiator.** "Exceptions to exceptions" cannot be structurally expressed with if-else. In a defeats graph, it's one edge.

**Supersedes is a crisp override.** `Attacks` weighs into the h-Categoriser; `winner.Supersedes(loser)` doesn't. While `winner`'s applicability `a_eff > 0`, `loser` is dropped from the tally outright — marked `Excluded` in the trace, never traversed — instead of merely having its verdict lowered. Use it when one rule must flatly take precedence over another rather than weigh against it.

`a_eff` is `winner`'s own `(v+1)/2` after its `Except` gates (see below); `Counter` rebuttals do not count, and a `Strict` winner keeps `(v+1)/2`. Any positive `a_eff`, even 0.3, excludes the whole loser. Example: a VIP discount supersedes the general discount. If a "suspended VIP" exception fully gates the VIP discount, the general discount is no longer excluded, so the customer still gets it; an exception with force 0.5 or a rebuttal against the VIP discount keeps the exclusion. An excluded rule keeps its own power to exclude (`X > Y > Z`: `Z` stays excluded even though `Y` is). Available in all four ports (`supersedes` in TS/Python, `rc_rule_supersedes` in C).

### Verdict

h-Categoriser computes a continuous value `[-1, +1]`:

```
raw(a) = w(a) / (1 + Σ raw(attackers))
verdict = 2 × raw - 1
```

| Verdict | Meaning |
|---|---|
| +1.0 | Confirmed |
| 0.0 | Undecided |
| -1.0 | Fully rebutted |

Not binary. **The framework interprets**:

- Security: `verdict ≤ 0` → deny
- Moderation: `verdict ≤ 0` → block, `0 < v ≤ 0.3` → flag, `> 0.3` → allow
- Feature flags: `verdict > 0` → enabled

### Graded rules, exceptions, and attack force

A rule function may return how much it applies instead of a plain yes/no. All four ports share the semantics below; the Go names are used in the examples.

| | Go | TypeScript | Python | C |
|---|---|---|---|---|
| graded rule | `(float64, any)` | `[number, unknown]` | `(float, Any)` | `rc_verdict_func` + `rc_graph_*_verdict` |
| attack force | `Attacks(t, f)` | `attacks(t, f)` | `attacks(t, force=f)` | `rc_rule_attacks_with_force(r, t, f)` |
| applicability | `EvalResult.Applicability` | `applicability` | `applicability` | `rc_eval_result.applicability` |
| rule's own v | `TraceEntry.RuleVerdict` | `ruleVerdict` | `rule_verdict` | `rc_trace_entry.rule_verdict` |
| invalid force / qualifier | panic | throws | `ValueError` | `RC_ERR_INVALID_ARG` |
| invalid rule verdict | `Evaluate` error | error | `RuntimeError` | `RC_ERR_RULE` |

In TypeScript and Python a return value that is neither a number nor a boolean (`undefined`, `None`) is an error, not "false".

```go
func fn(ctx Context, specs Specs) (float64, any) // v in [-1, +1]
```

| `v` | Meaning |
|---|---|
| `+1` | fully applies (the old `true`) |
| `0` | **half applies** |
| `-1` | does not apply (the old `false`) |

**"Does not apply" is −1, not 0. Zero means "half applies".** A rule written with bool habits that returns `0, nil` for "no" does not switch off: it stays Active with applicability 0.5, its attackers are evaluated, and it still weighs into the graph. The verdict silently comes out wrong, and **the engine cannot detect this — 0 is a legal value, so you must watch for it yourself.** Return `-1` when the rule does not apply.

- `v` must be in `[-1, +1]`. NaN or anything outside the range is an error: `Evaluate`/`Run` stop and return `rule "<id>": rule verdict <v> out of range [-1, 1]`, the same path as a panicking rule.
- The old `func(Context, Specs) (bool, any)` signature still works unchanged: `true` → `+1`, `false` → `-1`, and bool graphs produce exactly the same verdicts as before (except where an `Except` attacks — see below).
- A node is Active when `v > -1`. Only `v == -1` skips evaluating its attackers (lazy evaluation).
- `TraceEntry.RuleVerdict` records the rule's own `v`; `TraceEntry.Activated` is kept as `v > -1`.

Counter and Except are now computed differently:

```
a      = (v + 1) / 2                               own applicability
S      = Σ_counter  F · (v_j + 1) / 2              rebuttals: denominator
a_eff  = a · Π_except (1 − F · (v_j + 1) / 2)      exceptions: multiplicative gate
raw    = q · a_eff / (1 + S)
verdict = 2 · raw − 1
```

- A **Counter** (rebuttal) argues against the conclusion and stays in the denominator, as before.
- An **Except** (exception) says the rule does not apply here: it scales down the target's applicability instead of adding to the denominator. One fully applying exception gates its target to `-1`; three exceptions with `v = 0.5` each leave `(1 − 0.75)³ ≈ 0.016` of the applicability. (Before, three exceptions only pulled a target down to `-0.5`.)
- `Strict` rules ignore both. `Supersedes` excludes only while the superseder's `a_eff > 0`, so an exception that fully gates the superseder lifts its exclusion.
- `EvalResult.Applicability` reports `a_eff` for each warrant.

`Attacks` takes an optional force `F` in `[0, 1]`, default `1`:

```go
blocked.Attacks(auth)       // F = 1 (unchanged behaviour)
hint.Attacks(auth, 0.3)     // a weak rebuttal
partial.Attacks(rule, 0.5)  // an exception that removes at most half of the applicability
```

`F` scales both the rebuttal term and the exception gate. More than one force value, NaN, or a value outside `[0, 1]` panics at declaration, like `Qualifier`.

### Level

Orthogonal to the continuous verdict, each rule carries a crisp reporting `Level` — `Unset` / `Fail` / `Review` — for downstream aggregation (e.g. any `Fail` → FAIL, else any `Review` → REVIEW, else PASS). By default a `Counter` reports `Fail` and an `Except` reports `Review`; `rule.Level(l)` overrides that (even back to `Unset`). It surfaces as `TraceEntry.Level`.

```go
overdrawn := g.Counter(isOverdrawn).Level(toulmin.Fail)
```

### Evaluation Options

```go
ctx := toulmin.NewContext()
ctx.Set("req", req)
results, _ := g.Evaluate(ctx)                                                         // default (matrix)
results, _ = g.Evaluate(ctx, toulmin.EvalOption{Trace: true})                          // with trace
results, _ = g.Evaluate(ctx, toulmin.EvalOption{Duration: true})                       // with duration (trace auto-enabled)
```

`EvalOption` controls evaluation behavior: `Method` (Matrix/Recursive (planned)), `Trace` (collect TraceEntry), `Duration` (measure per-rule execution time).

### Tensor evaluation (Python, optional)

`evaluate_tensor` computes the same verdicts for a whole graph at once with PyTorch (`pip install rulecat[torch]`; `import rulecat` does not need torch). Nodes are in topological order; `f_counter[..., i, j]` and `f_except[..., i, j]` hold the force of attacker `j < i` on target `i` (anything on or above the diagonal is an error). Leading batch dimensions broadcast, and the result is differentiable.

```python
from rulecat import evaluate_tensor
verdict, applicability = evaluate_tensor(v, q, f_counter, f_except)  # v [..., N], q [N], f_* [..., N, N]
```

Each attacker contributes its final verdict, as in `Graph.evaluate` (exact, no approximation). `by_level=True` evaluates independent nodes together with the same values. Strict, `supersedes`, trace and `run` are not covered.

### Spec

Spec values must implement the `Spec` interface:

```go
type Spec interface {
    SpecName() string
    Validate() error
}
```

Same function + different spec = different rule. Reuse without closure factories:

```go
g := toulmin.NewGraph("access")
admin  := g.Rule(isInRole).With(&RoleSpec{Role: "admin"})
editor := g.Rule(isInRole).With(&RoleSpec{Role: "editor"}).Qualifier(0.8)
```

`nil` specs means the rule needs no judgment criteria. Func fields in Spec structs are forbidden — `Validate()` rejects them.

## Trace

`EvalOption{Trace: true}` tracks each rule's judgment basis:

```go
ctx := toulmin.NewContext()
results, _ := g.Evaluate(ctx, toulmin.EvalOption{Trace: true})
for _, t := range results[0].Trace {
    fmt.Printf("%s role=%s activated=%v level=%v excluded=%v evidence=%v\n",
        t.Name, t.Role, t.Activated, t.Level, t.Excluded, t.Evidence)
}
```

`Excluded` marks a node crisply superseded out of the tally; `Level` is its crisp reporting level (above). `Evidence` is the rule function's second return value — return a `Fact{Where, Expected, Actual}` for a located, quantified violation and recover it downstream via `t.Evidence.(toulmin.Fact)`.

Moderation logs, audit trails, debugging — built into the engine, no extra logging.

## Run

`Evaluate` judges and returns — pure and idempotent. `Run` judges first, **then acts**: it
does a full pass, then fires one handler per **Active** node. A node is Active when its rule
applied **and** prevailed (`activated && verdict > 0`) — that is the only event. To inspect
any other node's outcome, read the returned `trace`: `verdict > 0` prevailed, `verdict <= 0`
defeated, `activated == false` did not apply.

```go
g.Rule(isAuthenticated).
    RunOn(func(self toulmin.TraceEntry, t toulmin.Trace) error {
        return audit(self)                  // self = this handler's own node (ran and prevailed)
    })

results, trace, err := g.Run(ctx)  // []EvalResult, Trace, error
```

Handlers fire in registration order; the first handler error stops `Run`. The handler gets its
own node's entry as `self` plus a read-only `Trace` `t` — the same value `Run` returns — with
exactly three methods: `t.All()` (every node's `TraceEntry`, registration order), `t.Get(name)`
(one node by short name), and `t.Ctx()` (this Run's context). `self` is the first argument,
handed in by the engine, so a handler never has to look up its own row by name (which was
fragile when an entry's name carried a dynamic suffix). Each `TraceEntry` exposes **Claim** (`Name`), **Ground** (`Ground` = the `ctx`
as-is), **Backing** (`Specs`), and **Verdict** — enough to audit, explain, or apply gradient
thresholds without any separate view. There is no direct attacker lookup; reason from
`t.All()[i].Verdict`. `ctx` is mutable (side effects propagate); the trace is the judgment
record. If you serialise the trace as JSON, keep `ctx` to serialisable values (`Ground = ctx`).

### Execution composition

`rule.Run(g)` declares that when a node is **Active**, its sub-graph `g` is Run with the same
ctx — a graph of graphs. Judgment composes *upward* through `Attacks` (verdict flows up);
execution composes *downward* through `Run` (the sub-graph's verdict stays isolated, only
errors propagate). Execution composition must be a DAG — cycles are rejected up front, depth
is capped at 64.

```go
order := g.Rule(orderPlaced)
order.RunOn(logOrder).Run(notifyGraph)   // Active order → Run the notify graph
```

The `RunOn` handler + `Run(g)` execution composition is available across the Go, TypeScript, Python, and C ports.

## Framework Packages

Domain-specific frameworks built on the core. Pre-built rule functions and wrappers.

| Package | Domain | Key API |
|---|---|---|
| `pkg/toulmin` | Core engine | `Graph`, `EvalOption` |
| `pkg/policy` | Access control (auth, IP, rate limit) | `Guard` (net/http middleware) |
| `pkg/state` | State transitions (FSM) | `Machine.Can`, `Mermaid()` |
| `pkg/approve` | Multi-step approval workflow | `Flow.Evaluate` |
| `pkg/price` | Price judgment (coupons, membership) | `Pricer.Evaluate` |
| `pkg/feature` | Feature flags (rollout, toggle) | `Flags.IsEnabled` |
| `pkg/moderate` | Content moderation (hate speech, spam) | `Moderator.Review` |
| `pkg/tangl` | TANGEUL markdown policy language: en/ko codecs, validator, evaluator, Go codegen, effect analysis, saga runtime | `parser.Parse`, `eval.CompileDocument`, `gen.GenerateWithOptions` |

You can use the core without any framework. Writing your own rule functions — like the killer example above — is the most flexible approach.

## TANGEUL

TANGEUL is a markdown policy language that compiles directly onto the core: no separate runtime, no hand-written glue.

- **Markdown is the executable.** A `tangl:Cases` block — nodes, `don't` attack edges, `do`/`undo`/`run` execution edges — compiles straight to a `toulmin.Graph`. Nothing is hand-transcribed.
- **Rules declare predicates; Cases bind graph roles.** `tangl:Rules` owns expression or host-function implementations plus `with` and `grounded on`; `tangl:Cases` cites the same name and adds only general/counter/except role, qualifier, and reporting level.
- **List criteria stay in the document.** `` `domains` means ["a.com", "b.com"] `` creates a built-in exact-membership Spec. File-backed lists use `` `domains` reads `JSON list` from "./domains.json" ``; a consumer loader snapshots the file once relative to the document before eval or generation.
- **Judgment and execution are separated.** A `Provides`/`Internal` entry either `check`s a case (compiles to `Graph.Evaluate` — pure) or `run`s one (compiles to `Graph.Run` — judgment then `do`/`undo` side effects via `RunOn`).
- **Saga compensation, built in.** Each `do` arms its paired `undo` on a compensation stack the moment it succeeds; a later failure in the same pass replays the stack LIFO, and unrecoverable failures escalate to a `*tangl.ReviewError` carrying both the cause and the compensation error.
- **Effect summary, for audit.** `tangl effects` statically lists every `do`/`undo` an endpoint can trigger — without running it.
- **Attack force, in the surface too.** `` don't `X` when `Y` `` is an attack of force 1; `` `Y` attacks `X` with force 0.5 `` (KO `` `Y` 면 `X` 를 0.5의 세기로 공격한다 ``) compiles to `Y.Attacks(X, 0.5)`. The force is a weight in `[0, 1]` (at most four decimals) carried in `.geul` as the ATTACKS `F_FORCE` slot.
- **Crisp overrides and levels, in the surface too.** `` `X` supersedes `Y` `` excludes `Y` from the tally while `X` applies (`a_eff > 0`). `` supersede in order: `A` > `B` > `C` `` expands to every earlier→later priority edge. A trailing `, level fail` / `, level review` tags a case's crisp reporting level. All forms round-trip in either locale.
- **One binary source of truth (TANGEUL).** `tangl encode` absorbs an authored `.md` surface into a compact, locale-independent `.geul` file — exactly one GEUL DOC (GEUL t002, TOULMIN codec) holding the AST and the verbatim prose spans; every other command runs on that stream. `tangl decode` renders it back to a text surface — byte-identically in mode 1, or regenerated into another locale in mode 2.
- **English or Korean surface, same AST.** `tangl encode` auto-detects en/ko from the document's section headers; `tangl decode --locale ko` renders any `.geul` as a Korean audit surface for non-developer reviewers (see `TANGEUL.ko.md`).

```bash
go install github.com/park-jun-woo/toulmin/go/cmd/tangl@latest

tangl encode policy.md -o policy.geul   # absorb the .md surface into a .geul stream (locale auto-detected)
tangl check policy.geul                 # validate + lint
tangl effects policy.geul pay           # static do/undo summary reachable from endpoint "pay"
tangl gen policy.geul -o pay_gen.go     # compile the document to Go source
tangl decode policy.geul                # render the stream back to text (mode-1, byte-identical)
tangl decode policy.geul --locale ko    # render the same stream as a Korean audit surface (mode-2)
```

```
$ tangl encode pkg/tangl/parser/testdata/transfer.md -o transfer.geul

$ tangl check transfer.geul
ok

$ tangl effects transfer.geul transfer
do   bank.withdraw        once (can withdraw / balance sufficient)
undo bank.refund               (can withdraw / balance sufficient)
do   bank.deposit         once (can deposit / recipient valid)
do   log.TransferComplete      (can deposit / recipient valid)
```

## Why toulmin

### vs if-else

- Adding a rule: `new.Attacks(existing)` one line vs refactoring entire nesting
- Exception handling: edge declaration vs conditions inside conditions
- Audit trail: `Evaluate(EvalOption{Trace: true})` built-in vs separate logging
- Testing: unit test each rule function vs combinatorial explosion

### vs OPA/Casbin/Cedar

| | toulmin | OPA | Casbin | Cedar |
|---|---|---|---|---|
| Rule language | **TS/Python/Go/C functions** | Rego (DSL) | PERM model (config) | Cedar (DSL) |
| Exception handling | **defeats graph** | rule priority | policy priority | forbid/permit |
| Exception of exception | **Except** | none | none | none |
| Judgment | **continuous [-1,1]** | allow/deny | allow/deny | allow/deny |
| Audit trail | **Trace built-in** | Decision log | none | none |
| Dependencies | **Zero** | Go + Rego runtime | Go | Rust + FFI |
| Learning curve | Know your language | Learn Rego | Learn PERM model | Learn Cedar syntax |

### Academic Foundation

| Component | Source |
|---|---|
| 6-element argumentation | Toulmin (1958) |
| strict/defeasible/defeater | Nute (1994) |
| h-Categoriser | Amgoud & Ben-Naim (2013, 2017) |

## Testing

`RunCases` runs table-driven policy tests with zero boilerplate:

```go
func TestAccessPolicy(t *testing.T) {
    g := buildAccessGraph()
    toulmin.RunCases(t, g, []toulmin.TestCase{
        {Name: "admin allowed",    Context: &Ctx{Role: "admin"},  Expect: toulmin.VerdictAbove(0)},
        {Name: "blocked IP",       Context: &Ctx{IP: "blocked"},  Expect: toulmin.VerdictAtMost(0)},
        {Name: "unauthenticated",  Context: &Ctx{User: nil},      Expect: toulmin.NoResult},
        {Name: "partial override", Context: &Ctx{Role: "editor"}, Expect: toulmin.VerdictBetween(0, 0.5)},
    })
}
```

| Expectation | Condition |
|---|---|
| `VerdictAbove(v)` | verdict > v |
| `VerdictAtMost(v)` | verdict <= v |
| `VerdictBetween(lo, hi)` | lo < verdict <= hi |
| `NoResult` | no active warrants |

## CLI

```bash
toulmin evaluate    # run example
```

## Used By

- **[filefunc](https://github.com/park-jun-woo/filefunc)** — LLM-native Go code structure tool. The `validate` command uses toulmin defeats graph to handle rule exceptions (F5, F6, etc.).

## License

MIT
