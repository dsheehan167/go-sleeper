# Changelog

## [0.4.0](https://github.com/dsheehan167/go-sleeper/compare/v0.3.0...v0.4.0) (2026-12-06)


### Features

* add league metadata (team_name) to User ([03c315e](https://github.com/dsheehan167/go-sleeper/commit/03c315e8a3d36cae03d9c59e2809a7cccd8dc56a))
* add per-position reception bonus fields to ScoringSettings ([0799bd4](https://github.com/dsheehan167/go-sleeper/commit/0799bd44704565ae1e07a6a0cd6f3bacf1b747b4))
* export TransactionType ([8272a69](https://github.com/dsheehan167/go-sleeper/commit/8272a694a8434c836b796bc119e69b9928d628fb))
* export TransactionType ([26fa979](https://github.com/dsheehan167/go-sleeper/commit/26fa979a5d73309ff2d4fa30f986a8ad288fadf1))
* reception bonus scoring fields and user team name ([c142b4e](https://github.com/dsheehan167/go-sleeper/commit/c142b4ee0c3ec1000cf492987d5b93ebe85b8c5d))


### Bug Fixes

* escape caller-supplied path segments in request URLs ([8ed6dc2](https://github.com/dsheehan167/go-sleeper/commit/8ed6dc26dc6c68ef52870132207c347c32d1cb88))
* escape caller-supplied path segments in request URLs ([e9ca51c](https://github.com/dsheehan167/go-sleeper/commit/e9ca51cff0374bf16a3ffc3def09885d68c5eb98))
* never return (nil, nil) from GetLeague and GetDraft, and stop swallowing a URL parse error ([e475af7](https://github.com/dsheehan167/go-sleeper/commit/e475af73612c6f418a2d64aacefc422a98420e5c))
* never return (nil, nil) from GetLeague and GetDraft, and stop swallowing a URL parse error ([df6af53](https://github.com/dsheehan167/go-sleeper/commit/df6af5332c5e6b26c28d305503fc2f726e183859))
* return empty results instead of errors for drafts and trending ([59586a9](https://github.com/dsheehan167/go-sleeper/commit/59586a93a3a5e0d1ffebb76eee76187c56fe1972))
* return empty results instead of errors for drafts and trending ([7e134cd](https://github.com/dsheehan167/go-sleeper/commit/7e134cdc08e250e64aa975062d726630594de308))
* stop NewClient panicking on fractional RateLimitRPS ([ecc238e](https://github.com/dsheehan167/go-sleeper/commit/ecc238e624614dd202d073535544c828ed739954))
* stop NewClient panicking on fractional RateLimitRPS ([563bdda](https://github.com/dsheehan167/go-sleeper/commit/563bdda8b518168f82ab11ed9cb72189a61b9bca))


### Performance Improvements

* decode ListNFLPlayers one entry at a time ([49b512c](https://github.com/dsheehan167/go-sleeper/commit/49b512c7c94bf414f9696b80b3b7826f519f25bb))
* decode ListNFLPlayers one entry at a time ([638042d](https://github.com/dsheehan167/go-sleeper/commit/638042d514da75cb02ac20c9c4aa9092c4797363))
