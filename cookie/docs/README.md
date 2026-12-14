# tigr-cookie documentation

- [Headers](headers.md): parsing `Set-Cookie` and `Cookie`, building them.
- [Dates](dates.md): the lenient cookie date parser and HTTP date output.
- [Cookie jar](jar.md): storing cookies and choosing which to send.
- [Public Suffix List](public-suffix.md): loading the list and querying it.
- [Development](development.md): tests, benchmark, reference implementations.

Everything is imported from `cookie`. Times are `int` seconds since the Unix epoch and are always passed in by the caller; the module never reads a clock.

## Requirements and platforms

The module imports `url` from `tigr-url` (v0.2.0). The verified target is Windows x64, with both the interpreter and native builds. Other targets have not been verified.

## Where the code is

The [module map](../MODULE_MAP.md) lists each source file.
