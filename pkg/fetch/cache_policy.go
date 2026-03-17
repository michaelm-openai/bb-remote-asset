package fetch

import (
	"context"
	"net/http"
	"strings"
)

type cachePolicy struct {
	noStore bool
}

type cachePolicyContextKey struct{}

func withCachePolicy(ctx context.Context) (context.Context, *cachePolicy) {
	policy := &cachePolicy{}
	return context.WithValue(ctx, cachePolicyContextKey{}, policy), policy
}

func markResponseNoStore(ctx context.Context, headers http.Header) {
	if !hasCacheControlDirective(headers, "no-store") {
		return
	}
	if policy, ok := ctx.Value(cachePolicyContextKey{}).(*cachePolicy); ok {
		policy.noStore = true
	}
}

func hasCacheControlDirective(headers http.Header, directive string) bool {
	for _, value := range headers.Values("Cache-Control") {
		for _, part := range strings.Split(value, ",") {
			token := strings.TrimSpace(part)
			if token == "" {
				continue
			}
			if name, _, found := strings.Cut(token, "="); found {
				token = name
			}
			if strings.EqualFold(token, directive) {
				return true
			}
		}
	}
	return false
}
