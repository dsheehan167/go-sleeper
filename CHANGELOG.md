# Changelog

## [0.2.0](https://github.com/dsheehan167/go-sleeper/compare/v0.1.0...v0.2.0) (2026-12-06)


### Features

* add hidden player values and projections endpoints ([8a096e8](https://github.com/dsheehan167/go-sleeper/commit/8a096e8fd2ad4889e0cd657ada0a78af225eee5c))
* add hidden player values and projections endpoints ([d1d0746](https://github.com/dsheehan167/go-sleeper/commit/d1d07467e60fd79216f34b1d93d5c319d305e3f6))
* add league metadata (team_name) to User ([fb6a814](https://github.com/dsheehan167/go-sleeper/commit/fb6a81453e15d14f0c6f6d733668411305e12408))
* add per-position reception bonus fields to ScoringSettings ([735b416](https://github.com/dsheehan167/go-sleeper/commit/735b416782de95d91310df40d009fc4ba7dfa5c7))
* export Sport and TrendingType for dynamic value construction ([e704a5c](https://github.com/dsheehan167/go-sleeper/commit/e704a5c2d91bbd72fc9525d20b1ce69b81998fa9))
* export Sport and TrendingType for dynamic value construction ([937fac6](https://github.com/dsheehan167/go-sleeper/commit/937fac60b24eada9772035a1bb608ffaed9e2248))
* export TransactionType ([e4fdfa1](https://github.com/dsheehan167/go-sleeper/commit/e4fdfa1a553c2ca097b877d6c9398ca43547df6c))
* export TransactionType ([c9bde7d](https://github.com/dsheehan167/go-sleeper/commit/c9bde7dcc4ced2d345584dfe4bc48ac4ed232883))
* reception bonus scoring fields and user team name ([f42bc95](https://github.com/dsheehan167/go-sleeper/commit/f42bc958edb2ebb9fab75beb6597cac688a849cf))


### Bug Fixes

* escape caller-supplied path segments in request URLs ([a7bb921](https://github.com/dsheehan167/go-sleeper/commit/a7bb921ba42d07ac84c9948b7c883ef90e292e9b))
* escape caller-supplied path segments in request URLs ([c1a4eb8](https://github.com/dsheehan167/go-sleeper/commit/c1a4eb809b955835c99a7a7405eebb7d39100b5b))
* never return (nil, nil) from GetLeague and GetDraft, and stop swallowing a URL parse error ([5034574](https://github.com/dsheehan167/go-sleeper/commit/5034574aa6267120aad90c34790c24bca28dd181))
* never return (nil, nil) from GetLeague and GetDraft, and stop swallowing a URL parse error ([c21a4a7](https://github.com/dsheehan167/go-sleeper/commit/c21a4a78459423f326807f54627b757c6c776f00))
* return empty results instead of errors for drafts and trending ([888cec8](https://github.com/dsheehan167/go-sleeper/commit/888cec8710672641ba3241b4700855a2535c97b6))
* return empty results instead of errors for drafts and trending ([2693df9](https://github.com/dsheehan167/go-sleeper/commit/2693df9284acf5ad96c9ed36049d3754790bbc0c))
* stop NewClient panicking on fractional RateLimitRPS ([a64c396](https://github.com/dsheehan167/go-sleeper/commit/a64c396589984d1d0e15c21274bc1efcb1df538e))
* stop NewClient panicking on fractional RateLimitRPS ([cbc20c8](https://github.com/dsheehan167/go-sleeper/commit/cbc20c839f706caa0f32d505702562ef02c590e0))
* timeout bug, error formatting, type safety, and readme ([1927081](https://github.com/dsheehan167/go-sleeper/commit/192708118ef5b2418ba0ee1b1e03d4c6a2a75dc9))
* timeout bug, error formatting, type safety, and readme ([3d17c5d](https://github.com/dsheehan167/go-sleeper/commit/3d17c5d53d2703c30d2a36605c4db893cd248df9))
* timeout bug, error formatting, type safety, and readme ([d724ad4](https://github.com/dsheehan167/go-sleeper/commit/d724ad421fc5624c8079f91f6033b11c1f4280d6))


### Performance Improvements

* decode ListNFLPlayers one entry at a time ([6c98a82](https://github.com/dsheehan167/go-sleeper/commit/6c98a822cd7f45b4aad2df2258e0b1b076205575))
* decode ListNFLPlayers one entry at a time ([92ca2a0](https://github.com/dsheehan167/go-sleeper/commit/92ca2a08d23aff7aeeb7c1d5ab996bf1cd18cee1))
