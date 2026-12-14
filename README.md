# tigr-cookie

Cookies for Tigr: `Set-Cookie` and `Cookie` header parsing and serialization, the RFC 6265 date parser, a Public Suffix List matcher, and a cookie jar that follows RFC 6265 with the 6265bis additions (SameSite, Secure, `__Secure-` and `__Host-`). Pure Tigr; depends on `tigr-url`. Tested on Windows x64.

## Install

```sh
daomai install tigr-cookie
```

## Quick start

```tigr
from cookie import CookieJar, PublicSuffixList

def main() -> None:
    psl: PublicSuffixList = PublicSuffixList()
    psl.add_rule("com")
    jar: CookieJar = CookieJar(psl)
    now: int = 1797000000    # seconds since the Unix epoch
    jar.set_cookies("https://shop.example.com/cart", ["sid=abc; Path=/; Secure; HttpOnly"], now)
    print(jar.cookie_header("https://shop.example.com/", now))    # sid=abc

main()
```

No Public Suffix List is bundled. Real applications should [load one](cookie/docs/public-suffix.md) before trusting `Domain` attributes.

## Imports

| Import | Gives | Page |
|---|---|---|
| `cookie` | `Cookie`, header parsing and output | [Headers](cookie/docs/headers.md) |
| `cookie` | cookie date parsing and formatting | [Dates](cookie/docs/dates.md) |
| `cookie` | `CookieJar` | [Cookie jar](cookie/docs/jar.md) |
| `cookie` | `PublicSuffixList`, `from_text` | [Public Suffix List](cookie/docs/public-suffix.md) |

Full index: [cookie/docs/README.md](cookie/docs/README.md). Licence: [MIT](cookie/LICENSE-MIT) or [Apache-2.0](cookie/LICENSE-APACHE).
