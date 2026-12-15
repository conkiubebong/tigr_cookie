# Module map

## Capabilities

Distribution `tigr_cookie` installs with `daomai install tigr_cookie` and exposes `import cookie`.

Source paths are relative to this folder. `__init__.tg` re-exports the public API.

| Capability | Public API | Source | Docs |
| --- | --- | --- | --- |
| Cookie record, Set-Cookie and Cookie parsing and output | `Cookie`, `parse_set_cookie`, `ok_cookie`, `parse_cookie_header`, `cookie_header`, `is_valid_name`, `SAME_SITE_*` | `_cookie.tg` | [headers](docs/headers.md) |
| Dates | `parse_cookie_date`, `format_http_date`, `END_OF_TIME` | `_date.tg` | [dates](docs/dates.md) |
| Public Suffix List | `PublicSuffixList`, `from_text` | `_psl.tg` | [public-suffix](docs/public-suffix.md) |
| Cookie jar | `CookieJar`, `SITE_*`, `default_path`, `path_match`, `has_dot_suffix` | `_jar.tg` | [jar](docs/jar.md) |

Verified targets: windows-x64 (interpreter and native).

## Dependencies

- `tigr_url` v0.2.0 (import `url`): `_jar.tg` (`parse`, `parse_ipv4`, `domain_to_ascii`), `_psl.tg` (`domain_to_ascii`).
