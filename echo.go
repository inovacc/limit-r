package limit_r

// createEchoMiddleware returns a wrapper that can be used in an Echo handler by calling Wait() at the start of the handler.
func createEchoMiddleware(limiter RateLimiter) RateLimiter {
	return &echoLimiter{limiter: limiter}
}

type echoLimiter struct {
	limiter RateLimiter
}

// Wait implements the RateLimiter interface for Echo by delegating to the core limiter.
func (e *echoLimiter) Wait() {
	e.limiter.Wait()
}
