# Headers

## Parsing Set-Cookie

`parse_set_cookie(header) -> Cookie` reads one `Set-Cookie` value the way a user agent does (RFC 6265bis section 5.6). It always returns a `Cookie`; call `ok_cookie(c)` to see whether the header produced one.

```tigr
from cookie import Cookie, ok_cookie, parse_set_cookie

def main() -> None:
    c: Cookie = parse_set_cookie("sid=abc; Domain=.Example.com; Path=/; Max-Age=60; SameSite=lax; Secure")
    if ok_cookie(c):
        print(c.name, c.value, c.domain, c.path)    # sid abc example.com /
        print(c.max_age, c.same_site, c.secure)     # 60 Lax True
    print(ok_cookie(parse_set_cookie("no equals sign")))    # False

main()
```

The header is ignored (empty name and value) when:

- the first `;` part has no `=`;
- both name and value are empty;
- it contains a control character other than tab;
- it is longer than 4096 bytes (UTF-8).

`=value` is kept as a nameless cookie.

Attributes:

| Attribute | Handling |
|---|---|
| `Expires` | parsed as a [cookie date](dates.md); ignored if invalid |
| `Max-Age` | digits with an optional `-`; zero or less is stored as `-1`; more than 12 digits is stored as `999999999999` (or `-1` if negative) |
| `Domain` | one leading dot removed, lower-cased; an empty value is ignored |
| `Path` | kept only if it starts with `/` |
| `Secure`, `HttpOnly` | set the flag |
| `SameSite` | `Lax`, `Strict` or `None`, any case; anything else gives `""` |

Unknown attributes are ignored, and so is an attribute whose value is longer than 1024 bytes. When an attribute is repeated, the later valid one wins. Surrounding double quotes are removed from the value and recorded in `c.quoted`.

## The Cookie class

`Cookie(name="", value="")` has these fields:

- from the header: `name`, `value`, `quoted`, `domain`, `path`, `has_expires`, `expires`, `max_age`, `secure`, `http_only`, `same_site`;
- filled in by the [jar](jar.md): `host_only`, `persistent`, `creation`, `last_access`, `seq`.

`max_age` follows Go: `0` means unset and a negative value means "delete now". `same_site` is one of `SAME_SITE_DEFAULT` (`""`), `SAME_SITE_LAX`, `SAME_SITE_STRICT`, `SAME_SITE_NONE`.

## Writing Set-Cookie

`c.to_set_cookie()` uses Go's attribute order: `Path`, `Domain`, `Expires`, `Max-Age`, `HttpOnly`, `Secure`, `SameSite`.

```tigr
from cookie import Cookie, SAME_SITE_STRICT, is_valid_name

def main() -> None:
    c: Cookie = Cookie("sid", "a b")
    c.path = "/"
    c.max_age = 3600
    c.http_only = True
    c.secure = True
    c.same_site = SAME_SITE_STRICT
    print(c.to_set_cookie())    # sid="a b"; Path=/; Max-Age=3600; HttpOnly; Secure; SameSite=Strict
    print(is_valid_name("bad name"))    # False

main()
```

- It returns `""` when the name is not a token (`is_valid_name`).
- Bytes not allowed in a value (control and non-ASCII characters, `"`, `;`, `\`) are dropped. A value containing a space or comma is quoted.
- Control characters, non-ASCII characters and `;` are dropped from `path`.
- It returns `""` when `domain` has anything other than ASCII letters, digits, `-`, `.`, `_` or `:` (write international domains in their `xn--` form). This stops header and attribute injection; it does not check that the domain is well formed or that you may set cookies for it.

## The Cookie request header

`parse_cookie_header(text)` returns name/value cookies and skips pieces without `=`. `cookie_header(cookies)` joins a list back; `c.pair()` gives one `name=value`. When a name holds a control character other than tab, `;` or `=`, `pair()` returns `""` and `cookie_header` leaves that cookie out. Disallowed bytes are dropped from values as in `to_set_cookie()`.

```tigr
from cookie import Cookie, cookie_header, parse_cookie_header

def main() -> None:
    cookies: list[Cookie] = parse_cookie_header("a=1; b=\"two\"; junk; d=4")
    print(len(cookies), cookies[1].value)    # 3 two
    print(cookie_header(cookies))            # a=1; b="two"; d=4
    print(cookies[0].pair())                 # a=1

main()
```
