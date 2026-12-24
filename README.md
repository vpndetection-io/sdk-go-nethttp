# [<img src="https://s3.vpndetection.io/vpndetection-public/brand/mark.svg" alt="VPNDetection" height="28"/>](https://vpndetection.io/?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-nethttp) VPNDetection net/http Middleware

[![Go Reference](https://pkg.go.dev/badge/github.com/vpndetection-io/sdk-go-nethttp/v3.svg)](https://pkg.go.dev/github.com/vpndetection-io/sdk-go-nethttp/v3)
[![license](https://img.shields.io/github/license/vpndetection-io/sdk-go-nethttp.svg)](LICENSE)

Go middleware for `net/http` that looks each visitor up and puts the answer in the request's context, for any router that takes a handler. It says whether they come from a VPN, Tor, a proxy or a privacy relay, using the [VPNDetection](https://vpndetection.io/?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-nethttp) API. For Gin there is [a package of its own](https://github.com/vpndetection-io/sdk-go-gin).

## Getting Started

```bash
go get github.com/vpndetection-io/sdk-go-nethttp/v3
```

It needs Go 1.26 or newer, and an API key in `VPNDETECTION_API_KEY` ([make a free one](https://app.vpndetection.io/auth/signup?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-nethttp), no card needed).

This server takes files from people who have no account, which is also how a stranger gets you to host something you'd rather not. It refuses Tor before the handler runs, and the handler asks people on a VPN to confirm an email address first:

```go
package main

import (
    "log"
    "log/slog"
    "net/http"
    "os"

    vpndetectionhttp "github.com/vpndetection-io/sdk-go-nethttp/v3"
    vpndetection "github.com/vpndetection-io/sdk-go/v6"
)

func share(w http.ResponseWriter, r *http.Request) {
    visitor := vpndetectionhttp.FromContext(r.Context())
    switch {
    case visitor == nil || visitor.Result == nil: // no answer, so record: take the file, log why
        slog.Warn("upload not checked", "visitor", visitor)
    case vpndetection.BoolValue(visitor.Result.IsRelay):
        // allow: an iPhone, or somebody at work
    case vpndetection.BoolValue(visitor.Result.IsVpn): // ask
        http.Error(w, "Confirm your email address, then send the file again.", http.StatusForbidden)
        return
    }
    w.WriteHeader(http.StatusCreated) // save r.Body here
}

func main() {
    var options vpndetectionhttp.Options
    options.APIKey = os.Getenv("VPNDETECTION_API_KEY")
    options.BlockCondition = vpndetectionhttp.Conditions{{"is_tor": true}}
    check := vpndetectionhttp.Must(options)

    mux := http.NewServeMux()
    mux.Handle("POST /files", check(http.HandlerFunc(share)))
    log.Fatal(http.ListenAndServe(":8080", mux))
}
```

**Keep the first case.** Once your quota is used, `Result` is `nil`, and a handler that goes straight to `visitor.Result.IsVpn` panics on every upload. `visitor` itself is `nil` where the check isn't mounted, as in a test that calls `share` directly. `Must` panics too, at startup, if the options make no sense, and `New` returns the error instead.

## Behind a proxy, name the header

`net/http` knows one address, the one that connected (`r.RemoteAddr`), and has no setting for a proxy you trust. So with nginx on the same machine, every visitor is `127.0.0.1`, a private address that can't be a VPN. Nobody is flagged, and the log says once that it `resolved the client address as 127.0.0.1` (or `::1`). That's right on your laptop. On a server it means nobody is being checked. Behind a CDN you don't even get the warning, since the address is public and everyone is judged as the CDN's own server. Name the header that holds the visitor's address:

```go
// nginx, with: proxy_set_header X-Real-IP $remote_addr;
options.IPSelector = vpndetectionhttp.HeaderIPSelector("X-Real-IP")

// A load balancer that adds the visitor to the end of X-Forwarded-For
options.IPSelector = vpndetectionhttp.XFFIPSelector(1)

// Cloudflare
options.IPSelector = vpndetectionhttp.HeaderIPSelector("CF-Connecting-IP")
```

The number is how many proxies you have. Count them exactly: ask for more entries than the header holds and you get the first one, which the visitor can write. All three believe their header on every connection, so make the proxy the only way in, by listening on `127.0.0.1` or with a firewall that admits nobody else. [The visitor's address](https://docs.vpndetection.io/get-started/visitor-address?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-nethttp) covers longer chains.

## Mount it in chi, gorilla/mux or echo

`check` is a `func(http.Handler) http.Handler`, so it goes wherever your router takes one:

```go
router.With(check).Post("/files", share)              // chi, one route
subrouter.Use(check)                                  // gorilla/mux, a group of them
e.POST("/files", upload, echo.WrapMiddleware(check))  // echo; use c.Request().Context() in the handler
```

If chi already works out the visitor's address, which it can from 5.3 on, use what it found (`middleware` is chi's own package here):

```go
router.Use(middleware.ClientIPFromXFF("10.0.0.0/8"))
options.IPSelector = func(r *http.Request) string { return middleware.GetClientIP(r.Context()) }
```

Take chi's older `RealIP` out, though. It overwrites `r.RemoteAddr` from a header anyone can send, and this middleware would then check whatever address the visitor made up.

Mount the check on the routes where the answer changes something, so that every other page costs no lookup and makes nobody wait. Build it once and use the same `check` on all of them, since the answers it remembers are kept inside it.

## Refuse more than Tor

`BlockCondition` is written in the shape of an answer, with the API's own field names. A visitor whose answer fits gets a `403` with `{"error":"access denied"}`, and your handler never runs:

```go
// Tor, or any VPN
vpndetectionhttp.Conditions{{"is_tor": true}, {"is_vpn": true}}

// A datacenter proxy that was seen on at least half of the last 90 days
vpndetectionhttp.Conditions{{"dcproxy": vpndetectionhttp.BlockCondition{
    "hits_days_pct": vpndetectionhttp.Gte(50),
}}}

// An address that GPTBot or ClaudeBot crawls from
vpndetectionhttp.Conditions{{"bot": vpndetectionhttp.BlockCondition{
    "agents": vpndetectionhttp.AnyOf("GPTBot", "ClaudeBot"),
}}}
```

Inside one pair of braces everything has to match, and of several pairs any one is enough. `agents` holds a list in the answer too, where one match will do. For numbers there are `Gte`, `Gt`, `Lte` and `Lt`, and `Gte(50).Lt(90)` is a range.

There's no way to write an exception, because a `false` is ignored: `{"is_hosting": true, "is_relay": false}` refuses every server. Many iPhones come from one, since that's where iCloud Private Relay runs, and some of its addresses turn up in residential proxy networks too. So a rule about servers or residential proxies goes in the handler, below the relay case.

The last two conditions need a [paid plan that answers those fields](https://vpndetection.io/pricing?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-nethttp). On any other key they never match, and a warning in the log names them. The same goes for a detail your plan leaves out of an object it does answer, such as `vpn.confidence`.

To answer in your own words, set `OnBlocked`. It runs in place of your handler and has to write the response:

```go
options.OnBlocked = func(w http.ResponseWriter, r *http.Request, visitor *vpndetectionhttp.Lookup) {
    http.Error(w, "We don't take files over Tor.", http.StatusForbidden)
}
```

## Refuse servers, but not Googlebot

The pages that show those files draw scrapers, and scrapers run on servers. So does Googlebot, and a rule on `is_hosting` shuts out both. Set `options.AllowBots = true`, and the user agent of anything that calls itself a crawler is looked up along with its address. Then the order in that page's handler is this:

```go
case vpndetection.BoolValue(visitor.Result.IsRelay):
    // allow
case visitor.Result.UserAgent != nil && visitor.Result.UserAgent.Verdict == vpndetection.VerdictVerified:
    // allow: the crawler's owner vouches for this address
case vpndetection.BoolValue(visitor.Result.IsHosting):
    http.Error(w, "This page isn't open to servers.", http.StatusForbidden)
    return
```

A crawler whose claim holds gets past any `BlockCondition` as well. All of this takes a plan that answers both `is_hosting` and `user_agent`. On a plan with the first alone, the real Googlebot is refused with everyone else.

## When no answer comes

The file still arrives. Your handler runs with a `nil` `Result` and the reason in `Err`, and the condition is skipped, so Tor gets in as well. With `options.FailClosed = true` it's the other way around, and a visitor nobody could check is refused.

The middleware writes failures to the log by itself, each sort once a minute at most: a used-up quota or a refused key as an error, and a timeout, a network failure, a rate limit or a server error as a warning. Your handler can record each visitor who got through unchecked, as `share` does. If the log says `unauthorized` or `forbidden`, the key was refused, and nobody is checked until you fix it.

## What a visitor waits for

The first request from an address waits for a lookup, and the answer is then kept for an hour. A lookup gets 2.5 seconds and no second try. One that needs longer still finishes, and its answer is there for the visitor's next request. It remembers 10,000 addresses, and a busier site can pass a client built with a larger `vpndetection.WithCache` as `options.Client`. With millions of different visitors a day you may prefer [a database on your own disk](https://docs.vpndetection.io/get-started/api-or-database?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-nethttp).

## Test it without a proxy or a VPN

`httptest.NewRequest` comes from `192.0.2.1`, an address set aside for examples, so your existing tests cost no lookups and refuse nobody. To see a refusal, come from a Tor node:

```go
func TestTorIsRefused(t *testing.T) {
    r := httptest.NewRequest("POST", "/files", nil)
    r.RemoteAddr = "109.70.100.1:4000"
    w := httptest.NewRecorder()
    handler.ServeHTTP(w, r) // your mux, with the check mounted
    if w.Code != http.StatusForbidden {
        t.Errorf("a Tor node got %d", w.Code)
    }
}
```

The test needs your key and spends a lookup. Try `168.222.67.123` as well, an ExpressVPN server in Istanbul, and `130.41.255.20`, where offices on Prisma Access come out. That one should get in.

## Options

| Field | What it's for | If you leave it out |
| --- | --- | --- |
| `APIKey` | your key | |
| `Client` | a `*vpndetection.Client` you already have, so that both share one cache; `APIKey` is then ignored | the middleware makes its own |
| `BlockCondition` | who gets a `403` | nobody |
| `OnBlocked` | your own refusal | a short JSON body |
| `IPSelector` | where the visitor's address is | `r.RemoteAddr` |
| `Skip` | requests to leave alone; `FromContext` is `nil` for them | none |
| `AllowBots` | let a verified crawler past any condition | off |
| `FailClosed` | refuse when no answer comes | off |
| `OnMissingField` | what to do about a condition your plan can't match: `MissingFieldWarn`, `MissingFieldError` or `MissingFieldIgnore`, from `sdk-go/v6/middleware` | warn, once |
| `OnError` | the response to a request that `MissingFieldError` stops | a `500` |
| `Timeout` | the longest a visitor waits for the lookup | 2.5 seconds |
| `Retries` | further tries, as a pointer: `new(1)` | none |
| `Logger` | a `*slog.Logger` for the middleware's log lines | `slog.Default()` |
| `BaseURL` | a stub of the API, for your tests | the API |

## Fields your plan leaves out

Such a field is `nil`, and `BoolValue` makes that `false`, although nobody checked. [Plans and fields](https://docs.vpndetection.io/get-started/plans-and-fields?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-nethttp#a-missing-field-is-not-false) says which rule needs which plan.

## Other Libraries

There are official VPNDetection client libraries available for many languages including PHP, Python, Go, Java, Ruby, and many popular frameworks such as Django, Rails, and Laravel. See our GitHub at https://github.com/vpndetection-io for more.

## About VPNDetection

VPN Detection API: Accurate anonymity detection identifying VPNs, residential proxies, hosting servers, Tor nodes, CDNs, relays and more.

[<picture><source media="(prefers-color-scheme: dark)" srcset="https://s3.vpndetection.io/vpndetection-public/brand/logo-dark.svg"><img src="https://s3.vpndetection.io/vpndetection-public/brand/logo.svg" alt="VPNDetection" height="40"/></picture>](https://vpndetection.io/?utm_source=readme&utm_medium=referral&utm_campaign=sdk-go-nethttp)

## License

This project is licensed under the [MIT License](LICENSE).
