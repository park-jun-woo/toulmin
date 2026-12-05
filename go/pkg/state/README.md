# pkg/state

**Stop scattering state guards in if-else. Declare transitions and exceptions.**

State transition framework built on toulmin defeats graph. Each transition is a graph, exceptions are defeat edges, Mermaid diagrams are auto-generated.

## Install

```go
import "github.com/park-jun-woo/toulmin/go/pkg/state"
```

## Quick Start

```go
// in binds a rule input to a ctx key filled by Machine (see "Context keys").
in := func(name, key string) toulmin.InSpec {
    return toulmin.InSpec{Name: name, Path: []string{key}}
}

g := toulmin.NewGraph("proposal:accept")
current := g.Rule(state.IsCurrentState).
    With(in("from", "from")).With(in("current-state", "currentState"))
owner := g.Rule(state.IsOwner).
    With(in("user-id", "userID")).With(in("resource-owner-id", "resourceOwnerID"))
expired := g.Counter(state.IsExpired).With(&state.ExpirySpec{ExpiresAt: deadline})
override := g.Except(isAdminOverride)
expired.Attacks(current)
override.Attacks(expired)

m := state.NewMachine()
m.Add("pending", "accept", "accepted", g)

verdict, _ := m.Can(req, ctx)
// verdict > 0: transition allowed
// verdict <= 0: transition denied
```

## Rules

`func(ctx toulmin.Context, specs toulmin.Specs) (float64, any)` — +1 holds, -1 does not; evidence is nil or the input error. Rules read no fixed ctx keys: every runtime fact is a named input (`toulmin.InSpec`, a ctx path or a literal). A criterion input can also come as its typed Spec (TANGL criterion clause or Go `.With`), found by type among specs; the typed Spec wins.

| Rule | Inputs (`in:`) | Typed Spec | +1 when |
|---|---|---|---|
| `IsCurrentState` | `from: string`, `current-state: string` | — | current-state == from |
| `IsOwner` | `user-id: string`, `resource-owner-id: string` | `*OwnerSpec` (accepted, no criterion) | user-id == resource-owner-id |
| `IsExpired` | `expires-at: time.Time` | `*ExpirySpec` for `expires-at` | now is after expires-at |

All inputs are required (without the typed Spec); a missing or mistyped input gives -1 with the error as evidence. `Funcs` (`toulmin.Registry`) lists every rule above by Go function name with this Usage for TANGL documents.

### Context keys

`Can` and `CanTrace` fill the ctx under these keys; bind rule inputs to them with `toulmin.InSpec{Name: ..., Path: []string{key}}` (a second step reads a map key or struct field, e.g. `[]string{"resource", "ExpiresAt"}`).

| Key | Source |
|---|---|
| `from`, `to`, `event` | `TransitionRequest.From`, `.To`, `.Event` |
| `currentState` | `TransitionContext.CurrentState` |
| `user` | `TransitionContext.User` |
| `resource` | `TransitionContext.Resource` |
| `metadata` | `TransitionContext.Metadata` |
| `userID` | `TransitionContext.UserID` |
| `resourceOwnerID` | `TransitionContext.ResourceOwnerID` |

### Spec Types

```go
type OwnerSpec struct{}

type ExpirySpec struct {
    ExpiresAt time.Time
}
```

## Machine

```go
m := state.NewMachine()
m.Add("pending", "accept", "accepted", acceptGraph)
m.Add("pending", "reject", "rejected", rejectGraph)

verdict, err := m.Can(req, ctx)        // verdict only
result, err := m.CanTrace(req, ctx)    // verdict + trace
```

## Mermaid Diagram

```go
fmt.Println(m.Mermaid())
// stateDiagram-v2
//     pending --> accepted : accept
//     pending --> rejected : reject
```

Generated from the same source as runtime guards — always in sync.
