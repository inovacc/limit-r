limit-r: Framework-agnostic rate limiter with simple adapters

Overview
limit-r provides a tiny, framework-agnostic rate limiter and a small factory that returns an adapter suitable for your web framework. Under the hood it uses Uber's ratelimit implementation to smooth requests at a fixed Requests-Per-Second (RPS) rate.

The limiter is intentionally simple: it exposes a single method Wait(), which blocks until the next request is allowed. You can call Wait() at the beginning of a handler (or inside a middleware) to enforce a global, in-process request rate.

Features
- Framework-agnostic core interface (Wait()).
- Factory to create a limiter and wrap it for: Gin, Echo, Fiber, Chi, and HttpRouter (as simple wrappers that delegate to the core limiter).
- Choice of backend ("standard" and "uber" currently behave the same; separated for future customization).
- Zero-dependency integration with frameworks (adapters don’t import the frameworks; you call Wait() in your handlers/middlewares).

Install

Go 1.24+

go get github.com/inovacc/limit-r

Quick start (standard usage without a specific framework)

````go
package main

import (
    "fmt"
    "net/http"
    lr "github.com/inovacc/limit-r"
)

func main() {
    limiter, err := lr.NewRateLimiter(lr.RateLimiterConfig{
        Backend:   lr.StandardBackend,
        Framework: lr.StandardFramework,
        Rate:      50, // 50 requests per second
    })
    if err != nil {
        panic(err)
    }

    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        limiter.Wait() // block until this request is allowed
        _,_=fmt.Fprintln(w, "Hello, rate-limited world!")
    })

    if err := http.ListenAndServe(":8080", nil); err != nil {
        panic(err)
    }
}
````

Using with Gin

Note: This project doesn’t import Gin directly. You call Wait() at the top of your handler (or inside your own middleware function) to apply the rate limit.

````go
r := gin.Default()
limiter, err := limit_r.NewRateLimiter(limit_r.RateLimiterConfig{
    Backend:   limit_r.UberBackend,
    Framework: limit_r.GinFramework, // returns a wrapper, but you still call Wait()
    Rate:      100,
})
if err != nil {
    panic(err)
}

r.GET("/", func(c *gin.Context) {
    limiter.Wait()
    c.String(200, "OK")
})
````

Using with Echo

````go
e := echo.New()
limiter, err := limit_r.NewRateLimiter(limit_r.RateLimiterConfig{
    Backend:   limit_r.StandardBackend,
    Framework: limit_r.EchoFramework,
    Rate:      100,
})
if err != nil {
    panic(err)
}

e.GET("/", func(c echo.Context) error {
    limiter.Wait()
    return c.String(200, "OK")
})

e.Start(":8080")
````

Using with Fiber

````go
app := fiber.New()
limiter, err := limit_r.NewRateLimiter(limit_r.RateLimiterConfig{
    Backend:   limit_r.StandardBackend,
    Framework: limit_r.FiberFramework,
    Rate:      200,
})
if err != nil {
    panic(err)
}

app.Get("/", func(c *fiber.Ctx) error {
    limiter.Wait()
    return c.SendString("OK")
})

app.Listen(":8080")
````

Using with Chi

````go
r := chi.NewRouter()
limiter, err := limit_r.NewRateLimiter(limit_r.RateLimiterConfig{
    Backend:   limit_r.UberBackend,
    Framework: limit_r.ChiFramework,
    Rate:      75,
})
if err != nil {
    panic(err)
}

r.Get("/", func(w http.ResponseWriter, r *http.Request) {
    limiter.Wait()
    w.Write([]byte("OK"))
})
````

Using with HttpRouter

````go
router := httprouter.New()
limiter, err := limit_r.NewRateLimiter(limit_r.RateLimiterConfig{
    Backend:   limit_r.StandardBackend,
    Framework: limit_r.HTTPRouterFramework,
    Rate:      120,
})
if err != nil {
    panic(err)
}

router.GET("/", func(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
    limiter.Wait()
    w.Write([]byte("OK"))
})
````

Design notes
- Wait() blocks. This means requests will be smoothed to the configured rate rather than immediately rejected. If you prefer to return 429 Too Many Requests instead of waiting, you can extend the interface with an Allow() bool method and adjust your handlers accordingly. The current design keeps the surface minimal and consistent across frameworks.
- Backends: Both “standard” and “uber” use Uber’s ratelimit under the hood for now. The separation allows future customization or swap-in alternatives.
- Scope: This limiter is in-process and global to your application instance. To rate limit per IP, per user, or distribute limits across instances, you’ll need to add keys or use a distributed store; those are out of scope for this minimal package.

API reference

````go
// NewRateLimiter creates a new limiter. Unknown/empty fields use safe defaults.
func NewRateLimiter(cfg RateLimiterConfig) (RateLimiter, error)

// RateLimiter blocks until allowance is available.
type RateLimiter interface {
    Wait()
}

// RateLimiterConfig selects a backend, target framework adapter and rate.
type RateLimiterConfig struct {
    Backend   Backend
    Framework Framework
    Rate      int // RPS, default 100 if <= 0
}
````

Supported frameworks
- Standard (no framework)
- Gin
- Echo
- Fiber
- Chi
- HttpRouter

License
MIT