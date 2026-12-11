// Golden vectors from the Rust cookie crate 0.18.4. Usage: rust_cookie corpus.txt out.tsv
// Output per line: input, then OK with name, value, path, domain, secure, httponly, samesite,
// max-age seconds, expires (Unix seconds) or FAIL.
use cookie::Cookie;
use std::fs;

fn main() {
    let a: Vec<String> = std::env::args().collect();
    let text = fs::read_to_string(&a[1]).unwrap();
    let mut out = String::new();
    for line in text.lines() {
        match Cookie::parse(line) {
            Ok(c) => {
                let ss = c.same_site().map(|s| s.to_string()).unwrap_or_default();
                let ma = c.max_age().map(|d| d.whole_seconds().to_string()).unwrap_or_default();
                let ex = c
                    .expires_datetime()
                    .map(|d| d.unix_timestamp().to_string())
                    .unwrap_or_default();
                out.push_str(&format!(
                    "{}\tOK\t{}\t{}\t{}\t{}\t{}\t{}\t{}\t{}\t{}\n",
                    line,
                    c.name(),
                    c.value(),
                    c.path().unwrap_or(""),
                    c.domain().unwrap_or(""),
                    c.secure().unwrap_or(false),
                    c.http_only().unwrap_or(false),
                    ss,
                    ma,
                    ex
                ));
            }
            Err(_) => out.push_str(&format!("{}\tFAIL\n", line)),
        }
    }
    fs::write(&a[2], out).unwrap();
}
