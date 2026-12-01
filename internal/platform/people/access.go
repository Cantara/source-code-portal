package people

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/cantara/source-code-portal/internal/platform/github"
	"github.com/cantara/source-code-portal/internal/platform/snapshot"
	"github.com/cantara/source-code-portal/internal/platform/store"
)

// retryAfter is how long a listing that failed for a reason that passes (GitHub unavailable, a rate limit) waits to be tried again.
const retryAfter = time.Minute

// Run lists each person's tokens' repositories until ctx ends (design/enterprise.md, EN5): a token at once after it is linked, and
// again when its listing is older than Options.Refresh. A listing GitHub refuses (the token expired, was revoked or is refused by
// the enterprise's rules) drops what the token read; one that fails otherwise is tried again in a minute, and once its listing is
// older than Options.MaxAge it counts for nothing (fail closed).
func (p *People) Run(ctx context.Context) {
	for {
		next := p.listDue(ctx)
		timer := time.NewTimer(next)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-p.kick:
		case <-timer.C:
		}
		timer.Stop()
	}
}

func (p *People) wake() {
	select {
	case p.kick <- struct{}{}:
	default:
	}
}

func (p *People) changed(source string) {
	if p.o.Changed != nil {
		p.o.Changed(source)
	}
}

type due struct {
	person string
	slot   slot
	token  store.PersonToken
}

// listDue lists every token whose listing is due and returns how long until the next one is.
func (p *People) listDue(ctx context.Context) time.Duration {
	now := p.o.Now()
	next := p.o.Refresh
	var todo []due
	p.mu.Lock()
	for id, pp := range p.people {
		for sl, t := range pp.tokens {
			// A token of a source the configuration no longer names stays stored, unlisted: there is no source to ask with.
			if _, configured := p.sources[sl.source]; !configured || t.State != "ok" {
				continue
			}
			at := t.ListedAt.Add(p.o.Refresh)
			if _, listed := pp.listed[sl]; !listed { // listed before the start: its repositories are not in memory
				at = now
			}
			if r, ok := pp.retry[sl]; ok && r.After(at) {
				at = r
			}
			if !at.After(now) {
				todo = append(todo, due{id, sl, t})
				continue
			}
			next = min(next, at.Sub(now))
		}
	}
	p.mu.Unlock()
	slices.SortFunc(todo, func(a, b due) int { return a.token.ListedAt.Compare(b.token.ListedAt) })
	for _, d := range todo {
		if ctx.Err() != nil {
			return next
		}
		if p.list(ctx, d) {
			next = min(next, retryAfter)
		}
	}
	p.forget()
	return max(next, time.Second)
}

// forget drops the sources' credentials of tokens no longer linked or refused by GitHub, so a removed token's client and rate book
// do not stay in memory for the life of the process.
func (p *People) forget() {
	keep := map[string]bool{}
	p.mu.Lock()
	for id, pp := range p.people {
		for sl, t := range pp.tokens {
			if t.State == "ok" {
				keep[holderKey(id, sl, t.Sealed)] = true
			}
		}
	}
	p.mu.Unlock()
	for _, src := range p.sources {
		if src.Forget != nil {
			src.Forget(func(key string) bool { return keep[key] })
		}
	}
}

// list lists one token's repositories and records what it read; it reports whether the listing is to be tried again soon.
func (p *People) list(ctx context.Context, d due) (again bool) {
	src := p.sources[d.slot.source]
	token, err := p.sealer.open(d.person, d.slot.source, d.slot.owner, d.token.Sealed)
	if err != nil { // sealed under another key: the token cannot be used until it is linked again
		p.o.Log.Error("a token does not open: it is to be linked again", "owner", d.slot.owner, "err", err)
		p.refused(ctx, d, "sealed")
		return false
	}
	repos, err := src.List(ctx, d.slot.owner, github.Holder{Key: holderKey(d.person, d.slot, d.token.Sealed), Token: token})
	var e *github.Error
	switch {
	case err == nil:
	case errors.As(err, &e) && (e.Kind == github.Auth || e.Code == "forbidden" || e.Kind == github.NotFound):
		p.o.Log.Info("GitHub refused a person's token: what it read is dropped", "owner", d.slot.owner, "code", e.Code)
		p.refused(ctx, d, e.Code)
		return false
	default:
		if ctx.Err() == nil {
			p.o.Log.Warn("a person's repositories could not be listed; tried again in a minute", "owner", d.slot.owner, "err", err)
		}
		p.mu.Lock()
		if pp := p.people[d.person]; pp != nil {
			pp.retry[d.slot] = p.o.Now().Add(retryAfter)
		}
		p.mu.Unlock()
		return true
	}
	ids := make([]int64, 0, len(repos))
	for _, r := range repos {
		ids = append(ids, r.ID.GitHubID)
	}
	slices.Sort(ids)
	now := p.o.Now()
	if err := p.o.Store.SetAccess(ctx, store.Access{Person: d.person, Source: d.slot.source, Owner: d.slot.owner, Sealed: d.token.Sealed, Repos: ids}, now); err != nil {
		if !errors.Is(err, store.ErrNoPersonToken) && ctx.Err() == nil { // a token removed meanwhile keeps nothing
			p.o.Log.Error("a person's repositories could not be kept", "err", err)
		}
		return !errors.Is(err, store.ErrNoPersonToken)
	}
	p.mu.Lock()
	pp := p.people[d.person]
	t, ok := pp.tokens[d.slot]
	if ok && slices.Equal(t.Sealed, d.token.Sealed) { // not replaced meanwhile
		t.ListedAt, t.State = now, "ok"
		pp.tokens[d.slot] = t
		pp.access[d.slot] = ids
		pp.listed[d.slot] = repos
		delete(pp.retry, d.slot)
		pp.touch()
	}
	p.mu.Unlock()
	p.changed(d.slot.source)
	return false
}

// refused records that GitHub refused a token (state) and drops what it read.
func (p *People) refused(ctx context.Context, d due, state string) {
	if err := p.o.Store.SetTokenState(ctx, d.person, d.slot.source, d.slot.owner, d.token.Sealed, state); err != nil && ctx.Err() == nil &&
		!errors.Is(err, store.ErrNoPersonToken) { // a token replaced meanwhile keeps its own state
		p.o.Log.Error("a refused token could not be recorded", "err", err)
	}
	p.mu.Lock()
	if pp := p.people[d.person]; pp != nil {
		if t, ok := pp.tokens[d.slot]; ok && slices.Equal(t.Sealed, d.token.Sealed) {
			t.State, t.ListedAt = state, time.Time{}
			pp.tokens[d.slot] = t
			delete(pp.access, d.slot)
			delete(pp.listed, d.slot)
			pp.touch()
		}
	}
	p.mu.Unlock()
	p.changed(d.slot.source)
}

// holderKey names a person's token for one owner, and changes with the token: it is made from the sealed token, so the credentials to
// keep are known without opening every token.
func holderKey(person string, sl slot, sealed []byte) string {
	sum := sha256.Sum256(append([]byte(person+"\x00"+sl.source+"\x00"+sl.owner+"\x00"), sealed...))
	return hex.EncodeToString(sum[:12])
}

// allowance is Allowed's answer for a person, held while their tokens, their access and the listings that count are unchanged.
type allowance struct {
	gen   uint64
	slots []slot // the tokens whose listings counted
	key   string
	repos map[snapshot.RepoID]bool
}

// Allowed is what the person with subject may read: the repositories their tokens listed within Options.MaxAge, and a key equal for
// equal sets. Nothing for a person unknown, without a token or whose listings are all older (fail closed). The answer is shared
// between calls while nothing changed: callers do not change repos.
func (p *People) Allowed(subject string) (key string, repos map[snapshot.RepoID]bool) {
	now := p.o.Now()
	p.mu.Lock()
	defer p.mu.Unlock()
	pp := p.people[p.id(subject)]
	if pp == nil {
		return "", nil
	}
	var slots []slot
	for sl, t := range pp.tokens {
		if p.fresh(t, now) {
			slots = append(slots, sl)
		}
	}
	slices.SortFunc(slots, func(a, b slot) int {
		return cmp.Or(strings.Compare(a.source, b.source), strings.Compare(a.owner, b.owner))
	})
	if k := pp.known; k != nil && k.gen == pp.gen && slices.Equal(k.slots, slots) {
		return k.key, k.repos
	}
	key, repos = allowedOf(pp, slots)
	pp.known = &allowance{gen: pp.gen, slots: slots, key: key, repos: repos}
	return key, repos
}

// allowedOf is the set the listings of slots hold and its key.
func allowedOf(pp *person, slots []slot) (string, map[snapshot.RepoID]bool) {
	var ids []snapshot.RepoID
	for _, sl := range slots {
		for _, id := range pp.access[sl] {
			ids = append(ids, snapshot.RepoID{Source: sl.source, GitHubID: id})
		}
	}
	if len(ids) == 0 {
		return "", nil
	}
	slices.SortFunc(ids, func(a, b snapshot.RepoID) int {
		return cmp.Or(strings.Compare(a.Source, b.Source), cmp.Compare(a.GitHubID, b.GitHubID))
	})
	ids = slices.Compact(ids)
	h := sha256.New()
	repos := make(map[snapshot.RepoID]bool, len(ids))
	var n [8]byte
	for _, id := range ids {
		repos[id] = true
		h.Write([]byte(id.Source + "\x00"))
		binary.BigEndian.PutUint64(n[:], uint64(id.GitHubID)) //nolint:gosec // G115: a GitHub id is positive
		h.Write(n[:])
	}
	return hex.EncodeToString(h.Sum(nil)[:16]), repos
}

// fresh reports whether a token's listing counts at now: GitHub took the token and listed it within MaxAge.
func (p *People) fresh(t store.PersonToken, now time.Time) bool {
	return t.State == "ok" && !t.ListedAt.IsZero() && now.Sub(t.ListedAt) <= p.o.MaxAge
}

// Listed is every repository of the source's owner that a fresh listing since the start holds, each once, most recently pushed
// first: the catalogue the people's tokens read (github.Broker). False when no such listing exists.
func (p *People) Listed(source, owner string) ([]snapshot.Repo, bool) {
	now, sl := p.o.Now(), slot{source, strings.ToLower(owner)}
	p.mu.Lock()
	defer p.mu.Unlock()
	seen := map[int64]bool{}
	var out []snapshot.Repo
	found := false
	for _, pp := range p.people {
		repos, ok := pp.listed[sl]
		if !ok || !p.fresh(pp.tokens[sl], now) {
			continue
		}
		found = true
		for _, r := range repos {
			if !seen[r.ID.GitHubID] {
				seen[r.ID.GitHubID] = true
				out = append(out, r)
			}
		}
	}
	slices.SortStableFunc(out, func(a, b snapshot.Repo) int { return b.PushedAt.Compare(a.PushedAt) })
	return out, found
}

// Holders are the tokens of the people whose fresh listing holds owner/name (github.Broker).
func (p *People) Holders(source, owner, name string) []github.Holder {
	now, sl := p.o.Now(), slot{source, strings.ToLower(owner)}
	p.mu.Lock()
	defer p.mu.Unlock()
	var out []github.Holder
	for id, pp := range p.people {
		t := pp.tokens[sl]
		if !p.fresh(t, now) || !slices.ContainsFunc(pp.listed[sl], func(r snapshot.Repo) bool { return strings.EqualFold(r.Name, name) }) {
			continue
		}
		token, err := p.sealer.open(id, source, sl.owner, t.Sealed)
		if err != nil {
			continue
		}
		out = append(out, github.Holder{Key: holderKey(id, sl, t.Sealed), Token: token})
	}
	slices.SortFunc(out, func(a, b github.Holder) int { return strings.Compare(a.Key, b.Key) })
	return out
}
