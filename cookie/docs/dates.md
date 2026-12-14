# Dates

`parse_cookie_date(text) -> tuple[bool, int]` implements the lenient parser of RFC 6265 section 5.1.1 and returns `(ok, epoch_seconds)`. `format_http_date(epoch)` writes an IMF-fixdate. `END_OF_TIME` is 9999-12-31T23:59:59Z, the expiry the [jar](jar.md) gives to session cookies.

```tigr
from cookie import END_OF_TIME, format_http_date, parse_cookie_date

def main() -> None:
    got: tuple[bool, int] = parse_cookie_date("Sunday, 06-Nov-94 08:49:37 GMT")
    print(got[0], got[1])                  # True 784111777
    print(format_http_date(784111777))     # Sun, 06 Nov 1994 08:49:37 GMT
    print(parse_cookie_date("garbage")[0])    # False
    print(format_http_date(END_OF_TIME))   # Fri, 31 Dec 9999 23:59:59 GMT

main()
```

A date needs a time, a day, a month and a year. Two-digit years 70 to 99 become 19xx and 0 to 69 become 20xx. Years before 1601, impossible days (31 November) and out-of-range times are rejected. No time zone is interpreted: the result is read as UTC.
