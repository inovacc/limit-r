package limit_r

// createFiberMiddleware returns a wrapper that can be used in a Fiber handler by calling Wait() at the start of the handler.
func createFiberMiddleware(limiter RateLimiter) RateLimiter {
	return &fiberLimiter{limiter: limiter}
}

type fiberLimiter struct {
	limiter RateLimiter
}

// Wait implements the RateLimiter interface for Fiber by delegating to the core limiter.
func (f *fiberLimiter) Wait() {
	f.limiter.Wait()
}
