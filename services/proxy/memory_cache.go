package proxy

import (
	"context"
	"runtime"

	"github.com/yourheropaul/proxy-demo/stdlib/cache"
)

type MemoryCache struct {
	*cache.TTLMap[string, HTTPResponseCache]
}

func NewMemoryCache() *MemoryCache {
	underlying := cache.NewTTLMap[string, HTTPResponseCache]()
	underlying.Start()

	m := &MemoryCache{
		TTLMap: underlying,
	}

	runtime.AddCleanup(
		m,
		func(o *cache.TTLMap[string, HTTPResponseCache]) {
			o.Stop()
		},
		underlying,
	)

	return m
}
func (m *MemoryCache) Get(_ context.Context, key string) (v *HTTPResponseCache, age int, err error) {
	if !m.Exists(key) {
		return
	}

	v0, age0 := m.TTLMap.Get(key)
	v = &v0
	age = age0
	return
}

func (m *MemoryCache) Set(_ context.Context, key string, value HTTPResponseCache, ttl int) error {
	m.TTLMap.Set(key, value, ttl)
	return nil
}
