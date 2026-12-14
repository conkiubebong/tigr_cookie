# Cookie jar

`CookieJar(psl)` stores cookies and decides which to send. `psl` is a [PublicSuffixList](public-suffix.md). The jar lives in memory; it has no save or load function and no limit on the number of cookies.

## Store and send

```tigr
from cookie import Cookie, CookieJar, PublicSuffixList, SITE_CROSS, SITE_CROSS_TOP_LEVEL, SITE_SAME, parse_set_cookie

def main() -> None:
    psl: PublicSuffixList = PublicSuffixList()
    psl.add_rule("com")
    psl.add_rule("co.uk")
    jar: CookieJar = CookieJar(psl)
    now: int = 1797000000
    headers: list[str] = ["sid=abc; Path=/; Secure; HttpOnly; Max-Age=3600", "theme=dark; Domain=example.co.uk; SameSite=Lax"]
    print(jar.set_cookies("https://shop.example.co.uk/cart", headers, now))    # 2
    print(jar.cookie_header("https://www.example.co.uk/", now + 10))           # theme=dark
    print(jar.cookie_header("https://shop.example.co.uk/x", now + 10))         # sid=abc; theme=dark
    print(jar.cookie_header("https://shop.example.co.uk/x", now + 10, SITE_CROSS))    # sid=abc
    print(jar.cookie_header("https://www.example.co.uk/", now + 10, SITE_CROSS_TOP_LEVEL))    # theme=dark

    extra: Cookie = parse_set_cookie("lang=en; Path=/")
    print(jar.add("https://shop.example.co.uk/", extra, now + 20))    # True
    visible: list[Cookie] = jar.cookies("https://shop.example.co.uk/", now + 30, SITE_SAME, False)
    print(len(visible), len(jar))    # 2 3
    print(jar.remove_expired(now + 7200))    # 1

main()
```

| Method | Result |
|---|---|
| `set_cookies(url, headers, now)` | parses `Set-Cookie` values received for `url`; returns how many changed the jar |
| `add(url, cookie, now)` | stores one already parsed cookie; returns whether the jar changed |
| `cookies(url, now, site=SITE_SAME, include_http_only=True)` | copies of the cookies to send |
| `cookie_header(url, now, site=SITE_SAME)` | the `Cookie` header value, or `""` |
| `remove_expired(now)` | deletes expired persistent cookies and returns the count |
| `len(jar)` | number of stored cookies |

Only `http` and `https` URLs are used; other URLs store and return nothing. `cookies` also removes expired cookies and updates `last_access`. Changing a returned cookie does not change the jar.

Cookies are ordered by longer path first, then earlier creation. Replacing a cookie (same domain, path and name) keeps its original creation order. A `Max-Age` of `-1` or an expiry in the past deletes it. `Max-Age` takes precedence over `Expires`.

## SameSite

The jar cannot know how a request was started, so the caller says:

| `site` | Request | Sent |
|---|---|---|
| `SITE_SAME` | same site | all |
| `SITE_CROSS_TOP_LEVEL` | cross-site top-level navigation with a safe method | all except `Strict` |
| `SITE_CROSS` | any other cross-site request | all except `Strict` and `Lax` |

## What is refused

- A `Domain` that does not cover the request host, contains non-ASCII characters, or is a public suffix (a `Domain` equal to a public-suffix host becomes a host-only cookie).
- A `Domain` on an IP address host, unless it equals the host (the cookie is then host-only).
- `SameSite=None` without `Secure`.
- `Secure` set from an insecure origin. `https` and `localhost` names (including `*.localhost`) are secure origins.
- `__Secure-` names without `Secure` and a secure origin.
- `__Host-` names without `Secure`, a secure origin, a host-only domain and an explicit `Path=/` (a default path of `/` is not enough).
- Nameless cookies whose value begins with `__Secure-` or `__Host-`.
- Both prefixes are matched in any case (`__host-`, `__HOST-`), as 6265bis requires of user agents.
- Over an insecure origin, replacing or deleting a `Secure` cookie with the same name, domain and path.

`Secure` cookies are sent over `https`, to `localhost` names, and to `127.0.0.1` and `::1`. Setting a `Secure` cookie from `http://127.0.0.1` is refused by default.

## Options

Set these attributes after construction:

| Attribute | Default | Meaning |
|---|---|---|
| `require_secure_origin` | `True` | refuse `Secure` cookies from insecure origins |
| `protect_secure` | `True` | keep insecure origins from overwriting `Secure` cookies |
| `lax_by_default` | `False` | treat a cookie without `SameSite` as `Lax` |

The prefix rules do not depend on these options.

## Path helpers

The RFC 6265 section 5.1.4 helpers used by the jar are public, as is `has_dot_suffix`.

```tigr
from cookie import default_path, has_dot_suffix, path_match

def main() -> None:
    print(default_path("/a/b/c"))             # /a/b
    print(path_match("/a/b", "/a"))           # True
    print(path_match("/ab", "/a"))            # False
    print(has_dot_suffix("www.example.com", "example.com"))    # True

main()
```

## Relation to Go

The jar copies the rules of Go's `net/http/cookiejar` (public suffix refusal, IP and host-only cookies, ordering by path length then creation) and adds browser rules Go lacks: SameSite filtering, `SameSite=None` needing `Secure`, the two name prefixes, and refusal and protection of `Secure` cookies on insecure origins.
