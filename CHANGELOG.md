# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.4] - 2026-12-04

### Changed
- **Go 1.27.4+ is now required** (was 1.25.4): coregex v0.12.25+ requires Go 1.27.1; uawk
  requires 1.27.4 because earlier 1.27 releases carry standard-library vulnerabilities
  fixed in Go 1.27.3 and 1.27.4 (GO-2026-6809 in crypto/x509, GO-2026-6859 in net/http)
- Updated coregex to v0.12.30 (from v0.12.8)
  - **v0.12.21**: Tagged start states, DFA multiline `$` fix, 1100x fewer mallocs in FindAll
  - **v0.12.22**: Lazy memory architecture, per-pattern memory overhead 16x → ~3x vs stdlib
  - **v0.12.26**: Compile-time DoS fix (2^depth blowup in literal extractor), Unicode `(?i)`
    case folding, UTF-8 empty match advancement, `CompilePOSIX` semantics
  - **v0.12.27**: Anchored alternation false results fix (`^x(a|bc)`)
  - **v0.12.28**: FindAll/ReplaceAll/Split O(n²) → linear for `$`-anchored patterns,
    negated classes match runes instead of bytes, invalid UTF-8 matches as U+FFFD
  - **v0.12.29**: Concurrent use of one compiled `Regex` no longer returns wrong results or panics
  - **v0.12.30**: `(?s).*X` patterns start at the search start and end after the last `X`
    across newlines, as in stdlib ([coregex#191](https://github.com/coregx/coregex/issues/191),
    a regression in v0.12.15–v0.12.29); leftmost match for suffix-set patterns
- Updated github.com/coregx/ahocorasick to v0.3.1 (from v0.1.0, indirect)
- Updated golang.org/x/sys to v0.50.0 (from v0.42.0, indirect)
- CI and release workflows use Go 1.27

### Removed
- `scripts/pre-release-check.sh` — quality checks are listed in CONTRIBUTING.md

### Fixed
- String literals with non-ASCII text were silently corrupted (present in v0.2.3): the lexer
  kept only the low byte of each UTF-8 character, so `print "привет"` printed garbage, and
  a character whose low byte is a quote, slash, backslash, newline or NUL ended a string, a
  regex or the whole program early. Programs now keep such text exactly as written, in
  strings, regexes and comments, both from the command line and from `-f` files.
- Regex matching on strings that contain newlines now agrees with gawk (coregex v0.12.30).
  Wrong in v0.2.3: `gsub(/.*\.txt/, "<>")` on `"q.txt\nz\nb.txt"` made 2 replacements
  instead of 1; `match("a.txt b.log", /[a-z]+\.(txt|log)/)` found the second word
  (`RSTART=7` instead of 1); `match("xbaz", /.*(foo|bar)baz/)` and `sub()` with that
  regex matched although `~` correctly did not.
- Data race when regexes made of character classes with a custom bracket expression
  (e.g. `/[a-f]+[0-9]+/`) were compiled concurrently, as in parallel mode (`-j N`) or when running programs from several
  goroutines. The process could abort with `fatal error: concurrent map read and map write`.
  The shared table cache is removed; it also grew without bound for dynamic regexes.
- Regex fast paths now return exactly what the regex engine returns. uawk matches simple
  patterns such as `/[a-z]+/` or `/[a-zA-Z]+[0-9]+/` with byte tables; this shortcut now
  decides from the parsed regex and is used only when the result is guaranteed to be the
  same. Wrong in v0.2.3:
  - `.` did not match a newline: `match("a\nbc", /.+/)` gave `RLENGTH=1` instead of 4
  - a class followed by an overlapping class missed matches: `"abc" ~ /[a-z]+[a-c]+/` was 0
  - `x*` did not match the empty string at the start: `match("1a", /[a-z]*/)` gave `RSTART=2`
    instead of 1, and `"a" ~ /^[0-9]*/` was 0
  - bracket expressions with non-ASCII characters were read byte by byte:
    `/[а-я]+[0-9]+/` did not match `р1` and matched `ð1`
  - `\n`, `\t` and `\D` inside brackets were read as the letters `n`, `t`, `D`, and `\s`
    also matched `\v`, unlike the regex engine
  As a result, `\s` now follows Go's definition, `[\t\n\f\r ]`, and no longer matches
  `\v` (gawk's `[[:space:]]` still does).
- The literal prefilter no longer rejects matching lines. It took optional characters for
  required ones: `"ab" ~ /^abc*/`, `"b_" ~ /^a?[a-z]*/` and `"xyz abc" ~ /xyz.*abcd?/`
  were 0, and `(?i)` was ignored the same way. Literals are now taken from the parsed regex.
  A literal containing U+FFFD is left out of the prefilter: the engine matches each
  invalid UTF-8 input byte as U+FFFD, which a raw-byte comparison cannot see.

### Security
- A regex with a character range ending at byte 0xFF, such as `[a-\xff]`, made uawk loop
  forever while compiling it. Dynamic regexes come from input data (`$2 ~ $1`), so input
  alone could hang uawk.

## [0.2.3] - 2026-03-15

### Changed
- Updated coregex to v0.12.8 (from v0.10.6)
  - **v0.10.7**: UTF-8 fixes, 100% stdlib API compatibility
  - **v0.10.8**: FindAll 600x faster for anchored patterns
  - **v0.10.9**: UTF-8 optimization + fuzz bug fixes
  - **v0.10.10**: ReverseSuffix CharClass Plus fix
  - **v0.11.0**: UseAnchoredLiteral 32-133x speedup
  - **v0.11.1**: UseMultilineReverseSuffix 3.5-5.7x speedup
  - **v0.11.3**: Prefix fast path 319-552x speedup
  - **v0.11.5**: Fix checkHasWordBoundary catastrophic slowdown
  - **v0.11.6**: PikeVM 6MB optimization, 1.68x faster than stdlib
  - **v0.11.7**: FindAll optimization, 1.08x faster than stdlib
  - **v0.12.0**: Rust-inspired optimizations
  - **v0.12.3**: Cross-product literal expansion (14x speedup on regexdna)
  - **v0.12.5**: Non-greedy quantifier fix, ReverseSuffix correctness
  - **v0.12.6**: BoundedBacktracker span fix + DFA FindAll optimization
  - **v0.12.7**: PikeVM sparse-dispatch for dot patterns
  - **v0.12.8**: Streaming ReplaceAll + DFA-first FindSubmatchAt
- Updated golang.org/x/sys to v0.42.0 (from v0.40.0)

## [0.2.2] - 2026-01-14

### Changed
- Updated coregex to v0.10.6
  - **v0.10.4**: Thread-safety fix with `sync.Pool` for concurrent Regexp usage
  - **v0.10.5**: CompositeSearcher backtracking fix for overlapping patterns (`\w+[0-9]+`)
  - **v0.10.6**: CompositeSequenceDFA (25x faster overlapping char classes, 300 MB/s)
  - **v0.10.6**: `FindAllIndexCompact` API for near-zero allocations

## [0.2.1] - 2026-01-12

### Performance
- **Lazy ENVIRON loading** for 40-60% faster VM creation
  - `os.Environ()` syscall deferred until first ENVIRON access
  - Most AWK programs don't use ENVIRON, now they pay zero overhead
  - VM creation: 87μs → 38μs (-56%), memory: 63KB → 36KB (-43%)
  - Real-world benchmarks: -17% to -25% improvement (wordcount, groupby, filter)

## [0.2.0] - 2026-01-12

### Added
- **Parallel execution** with `-j N` flag for concurrent multi-file processing
  - Automatic detection of parallel-safe programs (no BEGIN/END, no shared state)
  - Worker pool processes files concurrently with output ordering preserved
  - Speedup scales with CPU cores on I/O-bound workloads

### Changed
- Updated coregex to v0.10.3

### Fixed
- **CompositeSearcher backtracking bug** for overlapping patterns
  - Patterns like `[a-z.]+\.com` now match correctly
  - Email pattern was silently failing due to greedy char class consuming literal dots
  - Added overlap detection: reject patterns where char class can match following literal's first char

### Performance
- **Specialized global array opcodes** eliminate scope switch overhead
  - New opcodes: `ArrayGetGlobal`, `ArraySetGlobal`, `ArrayDeleteGlobal`, `ArrayInGlobal`, `IncrArrayGlobal`, `AugArrayGlobal`
  - wordcount benchmark: 281ms → 271ms (7% improvement, now beats GoAWK)
- **email benchmark**: 181ms → 32ms (5.7x faster, was broken before fix)
- **All 16/16 benchmarks now faster than GoAWK**

## [0.1.6] - 2026-01-12

### Added
- `--posix` / `--no-posix` CLI flags for regex mode selection
- `POSIXRegex` option in `uawk.Config` for library usage
- `RegexConfig` and `VMConfig` for fine-grained control

### Performance
- **VM Performance V2**: Type specialization, opcode fusion, stack optimization
  - Static type inference for numeric operations
  - Peephole optimizer for instruction fusion
  - Optimized stack operations (PeekPop, ReplaceTop)
- `--no-posix` mode disables leftmost-longest matching for faster regex
- Up to 12% improvement on some patterns in fast mode
- **15/16 benchmarks** faster than GoAWK

## [0.1.5] - 2026-01-07

### Changed
- Updated coregex to v0.10.0 with Fat Teddy AVX2 prefilter
  - Fat Teddy: 33-64 patterns at **9+ GB/s** (vs 150 MB/s Aho-Corasick)
  - **73x faster** for 40-pattern scenarios
  - Small haystack optimization: **2.4x faster**
  - 5 patterns now faster than Rust regex (char class, IP, suffix, email, anchored)
  - Pure Go scalar fallback for non-AVX2 platforms

### Performance
- alternation: 19x faster vs GoAWK
- Note: inner literal pattern +53% regression in coregex (under investigation)

## [0.1.4] - 2026-01-07

### Changed
- Updated coregex to v0.9.5 with multiple improvements:
  - **v0.9.3**: Teddy 2-byte fingerprint (false positives: 25% → <0.5%)
  - **v0.9.3**: DigitPrefilter priority before tiny NFA fallback
  - **v0.9.4**: Streaming CharClassSearcher (15-30% faster FindAll)
  - **v0.9.5**: Teddy pattern limit 8→32 (Aho-Corasick threshold now >32)
  - **v0.9.5**: Fix for factored prefix patterns (**220x** speedup)

### Performance
- All 10/10 benchmarks faster than GoAWK
- alternation: 16x faster (Teddy improvements)
- regex: 58% faster
- select: 45% faster

## [0.1.3] - 2026-01-06

### Changed
- Updated coregex to v0.9.2 with compile-time strategy selection
  - Simple digit patterns (≤100 NFA states): DigitPrefilter
  - Complex digit patterns (>100 NFA states): LazyDFA
  - Eliminates runtime adaptive tracking overhead
  - IP pattern matching: **146x faster** vs v0.9.1

## [0.1.2] - 2026-01-05

### Changed
- Updated coregex to v0.9.1 with adaptive DigitPrefilter
  - Adaptive switching: transitions to DFA after 64 consecutive false positives
  - Sparse data: maintains 300x speedup via SIMD
  - Dense data: 3.5x faster with intelligent DFA fallback
  - No-match scenarios: up to 3000x faster

## [0.1.1] - 2026-01-05

### Changed
- Updated coregex to v0.9.0 with new optimization strategies
  - UseAhoCorasick: 75-113x faster for large alternations (>8 patterns)
  - DigitPrefilter: up to 2500x faster for IP address patterns
  - Paired-byte SIMD: improved rare byte pair searching
- Added ahocorasick transitive dependency for multi-pattern matching

### Performance
- regex benchmark: additional improvements from coregex v0.9.0
- All 7/8 benchmarks faster than GoAWK maintained

## [0.1.0] - 2025-01-04

### Added
- Initial uawk implementation with full AWK interpreter
- Stack-based bytecode VM with ~80 opcodes
- Coregex integration for high-performance regex (3-3000x faster than stdlib)
- Public API for embedding (Run, Compile, Config, Program)
- POSIX-compatible CLI with manual argument parsing
- Comprehensive test suite (2000+ test runs)
- Full POSIX AWK compatibility
- GNU AWK extensions support

### Performance
- IsTrueStr optimization for comparisons (-39% filter benchmark)
- Field opcode peek+replaceTop optimization
- Unary ops peek+replaceTop optimization
- Inline stack operations (removed pointer indirection)
- Lazy NumStr parsing
- Whitespace lookup table [256]bool
- PeekPop/ReplaceTop for binary operations

### Benchmarks (vs GoAWK)
- select: -65%
- regex: -53%
- count: -35%
- sum: -16%
- csv: -15%
- groupby: -15%
- wordcount: -6%
- filter: -2%

[Unreleased]: https://github.com/kolkov/uawk/compare/v0.2.4...HEAD
[0.2.4]: https://github.com/kolkov/uawk/compare/v0.2.3...v0.2.4
[0.2.3]: https://github.com/kolkov/uawk/compare/v0.2.2...v0.2.3
[0.2.2]: https://github.com/kolkov/uawk/compare/v0.2.1...v0.2.2
[0.2.1]: https://github.com/kolkov/uawk/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/kolkov/uawk/compare/v0.1.6...v0.2.0
[0.1.6]: https://github.com/kolkov/uawk/compare/v0.1.5...v0.1.6
[0.1.5]: https://github.com/kolkov/uawk/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/kolkov/uawk/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/kolkov/uawk/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/kolkov/uawk/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/kolkov/uawk/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/kolkov/uawk/releases/tag/v0.1.0
