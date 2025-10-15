package limit_r

import (
	"time"

	"go.uber.org/ratelimit"
)

type Backend string

const (
	UberBackend     Backend = "uber"
	StandardBackend Backend = "standard"
)

type Framework string

const (
	GinFramework        Framework = "gin"
	EchoFramework       Framework = "echo"
	FiberFramework      Framework = "fiber"
	ChiFramework        Framework = "chi"
	HTTPRouterFramework Framework = "httprouter"
	StandardFramework   Framework = "standard"
)

type RateLimiterConfig struct {
	Backend   Backend   // backend implementation: "uber" or "standard"
	Framework Framework // target framework adapter: "gin", "echo", "fiber", "chi", "httprouter", or "standard"
	Rate      int       // requests per second (RPS). If zero or negative, a sane default is used.
}

type RateLimiter interface {
	// Wait blocks until a request is allowed to proceed according to the configured rate.
	Wait()
}

func NewRateLimiter(config RateLimiterConfig) (RateLimiter, error) {
	// choose a sane default rate if not provided
	rate := config.Rate
	if rate <= 0 {
		rate = 100
	}

	// Select backend
	var core RateLimiter
	switch config.Backend {
	case UberBackend:
		core = createUberLimiter(rate)
	case StandardBackend:
		core = createStandardLimiter(rate)
	default:
		// treat unknown/empty as standard
		core = createStandardLimiter(rate)
	}

	// Wrap with framework adapter (all adapters delegate to core.Wait())
	switch config.Framework {
	case GinFramework:
		return createGinMiddleware(core), nil
	case EchoFramework:
		return createEchoMiddleware(core), nil
	case FiberFramework:
		return createFiberMiddleware(core), nil
	case ChiFramework:
		return createChiMiddleware(core), nil
	case HTTPRouterFramework:
		return createHttpRouterMiddleware(core), nil
	case StandardFramework:
		fallthrough
	default:
		// default to returning the core limiter (framework-agnostic)
		return core, nil
	}
}

type standardLimiter struct {
	limiter ratelimit.Limiter
}

func (s *standardLimiter) Wait() {
	// Use a token-per-interval strategy via uber/ratelimit to block until allowed.
	_ = s.limiter.Take()
}

func createStandardLimiter(rate int) RateLimiter {
	if rate <= 0 {
		rate = 100
	}
	return &standardLimiter{limiter: ratelimit.New(rate, ratelimit.WithoutSlack)}
}

type uberLimiter struct {
	limiter ratelimit.Limiter
}

func (u *uberLimiter) Wait() {
	_ = u.limiter.Take()
}

func createUberLimiter(rate int) RateLimiter {
	if rate <= 0 {
		rate = 100
	}
	// The uber backend uses the same underlying library but is kept separate for extension/customization.
	return &uberLimiter{limiter: ratelimit.New(rate, ratelimit.WithoutSlack)}
}

// compile-time check that wrappers implement the interface
var _ RateLimiter = (*standardLimiter)(nil)
var _ RateLimiter = (*uberLimiter)(nil)

// expose a no-op implementation for tests or special cases
type noopLimiter struct{}

func (n *noopLimiter) Wait()      {}
func NewNoopLimiter() RateLimiter { return &noopLimiter{} }

// Optionally expose a helper to SleepUntil to keep import of time used
var _ = time.Now
