package lib

import (
	"fmt"
	"time"

	"github.com/jellydator/ttlcache/v3"
	"github.com/orsinium-labs/josh"
	"github.com/orsinium-labs/josh/headers"
	"github.com/orsinium-labs/josh/statuses"
)

type Cache = *ttlcache.Cache[string, any]

func withCache(ttl time.Duration, h josh.Handler) josh.Handler {
	// https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Cache-Control
	cacheControl := fmt.Sprintf("public, max-age=%d", int(ttl.Seconds()))

	return func(r josh.Req) josh.Resp {
		cache := josh.Must(josh.GetSingleton[Cache](r))

		josh.SetHeader(r, headers.CacheControl, cacheControl)
		key := r.Pattern
		if key == "" {
			key = r.URL.Path
		}
		cached := cache.Get(key)
		if cached != nil && !cached.IsExpired() {
			return josh.Ok(cached.Value())
		}
		// TODO: single flight
		resp := h(r)
		if resp.Status == statuses.OK {
			cache.Set(key, resp.Data, ttl)
		}
		return resp
	}
}
