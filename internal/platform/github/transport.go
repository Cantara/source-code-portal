package github

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/cantara/source-code-portal/internal/lib/floor"
	"github.com/cantara/source-code-portal/internal/lib/lru"
)

const (
	maxCachedBody = 1 << 20
	entryOverhead = 1 << 10 // an entry's key, headers and etag, about
)

// notModifiedHeader marks a response replayed from the conditional cache after a 304.
const notModifiedHeader = "X-Scp-Not-Modified"

// scpTransport sits below authentication: it refuses a request below the job's rate floor (floor.Of), limits requests in flight,
// sends conditional GETs and replays the cached body on 304 (go-github treats a 304 as an error), and records the rate-limit headers
// of every response.
type scpTransport struct {
	base  http.RoundTripper
	cache *etagCache
	rate  *rateBook
	sem   chan struct{}
	src   *Source // its observe hook sees every status, 304s included
	same  keyLocks
}

// keyLocks serialise the GETs of one cache key, so a request that waits for an identical one in flight then asks with its ETag and
// is answered 304 instead of the same body twice (two jobs reading one blob at once).
type keyLocks struct {
	mu sync.Mutex
	m  map[string]*keyLock
}

type keyLock struct {
	ch chan struct{}
	n  int
}

// lock holds key until the returned function is called; false when ctx ended first.
func (k *keyLocks) lock(ctx context.Context, key string) (func(), bool) {
	k.mu.Lock()
	if k.m == nil {
		k.m = map[string]*keyLock{}
	}
	l := k.m[key]
	if l == nil {
		l = &keyLock{ch: make(chan struct{}, 1)}
		k.m[key] = l
	}
	l.n++
	k.mu.Unlock()
	release := func() {
		k.mu.Lock()
		if l.n--; l.n == 0 {
			delete(k.m, key)
		}
		k.mu.Unlock()
	}
	select {
	case l.ch <- struct{}{}:
		return func() { <-l.ch; release() }, true
	case <-ctx.Done():
		release()
		return nil, false
	}
}

func (t *scpTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := t.belowFloor(req); err != nil {
		return nil, err
	}
	if req.Method == http.MethodGet {
		if key := cacheKey(t.rate, req); key != "" {
			unlock, ok := t.same.lock(req.Context(), key)
			if !ok {
				return nil, req.Context().Err()
			}
			defer unlock()
		}
	}
	select {
	case t.sem <- struct{}{}:
	case <-req.Context().Done():
		return nil, req.Context().Err()
	}
	defer func() { <-t.sem }()

	req = req.Clone(req.Context())
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	key := ""
	var cached *cacheEntry
	if req.Method == http.MethodGet {
		key = cacheKey(t.rate, req)
		if cached = t.cache.get(key); key != "" && cached != nil {
			req.Header.Set("If-None-Match", cached.etag)
		}
	}
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	t.rate.observe(resp.Header)
	if t.src.observe != nil {
		t.src.observe(t.src.id, resp.StatusCode)
	}

	switch {
	case resp.StatusCode == http.StatusNotModified && cached != nil:
		_ = resp.Body.Close()
		h := cached.header.Clone()
		for _, k := range []string{"X-Ratelimit-Limit", "X-Ratelimit-Remaining", "X-Ratelimit-Reset", "X-Ratelimit-Resource"} {
			if v := resp.Header.Get(k); v != "" {
				h.Set(k, v)
			}
		}
		h.Set(notModifiedHeader, "1")
		return &http.Response{Status: "200 OK", StatusCode: http.StatusOK, Proto: resp.Proto, ProtoMajor: resp.ProtoMajor,
			ProtoMinor: resp.ProtoMinor, Header: h, Body: io.NopCloser(bytes.NewReader(cached.body)),
			ContentLength: int64(len(cached.body)), Request: req}, nil
	case resp.StatusCode == http.StatusOK && key != "" && resp.Header.Get("ETag") != "":
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxCachedBody+1))
		if err != nil {
			_ = resp.Body.Close()
			return nil, err
		}
		if len(body) > maxCachedBody {
			// Too large to keep: not cached, and read whole, the part already read and then the rest.
			resp.Body = struct {
				io.Reader
				io.Closer
			}{io.MultiReader(bytes.NewReader(body), resp.Body), resp.Body}
			return resp, nil
		}
		_ = resp.Body.Close()
		t.cache.put(key, &cacheEntry{etag: resp.Header.Get("ETag"), body: body, header: resp.Header.Clone()})
		resp.Body = io.NopCloser(bytes.NewReader(body))
	}
	return resp, nil
}

// belowFloor refuses a request when the credential's core limit is below the floor the job's context carries: the job stops and
// runs again at the reset instead of spending the share kept for others. GraphQL has a limit of its own and is not checked; a
// request with no floor, or before any limit is known, passes. Requests already in flight may each spend one more call.
func (t *scpTransport) belowFloor(req *http.Request) error {
	f := floor.Of(req.Context())
	if f <= 0 || t.rate == nil || strings.HasSuffix(req.URL.Path, "/graphql") {
		return nil
	}
	if left, reset := t.rate.remaining(); left < f {
		return floor.Reached{Left: left, Floor: f, Until: reset}
	}
	return nil
}

// cacheKey binds an entry to the credential (its rate book: one per token and per App installation), as GitHub's ETags depend on who
// asks. It is not the Authorization header: an installation's token changes about hourly, which would strand every entry.
func cacheKey(credential *rateBook, req *http.Request) string {
	if credential == nil {
		return "" // no credential to bind an entry to: nothing is kept
	}
	h := sha256.New()
	for _, s := range []string{fmt.Sprintf("%p", credential), req.URL.String(), req.Header.Get("Accept")} {
		h.Write([]byte(s))
		h.Write([]byte{0})
	}
	return string(h.Sum(nil))
}

type cacheEntry struct {
	etag   string
	body   []byte
	header http.Header
}

// etagCache is a bounded LRU of conditional-request entries.
type etagCache struct {
	mu    sync.Mutex
	items *lru.Cache[string, *cacheEntry]
}

// newETagCache holds answers up to max bytes of body (and a fixed cost for the rest of each entry).
func newETagCache(max int) *etagCache {
	return &etagCache{items: lru.New[string, *cacheEntry](max, func(e *cacheEntry) int { return len(e.body) + entryOverhead })}
}

func (c *etagCache) get(key string) *cacheEntry {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, _ := c.items.Get(key)
	return e
}

func (c *etagCache) put(key string, e *cacheEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items.Put(key, e)
}

// rateBook holds the last core rate-limit headers seen for one credential.
type rateBook struct {
	mu          sync.Mutex
	limit, left int
	reset       time.Time
	known       bool
}

func (r *rateBook) observe(h http.Header) {
	if res := h.Get("X-Ratelimit-Resource"); res != "" && res != "core" {
		return
	}
	limit, err1 := strconv.Atoi(h.Get("X-Ratelimit-Limit"))
	remaining, err2 := strconv.Atoi(h.Get("X-Ratelimit-Remaining"))
	reset, err3 := strconv.ParseInt(h.Get("X-Ratelimit-Reset"), 10, 64)
	if err1 != nil || err2 != nil || err3 != nil || limit <= 0 {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.limit, r.left, r.reset, r.known = limit, remaining, time.Unix(reset, 0), true
}

// fraction returns the fraction left; 1 when no limit is known or the window has reset.
func (r *rateBook) fraction() float64 {
	f, _ := r.remaining()
	return f
}

// remaining returns the fraction left and the reset time; 1 when no limit is known or the window has reset.
func (r *rateBook) remaining() (float64, time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.known || !time.Now().Before(r.reset) { // at the reset instant the window is new
		return 1, time.Time{}
	}
	return float64(r.left) / float64(r.limit), r.reset
}
