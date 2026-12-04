// Package texmath turns TeX into MathML on the server: Temml (temml.min.js, MIT, embedded) run by goja, a JavaScript engine in pure
// Go. A formula is the repository's text, so each one is bounded by size and time; Temml's links, pictures and HTML commands are off
// (trust false), and what it returns is cleaned by the portal's sanitiser like the rest of a document.
package texmath

import (
	_ "embed"
	"errors"
	"fmt"
	"regexp"
	"strings"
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

// colour is the one inline style kept, as MathML's own attribute: Temml writes \color and \textcolor as style="color:#rrggbb;".
var colour = regexp.MustCompile(`style="color:(#[0-9A-Fa-f]{3,8});"`)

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

// MathML renders tex as one <math> element, display (a block) or inline. An error is Temml's message, ErrTooLong or ErrTimeout.
func (r *Renderer) MathML(tex string, display bool) (out string, err error) {
	if len(tex) > MaxFormula {
		return "", ErrTooLong
	}
	e := <-r.pool
	defer func() {
		if p := recover(); p != nil {
			e, err = nil, fmt.Errorf("texmath: %v", p) // a runtime that panicked is not reused
		}
		r.pool <- e
	}()
	if e == nil {
		if e, err = newEngine(); err != nil {
			return "", err
		}
	}
	opts := e.inline
	if display {
		opts = e.block
	}
	timer := time.AfterFunc(perFormula, func() { e.vm.Interrupt(ErrTimeout) })
	v, err := e.render(goja.Undefined(), e.vm.ToValue(tex), opts)
	if !timer.Stop() {
		e.vm.ClearInterrupt()
	}
	if err != nil {
		var ie *goja.InterruptedError
		if errors.As(err, &ie) {
			e.vm.ClearInterrupt()
			return "", ErrTimeout
		}
		return "", parseError(err)
	}
	return colour.ReplaceAllString(v.String(), `mathcolor="$1"`), nil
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
