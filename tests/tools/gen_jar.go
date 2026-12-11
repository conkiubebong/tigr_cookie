// gen_jar runs the scenarios of tests/data/jar_scenarios.txt through Go net/http/cookiejar
// and prints the cookies it would send. Usage: go run gen_jar.go scenarios.txt out.tsv
package main

import (
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
)

// The same small rule list the Tigr tests use.
var normal = map[string]bool{"com": true, "net": true, "org": true, "uk": true, "co.uk": true, "jp": true, "tokyo.jp": true, "github.io": true}
var wild = map[string]bool{"ck": true, "kobe.jp": true}
var exc = map[string]bool{"www.ck": true, "city.kobe.jp": true}

type psl struct{}

func (psl) String() string { return "small" }
func (psl) PublicSuffix(domain string) string {
	labels := strings.Split(domain, ".")
	n := len(labels)
	best := 1
	for i := 0; i < n; i++ {
		s := strings.Join(labels[i:], ".")
		if exc[s] {
			return strings.Join(labels[n-(n-i-1):], ".")
		}
		size := n - i
		if normal[s] && size > best {
			best = size
		}
		if i+1 < n && wild[strings.Join(labels[i+1:], ".")] && size > best {
			best = size
		}
	}
	if best > n {
		best = n
	}
	return strings.Join(labels[n-best:], ".")
}

func main() {
	raw, _ := os.ReadFile(os.Args[1])
	out, _ := os.Create(os.Args[2])
	defer out.Close()
	var jar *cookiejar.Jar
	reset := func() { jar, _ = cookiejar.New(&cookiejar.Options{PublicSuffixList: psl{}}) }
	reset()
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r", ""), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		switch f[0] {
		case "R":
			reset()
			fmt.Fprintln(out, "R")
		case "S":
			u, err := url.Parse(f[1])
			if err != nil {
				continue
			}
			c, err := http.ParseSetCookie(f[2])
			if err != nil {
				continue
			}
			jar.SetCookies(u, []*http.Cookie{c})
		case "G":
			u, err := url.Parse(f[1])
			if err != nil {
				continue
			}
			var parts []string
			for _, c := range jar.Cookies(u) {
				parts = append(parts, c.Name+"="+c.Value)
			}
			fmt.Fprintf(out, "G\t%s\t%s\n", f[1], strings.Join(parts, "; "))
		}
	}
}
