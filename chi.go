package limit_r

// createChiMiddleware returns a wrapper that can be used in a Chi handler by calling Wait() at the start of the handler.
func createChiMiddleware(limiter RateLimiter) RateLimiter {
	return &chiLimiter{limiter: limiter}
}

type chiLimiter struct {
	limiter RateLimiter
}

// Wait implements the RateLimiter interface for Chi by delegating to the core limiter.
func (c *chiLimiter) Wait() {
	c.limiter.Wait()
}
