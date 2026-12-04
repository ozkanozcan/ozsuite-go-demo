package blog

import (
	"context"
	"strings"
	"sync/atomic"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/cache"
)

// StoreName is the cache store the blog's query cache uses.
const StoreName = "blogcache"

// Cache is a package that registers the "blogcache" store: a memory store that
// counts the reads of cached query results, so a page can say whether a query
// was served from the cache. querycache is pointed at it with
// querycache.Configure.
type Cache struct {
	store *countingStore
}

// NewCache returns the package.
func NewCache() *Cache { return &Cache{} }

// Register adds the store and the package as a service.
func (c *Cache) Register(app *laravel.Registrar) error {
	c.store = &countingStore{MemoryStore: cache.NewMemoryStore()}
	app.CacheStore(StoreName, c.store)
	app.Services(c)

	return nil
}

// CacheOf returns the Cache of the application that ctx carries.
func CacheOf(ctx context.Context) *Cache { return laravel.ServicesOf[*Cache](ctx) }

// Totals are the reads and writes of cached query results since the
// application started.
type Totals struct {
	Hits, Misses, Stored int64
}

// Totals returns the counters of the store.
func (c *Cache) Totals() Totals {
	return Totals{Hits: c.store.hits.Load(), Misses: c.store.misses.Load(), Stored: c.store.stored.Load()}
}

// Probe counts the cached reads made with the context Track returned.
type Probe struct {
	hits, misses atomic.Int64
}

// Hit reports whether the tracked reads found their result in the cache.
func (p *Probe) Hit() bool { return p.hits.Load() > 0 && p.misses.Load() == 0 }

type probeKey struct{}

// Track returns a context whose cached query reads are counted in the probe.
func (c *Cache) Track(ctx context.Context) (context.Context, *Probe) {
	p := &Probe{}

	return context.WithValue(ctx, probeKey{}, p), p
}

// countingStore counts the reads of result entries. The tag ids the query
// cache keeps next to them are not results and are skipped.
type countingStore struct {
	*cache.MemoryStore
	hits, misses, stored atomic.Int64
}

func isTag(key string) bool { return strings.Contains(key, "tag:") }

func (s *countingStore) Get(ctx context.Context, key string) ([]byte, error) {
	value, err := s.MemoryStore.Get(ctx, key)
	if err != nil || isTag(key) {
		return value, err
	}
	probe, _ := ctx.Value(probeKey{}).(*Probe)
	if value == nil {
		s.misses.Add(1)
		if probe != nil {
			probe.misses.Add(1)
		}
	} else {
		s.hits.Add(1)
		if probe != nil {
			probe.hits.Add(1)
		}
	}

	return value, nil
}

func (s *countingStore) Put(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	if !isTag(key) {
		s.stored.Add(1)
	}

	return s.MemoryStore.Put(ctx, key, value, ttl)
}
