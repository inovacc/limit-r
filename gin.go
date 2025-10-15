package limit_r

// createGinMiddleware returns a wrapper that can be used in a Gin handler by calling Wait() at the start of the handler.
func createGinMiddleware(limiter RateLimiter) RateLimiter {
	return &ginLimiter{limiter: limiter}
}

type ginLimiter struct {
	limiter RateLimiter
}

// Wait implements the RateLimiter interface for Gin by delegating to the core limiter.
func (g *ginLimiter) Wait() {
	g.limiter.Wait()
}
