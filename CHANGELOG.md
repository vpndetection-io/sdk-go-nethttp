# Changelog

What each release changed for you, newest first. Each line is a commit's summary, linked to its full description and diff. Releases before 2.1.2 are described by their release commits.

## 3.0.13 - 2026-12-30

### Features

- Require sdk-go v6.7.0: two more crawlers, and hide a numeric password in printed options ([`956dff8`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/956dff8c4763edc7c12cd90968e4c12ed360730e))

## 3.0.12 - 2026-12-29

### Fixes

- Require sdk-go v6.6.1: read an address written with its port, and three more crawlers ([`40ea6bc`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/40ea6bc0595728916dc0fc4227f2c9cb1355e724))
- Show OnBlocked and OnError when Options are printed ([`96b2145`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/96b2145ffd256bbfaa1ce471433283b50b80b98a))

## 3.0.11 - 2026-12-28

### Features

- Require sdk-go v6.6.0: block on how a proxy matched, and keep the key out of printed options ([`3f48561`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/3f485612ebed6c489f15ff6315aaba942583b0a3))

## 3.0.10 - 2026-12-27

### Fixes

- Require sdk-go v6.5.1: a wrong base URL is logged, and the API key stays on its own origin ([`c011086`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/c01108621e970542840021c87f9a09b75f476a1b))

## 3.0.9 - 2026-12-26

### Features

- Require sdk-go v6.5.0: a withheld crawler agent is reported, and 8 more crawlers are known ([`9b81332`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/9b81332704b177e54cda4a6cfeb7d4b247476487))

## 3.0.8 - 2026-12-25

### Features

- Require sdk-go v6.4.0: only an IP address is looked up, and 7 more crawlers are known ([`57fbc92`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/57fbc92fa102eaa6782d03b37e75cd4cae83574e))

## 3.0.7 - 2026-12-24

### Features

- Require sdk-go v6.3.0: failed lookups are logged, and a long User-Agent is cut ([`31f88b6`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/31f88b6b9391f85cf0d1298fc45d36323a2d06c9))

## 3.0.6 - 2026-12-23

### Fixes

- Require sdk-go v6.2.3: allowBots keeps public addresses only and knows 14 more crawlers; no zone in the log ([`75585b2`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/75585b2f1c694c624c15c151e2ad74a843318a0d))

## 3.0.5 - 2026-12-22

### Fixes

- Require sdk-go v6.2.2: the private-address warning is logged once ([`fc3151a`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/fc3151a7805bc57951355bf3eb6153d0fbf5ebbe))

## 3.0.4 - 2026-12-21

### Fixes

- Require sdk-go v6.2.1: a NaN term is refused when built, and AllowBots sends the agents of 71 more crawlers ([`b217f01`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/b217f01a1ad62ba3144c72601627ba98fec67968))

## 3.0.3 - 2026-12-05

### Features

- Require sdk-go v6.2.0: ISP proxies, and a spent quota logged once a minute ([`20b254d`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/20b254dad0e5d650fa972b2a9ac6e41203820d4f))

## 3.0.2 - 2026-12-04

### Fixes

- Read every X-Forwarded-For line as one list ([`761462a`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/761462a89eeff23e72da031cae0a7c32bc934780))

## 3.0.1 - 2026-11-29

### Features

- Require sdk-go v6.1.0: a capped lookup's error is a CappedError ([`878e56c`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/878e56c8b36ad4dcf267ac36da87edc3e6df4437))

## 3.0.0 - 2026-11-29

### Breaking changes

- Move the module path to /v3 ([`1327188`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/1327188fba994a007a7c5ad8b503eb786ffbee9e))
- Require sdk-go v6.0.0: a capped lookup fails open, logged once a minute ([`f7a14e3`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/f7a14e3ebebf59558b290d79c5a4c8af257b13c7))

## 2.2.9 - 2026-11-29

### Features

- Require sdk-go v5.25.0: a free key's answer without is_vpn is read, never refused ([`3658bc1`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/3658bc1c7dce93a3e3ff5d8a727850de87aa23cb))

## 2.2.8 - 2026-11-28

### Features

- Require sdk-go v5.24.0: a list of terms is any-of, an unmatchable term is refused ([`45da35a`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/45da35a93428d1b4e30a15e8dd0faccff89a1f37))

## 2.2.7 - 2026-11-27

### Fixes

- Require sdk-go v5.23.1: a bogon peer's crawler agent is no plan gap ([`301f386`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/301f3862b92bb10cd948c160e8e88428be774188))

## 2.2.6 - 2026-11-27

### Features

- Require sdk-go v5.23.0: a keyless answer without the AS's type reads ([`b8df4ca`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/b8df4ca10fa49c35ec5f4dec878469cf573136ac))

## 2.2.5 - 2026-11-26

### Fixes

- Require sdk-go v5.22.1: a condition on the verdict is no plan gap for a request that sent no agent ([`8678a5d`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/8678a5da62d898912f2ac8bfb16580f17f7d0dc8))

## 2.2.4 - 2026-11-26

### Features

- Require sdk-go v5.22.0: AllowBots sends only a crawler's User-Agent, at most four an address ([`3ed6625`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/3ed6625448f7c0e45e1b9f64b08c5c5e7524e1fe))

## 2.2.3 - 2026-11-25

### Fixes

- Require sdk-go v5.21.1: its doc comments name a paid plan, the entitlement example the Data plan ([`4ed9d2f`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/4ed9d2f035dcc7edd1c0afdf566402c2ff2d1fc7))

## 2.2.2 - 2026-11-24

### Fixes

- Require sdk-go v5.21.0: a condition on a list member matches any element ([`ae23fbe`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/ae23fbe5a973a95703cbd6aef2f207df1c556ee6))

## 2.2.1 - 2026-11-24

### Fixes

- Require sdk-go v5.20.1: a detail's first and last seen read as days ([`5511bbd`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/5511bbd58be757669081c75e25c62e3df5ada0f1))

## 2.2.0 - 2026-11-23

### Features

- AllowBots: send the visitor's user agent, and let a verified crawler through ([`5869fc4`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/5869fc4734f9acef861665ebfbe9ae72cf69689a))
- README: AllowBots, what it sends, and that a keyless client never gets a verdict ([`9300ee7`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/9300ee75e7edbdd374ecc38836361ffe9a414be4))
- Require sdk-go v5.20.0: a visitor's user agent, and AllowBots ([`13541a5`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/13541a5a9f50c773ab2b63c5a33548102f6d1f3e))

## 2.1.35 - 2026-11-22

### Features

- Require sdk-go v5.19.0: is_bot and bot, and an AS answer read whole ([`01b0414`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/01b0414832b9afd491bc6b9efaede8abafcae711))

## 2.1.34 - 2026-11-20

### Fixes

- Require sdk-go v5.18.0: the network, service, company and abuse members ([`d1ff97c`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/d1ff97c61ddbd7fb3b5149833ebf743472f48492))

## 2.1.33 - 2026-11-19

### Fixes

- Require sdk-go v5.17.1: re-pinned to spec 2026.11.18 ([`0468df3`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/0468df343a076f5bce745d089cf2e362fd54a4c8))

## 2.1.32 - 2026-11-18

### Fixes

- Require sdk-go v5.17.0: cap_reached past a paid plan's overage cap ([`01dee4a`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/01dee4a303d652d78ac0ef8df5e62987df5806da))

## 2.1.31 - 2026-11-16

### Fixes

- Require sdk-go v5.16.0: the plan's name ([`697b1cd`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/697b1cd83a40cecea8c75f47cf974ca99cca4338))

## 2.1.30 - 2026-11-14

### Fixes

- Require vpndetection v5.15.0: is_bogon on every answer, and provider_name beside each provider ([`aa62f17`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/aa62f1724b0a16ce1b0e6940aa7885838f449a59))

## 2.1.29 - 2026-11-13

### Fixes

- Require vpndetection v5.14.0: every request names the SDK in its User-Agent ([`ef35b95`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/ef35b955480a57021945c9611f5b4b78c54a00ee))

## 2.1.28 - 2026-11-11

### Fixes

- Require vpndetection v5.13.2: Unlimited, the free plan, never the Unlimited tier ([`483da45`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/483da4545eb85ac9ee7002f728c454b1d4f4ee5a))

## 2.1.27 - 2026-11-11

### Fixes

- Require vpndetection v5.13.1: the free plan's daily trial, never a trial key ([`13b92a8`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/13b92a83e46b3bbfc7412760845473894c1dda25))

## 2.1.26 - 2026-11-11

### Features

- Require vpndetection v5.13.0: trial_expired on a trial key's answers ([`4e00877`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/4e00877d367f94c31956e660ce1728ed9e4d850e))

## 2.1.25 - 2026-11-11

### Fixes

- Require vpndetection v5.12.2: the Unlimited tier and its terms ([`e2ae19a`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/e2ae19a6768116f717d6f3653383ce3c0dfeb3fb))

## 2.1.24 - 2026-11-11

### Fixes

- Require vpndetection v5.12.1: plainer words on lookups without a key ([`a3f6285`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/a3f6285621b409046031ca9db8e1d24656b126be))

## 2.1.23 - 2026-11-11

### Features

- Require vpndetection v5.12.0: a lookup without a key answers more ([`f82bd63`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/f82bd635f5b9204ab8e53fb75d791c0314211ab2))

## 2.1.22 - 2026-11-08

### Fixes

- Require sdk-go v5.11.1: the download methods keep v5.10's signatures ([`5244ede`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/5244ede13f3cdf010620bc65361c20e77ab4f9be))

## 2.1.21 - 2026-11-07

### Features

- Require sdk-go v5.11.0: downloads take the build a webhook names ([`ac406f8`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/ac406f8db652c2cf805a557fdf43b59d02d4efd4))

## 2.1.20 - 2026-10-29

### Fixes

- Require sdk-go v5.10.2: a lowercase t or z read, negative per-call retries refused ([`27024b6`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/27024b68e08094906a250cfbadc98e7d88a09102))

## 2.1.19 - 2026-10-26

### Fixes

- Require sdk-go v5.10.1: re-pinned to the 2026.10.25 spec ([`c7340cf`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/c7340cf70eb8101c98bfdbfe1b813998115d4c0b))

## 2.1.18 - 2026-10-22

### Fixes

- Require sdk-go v5.10.0: Retry-After and date-time zones, Oauth.Register ([`29c52f2`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/29c52f2425a1a330d08ee68d8a2d3a09099ff468))

## 2.1.17 - 2026-10-20

### Features

- Require sdk-go v5.9.0: lookup results carry Location and Asn ([`1ea1172`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/1ea1172264604f547351bbbf1eb889d10acf17fa))

## 2.1.16 - 2026-10-19

### Fixes

- Require sdk-go v5.8.0: num_ports and num_proxies in the pubproxy detail ([`fe19fb2`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/fe19fb2d40300f31eb27dd00b32e4ec00532572a))

## 2.1.15 - 2026-10-18

### Fixes

- Require sdk-go v5.7.0: is_pubproxy and the pubproxy detail ([`786849c`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/786849c3ff1f7eafea96e8d8d08ee56719c4aac0))

## 2.1.14 - 2026-10-17

### Features

- Require sdk-go v5.6.0: OauthMetadata carries registration_endpoint ([`cc93b20`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/cc93b204dbf1660817924017f96a5c5801b0f2d4))

## 2.1.13 - 2026-10-16

### Fixes

- Require sdk-go v5.5.3: unreadable answers retried, the key trimmed ([`0974297`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/097429762adc76b54a1e3a2d187052febc6bc4e4))

## 2.1.12 - 2026-10-10

### Fixes

- Require sdk-go v5.5.2: the spec re-pinned to 2026.10.09 ([`f332d4e`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/f332d4e71545c79c892ff31b35063123533e79d4))

## 2.1.11 - 2026-10-10

### Fixes

- Require sdk-go v5.5.1: the middleware starts with only an API key ([`29374b8`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/29374b8bfc50d55c677ed4270de674ee3df5e248))

## 2.1.10 - 2026-10-04

### Features

- Require sdk-go v5.5.0: the authorization code sign-in ([`4e16e24`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/4e16e249310c624c7c71484c50bef4977b5d2b0d))

## 2.1.9 - 2026-10-04

### Fixes

- Require sdk-go v5.4.4, re-pinned to spec 2026.10.03 ([`45c3b2f`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/45c3b2f72f418fc6c544389c716ff5e3b7f6a5cd))

## 2.1.8 - 2026-09-29

### Fixes

- Require sdk-go v5.4.3: 26 more reserved ranges are answered locally ([`bb61c6d`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/bb61c6d7b820e340ec07f51c7e85d60dbfbbf868))

## 2.1.7 - 2026-09-28

### Fixes

- Require sdk-go v5.4.2: IPv4-mapped visitors are looked up, not waved through ([`01ab295`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/01ab29544c3196beec90b0a49fd871f89230e227))

## 2.1.6 - 2026-09-28

### Fixes

- Require sdk-go v5.4.1: builds on 32-bit platforms again ([`f15da52`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/f15da52261367ce69579358b0255e85a488fc410))

## 2.1.5 - 2026-09-27

### Features

- Require sdk-go v5.4.0: OauthMetadata carries client_id_metadata_document_supported ([`6c6fb1c`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/6c6fb1c269e54b9e2810dd8006afff9fdd4c953b))

## 2.1.4 - 2026-09-27

### Fixes

- Require sdk-go v5.3.4: bounded Retry-After and poll, no doubled slash ([`63c82d3`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/63c82d39cdfddba94132ddcf88ffa6fcc18f6d94))

## 2.1.3 - 2026-09-26

### Fixes

- Require sdk-go v5.3.3: DownloadBytes no longer panics ([`389c119`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/389c119cf4cdc2101e6644ff075d541d0db95985))

## 2.1.2 - 2026-09-25

### Fixes

- Require sdk-go v5.3.2 ([`24d5825`](https://github.com/vpndetection-io/sdk-go-nethttp/commit/24d58255fd76ff9620214843dfbb1e149f016573))
