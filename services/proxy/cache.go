package proxy

import (
	"context"
	"fmt"
	"net/http"

	"github.com/yourheropaul/proxy-demo/stdlib/cache"
	"github.com/yourheropaul/proxy-demo/stdlib/third-party/redis"
)

//go:generate go run github.com/dmarkham/enumer -type=CacheType -json -text -yaml -transform=snake
type CacheType int

const (
	Memory CacheType = iota
	Redis
)

const (
	HeaderYHPOriginCacheStatus = "X-YHP-Proxy-Cache-Status"
	Hit                        = "HIT"
	Miss                       = "MISS"
)

type (
	CacheConfig struct {
		StringIdentifier `yaml:",inline"`
		Type             CacheType `yaml:"type"`
		URL              string    `yaml:"url"`
	}

	CacheGetterSetter[T any] interface {
		Get(_ context.Context, key string) (v *T, age int, err error)
		Set(_ context.Context, key string, value T, ttl int) error
	}

	HTTPCacheGetterSetter CacheGetterSetter[HTTPResponseCache]
)

var NewHTTPCacheManager = CreateManager(NewHTTPCacheGetterSetter)

func NewHTTPCacheGetterSetter(cfg CacheConfig) (HTTPCacheGetterSetter, error) {
	switch cfg.Type {
	case Memory:
		return NewMemoryCache(), nil

	case Redis:
		client, err := redis.NewClient(
			redis.ClientConfig{
				URL:             cfg.URL,
				SkipInitialPing: true,
			},
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create redis cache: %s", err.Error())
		}

		return cache.NewRedis[HTTPResponseCache](client, cfg.ID()), nil
	}

	return nil, fmt.Errorf("unknown cache type: %s", cfg.Type.String())
}

func CacheMiddleware(cache HTTPCacheGetterSetter, ttl int, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cacheKey := r.URL.String()
		responseCache, age, err := cache.Get(r.Context(), cacheKey)
		if err != nil {
			w.Header().Set(HeaderYHPOriginCacheStatus, fmt.Sprintf("Error: %s", err.Error()))
			next(w, r)
			return
		}

		if responseCache != nil {
			w.Header().Set(HeaderYHPOriginCacheStatus, Hit)
			responseCache.WriteResponse(w, r, age, ttl)
			return
		}

		w.Header().Set(HeaderYHPOriginCacheStatus, Miss)

		cachedWriter := NewHTTPResponseCache()
		next(cachedWriter, r)
		cachedWriter.GenerateEtag()

		if err := cache.Set(r.Context(), cacheKey, *cachedWriter, ttl); err != nil {
			w.Header().Set(HeaderYHPOriginCacheStatus, fmt.Sprintf("Error: %s", err.Error()))
		}
		cachedWriter.WriteResponse(w, r, age, ttl)
	}
}
