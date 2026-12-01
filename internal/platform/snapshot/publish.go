package snapshot

import (
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Builder is a private, mutable copy of the current snapshot. Maps are copied; entries are shared and replaced, never mutated.
type Builder struct {
	s    *Snapshot
	prev *Snapshot // the snapshot it was copied from: an index that cannot be built is kept as it was there
	log  *slog.Logger
}

// newBuilder copies cur for a publish with the publisher's settings: which members are retired and who sees each repository.
func newBuilder(cur *Snapshot, set settings, log *slog.Logger) *Builder {
	return &Builder{prev: cur, log: log, s: &Snapshot{
		Catalogued: cur.Catalogued,
		marks:      maps.Clone(cur.marks),
		sum:        cur.sum,
		Repos:      maps.Clone(cur.Repos),
		Aliases:    maps.Clone(cur.Aliases),
		Groups:     slices.Clone(cur.groupList()),
		Sources:    slices.Clone(cur.Sources),
		hidden:     cur.hidden,
		indexers:   cur.indexers,
		retire:     set.retire,
		audience:   set.audience,
	}}
}

// Repos returns the builder's repositories. Callers must not modify the map or the entries; use ReplaceSource.
func (b *Builder) Repos() map[RepoKey]*RepoEntry { return b.s.Repos }

// ReplaceSource replaces every repository and alias of source with repos and aliases, and records its status. Only Repo and Fresh
// of the given entries are used: what other jobs contributed is kept for a repository that stays at the same address.
func (b *Builder) ReplaceSource(source string, repos []*RepoEntry, aliases map[RepoKey]RepoKey, status SourceStatus) {
	old := map[RepoKey]*RepoEntry{}
	for k, e := range b.s.Repos {
		if e.Repo.ID.Source == source {
			old[k] = e
			delete(b.s.Repos, k)
		}
	}
	for old, cur := range b.s.Aliases {
		if _, ok := b.s.Repos[cur]; !ok {
			delete(b.s.Aliases, old)
		}
	}
	for _, e := range repos {
		k := e.Repo.Key()
		if held := b.s.Repos[k]; held != nil && held.Repo.ID.Source != source && !Outranks(source, held.Repo.ID.Source) {
			continue // another source owns the address (every entry of source itself was removed above)
		}
		if prev := old[k]; prev != nil && prev.Repo.ID == e.Repo.ID {
			merged := *prev
			merged.Repo, merged.Fresh = e.Repo, e.Fresh
			e = &merged
		}
		b.s.Repos[k] = e
	}
	for old, cur := range aliases {
		if _, taken := b.s.Repos[old]; !taken {
			b.s.Aliases[old] = cur
		}
	}
	i := slices.IndexFunc(b.s.Sources, func(s SourceStatus) bool { return s.ID == source })
	if i < 0 {
		b.s.Sources = append(b.s.Sources, status)
		slices.SortFunc(b.s.Sources, func(a, b SourceStatus) int { return strings.Compare(a.ID, b.ID) })
	} else {
		b.s.Sources[i] = status
	}
}

// UpdateRepo replaces the entry at key with a copy changed by fn. It reports false, and does nothing, when key is not catalogued.
func (b *Builder) UpdateRepo(key RepoKey, fn func(*RepoEntry)) bool {
	cur, ok := b.s.Repos[key]
	if !ok {
		return false
	}
	next := *cur
	fn(&next)
	b.s.Repos[key] = &next
	return true
}

// Sources returns the builder's source statuses. Callers must not modify the slice.
func (b *Builder) Sources() []SourceStatus { return b.s.Sources }

// Mark records the digests of the published item at key, of the repository repo ("" for a source's items), 0 when it is gone: digest
// is what its publish shows (the version is the sum of them), content what it holds (Snapshot.Digest).
func (b *Builder) Mark(key string, repo RepoKey, digest, content uint64) {
	if b.s.marks == nil {
		b.s.marks = map[string]mark{}
	}
	b.s.sum -= b.s.marks[key].digest
	if digest == 0 {
		delete(b.s.marks, key)
	} else {
		b.s.marks[key] = mark{repo: repo, digest: digest, content: content}
	}
	b.s.sum += digest
}

// SetGroups replaces the groups (config order).
func (b *Builder) SetGroups(groups []Group) { b.s.Groups = groups }

// SetHidden names the forks the default views leave out (no source shows them and no group pins them). The set is not modified
// afterwards; an empty one means none.
func (b *Builder) SetHidden(keys map[RepoKey]bool) {
	b.s.hidden = nil
	if len(keys) > 0 {
		b.s.hidden = keys
	}
}

// SetCatalogued marks the snapshot as holding a catalogue.
func (b *Builder) SetCatalogued() { b.s.Catalogued = true }

func (b *Builder) finish(now time.Time) *Snapshot {
	s := b.s
	s.Version = s.sum & (1<<53 - 1)
	s.BuiltAt = now
	s.digests = make(map[RepoKey]uint64, len(s.Repos))
	for _, m := range s.marks {
		if m.repo != "" {
			s.digests[m.repo] += m.content
		}
	}
	s.retireMembers()
	s.hideEmptyGroups()
	s.memberships()
	s.markAudience()
	s.index(b.prev.indexes, false, b.log)
	s.views(b.prev, b.log)
	return s
}

// views derives the other three views from the complete one A (s): B without the private repositories and the ones only signed-in
// viewers see (restricted), C without the hidden forks,
// D without both. A view that would hold what another holds is that view, so a portal without private repositories or hidden forks
// builds nothing more. Every view knows its siblings: public (private left out, forks as it has them) and lean (forks left out).
//
// The repositories no one sees (Publisher.Audience, design/visibility.md) are in none of the views: A is s without them (s itself when none is
// parked), and s, the base the next build starts from and the jobs and the webhook's lookups read, keeps them.
func (s *Snapshot) views(prev *Snapshot, log *slog.Logger) {
	var pa, pb, pc, pd *Snapshot // the views of the snapshot before, whose indexes are kept when one cannot be built
	if prev != nil {
		pa, pb, pc = prev.fat, prev.public, prev.lean
		if pc != nil {
			pd = pc.public
		}
	}
	a := s
	if len(s.parked) > 0 {
		if pa == prev {
			pa = nil
		}
		a = s.cut(func(e *RepoEntry) bool { return !s.parked[e.Repo.Key()] }, pa, s, log)
	}
	public := func(e *RepoEntry) bool { return e.Repo.Public() && !s.restricted[e.Repo.Key()] }
	b := a.cut(public, pb, s, log)
	c := a
	if slices.ContainsFunc(slices.Collect(maps.Values(a.Repos)), func(e *RepoEntry) bool { return s.hidden[e.Repo.Key()] }) {
		c = a.cut(func(e *RepoEntry) bool { return !s.hidden[e.Repo.Key()] }, pc, s, log)
	}
	d := b
	if c != a {
		d = c.cut(public, pd, s, log)
	}
	a.public, a.lean = b, c
	b.public, b.lean = b, d
	c.public, c.lean = d, c
	d.public, d.lean = d, d
	// When d is c (every private repository is a hidden fork) the one view serves the private lean reader and the public lean one, and
	// has one fat link: b, so the public reader never counts a private fork. The private reader then sees no hidden forks counted;
	// the failure is towards less, never towards a leak.
	a.fat, b.fat, c.fat, d.fat = a, b, a, b
	a.hidden, b.hidden, c.hidden, d.hidden = s.hidden, s.hidden, s.hidden, s.hidden
	a.restricted, c.restricted = s.restricted, s.restricted // the public views hold none of them
	if a != s {
		s.public, s.lean, s.fat = b, c, a
	}
}

// markAudience names the repositories no one sees (every view leaves them out) and the public ones only signed-in viewers see (the
// public views leave them out), as audience says at this build.
func (s *Snapshot) markAudience() {
	s.parked, s.restricted = nil, nil
	if s.audience == nil {
		return
	}
	for k, e := range s.Repos {
		switch s.audience(e, s.groupsOf[k]) {
		case NoOne:
			if s.parked == nil {
				s.parked = map[RepoKey]bool{}
			}
			s.parked[k] = true
		case SignedIn:
			if !e.Repo.Public() {
				continue // GitHub keeps it out of the public views already
			}
			if s.restricted == nil {
				s.restricted = map[RepoKey]bool{}
			}
			s.restricted[k] = true
		}
	}
}

// groupList is every group the catalogue resolved, the empty ones too: the base snapshot keeps them, so a group that gains a member
// at the next listing is still there to gain it. Snapshots made some other way hold only Groups.
func (s *Snapshot) groupList() []Group {
	if s.allGroups != nil {
		return s.allGroups
	}
	return s.Groups
}

// hideEmptyGroups keeps in Groups only the groups that hold a member, live or retired: a group that matches nothing, or whose
// repositories this view does not show, is not in it, so nothing that lists groups, counts them or serves one tells that it exists.
// The complete list stays in allGroups.
func (s *Snapshot) hideEmptyGroups() {
	s.allGroups = s.Groups
	s.Groups = slices.DeleteFunc(slices.Clone(s.Groups), func(g Group) bool { return len(g.Members) == 0 && len(g.Retired) == 0 })
}

// retireMembers sorts every group's members, live and retired, by what retire says of them now: a repository archived or deprecated
// since the listing leaves the product at the next publish, and one brought back returns to it.
func (s *Snapshot) retireMembers() {
	if s.retire == nil {
		return
	}
	for i, g := range s.Groups {
		all := slices.Concat(g.Members, g.Retired)
		slices.Sort(all)
		g.Members, g.Retired = make([]RepoKey, 0, len(all)), nil
		for _, k := range all {
			if e := s.Repos[k]; e != nil && s.retire(e) {
				g.Retired = append(g.Retired, k)
			} else {
				g.Members = append(g.Members, k)
			}
		}
		s.Groups[i] = g
	}
}

// index builds every feature's index over the memberships already built. An index whose builder panics keeps what the
// snapshot before had (before): that feature shows its last good state while the rest of the batch is published, and the panic is
// logged on every publish until it is fixed. With nothing to keep, a view (none: true) has no such index, which its readers take as
// empty; the base snapshot and a person's view fail as a whole instead (no half-built snapshot is served).
func (s *Snapshot) index(before map[string]any, none bool, log *slog.Logger) {
	s.indexes = make(map[string]any, len(s.indexers))
	for _, ix := range s.indexers {
		v, err := buildIndex(ix, s)
		if err != nil {
			prev, ok := before[ix.name]
			switch {
			case ok:
				log.Error("index not built; the last good one is kept", "index", ix.name, "err", err)
				v = prev
			case none:
				log.Error("index not built; the view has none until it is", "index", ix.name, "err", err)
				continue
			default:
				panic(fmt.Sprintf("index %s: %v", ix.name, err))
			}
		}
		s.indexes[ix.name] = v
	}
}

// memberships builds the lookup of the groups each repository is in, live or retired.
func (s *Snapshot) memberships() {
	s.groupsOf = map[RepoKey][]string{}
	for _, g := range s.Groups {
		for _, m := range g.Members {
			s.groupsOf[m] = append(s.groupsOf[m], g.ID)
		}
		for _, m := range g.Retired {
			s.groupsOf[m] = append(s.groupsOf[m], g.ID)
		}
	}
}

// buildIndex runs one indexer, a panic of it as an error.
func buildIndex(ix Indexer, s *Snapshot) (v any, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return ix.build(s), nil
}

// cut is s with the repositories keep refuses taken out, or s itself when it refuses none. before is the sibling view of the snapshot
// before, whose indexes are kept when one cannot be built. A view holds only the groups that keep one of their members, live or
// retired (a view does not tell the groups it holds nothing of).
//
// base is the snapshot the views are of; nil for a person's view (Restrict), whose index that cannot be built fails the request. With
// a base, before's index is kept only when every repository before held is in this view or gone from the base: an index built over a
// repository the view no longer holds (made private, moved to signed-in or no one) is never served from it; such a view has none.
func (s *Snapshot) cut(keep func(*RepoEntry) bool, before, base *Snapshot, log *slog.Logger) *Snapshot {
	if !slices.ContainsFunc(slices.Collect(maps.Values(s.Repos)), func(e *RepoEntry) bool { return !keep(e) }) {
		return s
	}
	p := &Snapshot{BuiltAt: s.BuiltAt, Catalogued: s.Catalogued, Repos: map[RepoKey]*RepoEntry{}, Aliases: map[RepoKey]RepoKey{},
		indexers: s.indexers, retire: s.retire}
	count := map[string]int{}
	for k, e := range s.Repos {
		if keep(e) {
			p.Repos[k] = e
			count[e.Repo.ID.Source]++
		}
	}
	for old, cur := range s.Aliases {
		if _, ok := p.Repos[cur]; ok {
			p.Aliases[old] = cur
		}
	}
	for _, g := range s.Groups {
		g.Members = slices.DeleteFunc(slices.Clone(g.Members), func(k RepoKey) bool { return p.Repos[k] == nil })
		g.Retired = slices.DeleteFunc(slices.Clone(g.Retired), func(k RepoKey) bool { return p.Repos[k] == nil })
		if len(g.Members) == 0 && len(g.Retired) == 0 {
			continue
		}
		if g.DefaultRepo != "" && p.Repos[g.DefaultRepo] == nil {
			// Private: told as a default that does not exist. An empty "ok" would tell that it exists and is private, since every
			// group names a default.
			g.DefaultRepo, g.DefaultMissing = "", true
		}
		p.Groups = append(p.Groups, g)
	}
	for _, src := range s.Sources {
		src.Repos = count[src.ID]
		p.Sources = append(p.Sources, src)
	}
	// The version sums the items of the repositories this view holds and those of no repository (a source's): the marks are the
	// base's, carried along, so a view cut from a view follows its items too, and a repository cut from any view before moves none.
	p.marks = s.marks
	var sum uint64
	for _, m := range s.marks {
		if e, _ := s.Repo(m.repo); m.repo == "" || e != nil && p.Repos[e.Repo.Key()] != nil {
			sum += m.digest
		}
	}
	p.Version = sum & (1<<53 - 1)
	p.digests = s.digests
	var prior map[string]any
	if before != nil && (base == nil || !slices.ContainsFunc(slices.Collect(maps.Keys(before.Repos)), func(k RepoKey) bool {
		return p.Repos[k] == nil && base.Repos[k] != nil
	})) {
		prior = before.indexes
	}
	p.memberships()
	p.index(prior, base != nil, log)
	return p
}

// Publisher owns the current snapshot. Updates are queued and applied in order at the next publish, which happens Debounce after
// the last update or MaxDelay after the first pending one, whichever comes first.
type Publisher struct {
	debounce, maxDelay time.Duration
	log                *slog.Logger
	indexers           []Indexer
	cur                atomic.Pointer[Snapshot]
	building           sync.Mutex // one build at a time: a build starts from the snapshot the previous one stored
	set                settings   // under building

	mu        sync.Mutex
	pending   []func(*Builder)
	firstAt   time.Time
	timer     *time.Timer
	closed    bool
	published chan struct{} // closed and replaced on every publish
}

// NewPublisher returns a publisher holding an empty version-0 snapshot whose publishes build the features' indexes.
func NewPublisher(debounce, maxDelay time.Duration, log *slog.Logger, indexers ...Indexer) *Publisher {
	p := &Publisher{debounce: debounce, maxDelay: maxDelay, log: log, indexers: indexers, published: make(chan struct{})}
	p.cur.Store(&Snapshot{Repos: map[RepoKey]*RepoEntry{}, Aliases: map[RepoKey]RepoKey{}, groupsOf: map[RepoKey][]string{},
		indexers: indexers})
	return p
}

// settings are what every publish applies besides the updates.
type settings struct {
	retire   func(*RepoEntry) bool
	audience func(e *RepoEntry, groups []string) Audience
}

// Retire names the group members that are retired (design/archive.md): they leave the groups' Members for their Retired from the
// next publish on.
func (p *Publisher) Retire(fn func(*RepoEntry) bool) {
	p.building.Lock()
	defer p.building.Unlock()
	p.set.retire = fn
}

// Audience says who sees each repository, given the ids of the groups it is in (design/visibility.md): no view holds one no one sees, and the base snapshot keeps it for the
// jobs and the webhook's lookups; no public view holds one only signed-in viewers see. fn is asked again at each publish, so a changed
// choice shows at the next one (Update with no change publishes). It applies from the next publish on.
func (p *Publisher) Audience(fn func(e *RepoEntry, groups []string) Audience) {
	p.building.Lock()
	defer p.building.Unlock()
	p.set.audience = fn
}

// Current returns the current snapshot. Handlers call it once per request.
func (p *Publisher) Current() *Snapshot { return p.cur.Load() }

// Published returns a channel that is closed at the next publish.
func (p *Publisher) Published() <-chan struct{} {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.published
}

// Update queues fn for the next publish.
func (p *Publisher) Update(fn func(*Builder)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return
	}
	now := time.Now()
	if len(p.pending) == 0 {
		p.firstAt = now
	}
	p.pending = append(p.pending, fn)
	wait := min(p.debounce, p.firstAt.Add(p.maxDelay).Sub(now))
	if p.timer == nil {
		p.timer = time.AfterFunc(wait, p.publish)
	} else {
		p.timer.Reset(wait)
	}
}

// Flush publishes pending updates now.
func (p *Publisher) Flush() { p.publish() }

// Close drops pending updates and stops publishing.
func (p *Publisher) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
	p.pending = nil
	if p.timer != nil {
		p.timer.Stop()
	}
}

func (p *Publisher) publish() {
	p.building.Lock()
	defer p.building.Unlock()
	p.mu.Lock()
	batch := p.pending
	p.pending = nil
	p.mu.Unlock()
	if len(batch) == 0 {
		return
	}
	next, err := build(p.cur.Load(), p.set, batch, p.log)
	if err != nil {
		p.log.Error("snapshot build failed; keeping the current snapshot", "err", err)
		return
	}
	p.cur.Store(next)
	p.mu.Lock()
	close(p.published)
	p.published = make(chan struct{})
	p.mu.Unlock()
}

// build applies the batch to a copy of cur. An update that panics is dropped alone (what it changed before the panic stays), an
// index that panics keeps its last good value; a panic elsewhere while finishing fails the build.
func build(cur *Snapshot, set settings, batch []func(*Builder), log *slog.Logger) (s *Snapshot, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic while indexing the snapshot: %v", r)
		}
	}()
	b := newBuilder(cur, set, log)
	for _, fn := range batch {
		apply(b, fn, log)
	}
	return b.finish(time.Now()), nil
}

func apply(b *Builder, fn func(*Builder), log *slog.Logger) {
	defer func() {
		if r := recover(); r != nil {
			log.Error("snapshot update panicked; dropped", "panic", fmt.Sprint(r))
		}
	}()
	fn(b)
}
