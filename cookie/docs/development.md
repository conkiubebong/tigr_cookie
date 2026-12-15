# Development

The `tests/` folder is in the repository, not in the installed package. Run these commands from the repository root.

## Tests

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1 -Daomai path\to\daomai.exe -UrlPath path\to\tigr_url
```

The test run (`--strict`) compares:

- `Set-Cookie` parsing with output recorded from Rust `cookie` 0.18.4: 36 lines, 1 difference (`=novalue`, which 6265bis keeps as a nameless cookie and the crate rejects);
- jar behaviour with Go `net/http/cookiejar`: 35 lookups over 10 scenarios, identical. Go's `String()` quoting is not compared, and Go's behaviour for `[::1]` set through a URL with a port is not mirrored (Go keys it differently);
- RFC 6265 dates, the public suffix algorithm, SameSite, prefixes and expiry.

The programs that generate the recorded Rust and Go output are in `tests/tools/`.

## Public Suffix List conformance

`tests/psl_full.tg` is a separate run against the real list and `test_psl.txt` from publicsuffix/list. Both are kept outside the repository; the file header says where to put them. All 78 checks passed with the list as downloaded on 2026-12-15.

## Benchmark

`tests/benchmarks/bench_cookie.tg` sets 3000 `Set-Cookie` headers (with URL parsing) and does 1000 `Cookie` header lookups over 50 cookies. On Windows x64 a native build took 0.8 s on its first run and 0.25 s on later runs, including start-up.

## References

The module is implemented from RFC 6265 and the 6265bis draft. The jar logic is compared against Go `net/http/cookiejar` (BSD-3-Clause) and the parser against Rust `cookie` 0.18.4 (MIT or Apache-2.0, see [LICENSE-UPSTREAM](../LICENSE-UPSTREAM)). Both serve as references and generators of expected output; no code is copied. The Public Suffix List algorithm is implemented from the publicsuffix.org specification.
