// Package commits keeps the latest default-branch commits of every catalogued repository and serves the merged commit feeds.
package commits

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/cantara/source-code-portal/internal/lib/actor"
	"github.com/cantara/source-code-portal/internal/lib/untrusted"
	"github.com/cantara/source-code-portal/internal/platform/github"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/store"
	"github.com/cantara/source-code-portal/internal/platform/sync"
)

// Kind is the job kind of the per-repository refresh.
const Kind = "commits"

const (
	maxMain       = 500              // default-branch commits kept
	maxBranch     = 100              // commits read per other branch
	maxBranches   = 10               // other branches kept, the newest heads
	fullEvery     = 24 * time.Hour   // a full read drops what a force push rewrote
	cutAgain      = 10 * time.Minute // a read cut by a failure runs again, in full, after this
	ttl           = 2 * time.Hour    // safety net: pushes notify the job
	maxSubject    = 200              // runes
	maxAuthor     = 100              // runes
	maxBody       = 4096             // runes
	maxLabel      = 100              // runes of a branch or tag name
	futureClamp   = 24 * time.Hour
	maxParents    = 8                   // an octopus merge beyond this keeps its first eight
	statsWindow   = 90 * 24 * time.Hour // commits older than this are never asked their stats (design/diffstat.md)
	maxStats      = 3 * statsBatch      // stats asked per run; the rest at the next
	payloadSchema = 3
)

var (
	shaPattern   = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)
	loginPattern = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,38})(?:\[bot\])?$`) // a GitHub App's login ends in [bot]
)

// Commits is the commits feature.
type Commits struct {
	sources map[string]Fetcher
}

// New returns the feature for one Fetcher per source id.
func New(sources map[string]Fetcher) *Commits { return &Commits{sources: sources} }

// payload is the stored history of a repository.
type payload struct {
	Schema int       `json:"schema"`
	Main   []Commit  `json:"main"`   // the default branch, newest first
	Side   []Commit  `json:"side"`   // commits only on other branches, newest first
	Labels []Label   `json:"labels"` // branches and tags at commits of the history
	Full   time.Time `json:"full"`   // the last read that reused nothing
	// Heads are the listed branches' head commits read once, by SHA, with their date: a commit's date never changes, so the newest
	// branches are chosen without reading a head again.
	Heads map[string]time.Time `json:"heads,omitempty"`
}

// Spec is the per-repository refresh job. A tag pushed or deleted refreshes it too: the history carries the tags as labels.
func (c *Commits) Spec() sync.Spec {
	return sync.Spec{Kind: Kind, Prio: sync.PrioScheduled, TTL: ttl, On: []sync.Event{sync.EventPush, sync.EventBranch, sync.EventTag}, Run: c.run, Publish: publish}
}

func (c *Commits) run(ctx context.Context, j sync.Job) (sync.Result, error) {
	f := c.sources[j.Source]
	if f == nil {
		return sync.Result{}, errors.New("commits: unknown source " + j.Source)
	}
	owner, name, _ := strings.Cut(string(j.Repo), "/")
	now := time.Now()
	prev := decode(j.Prev.Payload)
	full := prev == nil || now.Sub(prev.Full) > fullEvery
	if prev == nil {
		prev = &payload{}
	}
	out := payload{Schema: payloadSchema, Full: prev.Full, Labels: []Label{}}
	if full {
		out.Full = now.UTC().Truncate(time.Second)
	}
	known := map[string]bool{}
	if !full {
		for _, c := range prev.Main {
			known[c.SHA] = true
		}
	}
	read, err := line(ctx, f, owner, name, "", known, maxMain)
	state, cut := snapshot.StateOK, false
	var e *github.Error
	switch {
	case errors.As(err, &e) && e.Code == "empty":
		state, read = snapshot.StateNoContent, nil
	case github.IsNotFound(err):
		state, read = snapshot.StateNotFound, nil
	case err != nil && (len(read) == 0 || !keeps(err)):
		return sync.Result{}, err
	case err != nil:
		cut = true // the pages read before the failure are kept with the history held
	}
	old := slices.Concat(prev.Main, prev.Side)
	main := normalise(read, old, now)
	if !full || cut {
		main = union(main, prev.Main)
	}
	out.Main = main[:min(len(main), maxMain)]
	if state == snapshot.StateOK {
		var sideCut bool
		if out.Side, out.Labels, out.Heads, sideCut, err = sides(ctx, f, owner, name, out.Main, prev, full, now); err != nil {
			return sync.Result{}, err
		}
		cut = cut || sideCut
	}
	res := sync.Result{State: state}
	if state == snapshot.StateOK && !askStats(ctx, f, owner, name, &out, now) {
		res.Again = cutAgain // stats are an extra: what is left or failed is asked again soon, the history kept
	}
	if cut {
		// What a failure cut is read again soon and in full, so no gap stays between what was read and what was held.
		out.Full, res.Again = time.Time{}, cutAgain
	}
	if res.Payload, err = json.Marshal(out); err != nil {
		return sync.Result{}, err
	}
	res.Unchanged = j.Prev.State == state && bytes.Equal(res.Payload, j.Prev.Payload)
	return res, nil
}

// keeps reports whether a read that failed with err keeps what it read: every failure but a pause of the source (a rate limit, its
// credentials) and the run's own end, which the engine handles and which leave the stored history as it was.
func keeps(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var e *github.Error
	return !errors.As(err, &e) || e.Kind != github.RateLimited && e.Kind != github.Auth
}

// line reads the commits reachable from ref, page by page, up to limit new ones. It stops early once a page reaches a commit in known
// and every parent of the new commits is new or known: the rest of the line is held already. On a failure it returns the commits of
// the pages read before it with the error.
func line(ctx context.Context, f Fetcher, owner, name, ref string, known map[string]bool, limit int) ([]CommitInfo, error) {
	var out []CommitInfo
	seen := map[string]bool{}
	for page := 1; len(out) < limit; page++ {
		cs, more, err := f.Commits(ctx, owner, name, ref, page)
		if err != nil {
			return out, err
		}
		overlap := false
		for _, c := range cs {
			sha := strings.ToLower(c.SHA)
			switch {
			case known[sha]:
				overlap = true
			case !seen[sha]:
				seen[sha] = true
				out = append(out, c)
			}
		}
		if !more || overlap && closed(out, known, seen) {
			break
		}
	}
	return out[:min(len(out), limit)], nil
}

// closed reports whether every parent of cs is in known or seen.
func closed(cs []CommitInfo, known, seen map[string]bool) bool {
	for _, c := range cs {
		for _, p := range c.Parents {
			if p = strings.ToLower(p); !known[p] && !seen[p] {
				return false
			}
		}
	}
	return true
}

// union is a and the commits of b not in a, newest first.
func union(a, b []Commit) []Commit {
	in := map[string]bool{}
	for _, c := range a {
		in[c.SHA] = true
	}
	out := slices.Clone(a)
	for _, c := range b {
		if !in[c.SHA] {
			out = append(out, c)
		}
	}
	slices.SortStableFunc(out, newestFirst)
	return out
}

func newestFirst(a, b Commit) int {
	if c := b.CommittedAt.Compare(a.CommittedAt); c != 0 {
		return c
	}
	return strings.Compare(b.SHA, a.SHA)
}

// sides reads the other branches and the tags: the commits of the branches whose heads are not on the default branch (the newest
// maxBranches heads, bots' update branches left out), and a label for every branch and tag at a commit of the history. A failure
// that keeps (keeps) never costs the default branch: without the branches the held side commits stay, a branch that fails keeps
// what was read of it, and cut says so. dated is every listed head whose date is known, read now or before (prev.Heads): the
// reads of a run go first to the newest dated heads not held, then to heads never read, so the newest branches are found in a few
// runs and an unchanged repository reads none.
func sides(ctx context.Context, f Fetcher, owner, name string, main []Commit, prev *payload, full bool,
	now time.Time) (side []Commit, labels []Label, dated map[string]time.Time, cut bool, err error) {
	branches, err := f.Branches(ctx, owner, name)
	if err != nil {
		if !keeps(err) {
			return nil, nil, nil, false, err
		}
		return held(prev.Side, main), heldLabels(prev.Labels, main, prev.Side), prev.Heads, true, nil
	}
	tags, err := f.Tags(ctx, owner, name)
	if err != nil {
		if !keeps(err) {
			return nil, nil, nil, false, err
		}
		tags, cut = nil, true
	}
	onMain := map[string]bool{}
	for _, c := range main {
		onMain[c.SHA] = true
	}
	held := map[string]Commit{}
	if !full {
		for _, c := range prev.Side {
			held[c.SHA] = c
		}
	}
	dated = map[string]time.Time{}
	dateOf := func(sha string) time.Time {
		if c, ok := held[sha]; ok {
			return c.CommittedAt
		}
		return prev.Heads[sha]
	}
	var listed []head
	for _, b := range branches {
		sha := strings.ToLower(b.SHA)
		if onMain[sha] || actor.Branch(b.Name) || !shaPattern.MatchString(sha) {
			continue
		}
		listed = append(listed, head{b.Name, sha, dateOf(sha)})
	}
	if readCut, err := readHeads(ctx, f, owner, name, listed, held, onMain, prev.Side, now); err != nil {
		return nil, nil, nil, false, err
	} else if readCut {
		cut = true
	}
	var heads []head
	for _, h := range listed {
		h.at = dateOf(h.sha)
		if !h.at.IsZero() {
			dated[h.sha] = h.at
		}
		if _, ok := held[h.sha]; ok {
			heads = append(heads, h)
		}
	}
	slices.SortStableFunc(heads, func(a, b head) int { return b.at.Compare(a.at) })
	heads = heads[:min(len(heads), maxBranches)]
	// The side commits are those reachable from the kept heads without reaching the default branch.
	seen := map[string]bool{}
	for _, h := range heads {
		for stack := []string{h.sha}; len(stack) > 0; {
			sha := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			c, ok := held[sha]
			if !ok || seen[sha] {
				continue
			}
			seen[sha] = true
			side = append(side, c)
			stack = append(stack, c.Parents...)
		}
	}
	slices.SortStableFunc(side, newestFirst)
	labels = []Label{}
	kept := map[string]bool{}
	for _, h := range heads {
		kept[h.name] = true
	}
	for _, b := range branches {
		if sha := strings.ToLower(b.SHA); onMain[sha] || kept[b.Name] {
			labels = append(labels, Label{Name: untrusted.Text(b.Name, maxLabel), Kind: "branch", SHA: sha})
		}
	}
	for _, t := range tags {
		if sha := strings.ToLower(t.SHA); onMain[sha] || seen[sha] {
			labels = append(labels, Label{Name: untrusted.Text(t.Name, maxLabel), Kind: "tag", SHA: sha})
		}
	}
	return side, labels, dated, cut, nil
}

// head is a listed branch with its head commit's date; zero: not dated yet.
type head struct {
	name, sha string
	at        time.Time
}

// readHeads reads up to maxBranches of the listed branches into held: first the newest dated heads not held (they are kept), then
// the heads never read, in the listing's order. cut tells that a read failed and kept what it read.
func readHeads(ctx context.Context, f Fetcher, owner, name string, listed []head, held map[string]Commit, onMain map[string]bool,
	side []Commit, now time.Time) (cut bool, err error) {
	order := slices.Clone(listed)
	slices.SortStableFunc(order, func(a, b head) int { return b.at.Compare(a.at) })
	var toRead []head
	for i, h := range order {
		if _, ok := held[h.sha]; !ok && !h.at.IsZero() && i < maxBranches {
			toRead = append(toRead, h)
		}
	}
	for _, h := range listed {
		if _, ok := held[h.sha]; !ok && h.at.IsZero() {
			toRead = append(toRead, h)
		}
	}
	for _, h := range toRead[:min(len(toRead), maxBranches)] {
		if _, ok := held[h.sha]; ok { // read with an earlier branch that shares its head
			continue
		}
		known := maps.Clone(onMain)
		for s := range held {
			known[s] = true
		}
		read, err := line(ctx, f, owner, name, h.name, known, maxBranch)
		if err != nil {
			if !keeps(err) {
				return false, err
			}
			cut = true
		}
		for _, c := range normalise(read, side, now) {
			held[c.SHA] = c
		}
	}
	return cut, nil
}

// held is the side commits of the last read that are not on main now.
func held(side, main []Commit) []Commit {
	on := map[string]bool{}
	for _, c := range main {
		on[c.SHA] = true
	}
	out := []Commit{}
	for _, c := range side {
		if !on[c.SHA] {
			out = append(out, c)
		}
	}
	return out
}

// heldLabels is the labels of the last read that still point at a commit of main or side.
func heldLabels(labels []Label, main, side []Commit) []Label {
	at := map[string]bool{}
	for _, c := range slices.Concat(main, side) {
		at[c.SHA] = true
	}
	out := []Label{}
	for _, l := range labels {
		if at[l.SHA] {
			out = append(out, l)
		}
	}
	return out
}

func decode(b []byte) *payload {
	var p payload
	if len(b) == 0 || json.Unmarshal(b, &p) != nil || p.Schema != payloadSchema {
		return nil
	}
	return &p
}

// normalise cleans GitHub's commits: valid SHAs only (parents too), one-line subject, bounded names, plausible dates, newest first, no duplicates.
// A date more than a day ahead is clamped to the time the commit was first seen, which prev remembers.
func normalise(in []CommitInfo, prev []Commit, now time.Time) []Commit {
	firstSeen := map[string]time.Time{}
	stats, none := map[string]*Stats{}, map[string]bool{} // a commit never changes: its stats carry over by SHA
	for _, c := range prev {
		firstSeen[c.SHA] = c.CommittedAt
		if c.Stats != nil {
			stats[c.SHA] = c.Stats
		}
		none[c.SHA] = c.NoStats
	}
	seen := map[string]bool{}
	out := make([]Commit, 0, len(in))
	for _, c := range in {
		sha := strings.ToLower(c.SHA)
		if !shaPattern.MatchString(sha) || seen[sha] || c.Date.IsZero() {
			continue
		}
		seen[sha] = true
		at := c.Date.UTC().Truncate(time.Second)
		if at.After(now.Add(futureClamp)) {
			at = now.UTC().Truncate(time.Second)
			if t, ok := firstSeen[sha]; ok {
				at = t
			}
		}
		login := c.AuthorLogin
		if !loginPattern.MatchString(login) {
			login = ""
		}
		url := c.HTMLURL
		if !strings.HasPrefix(url, "https://") {
			url = ""
		}
		out = append(out, Commit{SHA: sha, Subject: untrusted.Text(untrusted.FirstLine(c.Message), maxSubject), Body: body(c.Message),
			AuthorName: untrusted.Text(c.AuthorName, maxAuthor), AuthorLogin: login, CommitterName: untrusted.Text(c.CommitterName, maxAuthor),
			URL: url, CommittedAt: at, Parents: parents(c.Parents), Stats: stats[sha], NoStats: none[sha]})
	}
	slices.SortStableFunc(out, newestFirst)
	return out
}

// body is the message after its subject line, cleaned and bounded.
func body(msg string) string {
	msg = strings.TrimLeft(msg, "\r\n\t ")
	_, rest, _ := strings.Cut(msg, "\n")
	rest = strings.TrimSpace(untrusted.Strip(rest))
	r := []rune(rest)
	if len(r) <= maxBody {
		return rest
	}
	// The trailers (Co-authored-by and the like) close the message and say who made it: a long body keeps them.
	tail := trailers(rest)
	if tail == "" {
		return string(r[:maxBody-1]) + "…"
	}
	return string(r[:maxBody-len([]rune(tail))-3]) + "…\n\n" + tail
}

// maxTrailers bounds the closing paragraph a cut body keeps.
const maxTrailers = 1024 // runes

// trailers is the last paragraph of a message when it is made of trailers ("Key: value" lines, an AI tool's footer among them), at
// most maxTrailers runes; else "".
func trailers(msg string) string {
	i := strings.LastIndex(msg, "\n\n")
	if i < 0 {
		return ""
	}
	last := strings.TrimSpace(msg[i:])
	if last == "" || len([]rune(last)) > maxTrailers {
		return ""
	}
	for line := range strings.Lines(last) {
		if strings.Contains(strings.ToLower(line), "generated with") {
			continue
		}
		if key, _, ok := strings.Cut(strings.TrimSpace(line), ": "); !ok || key == "" || strings.ContainsAny(key, " \t") {
			return ""
		}
	}
	return last
}

// parents keeps the valid parent SHAs, lower-case, in order, without duplicates, at most maxParents; never nil.
func parents(in []string) []string {
	out := []string{}
	for _, p := range in {
		if p = strings.ToLower(p); shaPattern.MatchString(p) && !slices.Contains(out, p) && len(out) < maxParents {
			out = append(out, p)
		}
	}
	return out
}

func publish(b *snapshot.Builder, it store.Item, fresh snapshot.Freshness) {
	p := decode(it.Payload)
	b.UpdateRepo(it.Repo, func(e *snapshot.RepoEntry) {
		var h *History
		if p != nil {
			h = newHistory(p.Main, p.Side, p.Labels, e.Repo.DefaultBranch)
		}
		facet.Set(e, h, fresh)
	})
}

// askStats asks the diff stats of the commits of out that have none and are within statsWindow, newest first and at most maxStats,
// and sets them in place. It reports whether nothing is left to ask: false after a failed query or with more waiting.
func askStats(ctx context.Context, f Fetcher, owner, name string, out *payload, now time.Time) bool {
	var want []*Commit
	for _, list := range [][]Commit{out.Main, out.Side} {
		for i := range list {
			if c := &list[i]; c.Stats == nil && !c.NoStats && now.Sub(c.CommittedAt) < statsWindow {
				want = append(want, c)
			}
		}
	}
	slices.SortStableFunc(want, func(a, b *Commit) int { return newestFirst(*a, *b) })
	done := len(want) <= maxStats
	want = want[:min(len(want), maxStats)]
	for batch := range slices.Chunk(want, statsBatch) {
		shas := make([]string, len(batch))
		for i, c := range batch {
			shas[i] = c.SHA
		}
		got, err := f.Stats(ctx, owner, name, shas)
		if err != nil {
			return false
		}
		for _, c := range batch {
			if s, ok := got[c.SHA]; ok {
				c.Stats = &s
			} else {
				c.NoStats = true // GitHub answered, without it: a commit it does not have (a force push dropped it)
			}
		}
	}
	return done
}
