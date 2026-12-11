# Module map

## Capabilities

Distribution `tigr-cookie` installs with `daomai install tigr-cookie` and exposes `import cookie`.

| Capability | Public API | Source |
| --- | --- | --- |
| Cookie record, Set-Cookie and Cookie parsing and output | `Cookie`, `parse_set_cookie`, `parse_cookie_header`, `cookie_header` | `cookie/_cookie.tg` |
| Dates | `parse_cookie_date`, `format_http_date` | `cookie/_date.tg` |
| Public Suffix List | `PublicSuffixList`, `from_text` | `cookie/_psl.tg` |
| Cookie jar | `CookieJar`, `SITE_*` | `cookie/_jar.tg` |

Verified targets: windows-x64 (interpreter and native).

## Dependencies

- `tigr-url` v0.2.0 (import `url`): `cookie/_jar.tg` (`parse`, `parse_ipv4`), `cookie/_psl.tg` (`domain_to_ascii`).
