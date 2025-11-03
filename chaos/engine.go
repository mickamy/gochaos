package chaos

import (
	"context"
	"errors"
	"math/rand"
	"sync"
	"time"
)

// Engine injects faults (sleep, error, panic, etc.) based on rules.
// It is disabled by default and becomes reproducible when a fixed seed is used.
// Safe for concurrent use.
type Engine struct {
	mu      sync.RWMutex
	rules   []rule
	r       *rand.Rand
	enabled bool
}

// Option configures Engine construction.
type Option func(*Engine)

// WithSeed sets a deterministic RNG seed for reproducible fault injection.
func WithSeed(seed int64) Option { return func(e *Engine) { e.r = rand.New(rand.NewSource(seed)) } }

// WithEnabled toggles whether the engine should inject faults.
func WithEnabled(b bool) Option { return func(e *Engine) { e.enabled = b } }

// New creates an Engine. By default it is disabled and uses a fixed seed (1).
func New(opts ...Option) *Engine {
	e := &Engine{
		r:       rand.New(rand.NewSource(1)), // default reproducible seed
		enabled: false,
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// Action performs a side effect (sleep, return error, panic, custom).
// Returning nil means "no failure"; non-nil error will be bubbled up by Maybe.
type Action interface {
	Do(ctx context.Context) error
}

// rule ties a tag to a probability and an action.
type rule struct {
	tag string
	p   float64 // 0.0..1.0
	act Action
}

// RuleBuilder helps construct a rule fluently.
type RuleBuilder struct{ r rule }

// Rule starts a new builder with default probability 1.0.
func Rule() *RuleBuilder { return &RuleBuilder{r: rule{p: 1.0}} }

// Tag sets the rule's tag (namespace for injection points).
func (b *RuleBuilder) Tag(tag string) *RuleBuilder { b.r.tag = tag; return b }

// Probability sets the trigger probability (0..1). Values outside range are clamped.
func (b *RuleBuilder) Probability(p float64) *RuleBuilder {
	if p < 0 {
		p = 0
	}
	if p > 1 {
		p = 1
	}
	b.r.p = p
	return b
}

// Action binds the behavior executed when the rule fires.
func (b *RuleBuilder) Action(a Action) *RuleBuilder { b.r.act = a; return b }

// Add registers the built rule in the engine.
func (e *Engine) Add(b *RuleBuilder) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.rules = append(e.rules, b.r)
}

// Maybe evaluates all rules matching tag and possibly injects a fault.
// If disabled, it is a fast no-op. If a rule fires and returns an error, it is returned.
// If a rule fires a panic action, the panic will propagate.
func (e *Engine) Maybe(ctx context.Context, tag string) error {
	if !e.enabled {
		return nil
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	for _, r := range e.rules {
		if r.tag != tag {
			continue
		}
		if e.r.Float64() < r.p {
			if err := r.act.Do(ctx); err != nil {
				return err
			}
		}
	}
	return nil
}

// Sleep delays for the given duration (cancellable by ctx).
func Sleep(d time.Duration) Action { return sleepAction(d) }

type sleepAction time.Duration

func (a sleepAction) Do(ctx context.Context) error {
	t := time.NewTimer(time.Duration(a))
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Err returns the provided error when triggered.
func Err(err error) Action { return errAction{err: err} }

type errAction struct{ err error }

func (a errAction) Do(context.Context) error { return a.err }

// Panic panics with the provided message when triggered.
func Panic(msg string) Action { return panicAction{msg: msg} }

type panicAction struct{ msg string }

func (a panicAction) Do(context.Context) error { panic(a.msg) }

var (
	ErrTimeout = errors.New("gochaos: timeout")
)
