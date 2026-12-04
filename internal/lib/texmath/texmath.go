// Package texmath turns TeX into MathML on the server: Temml (temml.min.js, MIT, embedded) run by goja, a JavaScript engine in pure
// Go. A formula is the repository's text, so each one is bounded by size and time; Temml's links, pictures and HTML commands are off
// (trust false), and what it returns is cleaned by the portal's sanitiser like the rest of a document.
package texmath

import (
	_ "embed"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/dop251/goja"
)

//go:embed temml.min.js
var temml string

// Version is the embedded Temml's; a change to it changes the documents' pipeline version.
const Version = "temml-0.14.0"

const (
	// MaxFormula is the longest formula rendered; a longer one stays its source.
	MaxFormula = 4 << 10
	// maxExpand bounds Temml's macro expansions, so \def\a{\a\a}\a ends.
	maxExpand = 1000
	// perFormula is the time one formula may take before goja is interrupted.
	perFormula = 250 * time.Millisecond
)

var (
	// ErrTooLong is returned for a formula over MaxFormula bytes.
	ErrTooLong = errors.New("texmath: formula too long")
	// ErrTimeout is returned when a formula took longer than its time.
	ErrTimeout = errors.New("texmath: formula took too long")
)

// Renderer renders formulas. It holds a small pool of goja runtimes, each made when first needed; it is safe for concurrent use.
type Renderer struct{ pool chan *engine }

type engine struct {
	vm     *goja.Runtime
	render goja.Callable
	inline *goja.Object
	block  *goja.Object
}

// New returns a renderer with up to n runtimes (at least 1).
func New(n int) *Renderer {
	n = max(n, 1)
	r := &Renderer{pool: make(chan *engine, n)}
	for range n {
		r.pool <- nil
	}
	return r
}

func newEngine() (*engine, error) {
	vm := goja.New()
	if _, err := vm.RunString(temml); err != nil {
		return nil, fmt.Errorf("texmath: load temml: %w", err)
	}
	obj := vm.Get("temml")
	if obj == nil {
		return nil, errors.New("texmath: temml missing")
	}
	render, ok := goja.AssertFunction(obj.ToObject(vm).Get("renderToString"))
	if !ok {
		return nil, errors.New("texmath: renderToString missing")
	}
	opts := func(display bool) *goja.Object {
		o := vm.NewObject()
		_ = o.Set("displayMode", display)
		_ = o.Set("throwOnError", true)
		_ = o.Set("trust", false)
		_ = o.Set("maxSize", 20)
		_ = o.Set("maxExpand", maxExpand)
		_ = o.Set("xml", false)
		return o
	}
	return &engine{vm: vm, render: render, inline: opts(false), block: opts(true)}, nil
}

// MathML renders tex as one <math> element, display (a block) or inline, on a runtime of the pool. An error is Temml's message,
// ErrTooLong or ErrTimeout.
func (r *Renderer) MathML(tex string, display bool) (string, error) {
	s := r.Session()
	defer s.Close()
	return s.MathML(tex, display)
}

// Session holds one runtime of the pool for a run of formulas (a document's), so they wait for a runtime once; Close gives it back.
// A session is not safe for concurrent use.
type Session struct {
	r *Renderer
	e *engine
}

// Session takes a runtime from the pool, waiting for one.
func (r *Renderer) Session() *Session { return &Session{r: r, e: <-r.pool} }

// Close gives the runtime back to the pool; a second Close does nothing.
func (s *Session) Close() {
	if s.r != nil {
		s.r.pool <- s.e
		s.r = nil
	}
}

// MathML renders tex as one <math> element, display (a block) or inline. An error is Temml's message, ErrTooLong or ErrTimeout.
func (s *Session) MathML(tex string, display bool) (out string, err error) {
	if len(tex) > MaxFormula {
		return "", ErrTooLong
	}
	defer func() {
		if p := recover(); p != nil {
			s.e, err = nil, fmt.Errorf("texmath: %v", p) // a runtime that panicked is not reused
		}
	}()
	if s.e == nil {
		if s.e, err = newEngine(); err != nil {
			return "", err
		}
	}
	e := s.e
	opts := e.inline
	if display {
		opts = e.block
	}
	// The timer and this call agree under a lock, so an interrupt that comes as the formula ends never stays set for the next one.
	var mu sync.Mutex
	finished, fired := false, false
	timer := time.AfterFunc(perFormula, func() {
		mu.Lock()
		defer mu.Unlock()
		if !finished {
			fired = true
			e.vm.Interrupt(ErrTimeout)
		}
	})
	v, err := e.render(goja.Undefined(), e.vm.ToValue(tex), opts)
	mu.Lock()
	finished = true
	mu.Unlock()
	timer.Stop()
	if fired {
		e.vm.ClearInterrupt()
	}
	if err != nil {
		var ie *goja.InterruptedError
		if errors.As(err, &ie) {
			return "", ErrTimeout
		}
		return "", parseError(err)
	}
	return styles(v.String()), nil
}

// parseError keeps Temml's message, one line without its position marks.
func parseError(err error) error {
	msg := err.Error()
	if i := strings.Index(msg, " at position"); i > 0 {
		msg = msg[:i]
	}
	msg = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(msg), "ParseError:"))
	if len(msg) > 200 {
		msg = msg[:200]
	}
	return errors.New(msg)
}
