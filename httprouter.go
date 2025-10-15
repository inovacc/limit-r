package limit_r

// createHttpRouterMiddleware returns a wrapper that can be used in an HttpRouter handler by calling Wait() at the start of the handler.
func createHttpRouterMiddleware(limiter RateLimiter) RateLimiter {
	return &httpRouterLimiter{limiter: limiter}
}

type httpRouterLimiter struct {
	limiter RateLimiter
}

// Wait implements the RateLimiter interface for HttpRouter by delegating to the core limiter.
func (h *httpRouterLimiter) Wait() {
	h.limiter.Wait()
}
