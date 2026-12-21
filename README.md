# [<img src="https://s3.vpndetection.io/vpndetection-public/brand/mark.svg" alt="VPNDetection" height="28"/>](https://vpndetection.io/?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-nethttp) VPNDetection net/http Middleware

[![Go Reference](https://pkg.go.dev/badge/github.com/vpndetection-io/sdk-go-nethttp/v3.svg)](https://pkg.go.dev/github.com/vpndetection-io/sdk-go-nethttp/v3)
[![license](https://img.shields.io/github/license/vpndetection-io/sdk-go-nethttp.svg)](LICENSE)

The official `net/http` middleware for the [VPNDetection](https://vpndetection.io/?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-nethttp) API: it checks each visitor's IP for VPN, Tor and proxy use, and can block them with a 403.

It classifies the visitor behind each request as VPN, residential proxy, Tor, hosting, CDN or relay, and puts the answer on the request context. Blocking is opt-in.

Anything that takes a `func(http.Handler) http.Handler` works with this: the standard library, [chi](https://github.com/go-chi/chi), [gorilla/mux](https://github.com/gorilla/mux), and echo through `echo.WrapMiddleware`. Gin has its own handler type and its own package, [sdk-go-gin](https://github.com/vpndetection-io/sdk-go-gin).

## Getting Started

```bash
go get github.com/vpndetection-io/sdk-go-nethttp/v3
```

Requires Go 1.26 or newer.

**Start with a free API key**, no card needed: create one in the [console](https://app.vpndetection.io/?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-nethttp) and pass it in. A free key returns the core fields on its organization's quota, with `is_vpn` and Tor and relay detection among them. Past the quota, the lookup fails with `quota_exceeded` until the quota resets ([below](#when-a-lookup-fails)). A paid plan answers more fields, each plan its own set ([pricing](https://vpndetection.io/pricing?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-nethttp)): among them the hosting, CDN and proxy flags, the provider behind each flag, `is_bot` (whether an automated client such as a search engine's crawler uses the address), `bot`, whose bot it is and whether its operator vouches for the address, and the AS's `type`. A field your plan does not answer is absent from the answer.

```go
package main

import (
    "fmt"
    "net/http"
    "os"

    vpndetectionhttp "github.com/vpndetection-io/sdk-go-nethttp/v3"
    vpndetection "github.com/vpndetection-io/sdk-go/v6"
    "github.com/vpndetection-io/sdk-go/v6/middleware"
)

func main() {
    guard := vpndetectionhttp.Must(vpndetectionhttp.Options{
        Options: middleware.Options[*http.Request]{
            APIKey: os.Getenv("VPNDETECTION_API_KEY"),
        },
    })

    mux := http.NewServeMux()
    mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        lookup := vpndetectionhttp.FromContext(r.Context())
        if lookup.Result != nil && vpndetection.BoolValue(lookup.Result.IsVpn) {
            fmt.Fprintln(w, "Hello, VPN user")
            return
        }
        fmt.Fprintln(w, "Hello")
    })

    http.ListenAndServe(":8080", guard(mux))
}
```

By default nothing is blocked. Every request gets a `Lookup` on its context and your own code decides what to do with it, since whether a VPN visitor is a problem depends on what they're doing.

`Must` panics on a misconfiguration, which suits a package-level variable. `New` returns the error instead.

## Blocking

Set a `BlockCondition` and a matching request is answered with `403` and never reaches your handlers.

```go
Options: middleware.Options[*http.Request]{
    APIKey:         os.Getenv("VPNDETECTION_API_KEY"),
    BlockCondition: middleware.Conditions{{"is_vpn": true}},
},
```

A condition is written in the shape of a result, keyed by the same names the API uses, and only the members you name are considered. That lets it reach the evidence, not just the flags:

```go
// one provider
middleware.Conditions{{"is_vpn": true, "vpn": middleware.BlockCondition{"provider": "nordvpn"}}}

// a numeric threshold
middleware.Conditions{{"resproxy": middleware.BlockCondition{"hits": vpndetectionhttp.Gte(5)}}}

// any of these
middleware.Conditions{{"vpn": middleware.BlockCondition{
    "confidence": vpndetectionhttp.AnyOf("high", "medium"),
}}}

// a bot, on a plan that answers it
middleware.Conditions{{"is_bot": true}}

// a list is OR
middleware.Conditions{{"is_tor": true}, {"is_resproxy": true}}
```

Values are matched by equality, strings without regard to case. `AnyOf` means any-of. `Gte`, `Gt`, `Lte` and `Lt` compare numbers and chain into a range (`Gte(5).Lt(100)`); every bound you give must hold. A member the answer holds as a list (`web`, `pubproxy.protocols`, `bittorrent.clients`, `bot.agents`, `bot.categories`) is never matched, so block on its flag alone (`is_bot`). Members set to `false` or `nil` are ignored, so a condition states the signals you act on; one that constrains nothing would match every request, and is refused when the middleware is built rather than silently blocking all your traffic.

### Let a verified crawler through

`AllowBots` sends a request's own `User-Agent` header with its lookup when it names a crawler, and a request whose answer verifies that agent, Googlebot from one of Google's own addresses, is never refused, whatever the condition matches. The answer is still on the context, its verdict in `lookup.Result.UserAgent`:

```go
Options: middleware.Options[*http.Request]{
    APIKey:         os.Getenv("VPNDETECTION_API_KEY"),
    BlockCondition: middleware.Conditions{{"is_hosting": true}},
    AllowBots:      true,
},
```

Not every plan answers the verdict ([pricing](https://vpndetection.io/pricing?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-nethttp)): on a key whose plan does not, no crawler is let through, and the middleware warns once. With `AllowBots` on, a condition can refuse a crawler forging its agent: `middleware.Conditions{{"user_agent": middleware.BlockCondition{"verdict": "spoofed"}}}`. It is off by default; off, no agent is sent, and the cache holds one answer per address rather than one per address and agent. Any other agent, or none, is not sent, since its verdict could only be `not_bot`. One address is looked up with at most four crawler agents an hour: past those its lookup sends none, and a request passes as a crawler only where the answer's `Bot.Verified` is true.

Replace the refusal with `OnBlocked`:

```go
OnBlocked: func(w http.ResponseWriter, r *http.Request, lookup *middleware.Lookup) {
    http.Error(w, "VPN not allowed", http.StatusForbidden)
},
```

## Where the client address comes from

Get this setting right, or none of the above works.

By default the middleware uses `r.RemoteAddr`, with the port stripped. **`net/http` has no trusted-proxy setting**, so that is the socket peer and nothing else. If your app sits behind nginx, a load balancer, or a CDN, every visitor arrives wearing your proxy's address, and that is the address that gets checked: VPN visitors pass unnoticed, and if it is a hosting address, a hosting rule blocks everyone. nginx on the same machine is `127.0.0.1` and a load balancer usually has a private address, which the middleware answers locally without a lookup, flagging nobody and logging a warning.

For an edge that writes the address into its own header, name the header:

```go
IPSelector: vpndetectionhttp.HeaderIPSelector("CF-Connecting-IP"),  // or True-Client-IP
```

That header is read from every connection, whatever your proxy settings, so name it only when your edge is the one way in: let only its published address ranges reach the app, or have your own proxy drop the header from every other connection. Otherwise a visitor who reaches the app directly picks the address that gets looked up.

`XFFIPSelector(0)` reads the left-most `X-Forwarded-For` entry. The left-most entry is whatever the caller sent, since proxies append to that header, so trust it only when an edge you control overwrites it. If you know how many proxies sit in front, count from the right instead: `XFFIPSelector(1)` is the address your nearest proxy saw.

Anything else, pass your own function. It receives the request and returns an address:

```go
IPSelector: func(r *http.Request) string { return r.Header.Get("X-Real-IP") },
```

If the address resolves to a private one, the middleware says so once through its logger. That is expected on localhost and is the signal to fix your configuration anywhere else.

## When a lookup fails

The request is let through, and the reason is on `Lookup.Err`. Our outage should not become yours, so a network failure, an exhausted quota or a rejected key all fail open.

```go
lookup := vpndetectionhttp.FromContext(r.Context())
if lookup.Err != nil {
    slog.Warn("vpndetection unavailable", "err", lookup.Err)
}
```

Set `FailClosed: true` to block instead. Private addresses are answered locally and never fail, so this will not lock you out in development.

**A spent quota is a failed lookup.** A key whose organization has spent its quota is refused by the API with a `429`, which the base library returns as a `quota_exceeded` error until the quota resets. The request is let through with nothing attached but that error (`Lookup.Result` is nil, `Lookup.Err` is the error, and no `BlockCondition` is evaluated), and `FailClosed` refuses it as any failed lookup. Each `quota_exceeded` is logged, at error level, naming `quota_exceeded`, at most once a minute per middleware, so a site whose key ran out sees it. An answer whose `cap_reached` is true (none is today) fails the same way and shares that line.

## Cost and latency

Answers are cached per middleware for an hour, so a returning visitor costs nothing, and private addresses never leave the process. A cache miss is one request to our API, bounded at 2500 ms by default and not retried: on a request path, failing open fast beats holding a visitor while we retry. Change either with `Timeout` and `Retries` in the options, not on a client: the middleware sets both on every lookup it makes. The cache is sized on a client you build yourself (`vpndetection.WithCache`) and pass as `Client`.

Wrap the routes that matter rather than the whole server, or skip what you do not care about:

```go
Skip: func(r *http.Request) bool { return strings.HasPrefix(r.URL.Path, "/static") },
```

If you already hold a `vpndetection.Client`, pass it as `Client` and the middleware will share it rather than building a second cache.

Beyond a few million distinct visitors a day, stop calling the API per request: [download the dataset](https://vpndetection.io/?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-nethttp#databases) and look addresses up locally instead.

## Absent is not false

A free key's answer leaves out `IsBot`, `IsHosting`, `IsCdn`, the five proxy flags (`IsResproxy`, `IsDcproxy`, `IsMobproxy`, `IsIspproxy` and `IsPubproxy`) and the carrier, satellite, SSH, SMTP, web, DNS resolver and BitTorrent flags, the AS's `Type`, and of the detail behind each flag it answers only Tor's and relay's. A field your plan does not include is a nil pointer, which means "not in your plan" rather than "checked, and no". `IsVpn` and `Asn.Type` are pointers too, and nil where the answer leaves them out, so an absent one never reads as "not a VPN".

```go
vpndetection.BoolValue(lookup.Result.IsHosting)  // when you only want the flag
```

A `BlockCondition` naming a member your plan does not serve can never match, so the middleware warns once instead of failing silently. Set `OnMissingField: middleware.MissingFieldError` to make it an error. A condition on `is_bot`, `asn.type` or `is_vpn` is reported missing where the answer lacks it, never matched.

## Other Libraries

There are official VPNDetection client libraries available for many languages including PHP, Python, Go, Java, Ruby, and many popular frameworks such as Django, Rails, and Laravel. See our GitHub at https://github.com/vpndetection-io for more.

## About VPNDetection

VPN Detection API: Accurate anonymity detection identifying VPNs, residential proxies, hosting servers, Tor nodes, CDNs, relays and more.

[<picture><source media="(prefers-color-scheme: dark)" srcset="https://s3.vpndetection.io/vpndetection-public/brand/logo-dark.svg"><img src="https://s3.vpndetection.io/vpndetection-public/brand/logo.svg" alt="VPNDetection" height="40"/></picture>](https://vpndetection.io/?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-nethttp)

## License

This project is licensed under the [MIT License](LICENSE).
