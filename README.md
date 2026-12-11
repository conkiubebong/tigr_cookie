# tigr-cookie

Cookies for Tigr: Set-Cookie and Cookie header parsing, serialization, the RFC 6265 date parser, a Public Suffix List matcher, and a cookie jar that follows RFC 6265 and the 6265bis additions (SameSite, Secure and `__Host-` prefixes). Pure Tigr; depends on `tigr-url` for host and URL handling.

## Install

```sh
daomai install tigr-cookie
```

```tigr
from cookie import CookieJar, PublicSuffixList, parse_set_cookie, SITE_SAME

psl = PublicSuffixList()
psl.add_rule("com")
psl.add_rule("co.uk")
jar = CookieJar(psl)
now = 1797000000                       # seconds since the Unix epoch
headers: list[str] = ["sid=abc; Path=/; Secure; HttpOnly; Max-Age=3600", "theme=dark; Domain=example.co.uk"]
jar.set_cookies("https://shop.example.co.uk/cart", headers, now)
print(jar.cookie_header("https://www.example.co.uk/", now + 10))   # theme=dark
print(jar.cookie_header("https://shop.example.co.uk/cart/x", now + 10))  # sid=abc; theme=dark
c = parse_set_cookie("a=1; Max-Age=60; SameSite=Lax")
print(c.to_set_cookie())               # a=1; Max-Age=60; SameSite=Lax
```

## API

| API | Behavior |
| --- | --- |
| `parse_set_cookie(header) -> Cookie` | User-agent parsing of RFC 6265bis section 5.6: needs `=`, 4096 byte limit, control characters rejected, bad attributes ignored. `ok_cookie(c)` tells whether a cookie came out. |
| `Cookie` | `name value quoted domain path has_expires expires max_age secure http_only same_site host_only persistent creation last_access seq`; `pair()`, `to_set_cookie()` (Go attribute order, values sanitized and quoted like Go). |
| `parse_cookie_header(text)`, `cookie_header(cookies)` | Request `Cookie` header in and out. |
| `parse_cookie_date(text)`, `format_http_date(epoch)`, `END_OF_TIME` | RFC 6265 section 5.1.1 lenient date parser; IMF-fixdate output. |
| `PublicSuffixList` (`add_rule`, `public_suffix`, `registrable_domain`, `is_public_suffix`), `from_text(text, include_private=True)` | The publicsuffix.org algorithm (normal, wildcard and exception rules, implicit `*`). |
| `CookieJar(psl)` | `set_cookies(url, headers, now)`, `add(url, cookie, now)`, `cookies(url, now, site, include_http_only)` (returns copies), `cookie_header(url, now, site)`, `remove_expired(now)`, `len(jar)`. Options: `require_secure_origin`, `protect_secure`, `lax_by_default`. `SITE_SAME`, `SITE_CROSS_TOP_LEVEL`, `SITE_CROSS` describe the request for SameSite. |
| `default_path`, `path_match`, `has_dot_suffix` | RFC 6265 section 5.1.4 helpers. |

## Design

- Time is an argument (`now` in Unix seconds), never read from a clock, so the jar is deterministic and testable and needs no host call.
- The jar copies Go's `net/http/cookiejar` rules (public suffix refusal, IP and host-only cookies, ordering by path length then creation) and adds browser rules Go lacks: SameSite filtering, `SameSite=None` needs Secure, `__Secure-` and `__Host-` prefixes, Secure cookies refused and protected on insecure origins (localhost counts as secure).
- `cookies()` returns copies because Tigr values have a single owner.
- No Public Suffix List is bundled. The list's data is under MPL-2.0 and is updated several times a week; load it with `from_text(fs.read_text("public_suffix_list.dat"))`. Without rules every single label is a suffix.

## Tests

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1 -Daomai path\to\daomai.exe -UrlPath path\to\tigr-url
```

DaoMai 0.2.4, interpreter, `--strict`, Windows x64:

- Rust `cookie` 0.18.4 parse golden: 36 lines compared, 1 difference (`=novalue`, which 6265bis keeps as a nameless cookie and the crate rejects).
- Go `net/http/cookiejar` scenarios: 35 lookups over 10 scenarios identical (Go's behavior for `[::1]` set via a URL with a port is not mirrored: Go keys it differently; Go's `String()` quoting is not part of the comparison).
- RFC 6265 dates, the publicsuffix algorithm, SameSite, prefixes and expiry unit tests.
- Full Public Suffix List conformance: `tests/psl_full.tg` with the real list and `test_psl.txt` from publicsuffix/list (kept outside the repository, see the file header): 78 / 78.

## Performance

`tests/bench_cookie.tg`, native build: 3000 Set-Cookie headers (with URL parsing) and 1000 `Cookie` header lookups over 50 cookies in 0.76 s including start-up.

## Origin

Implemented from RFC 6265 and the 6265bis draft, with the jar logic compared against Go `net/http/cookiejar` (BSD-3-Clause) and the parser compared with Rust `cookie` 0.18.4 (MIT or Apache-2.0, `LICENSE-UPSTREAM`), both used as references and golden generators; no code is copied. The Public Suffix List algorithm is implemented from the publicsuffix.org specification.

Licensed under [MIT](LICENSE-MIT) or [Apache-2.0](LICENSE-APACHE).

See [MODULE_MAP.md](MODULE_MAP.md).
