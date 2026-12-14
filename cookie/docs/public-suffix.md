# Public Suffix List

A public suffix (`com`, `co.uk`) is a domain under which anyone can register names, so no site may set a cookie for it. `PublicSuffixList` implements the algorithm of publicsuffix.org: normal, wildcard (`*.ck`) and exception (`!www.ck`) rules, with the implicit `*` rule.

**No list is bundled.** The list's data is under MPL-2.0 and changes often. Without rules only the last label counts as a suffix, so the [jar](jar.md) would accept `Domain=co.uk`.

## Load the real list

Download `public_suffix_list.dat` from <https://publicsuffix.org/list/> and put it next to your program.

```tigr
import fs
from cookie import CookieJar, PublicSuffixList, from_text

def main() -> None:
    psl: PublicSuffixList = from_text(fs.read_text("public_suffix_list.dat"))
    jar: CookieJar = CookieJar(psl)
    print(jar.set_cookies("https://a.example.co.uk/", ["x=1; Domain=co.uk"], 1797000000))    # 0

main()
```

`from_text(text, include_private=True)` skips comments; pass `include_private=False` to leave out the private-domains section.

## Build and query a list

```tigr
from cookie import PublicSuffixList

def main() -> None:
    psl: PublicSuffixList = PublicSuffixList()
    rules: list[str] = ["uk", "co.uk", "*.ck", "!www.ck"]
    for rule in rules:
        psl.add_rule(rule)
    print(psl.public_suffix("a.example.co.uk"))         # co.uk
    print(psl.registrable_domain("a.example.co.uk"))    # example.co.uk
    print(psl.is_public_suffix("co.uk"))                # True
    print(psl.public_suffix("foo.bar.ck"))              # bar.ck
    print(psl.registrable_domain("a.www.ck"))           # www.ck

main()
```

- `add_rule(rule)` converts non-ASCII labels to Punycode and returns `False` for an empty or unconvertible rule.
- `public_suffix`, `registrable_domain` and `is_public_suffix` expect a lower-case ASCII domain.
- `registrable_domain` returns `""` when the domain is itself a public suffix.
