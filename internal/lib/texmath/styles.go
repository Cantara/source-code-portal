package texmath

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"golang.org/x/net/html"
)

// The pages forbid style attributes (their CSP), so the inline styles Temml writes become classes or MathML attributes here, and
// web/src/styles/math.css holds the classes (TestStylesheet). A declaration not listed is dropped: the formula still reads, only less
// finely laid out.

// maxStep is the largest padding class, in tenths of an em.
const maxStep = 30

// fixed maps a declaration, as Temml writes it with its value, to a class.
var fixed = map[string]string{ //nolint:gochecknoglobals // lookup table
	"border:1px solid":            "tml-box",
	"padding:3pt":                 "tml-pad-box",
	"padding:0.3em":               "tml-pad-color",
	"border-top:0.15em double":    "tml-bt-double",
	"border-top:0.06em solid":     "tml-bt-solid",
	"border-top:0.06em dashed":    "tml-bt-dashed",
	"border-bottom:0.15em double": "tml-bb-double",
	"border-bottom:0.06em solid":  "tml-bb-solid",
	"border-bottom:0.06em dashed": "tml-bb-dashed",
	"border-left:0.15em double":   "tml-bl-double",
	"border-left:0.06em solid":    "tml-bl-solid",
	"border-left:0.06em dashed":   "tml-bl-dashed",
	"border-right:0.15em double":  "tml-br-double",
	"border-right:0.06em solid":   "tml-br-solid",
	"border-right:0.06em dashed":  "tml-br-dashed",
	"text-align:left":             "tml-left",
	"text-align:right":            "tml-right",
	"text-align:center":           "tml-center",
	"font-weight:bold":            "tml-bold",
	"math-depth:0":                "tml-depth-0",
	"math-depth:2":                "tml-depth-2",
	"white-space:pre-line":        "tml-pre-line",
	"transform:scaleX(-1)":        "tml-flip",
	"width:100%":                  "tml-w-100",
	"width:90%":                   "tml-w-90",
	"width:7.5%":                  "tml-w-7",
}

// paddings are the sides a padding class is made for, from tml-pl-0 to tml-pl-30 (tenths of an em).
var paddings = map[string]string{"padding-left": "pl", "padding-right": "pr", "padding-top": "pt", "padding-bottom": "pb"} //nolint:gochecknoglobals // lookup table

// Classes is every class styles can write besides Temml's own, for the stylesheet's test.
func Classes() []string {
	var out []string
	for _, c := range fixed {
		out = append(out, c)
	}
	for _, side := range paddings {
		for n := range maxStep + 1 {
			out = append(out, fmt.Sprintf("tml-%s-%d", side, n))
		}
	}
	return out
}

// styles rewrites Temml's markup: every style attribute becomes classes, or mathcolor and mathbackground for colours. Temml's markup
// is well formed, so the tokenizer reads it to its end.
func styles(markup string) string {
	if !strings.Contains(markup, "style=") {
		return markup
	}
	var b strings.Builder
	z := html.NewTokenizer(strings.NewReader(markup))
	for {
		switch z.Next() {
		case html.ErrorToken:
			return b.String()
		case html.StartTagToken, html.SelfClosingTagToken:
			t := z.Token()
			b.WriteString(restyled(t).String())
		default:
			b.Write(z.Raw())
		}
	}
}

func restyled(t html.Token) html.Token {
	var classes []string
	attrs := t.Attr[:0:0]
	style := ""
	for _, a := range t.Attr {
		switch a.Key {
		case "style":
			style = a.Val
		case "class":
			classes = append(classes, strings.Fields(a.Val)...)
		default:
			attrs = append(attrs, a)
		}
	}
	for d := range strings.SplitSeq(style, ";") {
		k, v, ok := strings.Cut(d, ":")
		k, v = strings.TrimSpace(k), strings.TrimSpace(v)
		if !ok {
			continue
		}
		switch {
		case fixed[k+":"+v] != "":
			classes = append(classes, fixed[k+":"+v])
		case paddings[k] != "":
			if n, ok := tenths(v); ok {
				classes = append(classes, fmt.Sprintf("tml-%s-%d", paddings[k], n))
			}
		case k == "color" && hexColour(v):
			attrs = append(attrs, html.Attribute{Key: "mathcolor", Val: v})
		case k == "background-color" && hexColour(v):
			attrs = append(attrs, html.Attribute{Key: "mathbackground", Val: v})
		case k == "border" && strings.HasPrefix(v, "0.0667em solid"):
			classes = append(classes, "tml-box")
		}
	}
	if len(classes) > 0 {
		attrs = append(attrs, html.Attribute{Key: "class", Val: strings.Join(classes, " ")})
	}
	t.Attr = attrs
	return t
}

// units are the lengths Temml writes, in em.
var units = []struct { //nolint:gochecknoglobals // lookup table
	name string
	em   float64
}{{"em", 1}, {"ex", 0.5}, {"pt", 1.0 / 12}, {"px", 1.0 / 16}, {"mu", 1.0 / 18}}

// tenths reads a CSS length as tenths of an em (an em is 12pt, 16px, 18mu; an ex half an em), within 0 to maxStep.
func tenths(v string) (int, bool) {
	for _, u := range units {
		if n, ok := strings.CutSuffix(v, u.name); ok {
			x, err := strconv.ParseFloat(n, 64)
			if err != nil || math.IsNaN(x) {
				return 0, false
			}
			return min(max(int(math.Round(x*u.em*10)), 0), maxStep), true
		}
	}
	if v == "0" {
		return 0, true
	}
	return 0, false
}

// hexColour reports whether v is a colour as Temml writes it: it turns every colour name it knows into #rrggbb, and refuses others.
func hexColour(v string) bool {
	if len(v) < 4 || len(v) > 9 || v[0] != '#' {
		return false
	}
	_, err := strconv.ParseUint(v[1:], 16, 32)
	return err == nil
}
