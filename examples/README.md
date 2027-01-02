# Examples

## `cut/`: 27 recorded cases for GNU `cut`

A small hand-written spec: fields, ranges, delimiters, `--complement`,
`--only-delimited`, `--output-delimiter`, file arguments, and the usual error paths.
Recorded with GNU coreutils 9.7. Each case is one YAML file in `cut/cases/`, so you can
read exactly what was run and what came back.

```sh
git clone https://github.com/emirmrkaljevic/behave && cd behave
go install ./cmd/behave        # or grab a binary from Releases

# replay against the cut on your PATH (passes on any recent GNU coreutils)
behave run examples/cut
# cut vs cut: 27/27 passed, 0 failed, 0 skipped
```

Now point it at another implementation, for example the Rust rewrite from
[uutils/coreutils](https://github.com/uutils/coreutils) (0.12.0 here):

```sh
behave diff examples/cut --impl ./coreutils-0.12.0/cut
```

```
✗ fields: --output-delimiter value starting with -  0012-fields-output-delimiter-value-starting-w.yaml
  $ cut -d, -f1,2 --output-delimiter -1
  exit:
    exit: want 0, got 1
  stdout:
    - a-1b
    - 1-12
  stderr:
    + error: unexpected argument '-1' found
    ...

✗ error: unknown option  0027-error-unknown-option.yaml
  $ cut --no-such-flag
  stderr:
    - $CMD: unrecognized option '--no-such-flag'
    + error: unexpected argument '--no-such-flag' found
    ...

cut vs ./coreutils-0.12.0/cut: 25/27 passed, 2 failed, 0 skipped  (differs in: exit 1, stderr 2, stdout 1)
```

Add `--ignore-stderr` if you only care about output and exit codes (26/27 here).

On macOS the system `cut` is BSD, so `behave run` will show real differences there;
with Homebrew coreutils use `behave diff examples/cut --impl gcut`.


## `paste/`: 18 recorded cases for GNU `paste`

Parallel and serial paste, custom delimiter lists (including empty and cycling),
stdin with files, empty inputs, `-z`, and error paths. Recorded with GNU coreutils 9.7.

```sh
behave run examples/paste
# paste vs paste: 18/18 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0 (stderr wording differs on errors; output and exits match):

```sh
behave diff examples/paste --impl ./coreutils-0.12.0/paste
# 16/18: both failures are stderr only
behave diff examples/paste --impl ./coreutils-0.12.0/paste --ignore-stderr
# 18/18
```



## `join/`: 26 recorded cases for GNU `join`

Join keys (`-1`/`-2`/`-j`), `-a`/`-v` unpairable lines, `-e` empty fills with `-o`,
`-t` delimiters, `-i`, `--header`, stdin as a file, empty inputs, `-z`, and error paths.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/join
# join vs join: 26/26 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/join --impl ./coreutils-0.12.0/join
# 23/26: two stderr-only usage errors, plus -o fields as separate operands (exit/stdout)
behave diff examples/join --impl ./coreutils-0.12.0/join --ignore-stderr
# 25/26: remaining miss is GNU accepting `join -o 1.1 1.2 2.2 …` (uutils rejects)
```



## `nl/`: 26 recorded cases for GNU `nl`

Body numbering (`-b a`/`t`/`n`/`pPATTERN`), formats (`-n ln`/`rn`/`rz`), `-w`, `-s`,
`-v`, `-i`, `-l`, section delimiters (`-d`, `-p`), stdin/files, empty input, and errors.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/nl
# nl vs nl: 26/26 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0 (stderr wording differs on usage errors; output and exits match):

```sh
behave diff examples/nl --impl ./coreutils-0.12.0/nl
# 24/26: both failures are stderr only
behave diff examples/nl --impl ./coreutils-0.12.0/nl --ignore-stderr
# 26/26
```

## `fold/`: 28 recorded cases for GNU `fold`

`-w` widths (default 80, obsolete `-5`, width 1), `-s` breaking at blanks, `-b` bytes,
tabs, backspace and carriage return, multibyte input, stdin/files, empty input, and errors.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/fold
# fold vs fold: 28/28 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/fold --impl ./coreutils-0.12.0/fold
# 24/28: three stderr-only errors, plus multibyte input (stdout)
behave diff examples/fold --impl ./coreutils-0.12.0/fold --ignore-stderr
# 27/28: GNU 9.7 wraps UTF-8 by bytes; 9.8+ (and uutils) wrap by column
```


## `jq/`: 33 recorded cases for GNU/`jq`

Filters, builtins, common flags (`-r`/`-c`/`-n`/`-s`/`-e`/`--arg`), stdin/file input,
and error paths. Recorded with jq 1.7.

```sh
behave run examples/jq
# jq vs jq: 33/33 passed, 0 failed, 0 skipped
```

Against gojq 0.12.19 (stderr wording differs on errors; output and exits match):

```sh
behave diff examples/jq --impl gojq
# 29/33: stderr only
behave diff examples/jq --impl gojq --ignore-stderr
# 33/33
```

Against jaq 3.1.1 (`1/0` → `Infinity` is intentional; see jaq#230):

```sh
behave diff examples/jq --impl jaq --ignore-stderr
# 32/33
```

## `head/`: 24 recorded cases for GNU `head`

`-n` and `-c` counts (including negative "all but the last N", `0`, and the `k` suffix),
obsolete `-5`, `-z`, headers with several files, `-q`/`-v`, `-` for stdin, empty files,
and error paths. Recorded with GNU coreutils 9.12.

```sh
behave run examples/head
# head vs head: 24/24 passed, 0 failed, 0 skipped
```

Against uutils coreutils built from main (0.13.0), output and exit codes match; the four
failures are error wording only (quote style in invalid-count messages, and the clap
usage errors for an unknown option and a missing `-n` value):

```sh
behave diff examples/head --impl ./coreutils-main/head
# 20/24, all stderr
behave diff examples/head --impl ./coreutils-main/head --ignore-stderr
# 24/24
```

## `expand/`: 21 recorded cases for GNU `expand`

Default and `-t` tab stops, obsolete `-4`, tab lists with commas or spaces, the `/N` and
`+N` extensions, `-i`, backspace, several files with `-` for stdin, and error paths.
Recorded with GNU coreutils 9.12. There is no multibyte case on purpose: GNU 9.12 counts
`é` as one column, while 9.4 (still the Ubuntu 24.04 default) counts its two bytes, so
the spec would fail on older systems for a reason unrelated to the tool under test.

```sh
behave run examples/expand
# expand vs expand: 21/21 passed, 0 failed, 0 skipped
```

Against uutils coreutils built from main (0.13.0), one output difference: a bare `-`
after a file name is dropped, so `expand f - f` never reads stdin (already fixed in
[uutils/coreutils#15716](https://github.com/uutils/coreutils/pull/15716), not merged yet).
The other two are error wording (quote style, and the clap message for an unknown option):

```sh
behave diff examples/expand --impl ./coreutils-main/expand
# 18/21 (stdout 1, stderr 2)
```

## `unexpand/`: 26 recorded cases for GNU `unexpand`

The reverse of `expand`: leading blanks only by default, `-a` for all blanks, `-t` (which
implies `-a`) with `--first-only`, obsolete `-4`, tab lists, the `/N` and `+N` extensions,
blanks past the last stop, a single space before a stop (kept), backspace, input without
a trailing newline, several files with `-` for stdin, and error paths. Recorded with GNU
coreutils 9.12, and it also passes on 9.7.

```sh
behave run examples/unexpand
# unexpand vs unexpand: 26/26 passed, 0 failed, 0 skipped
```

Against uutils coreutils built from main (0.13.0) the result matches `expand`: `unexpand
f - f` skips stdin (also covered by
[uutils/coreutils#15716](https://github.com/uutils/coreutils/pull/15716)), plus the same
two error wording differences:

```sh
behave diff examples/unexpand --impl ./coreutils-main/unexpand
# 23/26 (stdout 1, stderr 2)
```

## `tr/`: 29 recorded cases for GNU `tr`

Translate with ranges and character classes, set2 padding versus `-t`, the `[c*]` and
`[c*n]` repeat constructs, octal and `\n` escapes, `-d`, `-s`, `-c` and their
combinations, `[=a=]`, and the error paths (reverse range, missing or extra operand,
classes in set2, `[c*]` in set1, unknown class or option). Recorded with GNU coreutils
9.12, and it also passes on 9.7.

```sh
behave run examples/tr
# tr vs tr: 29/29 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0 every stdout and exit code matches; the 6 failures are
error wording only (quote style, the set2 class message split over two lines in GNU,
tracked in [uutils/coreutils#15948](https://github.com/uutils/coreutils/issues/15948),
and the clap message for an unknown option):

```sh
behave diff examples/tr --impl ./uutils/tr
# 23/29 (stderr 6)
```

## `comm/`: 30 recorded cases for GNU `comm`

The three-column layout and every `-1`/`-2`/`-3` combination, `--output-delimiter`
(including the empty delimiter, which writes NUL), `--total`, `-` for stdin on either
side, duplicate lines, a missing final newline, `-z` records, sort-order checking
(default warning, `--check-order`, `--nocheck-order`) and the error paths (missing,
single or extra operand, missing file, unknown option). Recorded with GNU coreutils
9.12, and it also passes on 9.7.

```sh
behave run examples/comm
# comm vs comm: 30/30 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0 all output, ordering checks and exit codes match; the 4
failures are the clap usage messages for operand and option errors:

```sh
behave diff examples/comm --impl ./uutils/comm
# 26/30 (stderr 4)
```

## `uniq/`: 31 recorded cases for GNU `uniq`

Adjacent-only collapsing, `-c`/`-d`/`-u`/`-D` and their combinations, `--all-repeated`
and `--group` with every method, `-i`, field and character skipping (`-f`, `-s`, `-w`,
alone and combined), `-z` records, file and `-` input, a missing final newline, empty
input, and the error paths (meaningless option combos, bad method, bad number, missing
file, extra operand, unknown option). Recorded with GNU coreutils 9.12, and it also
passes on 9.7.

```sh
behave run examples/uniq
# uniq vs uniq: 31/31 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0 all output and exit codes match. Four failures are clap
usage messages; the fifth was a real wording difference for a bad `-f`/`-s`/`-w` value
(`x: invalid number of fields to skip`), reported upstream as
[uutils/coreutils#15970](https://github.com/uutils/coreutils/issues/15970):

```sh
behave diff examples/uniq --impl ./uutils/uniq
# 26/31 (stderr 5)
```

## `sort/`: 35 recorded cases for GNU `sort`

Plain, reverse and unique sorts, numeric (`-n`, `-g`, `-h`), version and month order,
keys with `-k` (whole fields, character offsets, several keys breaking ties) and `-t`,
`-s`, `-f`, `-b`, `-c`/`-C` checks, `-z`, `-m` merges, `-o`, several files and `-`,
a missing final newline, empty input, and the error paths (bad key, incompatible modes,
multi-character tab, `-c` with two files, missing file, unknown option). Inputs stay in
plain ASCII so the order does not depend on the locale. Recorded with GNU coreutils
9.12, and it also passes on 9.7.

```sh
behave run examples/sort
# sort vs sort: 35/35 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0 all output and exit codes match. The four failures are
stderr only: a clap usage message, straight instead of curly quotes for `-k0`, and
`-t ab` / `-c a b` errors that use different wording or add a usage hint:

```sh
behave diff examples/sort --impl ./uutils/sort
# 31/35 (stderr 4)
```

## `cat/`: 39 recorded cases for GNU `cat`

Plain copies, empty input, a missing final newline, several files and `-` (also `- -`),
numbering with `-n` and `-b` (and `-b` winning over `-n`, numbering that carries on across
files, even when a file has no final newline), `-s` squeezing (also across files), `-E`,
`-T`, `-v` on control, DEL and high bytes, `-A`/`-e`/`-t`, long options, `-u`, NUL bytes,
a file called `-n` after `--`, and the error paths (missing file, directory operand,
unknown option). Recorded with GNU coreutils 9.12, and it also passes on 9.7.

```sh
behave run examples/cat
# cat vs cat: 39/39 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0 everything matches except the two bad-option cases,
where clap prints its own usage message:

```sh
behave diff examples/cat --impl ./uutils/cat
# 37/39 (stderr 2)
```

## `wc/`: 38 recorded cases for GNU `wc`

Default counts on stdin and files, empty input, a last line without a newline, each of
`-l`, `-w`, `-c`, `-m`, `-L` (tabs counted to the next multiple of 8), combined flags and
the fixed column order whatever order you pass them in, long options, several files with a
total line, `-` between files, every `--total` mode, `--files0-from`, form feed and vertical
tab as word separators, NUL bytes, a file name with spaces, and the error paths (missing
file, directory operand, unknown option, bad `--total` value, `--files0-from` misuse).
Recorded with GNU coreutils 9.12, and it also passes on 9.7.

```sh
behave run examples/wc
# wc vs wc: 38/38 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0 every count matches; only the two bad-option cases differ,
where clap prints its own usage message:

```sh
behave diff examples/wc --impl ./uutils/wc
# 36/38 (stderr 2)
```

## `tac/`: 33 recorded cases for GNU `tac`

Reversing stdin and files, empty input, a last line without a newline, blank lines, files
reversed one by one (and a file without a trailing newline running into the next), `-`
between files, `-b`/`--before`, `-s`/`--separator` with one and several characters, an
accepted empty separator, `-r`/`--regex` (including GNU's backward matching, where
`-r -s '[0-9]+'` on `a1b22c333` prints `33c32b2a1`), NUL bytes, UTF-8, a long line, and
the error paths (missing file, unknown option, `-s` without a value, invalid regex).
Recorded with GNU coreutils 9.12, and it also passes on 9.7.

```sh
behave run examples/tac
# tac vs tac: 33/33 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0 every output matches, even the backward regex matching;
the 3 differences are error wording on stderr (clap usage text and the regex parser's
own message):

```sh
behave diff examples/tac --impl ./uutils/tac
# 30/33 (stderr 3)
```

## `numfmt/`: 41 recorded cases for GNU `numfmt`

`--to` and `--from` with `si`, `iec`, `iec-i` and `auto`, the four `--round` modes,
`--suffix`, `--padding` both ways, `--format` width and precision, `--grouping`,
`--from-unit`/`--to-unit`, several arguments, stdin, `--field` (one field and a range),
`--header`, `-d`, `-z`, the three `--invalid` modes, negative and decimal input, and the
error paths (invalid number, invalid or rejected suffix, a value too large to print,
unknown option, bad `--to` value, bad `--format`). Recorded with GNU coreutils 9.12, and it
also passes on 9.7.

```sh
behave run examples/numfmt
# numfmt vs numfmt: 41/41 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 32/41 match. Most differences are quoting and clap
wording on stderr, but one is real: `numfmt --from=si 2000Y` prints
`2000000000000000026575110144` and exits 0, where GNU refuses any value it cannot print
exactly (`value too large to be printed: '2e+27'`, exit 2):

```sh
behave diff examples/numfmt --impl ./uutils/numfmt
# 32/41 (stderr 9, stdout 1, exit 1)
```

## `od/`: 36 recorded cases for GNU `od`

Octal, hex, decimal and named-character output (`-b`, `-c`, `-a`, `-x`, `-d`, `-t x1` up
to `x8`, signed and unsigned bytes, `f4` floats), several types at once, the `z` printable
column, the four address radixes, `-j` and `-N` (with a `b` suffix), `-w`, repeated-line
collapsing with and without `-v`, `--endian`, `-S` strings, the traditional `+OFFSET`
form, empty input, and the error paths (unknown option, bad type, unsupported size, bad
radix, skip past end, missing file). Binary input is stored as base64 in the case file.
Recorded with GNU coreutils 9.12, and it also passes on 9.7.

```sh
behave run examples/od
# od vs od: 36/36 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 32/36 match. Every dump matches byte for byte; the four
differences are error wording on stderr (`Radix must be one of [o, d, x, n], got: z`
where GNU says `invalid output address radix 'z'; it must be one character from [doxn]`,
and similar for bad `-t` types):

```sh
behave diff examples/od --impl ./uutils/od
# 32/36 (stderr 4)
```

## `basenc/`: 35 recorded cases for GNU `basenc`

Encoding and decoding with every alphabet that exists since coreutils 9.4: `--base64`,
`--base64url`, `--base32`, `--base32hex`, `--base16`, `--base2msbf`, `--base2lsbf` and
`--z85` (including its multiple-of-4 rule), `-w` wrapping (default 76, `-w 0`, `-w 8`),
`-i` to skip garbage, newlines inside encoded input, file and `-` operands, and the error
paths (no encoding given, bad and negative `-w`, invalid input, unknown option, extra
operand, missing file), plus three decodes that hit a bad byte after valid input: GNU
still writes the complete groups it decoded before the error. Recorded with GNU coreutils 9.12, and it also passes on 9.7.
`--base58` (new in 9.8) and lowercase `--base16 -d` (accepted since 9.5) are left out so
the spec also replays on the older GNU in CI.

```sh
behave run examples/basenc
# basenc vs basenc: 35/35 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 26/32 match. All encoded and decoded output matches; the
six differences are on stderr: ASCII quotes where GNU uses `‘’` in a UTF-8 locale, an
extra `error: ` before `invalid input`, and clap rejecting `-w -1` and `--bogus` with its
own message. The `error: ` prefix and `-w -1` are already fixed on uutils main.
On uutils main (0.13.0) the three partial-decode cases fail too: `--z85`, `--base16` and
`--base64` print nothing before `invalid input`, while GNU keeps the decoded prefix
(tracked upstream in [#6008](https://github.com/uutils/coreutils/issues/6008) and
[#12923](https://github.com/uutils/coreutils/issues/12923)).

```sh
behave diff examples/basenc --impl ./uutils/basenc
# 26/32 (stderr 6)
```

## `seq/`: 39 recorded cases for GNU `seq`

One, two and three operands, negative and fractional steps, an empty range, decimal
precision taken from the operands (`0.10 0.05 0.25`), exponent and hex float input, `-w`
equal width (also with negatives and fractions), `-s` separators (empty and multi-char),
`-f` formats (`%03g`, `%e`, `%f`, text around the directive, `%%`), and the error paths:
zero increment, non-numeric operands, `nan`, missing and extra operands, a format with no
or two directives, `-w` together with `-f`, and an unknown option. Recorded with GNU
coreutils 9.12, and it also passes on 9.7. Huge start values are left out, since 9.12
changed how they are rounded.

```sh
behave run examples/seq
# seq vs seq: 39/39 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 31/39 match. Every number it prints matches; the eight
differences are on stderr. Most are ASCII quotes where GNU uses `‘’` in a UTF-8 locale
and clap's own `extra operand` message, but one is a real parsing difference: uutils lets
`--no-such-flag` through as a number and reports `invalid floating point argument`, where
GNU says `unrecognized option`.

```sh
behave diff examples/seq --impl ./uutils/seq
# 31/39 (stderr 8)
```

## `expr/`: 43 recorded cases for GNU `expr`

Arithmetic with truncating division and a modulo that keeps the dividend's sign,
operator precedence and parentheses, a sum past 64 bits, numeric versus string
comparison (`2 < 10` is true, `2 < 10a` compares as text), `|` and `&` with empty and
zero values, `:` and `match` (anchored at the start, a `\(...\)` group returns the text),
`substr`, `index`, `length`, `+` to quote a keyword, and every exit status: 1 when the
result is empty or zero, 2 for syntax errors, missing operands and a bad regex, and
division by zero. Recorded with GNU coreutils 9.12, and it also passes on 9.7.

```sh
behave run examples/expr
# expr vs expr: 43/43 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 40/43 match. Every result and exit status is the same;
the three differences are ASCII quotes in syntax errors where GNU uses `‘’` in a UTF-8
locale.

```sh
behave diff examples/expr --impl ./uutils/expr
# 40/43 (stderr 3)
```

## `printf/`: 38 recorded cases for GNU `printf`

Escapes in the format (`\n`, octal, `\x41`, `\u00e9`, `\c` to stop output), the format
reused for extra arguments and missing arguments read as empty, `%d` with width, `-`, `0`
and `+` flags, `%*d`, hex, octal and character-constant input (`'A` is 65), `%x %X %o`
with and without `#`, `%u` of -1, `%f %e %g` with precision, `%.3s`, `%c`, `%b` and `%q`,
`%%`, and the errors: a non-numeric or half-numeric argument (printed as far as it parsed,
exit 1), a value out of range, a missing format and an invalid conversion. Recorded with
GNU coreutils 9.12, and it also passes on 9.7.

```sh
behave run examples/printf
# printf vs printf: 38/38 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 33/38 match. Four are ASCII quotes in error messages where
GNU uses `‘’` in a UTF-8 locale. The fifth is `printf '%.2f' 2.675`: GNU parses the
argument into a binary `long double` (2.67499999...) and prints `2.67`, while uutils keeps
the exact decimal and prints `2.68`. uutils already tracks this as a known limitation (an
ignored test that needs `long double` precision), so it was not filed.

```sh
behave diff examples/printf --impl ./uutils/printf
# 33/38 (stderr 4, stdout 1)
```

## `factor/`: 31 recorded cases for GNU `factor`

Primes, composites, repeated factors, several arguments, 0, 1 and 2, `2^31-1`, the 64-bit
maximum and numbers above it up to 128 bits, a product of two large primes, a leading `+`,
leading zeros and spaces, `-h`/`--exponents`, numbers from stdin split on any whitespace,
and the errors: negative numbers (with and without `--`), words, decimals, hex, an empty
argument, a bad token in the middle (the rest still gets factored, exit 1) and an unknown
option. Recorded with GNU coreutils 9.12, and it also passes on 9.7.

```sh
behave run examples/factor
# factor vs factor: 31/31 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 21/31 match. Seven are ASCII quotes in error messages and
two are clap's wording for an unknown option. The last one is a real difference:
`factor ' 30 '` prints `30: 2 3 5` in uutils, while GNU skips only leading spaces and rejects
the trailing one (exit 1). Reported in
[uutils/coreutils#16142](https://github.com/uutils/coreutils/issues/16142), fix in
[#16143](https://github.com/uutils/coreutils/pull/16143).

```sh
behave diff examples/factor --impl ./uutils/factor
# 21/31 (stderr 10, stdout 1, exit 1)
```

## `cksum/`: 35 recorded cases for GNU `cksum`

The default CRC, `bsd`, `sysv`, `crc32b`, `md5`, `sha1`, `sha256`, `sha384`, `sha512`,
`blake2b` (default and `-l 256`) and `sm3`, tagged and `--untagged` output, `--base64`, `-z`,
stdin with and without `-`, several files, and `--check` with good, mismatched, malformed and
missing entries (`--quiet`, `--status`, `--strict`, `--ignore-missing`), plus the errors: a
missing file, a directory, a bad algorithm, a bad `-l`, `-l` with sha256, `--check` with
`-a crc` and an unknown option. Recorded with GNU coreutils 9.12. On 9.7, 33/35 pass: the list of
valid algorithms and the `--length` error changed in between.

```sh
behave run examples/cksum
# cksum vs cksum: 35/35 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 31/35 match. Three are error wording (clap's messages for a
bad algorithm and an unknown option, ASCII quotes in the `-l` error). The fourth is real:
`cksum -` prints `3015617425 6` in uutils, where GNU prints the name, `3015617425 6 -`. It was
already reported in [uutils/coreutils#15984](https://github.com/uutils/coreutils/issues/15984)
with a fix in review ([#16031](https://github.com/uutils/coreutils/pull/16031)).

```sh
behave diff examples/cksum --impl ./uutils/cksum
# 31/35 (stderr 3, stdout 1)
```

## `md5sum/`: 37 recorded cases for GNU `md5sum`

Digests of stdin (with and without `-`), one and two files, `--tag`, `-b`, `-t`, `-z` (also with
`--tag`), and the escaping of a name with a backslash. `--check` with good, mismatched, binary
(`*`), tagged and escaped lines, from stdin, with a missing or malformed entry, `--quiet`,
`--status`, `-w`, `--strict` and `--ignore-missing`, plus an empty or garbage checksum file. The
errors: a missing file, a directory, `--tag` with `--text`, `--quiet` or `--tag` where they make
no sense, and an unknown option. Recorded with GNU coreutils 9.12. On 9.7, 36/37 pass: 9.7
prints an escaped name as `\a\\b: OK` where 9.12 quotes it, `'a\b': OK`.

```sh
behave run examples/md5sum
# md5sum vs md5sum: 37/37 passed, 0 failed, 0 skipped
```

Against uutils coreutils (0.12.0 and main), 32/37 match. Four are error wording (clap's message
for an unknown option, no `Try --help` line after three usage errors). The fifth is real:
`md5sum -c` rejects the line md5sum writes for a name with a backslash or a newline
(`\b1946...  a\\b`), because only the tagged parser skips the leading `\`, and it unescapes
names on lines without it. Reported in
[uutils/coreutils#16166](https://github.com/uutils/coreutils/issues/16166), fix in
[#16167](https://github.com/uutils/coreutils/pull/16167).

```sh
behave diff examples/md5sum --impl ./uutils/md5sum
# 32/37 (stderr 5, stdout 1, exit 1)
```

## `tail/`: 33 recorded cases for GNU `tail`

`-n` and `-c` counts from the end and from a `+N` start (including `0`, `+0`, the `b`
multiplier, and more lines than the input has), obsolete `-2`, `+11` and `-3c`, `-z`, a
missing trailing newline, a multibyte character cut by `-c`, headers with several files,
`-q`/`-v`, `-` for stdin, empty files, the warning for `--pid` without `-f`, and error paths
(missing file, directory, bad counts, bad `-s` and `--pid` values, unknown options). The cases
never follow a file, so they finish instantly. Recorded with GNU coreutils 9.12. On 9.7, 32/33
pass: 9.7 prints the stdin header as `==> standard input <==` where 9.12 quotes it.

```sh
behave run examples/tail
# tail vs tail: 33/33 passed, 0 failed, 0 skipped
```

Against uutils coreutils built from main (0.13.0), output and exit codes all match; the seven
failures are error wording only (ASCII instead of curly quotes, clap usage errors, and an extra
`invalid digit found in string` after a bad `--pid`):

```sh
behave diff examples/tail --impl ./coreutils-main/tail
# 26/33, all stderr
behave diff examples/tail --impl ./coreutils-main/tail --ignore-stderr
# 33/33
```

## `base64/`: 34 recorded cases for GNU `base64`

Encoding from stdin, a file and `-`, padding for one, two and three bytes, binary input,
wrapping (default 76, `-w 0`, `-w 1`, `-w 20`, `--wrap=10`, and a size too large to
represent, which GNU treats as no wrapping), decoding wrapped input, missing and misplaced
padding, truncated input, spaces and CRLF line ends, `-i` with garbage, and error paths
(invalid characters, bad and negative `-w` values, missing file, directory, extra operand,
unknown option). Recorded with GNU coreutils 9.12; 9.7 passes all 34.

Unpadded input decodes since GNU coreutils 9.5; older releases stop with `invalid input`. The
cases that depend on it (`decode-truncated` here, `decode-missing-padding` and
`decode-truncated` in `base32/`) are tagged `gnu-9.5`, and CI, which runs on 9.4, skips them
with `--skip-tag gnu-9.5`.

```sh
behave run examples/base64
# base64 vs base64: 34/34 passed, 0 failed, 0 skipped
```

Against uutils coreutils built from main (0.13.0), 26/34 pass. Besides error wording, three
behaviour differences: a too-large `-w` is rejected instead of turning wrapping off (reported
in [#16180](https://github.com/uutils/coreutils/issues/16180), fix in
[#16181](https://github.com/uutils/coreutils/pull/16181)), `\r` before a newline is accepted
when decoding where GNU stops with `invalid input`, and on invalid input GNU writes the bytes
decoded so far while uutils writes nothing:

```sh
behave diff examples/base64 --impl ./coreutils-main/base64
# 26/34
```

## Grow it

```sh
behave add examples/cut --name 'fields: unicode' --stdin $'é,ü\n' -- -d, -f2
behave run examples/cut
```

`behave add` runs the original right away and stores what it did. To record a much
bigger spec automatically from `--help`, use `behave probe cut` (about 175 cases).


## `behave/`: behave's own CLI, recorded with behave

behave tests itself the same way it tests other tools: usage and unknown-command errors,
`behave normalizers`, missing spec dirs, and two end-to-end cases that write a tiny spec
for `echo` into the work dir and replay it (once with `run`, once with `diff --impl printf`,
which fails because `printf` drops the trailing newline). CI replays these on every push,
so a change to messages or exit codes shows up as a diff.

```sh
behave run examples/behave
# behave vs behave: 7/7 passed, 0 failed, 0 skipped
```

## `basename/` and `dirname/`: 35 + 26 recorded cases for GNU `basename` and `dirname`
Path edge cases that are easy to get wrong in a rewrite: trailing and repeated slashes,
`/`, `//` and `///`, the empty string, `.` and `..`, suffix removal (`-s`, a suffix equal
to the whole name is kept, suffix after a trailing slash), `-a`/`--multiple`, `-z`, names
with a leading dash, UTF-8 and a newline inside a name, plus the error paths (missing and
extra operand, missing `-s` argument, unknown options). Recorded with GNU coreutils 9.12,
and both also pass on 9.7, so they run in CI.

```sh
behave run examples/basename
# basename vs basename: 35/35 passed, 0 failed, 0 skipped
behave run examples/dirname
# dirname vs dirname: 26/26 passed, 0 failed, 0 skipped
```

Against uutils coreutils main, every path result matches (basename 31/35, dirname 24/26);
the differences are only error wording on stderr (ASCII quotes and clap's messages for
unknown options and a missing `-s` value).

```sh
behave diff examples/basename --impl ./uutils/basename
behave diff examples/dirname --impl ./uutils/dirname
```


## `fmt/`: 39 recorded cases for GNU `fmt`

Line filling at the default width and with `-w`, `-WIDTH` and `--width`, `-g` goal width,
`-s` split only, `-u` uniform spacing, `-c` crown and `-t` tagged paragraphs, `-p` prefix,
paragraph breaks on blank lines and indentation changes, long words, empty input, a missing
final newline, CRLF input (GNU keeps each `\r` as part of the word before it), a missing
file followed by a good one, and the error paths (bad, huge and missing widths, a goal
above the width, a missing file, unknown options). Recorded with GNU coreutils 9.12. GNU
9.7 fills two cases differently (multibyte words and `-w 20 -g 20`), so those are tagged
`gnu-9.12` and CI skips them.

```sh
behave run examples/fmt
# fmt vs fmt: 39/39 passed, 0 failed, 0 skipped
```

Against uutils coreutils main (0.13.0), 29/39, and 35/39 with `--ignore-stderr`. Two of the
four output differences are the known `--goal` difference ([uutils/coreutils#5162](https://github.com/uutils/coreutils/issues/5162)).
The other two are CRLF input: `printf 'one\r\ntwo\r\n' | fmt` prints `one\r two\r` with
GNU and `one two` with uutils, which drops the carriage returns. An earlier run of this suite
found an indented paragraph getting a line longer than `-w` (`    at a narrow width` at
`-w 20`), reported in [uutils/coreutils#16190](https://github.com/uutils/coreutils/issues/16190)
with a fix in [#16191](https://github.com/uutils/coreutils/pull/16191).

```sh
behave diff examples/fmt --impl ./uutils/fmt --ignore-stderr
```

## `realpath/`: 38 recorded cases for GNU `realpath`

Files in nested directories, `.` and `..` components, missing files with the default mode,
`-e` and `-m`, `-q`, `-z`, `-s`/`--no-symlinks`, `-L` and `-P`, `--relative-to` and
`--relative-base` (alone and together), root and double-slash paths, a trailing slash on a
file, an empty operand, `--`, and the error paths. Paths inside the case's temp directory are
normalized, so the spec replays anywhere. Recorded with GNU coreutils 9.12 (9.7 passes too).

```sh
behave run examples/realpath
# realpath vs realpath: 38/38 passed, 0 failed, 0 skipped
```


## `pr/`: 40 recorded cases for GNU `pr`

Columns (`-COLS` / `--columns`, `-a` across), `-d` double-space, `-t` / `-T` omit headers,
pinned `-h` / `-D` headers, `-l` length (including length that implies `-t`), `-o` indent,
`-n` / `-N` line numbers, `-m` merge, `-s` / `-S` separators, `-w` / `-W` width, `-f` / `-F`
form feeds, `+FIRST_PAGE` page ranges, `-J` join, `-c` / `-v` / `-e` / `-i`, multiple files,
stdin with `-`, empty input, `--`, and the error paths. Header dates are pinned with `-D` so
the cases stay deterministic. Recorded with GNU coreutils 9.12 (9.7 passes too).

```sh
behave run examples/pr
# pr vs pr: 40/40 passed, 0 failed, 0 skipped
```

Against uutils coreutils main, 25/40, and 27/40 with `--ignore-stderr`. Most
remaining misses are column separator/alignment (see
[uutils/coreutils#12313](https://github.com/uutils/coreutils/issues/12313)) and
unimplemented `-c`/`-v`/`-i`. One real bug was `-o` skipping the page header
([uutils/coreutils#16211](https://github.com/uutils/coreutils/issues/16211),
fix in [#16212](https://github.com/uutils/coreutils/pull/16212)).

```sh
behave diff examples/pr --impl ./uutils/pr --ignore-stderr
```

## `tee/`: 38 recorded cases for GNU `tee`

Stdin copy to stdout, one/multiple output files, overwrite vs `-a`/`--append`,
`-i`/`--ignore-interrupts`, `-p`, `--output-error` modes (`warn`, `warn-nopipe`,
`exit`, `exit-nopipe`) plus invalid values, flag combinations, empty and large
stdin, CRLF and unicode, `--`, and the error paths (directory operand, missing
parent directory, trailing slash on a file, unknown options). Recorded with GNU
coreutils 9.12 (9.7 passes too). What tee writes to each file is stored under
`expect.files`, so append vs overwrite is checked on the file contents.

```sh
behave run examples/tee
# tee vs tee: 38/38 passed, 0 failed, 0 skipped
```

Against uutils 0.13.0 stdout, exit codes and every written file match; the 4
failures are error wording (the `--output-error` value list and the clap message
for an unknown option):

```sh
behave diff examples/tee --impl ./uutils/tee
# 34/38 (stderr 4)
```


## `split/`: 40 recorded cases for GNU `split`

Line/byte/`-C` splits, `-n` chunk modes that write to stdout (`K/N`, `l/K/N`,
`r/K/N`) and to files, numeric/hex/`--additional-suffix`/`-a` suffixes,
custom prefix, `--filter=cat`, record separators (`-t`, NUL), `--verbose`
diagnostics, `-e` elide-empty, file and stdin/`-` inputs, `--`, and the common
error paths (zero/invalid sizes, missing file, bad chunk number, unknown
options). Recorded with GNU coreutils 9.12 (9.7 passes too). The 21 cases that
write pieces store them under `expect.files`, so the names and contents of
`xaa`, `xab` and so on are compared, not only what split prints.

```sh
behave run examples/split
# split vs split: 40/40 passed, 0 failed, 0 skipped
```

Against uutils 0.13.0 every piece split writes matches. One stdout miss is
`--verbose` printing nothing with `-n 3` (open as
[uutils/coreutils#15583](https://github.com/uutils/coreutils/issues/15583));
the other 9 are error wording (quote style and the clap message for an unknown
option):

```sh
behave diff examples/split --impl ./uutils/split
# 30/40 (stderr 9, stdout 1)
```


## `tsort/`: 33 recorded cases for GNU `tsort`

Topological sort of pairs from stdin, a file operand and `-`: chains, diamonds,
disconnected components, duplicate and self edges, pairs spread over lines or
packed on one line, tabs/CRLF/empty lines, numeric and UTF-8 tokens, a long
token, a 31-node chain, and the cycle paths (two-node, three-node, cycle with
a tail, two separate cycles) where GNU prints `input contains a loop` on stderr,
still emits every node and exits 1. Error paths: odd token count, missing file,
directory operand, extra operand, unknown options. `--help`, `--version` and
`-w` are left out on purpose: `-w` is accepted (and ignored) only since GNU
9.12, so older coreutils in CI would reject it. Recorded with GNU coreutils 9.12
(9.7 passes too).

```sh
behave run examples/tsort
# tsort vs tsort: 33/33 passed, 0 failed, 0 skipped
```

## `csplit/`: 37 recorded cases for GNU `csplit`

Context splitting by line numbers and regexes: `/re/` with `+N`/`-N` offsets,
`%re%` skips, `{N}` and `{*}` repeats, `-s`, `-z`, `-k`, `-f`, `-n` and `-b`
naming options, stdin via `-`, input without a final newline, and the error
paths (no match, line out of range or not increasing, bad repeat count, bad
regex, bad suffix format, missing file or operand). The cases that write pieces
store them under `expect.files`, so `xx00`, `xx01` and the names from `-f`, `-n`
and `-b` are compared along with the byte counts csplit prints.

```sh
behave run examples/csplit
# csplit vs csplit: 37/37 passed, 0 failed, 0 skipped
```

Against uutils 0.13.0 every piece csplit writes matches. The exit miss is
`-b "%'x"`, which GNU rejects and uutils accepts (open as
[uutils/coreutils#16350](https://github.com/uutils/coreutils/issues/16350));
the rest is error wording:

```sh
behave diff examples/csplit --impl ./uutils/csplit
# 22/37 (stderr 15, exit 1, stdout 1)
```

## `ptx/`: 36 recorded cases for GNU `ptx`

Permuted indexes from stdin and files: the default GNU mode (contexts run across
line ends), `-G` traditional mode with an output file operand, `-A` and `-r`
references, `-R`, `-w` and `-g` layout, `-f`, `-o`/`-i` word files, `-W`, `-b`
and `-S` regexes, `-F` truncation flags, `-O`/`--format=roff`/`-M` and `-T`
output, `-t`, plus the error paths (missing input or word file, bad width or
gap, unknown option, bad regex, bad `--format`, extra operands). The `-t` case
changed after GNU 9.7, so it is tagged `gnu-9.12` and skipped in CI.

```sh
behave run examples/ptx
# ptx vs ptx: 36/36 passed, 0 failed, 0 skipped
```

## `echo/`: 44 recorded cases for GNU `echo`

The standalone `echo` binary (not the shell builtin): plain words, empty
arguments, `-n`, and every `-e` escape (`\a \b \c \e \f \n \r \t \v \\`,
`\0NNN` and `\NNN` octal including the wrap past 255, `\xHH` with one, two or
no hex digits), unknown escapes kept as is, a trailing backslash, `-e`/`-E`
where the last one wins, and the option rules that trip up rewrites: an unknown
flag or a cluster like `-nx` or `-n-` is printed as text, `--` is printed, a
flag after the first word is printed, and `--help` with other arguments is just
text. `--help` and `--version` alone are left out because their text changes
between releases. Recorded with GNU coreutils 9.12 (9.7 and uutils 0.12.0 pass
too).

```sh
behave run examples/echo
# echo vs echo: 44/44 passed, 0 failed, 0 skipped
```

## `readlink/`: 45 recorded cases for GNU `readlink`

Plain `readlink` on a regular file, a missing file and an empty operand (silent
by default, messages with `-v`/`--verbose`, `-q`/`-s` and `-v` where the last
one wins), real links read through `/proc/self/root` and `/proc/self/cwd`,
`-n` (and the warning when it is ignored with several operands), `-z`, a mix of
links and non-links, `-f`/`-e`/`-m` and their long forms on files, directories,
`.` and `..` components, missing last or middle components, a file used as a
directory, root and `//`, an empty operand, `--` before a name starting with a
dash, and the option errors. Paths inside the case's temp directory are
normalized, so the spec replays anywhere on Linux. Recorded with GNU coreutils
9.12 (9.7 passes too).

```sh
behave run examples/readlink
# readlink vs readlink: 45/45 passed, 0 failed, 0 skipped
```

## `env/`: 55 recorded cases for GNU `env`

`-i`/`--ignore-environment` and a lone `-`, assignments (empty value, repeated
name, `=` and spaces in the value, no name), `-u`/`--unset` with its errors, the
case's own environment passed through, `-0` (and its error with a command), `--`,
running a command (exit status, missing, not executable, a directory),
`-C`/`--chdir`, `-S`/`--split-string` (quotes, escapes, `\c`, comments,
`${VAR}` and its errors), `-v`, the signal options, `-a`/`--argv0` and the option
errors. Recorded with GNU coreutils 9.12, which shell-quotes printed values
(honoring `QUOTING_STYLE`) and adds `--env0-from`; those cases and the changed
`-v` wording are tagged `gnu-9.12`, and `-a` is tagged `gnu-9.5`.

```sh
behave run examples/env
# env vs env: 55/55 passed, 0 failed, 0 skipped
```

## `dircolors/`: 46 recorded cases for GNU `dircolors`

`-b`/`-c` and their long forms, the shell guessed from `SHELL` (bash, csh, tcsh, fish,
unset), `-p` and `--print-ls-colors`, and custom databases from a file or stdin: `TERM`
and `COLORTERM` filters with globs, comments and blank lines, every file-type keyword,
case-insensitive keywords, ignored `COLOR`/`OPTIONS`/`EIGHTBIT`, extension entries,
values with quotes and colons. Error paths: an unknown keyword (with `file:line`), a
keyword without a value, a missing file, a directory, extra operands, `-p` with `-b`, and
option errors. With `TERM=dumb` the default database matches no terminal, so the output
is empty. Recorded with GNU coreutils 9.12; cases that print the built-in database are
tagged `gnu-9.12` because its contents change between releases. This suite found
[uutils/coreutils#16462](https://github.com/uutils/coreutils/issues/16462) (unknown keyword error without `file:line`)
and [#16470](https://github.com/uutils/coreutils/issues/16470) (directory operand exit status).

```sh
behave run examples/dircolors
# dircolors vs dircolors: 46/46 passed, 0 failed, 0 skipped
```

## `test/`: 54 recorded cases for GNU `test`

Zero, one, two, three and four argument forms, `!`, string tests (`-n`, `-z`, `=`, `==`,
`!=`, `<`, `>`), integer comparisons with leading zeros, signs, blanks and values past
64 bits, `-l STRING` as an integer operand, `-a`/`-o` precedence, parentheses, file tests
(`-e`, `-f`, `-d`, `-s`, `-r`, `-ef`, `-nt`, `-ot`) and `-t`. A lone `--help` or
`--version` is just a non-empty string for `test`. Error paths: invalid integers, an
unbalanced parenthesis, unknown unary and binary operators, an extra argument and a
missing operand. Recorded with GNU coreutils 9.12; the `<` and `>` cases are tagged
`gnu-9.6`, the release that added those operators.

```sh
behave run examples/test
# test vs test: 54/54 passed, 0 failed, 0 skipped
```

## `date/`: 50 recorded cases for GNU `date`

Fixed dates with `TZ=UTC` and `LC_ALL=C`: `@epoch` input (fractions, negative), ISO 8601,
RFC 5322 and RFC 3339 output at every precision, format conversions with padding flags
and widths, `%N` precisions, the `%z` variants, composite formats, relative dates (days,
months past the end of a month, weeks ago, next weekday, last year), offsets and `TZ="..."`
in the input, `-f` files and stdin, the `E` and `O` modifiers (which fall back to the plain
conversion in the C locale), and an unknown conversion such as `%Q`, which GNU
prints unchanged. Error paths: an invalid date, a bad `--iso-8601` value, an extra operand,
a format without `+`, a missing `-r` file. Recorded with GNU coreutils 9.12; the
"multiple output formats" and `--debug` cases are tagged `gnu-9.12` and `--resolution` is
tagged `gnu-9.6`. This suite found [uutils/coreutils#16519](https://github.com/uutils/coreutils/issues/16519)
(`%f`, `%Q` and friends expanded instead of printed literally).

```sh
behave run examples/date
# date vs date: 50/50 passed, 0 failed, 0 skipped
```

## `xargs/`: 48 recorded cases for GNU `xargs`

Argument building from stdin or `-a`/`--arg-file`: default `echo`, `-n`/`-L`/`-l` batching,
`-d` and `-0` delimiters, `-I`/`-i`/`--replace` (including with the default command, which
prints a blank line per item), shell-like quoting and backslash escapes, `-E`/`-e`/`--eof`
(including `--eof -l` and `-e -l`, which still enable line mode because the optional EOF
value is not taken from the next option), `-e=cd` keeping the `=` in the EOF string, `-e`
attached inside a cluster (`-recd`), a command argument that looks like `-e` left alone,
`-d -` splitting on dashes, `--`, a custom `printf` command, Unicode and CRLF input, and a
hyphen-leading arg-file name. Error paths: unknown options, bad `-n`/`-L`/`-s`
values, a missing `-I` value, an empty `-d`, a missing arg file, and a missing command.
`--help`, `--version`, `--show-limits`, `-t`, `-p`, `-o`, `-P` greater than 1, and `-s` size
limits that depend on ARG_MAX are left out so the suite stays deterministic and CI-safe.
Recorded with GNU findutils 4.10.0. This suite is what found [uutils/findutils#984](https://github.com/uutils/findutils/issues/984)
(`-I` with the default command) and [#985](https://github.com/uutils/findutils/issues/985) (option values that start with a dash).

```sh
behave run examples/xargs
# xargs vs xargs: 48/48 passed, 0 failed, 0 skipped
```

## `find/`: 44 recorded cases for GNU `find`

Name, path and regex tests (`-name`, `-iname`, `-path`, `-regex`, `-iregex`,
`-regextype posix-extended`), `-type` with a list, `-empty`, `-size` in bytes and with
`+`/`-`, `-maxdepth`/`-mindepth`, `-depth`, `-prune`, `!`, parentheses, the comma
operator, `-quit`, `-print0`, `-printf` (path parts, mode, size, width flags, escapes,
mtime fields including `%TS`, `%TT`, `%T+`, `%T@`, `%TX` and `%t`), `-newer`,
`-newermt`, `-mmin`, and `-exec`/`-execdir` with `;` and `+`. Error paths: a missing
start path, a missing argument, an unknown predicate, an unbalanced parenthesis, a bad
`-size` unit and a bad `-maxdepth`. Each case creates the same small tree with fixed
file times, and the spec uses the `sortlines` normalizer because the order in which
`find` lists a directory is not specified. `-printf` directives that depend on the file
system (`%k`, `%b`, directory sizes) are left out. Recorded with GNU findutils 4.10.0.

```sh
behave run examples/find
# find vs find: 44/44 passed, 0 failed, 0 skipped
```

Against [bfs](https://github.com/tavianator/bfs) 4.1.7: 34/44. Eight differences are
error wording. `-regex '.*\.[a-z]+'` matches nothing in bfs because its default regex
type is POSIX basic, where GNU defaults to Emacs syntax; bfs documents that. The last one
is `%TX`: GNU prints the seconds with a fractional part (`13:00:00.0000000000`, as its
manual describes for `X`), bfs prints `13:00:00`.

```sh
behave diff examples/find --impl bfs
```


## `sysctl/`: 31 recorded cases for procps-ng `sysctl`

Read-only lookups of stable keys (`kernel.ostype`, `fs.overflowuid`, `fs.overflowgid`,
`kernel.overflowuid`): default `name = value` output, `-n`/`--values`, `-N`/`--names`
(including `-n -N` and `-nN`), slash keys such as `kernel/ostype`, `--`, and `-q` on a
read. Also the BSD no-op flags `-o` and `-x` (they must not consume the next key),
`-e`/`--ignore` with missing keys, a missing key that still prints later keys, and an
absolute `/proc/sys/...` path that GNU rejects. `--help`, `--version`, `-a`/`-A`/`-X`,
`-w`, `-p`/`--load`, `--pattern`, and `-b` are left out so the suite stays deterministic
and CI-safe (no host-specific values, no writes, no full dumps). Recorded with
procps-ng 4.0.4. This suite is what found [uutils/procps#835](https://github.com/uutils/procps/issues/835)
(`-o`/`-x` swallowing the next operand). CI puts `/usr/sbin` on `PATH` because `sysctl`
often lives there.

```sh
PATH="/usr/sbin:$PATH" behave run examples/sysctl
# sysctl vs sysctl: 31/31 passed, 0 failed, 0 skipped
```

Against uutils procps main (before #837): 24/31. Four of the misses are the `-o`/`-x`
bugs; the other three are error wording on a missing key and GNU rejecting an absolute
`/proc/sys` path.

```sh
PATH="/usr/sbin:$PATH" behave diff examples/sysctl --impl ./uutils/sysctl
```


## `awk/`: 59 recorded cases for POSIX `awk`

Field splitting (`-F`, `FS` as a single space, a tab, assigning past `NF`, shrinking
`NF`, `OFS` after `$1=$1`), record handling (paragraph mode with `RS=""`, a single
character `RS`, `getline`, `next`, `exit` and its status), `printf` conversions with
widths, flags and `*`, number output (`OFMT`, `CONVFMT`, integral values), numeric
string comparisons on input fields, `substr`, `index`, `match`, `gsub` with `&`,
`split`, regex bracket expressions and intervals, arrays with `SUBSEP`, functions,
pipes, `system()` and `getline` from a missing file. Everything is plain POSIX awk with
ASCII input, so the cases mean the same thing in every implementation. Recorded with the
one true awk (version 20261106).

```sh
behave diff examples/awk --impl gawk
# awk vs gawk: 59/59 passed, 0 failed, 0 skipped
```

mawk 1.3.4 passes 58/59: `substr("hello", -1, 3)` gives `hell` where the others give
`hel`. `gawk --posix` passes 56/59, because POSIX mode rejects `length()` of an array and
returns the raw wait status from `system()` (768 for `exit 3`).
Against [GoAWK](https://github.com/benhoyt/goawk) 1.32.0: 58/59. `printf "%u", 1e19`
prints `9223372036854775808` instead of `10000000000000000000`.

```sh
behave diff examples/awk --impl goawk
```


## `sed/`: 78 recorded cases for GNU `sed`

The `s` command (`g`, a numeric flag, `Ng`, `p`, `I`, `M`, `w /dev/stdout`, `&`,
back-references in BRE and ERE, a newline in the replacement, `\U`, `\u`, `\L`, an empty
regex that reuses the last one), addresses (line numbers, `$`, regex ranges, `first~step`,
`addr,+N`, `addr,~N`, `0,/re/`, `!`, braces), the editing commands (`a`, `i`, `c`, `y`,
`=`, `l`, `q` and `Q` with exit codes, `n`/`N`/`P`/`D`, hold space, `z`, `r`, `F`, labels
with `t` and `T`), the options `-e`, `-f`, `-s`, `-z`, `-i`, `-E`, `-l` and error
messages. Recorded with GNU sed 4.9.

```sh
behave run examples/sed
# sed vs sed: 78/78 passed, 0 failed, 0 skipped
```

Against [uutils/sed](https://github.com/uutils/sed) 0.3.0 (main at ccbcb5b): 63/78, or
70/78 with `--ignore-stderr`. Error messages use another format, and a missing input
file exits 1 instead of 2. The output differences:

- `\U`, `\u` and `\L` in the replacement are copied as letters: `s/\w\+/\u&/g` turns
  `hello world` into `uhello uworld`.
- `2,3c changed` deletes the range but never prints `changed`; a one-address `2c` works.
- `-z 's/^/>/'` on `a\0b\0` gives `>a\0b\0`, so the input is read as one record.
- `sed` with no script prints the full help instead of a usage error.

```
✗ cmd: c changes a range to one line  0038-cmd-c-changes-a-range-to-one-line.yaml
  $ sed '2,3c changed'
  stdout:
      one
    - changed
      four
```

BusyBox 1.37.0 `sed` passes 49/78. It rejects `first~step`, `addr,~N`, the `I` address
flag, the `M` flag, `Q`, `z`, `F`, `l 10`, `-s`, `-z` and `-l`, copies `\U` and `\u`
as letters, exits 1 for `2q5`, and `s/o/0/2g` replaces from the
first match (POSIX leaves a number combined with `g` unspecified).

```sh
behave diff examples/sed --impl "busybox sed"
```

## `pathchk/`: 24 recorded cases for GNU `pathchk`

Plain, absolute and several names, the empty name (with and without `-P`), a leading `-` in
the first or a later component under `-P`, `-p` with portable characters, a space, a
non-ASCII letter, a 15-byte component and a path over 256 bytes, the default limits (a
256-byte component, a path over 4096 bytes), `-p -P` together, one bad name among good
ones, a name under a regular file, `.` and `..`, a trailing slash, `a//b`, and the usage
errors. Recorded with GNU coreutils 9.7.

```sh
behave run examples/pathchk
# pathchk vs pathchk: 24/24 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 12/24 match, and all 24 match with `-ignore-stderr`: every
exit code and stdout agrees. The 12 differences are wording. uutils says `leading hyphen in
file name component '-b'` where GNU names the whole path, `nonportable` where GNU writes
`non-portable`, uses ASCII quotes, prints clap's usage errors, and for `-p` on a long path
reports `limit 256` where GNU reports `limit 255`.

```sh
behave diff examples/pathchk --impl ./uutils/pathchk
# 12/24 (stderr 12)
behave diff examples/pathchk --impl ./uutils/pathchk -ignore-stderr
# 24/24
```

## `mktemp/`: 24 recorded cases for GNU `mktemp`

Plain, `-d`, `-u` (dry run), `--suffix`, templates with too few X's or none, X's followed
by `.txt`, a suffix with a slash, two templates, `--tmpdir`, `-p` and `-t` into existing and
missing directories, `-q`, a template under a missing directory, `-d -u`, `-d --suffix`,
and the usage errors. The random part of each name changes on every run, so the spec uses
the `tmpname` normalizer, which turns `tmp.Xk3j2Qa9Lm` into `$TMPNAME`. Recorded with GNU
coreutils 9.7.

```sh
behave run examples/mktemp
# mktemp vs mktemp: 24/24 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 15/24 match, and all 24 match with `-ignore-stderr`: every
exit code, created name and directory layout agrees. Seven of the nine differences are
ASCII quotes where GNU prints curly ones in a UTF-8 locale, and the other two are clap's
usage errors.

```sh
behave diff examples/mktemp --impl ./uutils/mktemp
# 15/24 (stderr 9)
behave diff examples/mktemp --impl ./uutils/mktemp -ignore-stderr
# 24/24
```

## `sum/`: 22 recorded cases for GNU `sum`

The BSD (`-r`, the default) and System V (`-s`, `--sysv`) checksums on stdin, empty input,
one and two files, an empty file, `-` among files, files over one block, raw bytes, `-r`
and `-s` given together in both orders, a missing file alone and among good ones, a
directory, a file named `-s` after `--`, and the usage error. Recorded with GNU coreutils 9.7.

```sh
behave run examples/sum
# sum vs sum: 22/22 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.13.0, 21/22 match; the one difference is clap's usage error for an
unknown option. uutils 0.12.0 also differed on `sum -s -r`: GNU lets the last of the two
options win and prints the BSD checksum, while 0.12.0 kept System V. 0.13.0 matches GNU there.

```sh
behave diff examples/sum --impl ./uutils/sum
# 21/22 (stderr 1)
```

## `stat/`: 25 recorded cases for GNU `stat`

Only format output that does not depend on the machine: `%s`, `%n`, `%N`, `%F`, `%h`, `%%`,
an unknown directive, a lone trailing `%`, width, padding and precision, `--printf` with
backslash, octal and hex escapes, `-c` leaving escapes alone, an empty format, two files,
an empty file, a directory, missing files, `-t` and `-f`, and the usage errors. Recorded
with GNU coreutils 9.7.

```sh
behave run examples/stat
# stat vs stat: 25/25 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.13.0, 21/25 match. Two are clap's usage errors. The other two are
real: `stat -c ''` prints the full default report where GNU prints an empty line, and
`stat -c %N` prints the name without the single quotes GNU adds. uutils 0.12.0 still quoted
the name, so that one is new in 0.13.0.

```sh
behave diff examples/stat --impl ./uutils/stat
# 21/25 (stderr 2, stdout 2)
```

## `truncate/`: 27 recorded cases for GNU `truncate`

Shrinking and zero-extending existing files, creating new files, `-c` (`--no-create`),
relative sizes (`+N`, `-N`, clamping at 0), at-most (`<N`), at-least (`>N`), rounding to
multiples (`/N`, `%N`), `-r` reference files with and without relative offsets, `1K` vs
`1KB` unit suffixes, multiple files, `--` for a `-s` filename, and error paths. Each case
records the resized or created file contents under `expect.files` (NUL-extended files as
size and SHA-256). Recorded with GNU coreutils 9.7.

```sh
behave run examples/truncate
# truncate vs truncate: 27/27 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 23/27 match; all four differences are stderr wording
(one curly vs straight quote on an invalid size and three clap usage errors). Every
written file matches, and `--ignore-stderr` passes 27/27.

```sh
behave diff examples/truncate --impl ./uutils/truncate
# 23/27 (stderr 4)
behave diff examples/truncate --impl ./uutils/truncate --ignore-stderr
# 27/27
```

## `mv/`: 25 recorded cases for GNU `mv`

Renaming and overwriting files, `-f`, `-n` (`--no-clobber`), `--update=none` and
`--update=all`, `-u` with deterministic file mtimes, simple, numbered and custom-suffix
backups (`-b`, `--backup=numbered`, `-S`), moving into a directory, `-t`, `-T`, `-v`,
`--` for a `-f` filename, and error paths. Each case records both the created or updated
files (`expect.files`) and the moved-away source files (`expect.removed`). Recorded with
GNU coreutils 9.7.

```sh
behave run examples/mv
# mv vs mv: 25/25 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 21/25 match; the four differences are stderr wording
(`-T` against a directory omits the source name in the error message, plus three clap
usage errors). Every written and removed file matches, and `--ignore-stderr` passes 25/25.

```sh
behave diff examples/mv --impl ./uutils/mv
# 21/25 (stderr 4)
behave diff examples/mv --impl ./uutils/mv --ignore-stderr
# 25/25
```

## `cp/`: 29 recorded cases for GNU `cp`

Copying and overwriting files, `-f`, `-n` (`--no-clobber`), `--update=none` and
`--update=all`, `-u` with deterministic file mtimes, simple, numbered and custom-suffix
backups (`-b`, `--backup=numbered`, `-S`), copying into a directory, `-t`, `-T`,
recursive directory copy (`-r`), `--parents`, `-v`, `--` for a `-f` filename, and
error paths. Each case records the created or updated files under `expect.files`.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/cp
# cp vs cp: 29/29 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 24/29 match; all five differences are stderr wording
(`-T` against a directory omits the source name, `target: 'c' is not a directory`, and
three clap usage errors). uutils 0.13.0 adds the source name to the `-T` error and
reaches 25/29. Every written file matches, and `--ignore-stderr` passes 29/29 on both.

```sh
behave diff examples/cp --impl ./uutils/cp
# 24/29 on 0.12.0 (stderr 5), 25/29 on 0.13.0 (stderr 4)
behave diff examples/cp --impl ./uutils/cp --ignore-stderr
# 29/29
```

## `rm/`: 22 recorded cases for GNU `rm`

Removing single and multiple files, mixed existing and missing operands, `-f` (existing,
missing, and no operands), recursive directory removal (`-r`, `-R`, `-rf`), `-d`
(regular file and non-empty directory error), `-v` and `-rv`, `--` for a `-f`
filename, refusing `.`, and error paths. Each case records the deleted files under
`expect.removed`. Recorded with GNU coreutils 9.7.

```sh
behave run examples/rm
# rm vs rm: 22/22 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0 and 0.13.0, 21/22 match; the only difference is clap's
unknown-option error wording. Every removed file matches, and `--ignore-stderr` passes
22/22 on both.

```sh
behave diff examples/rm --impl ./uutils/rm
# 21/22 (stderr 1)
behave diff examples/rm --impl ./uutils/rm --ignore-stderr
# 22/22
```

## `ln/`: 26 recorded cases for GNU `ln`

Hard links and symbolic links, `-f` overwriting regular files, dangling symlinks,
relative symlinks (`-sr`) into and across subdirectories, backups (`-b`,
`--backup=numbered`, `-S`), linking into a directory, `-t`, `-T`, `-v` and `-sv`,
`--` for a `-a.txt` filename, single-operand link into cwd, and error paths. Each case
records the created files and symlink targets under `expect.files`. Recorded with GNU
coreutils 9.7.

```sh
behave run examples/ln
# ln vs ln: 26/26 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 18/26 match: `ln -v` prints `->` instead of `=>` for a
hard link (1 stdout diff) and 7 error messages differ in wording (25/26 with
`--ignore-stderr`). uutils 0.13.0 fixes the `-v` hard-link arrow and three of the error
messages, reaching 22/26 (26/26 with `--ignore-stderr`). Every written file and symlink
target matches on both.

```sh
behave diff examples/ln --impl ./uutils/ln
# 18/26 on 0.12.0 (stderr 7, stdout 1), 22/26 on 0.13.0 (stderr 4)
behave diff examples/ln --impl ./uutils/ln --ignore-stderr
# 25/26 on 0.12.0, 26/26 on 0.13.0
```

## `mkdir/`: 25 recorded cases for GNU `mkdir`

Single and multiple directories, `-p` / `--parents` nested creation (including existing
directories, trailing slashes, and dot segments), `-v` and `-pv`, `-m` octal and
symbolic modes, `--` for a leading-hyphen name, partial failure continuing to later
operands, and error paths. Each case records created empty directories under
`expect.files`. Recorded with GNU coreutils 9.7.

```sh
behave run examples/mkdir
# mkdir vs mkdir: 25/25 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 18/25 match: 7 error messages differ in wording
(existing directory/file errors omit `cannot create directory`, `-p` through a file
names the full path instead of the file component, invalid `-m` mode prints a different
message, and missing/unknown arguments use clap's format). Every created directory and
exit code matches, so `--ignore-stderr` passes 25/25.

```sh
behave diff examples/mkdir --impl ./uutils/mkdir
# 18/25 (stderr 7)
behave diff examples/mkdir --impl ./uutils/mkdir --ignore-stderr
# 25/25
```

## `rmdir/`: 21 recorded cases for GNU `rmdir`

Single and multiple empty directories, trailing slashes, `-p` / `--parents` nested
removal (including stopping at a non-empty parent), `--ignore-fail-on-non-empty`
(both alone and with `-p`, and still failing on missing paths), `-v` and `-pv`,
`--` for a leading-hyphen name, partial failure continuing to later operands, refusing
`.`, and error paths. Each case seeds empty directories with trailing `/` under
`files` and records removed directories under `expect.removed`. Recorded with GNU
coreutils 9.7.

```sh
behave run examples/rmdir
# rmdir vs rmdir: 21/21 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 18/21 match: `rmdir -p` omits the word `directory`
when a parent is non-empty, and missing/unknown arguments use clap's format. Every
removed directory and exit code matches, so `--ignore-stderr` passes 21/21.

```sh
behave diff examples/rmdir --impl ./uutils/rmdir
# 18/21 (stderr 3)
behave diff examples/rmdir --impl ./uutils/rmdir --ignore-stderr
# 21/21
```

## `dd/`: 25 recorded cases for GNU `dd`

Copying between stdin, stdout, and files with `if=` / `of=`, `bs=`, `ibs=` / `obs=`,
`count=` (including `count=0`), `skip=`, `seek=` (binary NUL-padded output file),
`status=none` and `status=noxfer`, `conv=ucase`, `lcase`, `swab` (even and odd length),
`notrunc`, `excl`, `nocreat`, `block` / `unblock` with `cbs=`, `oflag=append`,
`iflag=count_bytes` / `skip_bytes`, and error paths. Written files (both text and binary
SHA-256) are recorded under `expect.files`. Recorded with GNU coreutils 9.7.

```sh
behave run examples/dd
# dd vs dd: 25/25 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 24/25 match: the only difference is `conv=excl` on an
existing output file printing `Already exists` instead of `File exists`. Every written
file, stdout byte, and exit code matches, so `--ignore-stderr` passes 25/25.

```sh
behave diff examples/dd --impl ./uutils/dd
# 24/25 (stderr 1)
behave diff examples/dd --impl ./uutils/dd --ignore-stderr
# 25/25
```

## `ls/`: 27 recorded cases for GNU `ls`

Default and `-1` listings, hidden files (`-a`, `-A`), `-d`, type indicators (`-F`,
`-p`, `--indicator-style=file-type`), sorting (`-r`, `-S`, `-t`, `-X`, `-v`,
`--group-directories-first`), recursive listing (`-R`), comma format (`-m`), filtering
(`-B`, `-I`, `--hide`), symlink dereferencing (`-L`, `-H`, including a dangling
symlink), quoting (`-Q`, `--quoting-style=c`), `--`, and error paths. Cases seed
regular files, empty directories, and symlinks under `files`. Recorded with GNU
coreutils 9.7.

```sh
behave run examples/ls
# ls vs ls: 27/27 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 26/27 match: the only difference is clap's error
wording on `--no-such-flag`. Every listing, indicator, sort order, and exit code
matches, so `--ignore-stderr` passes 27/27.

```sh
behave diff examples/ls --impl ./uutils/ls
# 26/27 (stderr 1)
behave diff examples/ls --impl ./uutils/ls --ignore-stderr
# 27/27
```

## `install/`: 26 recorded cases for GNU `install`

Copying files to new or existing destinations, into directories (`-t`, `-T`),
creating directories (`-d`) and leading parent directories (`-D`, `-D -t`),
backups (`-b`, `--backup=numbered`, `-S`), verbose output (`-v`), compare (`-C`),
following source symlinks, `--`, and error paths. Written files and created
directories are recorded under `expect.files`. Recorded with GNU coreutils 9.7.

```sh
behave run examples/install
# install vs install: 26/26 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 23/26 match: `install -v -d a/b` prints only
`creating directory 'a/b'` without the command prefix or the parent directory `a`,
and two error messages differ in wording. With `--ignore-stderr`, 25/26 match.

```sh
behave diff examples/install --impl ./uutils/install
# 23/26 (stderr 2, stdout 1)
behave diff examples/install --impl ./uutils/install --ignore-stderr
# 25/26 (stdout 1)
```

## `du/`: 27 recorded cases for GNU `du`

Apparent sizes (`-b`, `--apparent-size`, `-h`), directory trees (`-a`, `-s`, `-d`,
`-c`, `-S`), empty directories, inode counts (`--inodes`), symlink handling (`-P`,
`-L`, `-H`), exclusions (`--exclude`, `-X`), NUL-delimited output and input (`-0`,
`--files0-from`), thresholds (`-t`), fixed timestamps (`--time`, `--time-style=full-iso`),
`--`, and error paths. Cases seed regular files, empty directories, and symlinks under
`files`. Recorded with GNU coreutils 9.7.

```sh
behave run examples/du
# du vs du: 27/27 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 25/27 match: both differences are stderr wording on
`-s -d 1` and `--no-such-flag`. Every size, inode count, timestamp, and exit code
matches, so `--ignore-stderr` passes 27/27.

```sh
behave diff examples/du --impl ./uutils/du
# 25/27 (stderr 2)
behave diff examples/du --impl ./uutils/du --ignore-stderr
# 27/27
```

## `shuf/`: 25 recorded cases for GNU `shuf`

Deterministic shuffling with `--random-source`, integer ranges (`-i`), argument lists
(`-e`), stdin and file input (including empty input and missing trailing newline),
head counts (`-n`, including 0 and larger than input), sampling with replacement (`-r`),
NUL-terminated input and output (`-z`), writing to an output file (`-o`, checked under
`expect.files`), `--`, and error paths. Recorded with GNU coreutils 9.7.

```sh
behave run examples/shuf
# shuf vs shuf: 25/25 passed, 0 failed, 0 skipped
```

Against uutils coreutils 0.12.0, 20/25 match: all five differences are stderr wording on
invalid ranges, negative `-n`, extra operands, and unknown options. Every permutation,
written file, and exit code matches, so `--ignore-stderr` passes 25/25.

```sh
behave diff examples/shuf --impl ./uutils/shuf
# 20/25 (stderr 5)
behave diff examples/shuf --impl ./uutils/shuf --ignore-stderr
# 25/25
```


## `mkfifo/`: 20 recorded cases for GNU `mkfifo`

Single and multiple FIFOs, `-m`/`--mode` (octal, symbolic, special-bit rejection),
subdirectories, `--`, existing file/FIFO/dir/symlink collisions, partial failures,
missing parent directory, and error paths. Uses `[fifo]` in input `files` and
`expect.files`. Recorded with GNU coreutils 9.7.

```sh
behave run examples/mkfifo
# mkfifo vs mkfifo: 20/20 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/mkfifo --impl ./coreutils-0.12.0/mkfifo
# 17/20: three stderr-only errors (invalid mode, missing operand, unknown option)
behave diff examples/mkfifo --impl ./coreutils-0.12.0/mkfifo --ignore-stderr
# 20/20
```


## `sha256sum/`: 25 recorded cases for GNU `sha256sum`

Stdin and file hashing, `-b`/`-t`, `--tag` BSD format, NUL-terminated `-z`,
escaped backslash filenames, `--`, `-c`/`--check` (valid, BSD tag, stdin, mismatch,
`--quiet`, `--status`, `--ignore-missing`, `--strict`, `-w`/`--warn`, all malformed),
missing file, directory operand, and unknown option. Recorded with GNU coreutils 9.7.

```sh
behave run examples/sha256sum
# sha256sum vs sha256sum: 25/25 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/sha256sum --impl ./coreutils-0.12.0/sha256sum
# 24/25: only unknown option (-Q) differs on stderr
behave diff examples/sha256sum --impl ./coreutils-0.12.0/sha256sum --ignore-stderr
# 25/25
```

## `chmod/`: 26 recorded cases for GNU `chmod`

Octal modes (including `000`, sticky `1755`, setgid `2755`, setuid `4755`),
symbolic clauses (`u+x`, `go-r`, `a=r`, `u=rwx,g=rx,o=`, `g=u`, `a=rX` on file
and directory), multiple files, `-R` recursive trees, `--reference`, `-v`/`-c`/`-f`,
symlinks and dangling symlinks, `--`, and error paths. Uses `expect.modes` to check
the resulting permission bits. Recorded with GNU coreutils 9.7.

```sh
behave run examples/chmod
# chmod vs chmod: 26/26 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/chmod --impl ./coreutils-0.12.0/chmod
# 23/26: three stderr-only errors (invalid mode, missing operand, unknown option)
behave diff examples/chmod --impl ./coreutils-0.12.0/chmod --ignore-stderr
# 26/26
```

## `b2sum/`: 25 recorded cases for GNU `b2sum`

Stdin and file BLAKE2b hashing, `-l`/`--length` (8, 128, 256, 0 default, non-multiple
of 8 error), `-b`, `--tag` (default and with `-l`), NUL-terminated `-z`, `--`,
`-c`/`--check` (valid, BSD tag with length, mismatch, `--quiet`, `--status`,
`--ignore-missing`, `--strict`, `-w` warning on malformed line), missing file, and
unknown option. Recorded with GNU coreutils 9.7.

```sh
behave run examples/b2sum
# b2sum vs b2sum: 25/25 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/b2sum --impl ./coreutils-0.12.0/b2sum
# 24/25: only unknown option (-Q) differs on stderr
behave diff examples/b2sum --impl ./coreutils-0.12.0/b2sum --ignore-stderr
# 25/25
```

## `nproc/`: 31 recorded cases for GNU `nproc`

`OMP_NUM_THREADS` (including a value above the available count, a nested list, `1`,
overflow, and empty, zero, negative and invalid values), `OMP_THREAD_LIMIT` alone and
combined with `OMP_NUM_THREADS`, `--ignore=N` (zero, one, equal to or above the count, a
separate value, a leading `+`, a huge number), `--`, and error paths (negative, invalid
and fractional `--ignore`, missing `--ignore` value, `--all=1`, extra operand, unknown
options, an option after `--`). Every case pins the count with `OMP_NUM_THREADS` or
`OMP_THREAD_LIMIT=1`, or ends in an error, so the results do not depend on the CPU count
of the machine. Cases that succeed with `--all` are left out for the same reason.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/nproc
# nproc vs nproc: 31/31 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/nproc --impl ./coreutils-0.12.0/nproc
# 22/31: nine stderr-only errors (invalid --ignore values, missing --ignore value, --all=1, extra operands, unknown options)
behave diff examples/nproc --impl ./coreutils-0.12.0/nproc --ignore-stderr
# 31/31
```

## `sleep/`: 34 recorded cases for GNU `sleep`

Zero and small durations that return at once (`0`, `0.001`, `.01`, `0.`, `0.000001`,
`00`), the `s`, `m`, `h` and `d` suffixes with a zero value, scientific notation
(`1e-3`), hexadecimal zero, a leading `+`, leading and trailing whitespace, several
operands that are summed (`0 0.001 0s`), `--` alone and before an operand, and error
paths (`-1` and `-0`, which are parsed as options, `-- -1`, invalid numbers and
suffixes, two decimal points, a decimal comma, `nan`, an empty operand, a missing
operand, an unknown option). Every case finishes in well under 100 ms. Recorded with
GNU coreutils 9.7.

```sh
behave run examples/sleep
# sleep vs sleep: 34/34 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/sleep --impl ./coreutils-0.12.0/sleep
# 29/34: `--` alone exits 1 instead of 0; the other four differ only on stderr (-1, -0, missing operand, unknown option)
behave diff examples/sleep --impl ./coreutils-0.12.0/sleep --ignore-stderr
# 33/34
```

## `sha1sum/`: 27 recorded cases for GNU `sha1sum`

Stdin (default, empty, `-`), single and multiple files, `-b`/`-t` mode markers,
`--tag` BSD format, `-z` NUL-terminated lines, backslash-escaped filenames, `--`,
`-c` verification (GNU lines, BSD tag lines, stdin, uppercase hex, mismatch,
`--quiet`, `--status`, `--ignore-missing` including all-absent, `--strict`,
`--warn`, all-malformed), and error paths (missing file, directory operand, unknown
option). Recorded with GNU coreutils 9.7.

```sh
behave run examples/sha1sum
# sha1sum vs sha1sum: 27/27 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/sha1sum --impl ./coreutils-0.12.0/sha1sum
# 26/27: only unknown option (-Q) differs on stderr
behave diff examples/sha1sum --impl ./coreutils-0.12.0/sha1sum --ignore-stderr
# 27/27
```

## `dir/`: 30 recorded cases for GNU `dir`

Default multi-column layout with C-style escaping (spaces, backslashes, tabs), `-N`
literal output, `-w` width wrapping, `-x` across layout, `-m` comma-separated, `-1`,
`-a`/`-A`, `-d`, `-F`/`-p`/`--file-type` (with executable mode and FIFO), sorting
(`-r`, `-S`, `-t` with explicit `mtimes`, `-X`, `-v`, `--group-directories-first`),
`-R` recursion, `-B`/`-I`/`--hide`, `-Q`, `-L` symlink dereference (valid and
dangling), seeded hard links, `--`, and error paths. Recorded with GNU coreutils 9.7.

```sh
behave run examples/dir
# dir vs dir: 30/30 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/dir --impl ./coreutils-0.12.0/dir
# 28/30: default column padding uses a tab instead of spaces (case 0001); unknown option differs on stderr
behave diff examples/dir --impl ./coreutils-0.12.0/dir --ignore-stderr
# 29/30
```

## `sha512sum/`: 29 recorded cases for GNU `sha512sum`

Stdin (default, empty, `-`), single and multiple files, binary input seeded via
`[base64: ...]`, `-b`/`-t` mode markers, `--tag` BSD format, `-z` NUL-terminated
lines, backslash-escaped filenames, `--`, `-c` verification (GNU lines, binary
file with `*` marker, BSD tag lines, stdin, uppercase hex, mismatch, `--quiet`,
`--status`, `--ignore-missing` including all-absent, `--strict`, `--warn`,
all-malformed), and error paths (missing file, directory operand, unknown option).
Recorded with GNU coreutils 9.7.

```sh
behave run examples/sha512sum
# sha512sum vs sha512sum: 29/29 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/sha512sum --impl ./coreutils-0.12.0/sha512sum
# 28/29: only unknown option (-Q) differs on stderr
behave diff examples/sha512sum --impl ./coreutils-0.12.0/sha512sum --ignore-stderr
# 29/29
```

## `vdir/`: 30 recorded cases for GNU `vdir`

Default long listing with C-style escaping (spaces, backslashes, tabs), `-N`
literal output, owner/group flags (`-g`, `-o`, `-g -G`, `-n`), sizes (`-h`,
`--si`), timestamps (`--time-style=long-iso`, `--time-style=+FORMAT`),
`-a`/`-A`, `-d`, `-F`/`--file-type` (with executable mode, symlink, and FIFO),
sorting (`-r`, `-S`, `-t` with explicit `mtimes`, `-v`,
`--group-directories-first`), `-R` recursion, `-I`, `-Q`, `-L` symlink
dereference, seeded hard links (link count 2), `-1` override, `--`, and error
paths. Uses `replace` rules in `behave.yaml` to normalize block totals,
owner/group columns, and directory sizes across filesystems and runners.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/vdir
# vdir vs vdir: 30/30 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/vdir --impl ./coreutils-0.12.0/vdir
# 29/30: only unknown option (--bogus-flag) differs on stderr
behave diff examples/vdir --impl ./coreutils-0.12.0/vdir --ignore-stderr
# 30/30
```

## `sha224sum/`: 29 recorded cases for GNU `sha224sum`

Stdin (default, empty, `-`), single and multiple files, binary input seeded via
`[base64: ...]`, `-b`/`-t` mode markers, `--tag` BSD format, `-z` NUL-terminated
lines, backslash-escaped filenames, `--`, `-c` verification (GNU lines, binary
file with `*` marker, BSD tag lines, stdin, uppercase hex, mismatch, `--quiet`,
`--status`, `--ignore-missing` including all-absent, `--strict`, `--warn`,
all-malformed), and error paths (missing file, directory operand, unknown option).
Recorded with GNU coreutils 9.7.

```sh
behave run examples/sha224sum
# sha224sum vs sha224sum: 29/29 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/sha224sum --impl ./coreutils-0.12.0/sha224sum
# 28/29: only unknown option (-Q) differs on stderr
behave diff examples/sha224sum --impl ./coreutils-0.12.0/sha224sum --ignore-stderr
# 29/29
```

## `sha384sum/`: 29 recorded cases for GNU `sha384sum`

Stdin (default, empty, `-`), single and multiple files, binary input seeded via
`[base64: ...]`, `-b`/`-t` mode markers, `--tag` BSD format, `-z` NUL-terminated
lines, backslash-escaped filenames, `--`, `-c` verification (GNU lines, binary
file with `*` marker, BSD tag lines, stdin, uppercase hex, mismatch, `--quiet`,
`--status`, `--ignore-missing` including all-absent, `--strict`, `--warn`,
all-malformed), and error paths (missing file, directory operand, unknown option).
Recorded with GNU coreutils 9.7.

```sh
behave run examples/sha384sum
# sha384sum vs sha384sum: 29/29 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/sha384sum --impl ./coreutils-0.12.0/sha384sum
# 28/29: only unknown option (-Q) differs on stderr
behave diff examples/sha384sum --impl ./coreutils-0.12.0/sha384sum --ignore-stderr
# 29/29
```

## `stdbuf/`: 30 recorded cases for GNU `stdbuf`

Buffer modes and size suffixes (seen through the variables stdbuf sets for the command), stdin passthrough, argument splitting, exit statuses 125, 126 and 127, and option errors.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/stdbuf
# stdbuf vs stdbuf: 30/30 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/stdbuf --impl ./coreutils-0.12.0/stdbuf
# 19/30: a repeated -o is rejected, plus stderr wording on usage and exec errors
behave diff examples/stdbuf --impl ./coreutils-0.12.0/stdbuf --ignore-stderr
# 29/30: only the repeated -o fails (GNU uses the last one)
```

## `mknod/`: 29 recorded cases for GNU `mknod`

FIFO creation with octal and symbolic modes, existing and missing paths, operand count and device number errors, and invalid modes. No case creates a device node, so it runs without root.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/mknod
# mknod vs mknod: 29/29 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/mknod --impl ./coreutils-0.12.0/mknod
# 12/29: a repeated -m is rejected, creation errors exit 255 without the file name, plus stderr wording on usage errors
behave diff examples/mknod --impl ./coreutils-0.12.0/mknod --ignore-stderr
# 25/29: a repeated -m and the three creation errors (exit 255, GNU exits 1)
```

## `id/`: 31 recorded cases for GNU `id`

Default format, `-u`/`-g`/`-G` with `-n`/`-r`/`-z`, multiple users, unknown users, numeric uid lookup, conflicting options, and usage errors, all using `root` so the spec replays identically on any Linux host.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/id
# id vs id: 31/31 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/id --impl ./coreutils-0.12.0/id
# 27/31: stderr wording on conflicting -u/-g/-G flags and unknown options
behave diff examples/id --impl ./coreutils-0.12.0/id --ignore-stderr
# 31/31
```

## `nohup/`: 27 recorded cases for GNU `nohup`

Child exit codes, stdout/stderr/stdin passthrough without creating `nohup.out` when piped, SIGHUP ignored in the child, `--` and flags after the command, local executable scripts, exit 126/127 on non-executable/directory/missing commands, and exit 125 vs 127 under `POSIXLY_CORRECT`.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/nohup
# nohup vs nohup: 27/27 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/nohup --impl ./coreutils-0.12.0/nohup
# 21/27: stderr wording on missing operand and unknown option
behave diff examples/nohup --impl ./coreutils-0.12.0/nohup --ignore-stderr
# 27/27
```

## `uname/`: 31 recorded cases for GNU `uname`

Default kernel name, individual short and long flags (`-s`/`--kernel-name`, `-n`/`--nodename`, `-r`/`--kernel-release`, `-v`/`--kernel-version`, `-m`/`--machine`, `-p`/`--processor`, `-i`/`--hardware-platform`, `-o`/`--operating-system`, `-a`/`--all`), canonical field ordering for combined flags (`-sm`, `-ms`, `-sro`, `-sn`), repeated flags (`-s -s`), `--`, stdin ignored, extra operands, and unknown options. Per-case `replace` rules mask host-specific values.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/uname
# uname vs uname: 31/31 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/uname --impl ./coreutils-0.12.0/uname
# 26/31: four stderr wording errors, plus uutils rejects repeated -s -s (exit 1)
behave diff examples/uname --impl ./coreutils-0.12.0/uname --ignore-stderr
# 30/31: remaining miss is repeated -s -s
```

## `groups/`: 22 recorded cases for GNU `groups`

Current user groups (no args and `--`), single and repeated user operands (`root`), nonexistent users mixed with valid users, empty string and `-` usernames, numeric `0` treated as username rather than UID, `--` before dash-prefixed operands, unknown options, and `POSIXLY_CORRECT` option parsing after operands. Per-case `replace` rules mask the current user's group list.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/groups
# groups vs groups: 22/22 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/groups --impl ./coreutils-0.12.0/groups
# 17/22: three stderr-only option errors, plus numeric UID lookup (groups 0) and POSIXLY_CORRECT
behave diff examples/groups --impl ./coreutils-0.12.0/groups --ignore-stderr
# 20/22: uutils accepts numeric UID 0 (exits 0) and parses -Z as a flag under POSIXLY_CORRECT
```

## `sync/`: 33 recorded cases for GNU `sync`

Regular and empty files, multiple operands, directories, symlinks, broken symlinks, nonexistent and empty paths, mixed valid and missing operands, `-d`/`--data` (including missing operand error and directory sync), `-f`/`--file-system`, conflicting `-d -f` / `-df`, repeated `-d -d` and `-f -f`, `--` before dash-prefixed names, `cwd`, read-only files, unknown options, and `POSIXLY_CORRECT` option parsing after operands.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/sync
# sync vs sync: 33/33 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/sync --impl ./coreutils-0.12.0/sync
# 26/33: four stderr-only option errors, plus repeated -d/-f and POSIXLY_CORRECT
behave diff examples/sync --impl ./coreutils-0.12.0/sync --ignore-stderr
# 30/33: uutils rejects repeated -d -d and -f -f (exit 1) and parses -d after an operand under POSIXLY_CORRECT
```

## `whoami/`: 20 recorded cases for GNU `whoami`

Effective username with no arguments and `--`, ignoring stdin, `USER`/`LOGNAME` env overrides and unsetting them, `cwd`, extra operands (single, multiple, empty, `-`, and after `--`), unknown short and long options, and `POSIXLY_CORRECT` option parsing after operands. Per-case `replace` rules mask the current user's name.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/whoami
# whoami vs whoami: 20/20 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/whoami --impl ./coreutils-0.12.0/whoami
# 8/20: all twelve failures are stderr wording on extra operands and unknown options
behave diff examples/whoami --impl ./coreutils-0.12.0/whoami --ignore-stderr
# 20/20
```

## `tty/`: 32 recorded cases for GNU `tty`

Non-tty default output and exit status 1, `--`, `-s`/`--silent`/`--quiet` (including repeated `-s -s`, clustered `-ss`, combined flags, and unambiguous long prefixes), ignoring stdin and `cwd`, `POSIXLY_CORRECT` option parsing after operands, extra operands (single, multiple, empty, `-`, after `-s`, and after `--`), and unknown or argument-bearing options exiting 2.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/tty
# tty vs tty: 32/32 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/tty --impl ./coreutils-0.12.0/tty
# 15/32: fourteen stderr-only error wording differences, plus repeated -s/--silent/--quiet
behave diff examples/tty --impl ./coreutils-0.12.0/tty --ignore-stderr
# 29/32: uutils rejects repeated -s -s, clustered -ss, and combined -s --silent --quiet (exit 2)
```

## `arch/`: 20 recorded cases for GNU `arch`

Machine architecture output with no arguments and `--`, ignoring stdin, `ARCH`/`HOSTTYPE` environment overrides, and `cwd`, extra operands (single, multiple, empty, `-`, and after `--`), unknown short and long options, and `POSIXLY_CORRECT` option parsing after operands. Per-case `replace` rules mask the host architecture name.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/arch
# arch vs arch: 20/20 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/arch --impl ./coreutils-0.12.0/arch
# 7/20: all thirteen failures are stderr wording on extra operands and unknown options
behave diff examples/arch --impl ./coreutils-0.12.0/arch --ignore-stderr
# 20/20
```

## `hostid/`: 20 recorded cases for GNU `hostid`

Host id output with no arguments and `--`, ignoring stdin, `cwd`, and the `HOSTTYPE`/`ARCH` environment variables, `POSIXLY_CORRECT` option parsing after operands, extra operands (single, multiple, empty, `-`, and after `--`), and unknown short and long options. Per-case `replace` rules mask the host id.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/hostid
# hostid vs hostid: 20/20 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/hostid --impl ./coreutils-0.12.0/hostid
# 7/20: twelve stderr-only error wording differences, plus -h
behave diff examples/hostid --impl ./coreutils-0.12.0/hostid --ignore-stderr
# 19/20: uutils treats -h as --help and exits 0
```

## `false/`: 20 recorded cases for GNU `false`

Exit status 1 with no output for no arguments, `--`, stdin, `cwd`, and any operands, including dash-prefixed, empty, `-`, numeric, and `--help`/`--version` after `--`. `--h`, `--help` with an extra operand, and `--help` after an operand are ignored as well and print nothing.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/false
# false vs false: 20/20 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/false --impl ./coreutils-0.12.0/false
# 20/20
behave diff examples/false --impl ./coreutils-0.12.0/false --ignore-stderr
# 20/20
```

## `true/`: 20 recorded cases for GNU `true`

Exit status 0 with no output for no arguments, `--`, stdin, `cwd`, and any operands, including dash-prefixed, empty, `-`, numeric, and `--help`/`--version` after `--`. `--h`, `--help` with an extra operand, and `--help` after an operand are ignored as well and print nothing. The cases mirror `false/` so the two can be compared side by side.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/true
# true vs true: 20/20 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/true --impl ./coreutils-0.12.0/true
# 20/20
behave diff examples/true --impl ./coreutils-0.12.0/true --ignore-stderr
# 20/20
```

## `chgrp/`: 20 recorded cases for GNU `chgrp`

Error and no-op paths that work without root: missing operands, an unknown group name, gid 0 on a file you own (Operation not permitted, exit 1, silent with `-f`), `--reference` in both spellings, a missing reference or target file, `-R`, `-H` and `-h`, `--preserve-root` refusing `/`, an empty group name and `--`.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/chgrp
# chgrp vs chgrp: 20/20 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/chgrp --impl ./coreutils-0.12.0/chgrp
# 14/20: clap usage errors, and "cannot dereference" instead of "cannot access" for a missing file
behave diff examples/chgrp --impl ./coreutils-0.12.0/chgrp --ignore-stderr
# 20/20
```

## `chown/`: 20 recorded cases for GNU `chown`

Error and no-op paths that work without root: missing operands, an unknown user, an unknown group after `:`, the old `user.group` spelling with unknown names, uid 0 on a file you own (Operation not permitted, exit 1, silent with `-f` and `--silent`), `--reference` with a missing reference or target file, `-c` and `-R` with no change, `:` and an empty owner as no-ops, `--from` with an owner that does not match, and `--preserve-root` refusing `/`.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/chown
# chown vs chown: 20/20 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/chown --impl ./coreutils-0.12.0/chown
# 13/20: clap usage errors, "cannot dereference" instead of "cannot access" for a missing file,
# and an extra "'.' should be ':'" warning before the invalid user error
behave diff examples/chown --impl ./coreutils-0.12.0/chown --ignore-stderr
# 20/20
```

## `who/`: 35 recorded cases for GNU `who`

Every case reads a utmp file passed as the operand, so the output does not depend on who is logged in on the machine running it. Twenty cases use an empty file: the column headings for `-H` alone and with `-u`, `-a`, `-b`, `-d`, `-l`, `-p`, `-r`, `-t`, `-T` and `-s`, `-q` and `--count`, the shorter TIME column under `LC_ALL=C`, the two-operand `am i` form, a missing file, three operands and an unknown option.

The other fifteen use real binary records (boot, run level, a login process, three sessions for two users with one remote host, a dead process), stored as base64 with `behave add --file-from` and replayed with `TZ` and `LC_ALL` set: the default listing with the host comment, `-H`, `-b`, `-q`, `-u` and `-T` on ttys that do not exist, `-a` with and without headings, `-d`, `-l`, `-r`, `-t` with no clock change records, ISO times under `C.UTF-8`, times shifted by `TZ`, and a truncated last record. The GNU `who` on the Ubuntu 26.04 CI runner prints no records from a file operand, so CI skips the cases tagged `utmp-records`.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/who
# who vs who: 35/35 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/who --impl ./coreutils-0.12.0/who
# 18/35: every record is printed the same way; the TIME heading is padded to 10 columns
# in both C and C.UTF-8, where GNU uses 12 and 16, plus clap usage errors for the bad
# operand and option cases
behave diff examples/who --impl ./coreutils-0.12.0/who --ignore-stderr
# 20/35
```

## `stty/`: 20 recorded cases for GNU `stty`

Runs with stdin that is not a terminal, so every case is an error path and nothing on the machine's terminal changes: the "Inappropriate ioctl for device" error for no arguments, `-a`, `-g`, `size`, `speed`, `sane`, a baud rate and `rows 10`, `-a` with `-g`, an unknown setting and option, `-F` on a regular file, a missing file and with no device, settings that need a value (`ispeed`, `rows`, `line`), and `cols` with a non-number.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/stty
# stty vs stty: 20/20 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/stty --impl ./coreutils-0.12.0/stty
# 7/20: the stdin error is not quoted, -a with -g is one line instead of two, -F on a missing file
# leaves out the file name, and speed and cols x fail on the argument before touching stdin
behave diff examples/stty --impl ./coreutils-0.12.0/stty --ignore-stderr
# 20/20
```

## `users/`: 11 recorded cases for GNU `users`

The utmp files are real binary records (one boot record, three sessions for two users, one dead process), stored in the cases as base64 with `behave add --file-from`, so the output does not depend on who is logged in on the machine running it. Covers an empty and a missing file, one user, names sorted with one entry per session, a file with only boot and dead process records, a truncated last record, `--` before the file, a directory as the operand, an extra operand and unknown options.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/users
# users vs users: 11/11 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/users --impl ./coreutils-0.12.0/users
# 8/11: output and exit codes match, the three failures are clap usage errors
behave diff examples/users --impl ./coreutils-0.12.0/users --ignore-stderr
# 11/11
```

## `df/`: 21 recorded cases for GNU `df`

Only paths whose output does not depend on the machine's mounts: a missing file (alone and with `-l`, `--total`, `--sync` and `-x`), a type no file system has (with and without `-a`), the same type selected and excluded, bad `-B` values (zero, not a number, negative) and an unknown `--block-size` suffix, `--output` with an unknown or repeated field and together with `-P`, `-i` and `-T`, `--output=file` on a regular file and next to a missing one, and unknown short and long options.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/df
# df vs df: 21/21 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/df --impl ./coreutils-0.12.0/df
# 11/21: -B errors name --block-size, -B -1 is read as an option, 1Q is reported as too large,
# and the --output conflicts and unknown options use the argument parser's own messages
behave diff examples/df --impl ./coreutils-0.12.0/df --ignore-stderr
# 21/21
```

## `logname/`: 20 recorded cases for GNU `logname`

No login session (exit 1, "no login name") with no arguments and `--`, ignoring stdin, `cwd`, `LOGNAME`/`USER` overrides and unsetting them, extra operands (single, multiple, empty, `-`, and after `--`), unknown short and long options, and `POSIXLY_CORRECT` option parsing after operands. The cases tagged `no-session` assume the process has no login name, as in a container or CI job; skip them with `--skip-tag no-session` from a terminal login.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/logname
# logname vs logname: 20/20 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/logname --impl ./coreutils-0.12.0/logname
# 8/20: all twelve failures are stderr wording on extra operands and unknown options
behave diff examples/logname --impl ./coreutils-0.12.0/logname --ignore-stderr
# 20/20
```

## `pinky/`: 20 recorded cases for GNU `pinky`

Long format (`-l`) for `root` and `nobody`, two and repeated users, `-b`/`-h`/`-p` omissions alone and combined, unknown users before and after a real one, `-l` without a user, the short-format heading with `-s`, `-f`, `-w`, `-i`, `-q` and `--lookup`, and unknown short and long options. The cases tagged `no-session` assume nobody is logged in, as in a container or CI job.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/pinky
# pinky vs pinky: 20/20 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/pinky --impl ./coreutils-0.12.0/pinky
# 11/20: three stderr wording failures, six short-format headings
behave diff examples/pinky --impl ./coreutils-0.12.0/pinky --ignore-stderr
# 14/20: the heading pads Name to 19 columns and TTY to 9, GNU uses 20 and 8
```

## `yes/`: 21 recorded cases for GNU `yes`

`yes` never stops on its own, so every case sets `stdout_limit`: behave keeps the first N bytes and closes the pipe, as `yes | head -c N` would, and the recorded exit is 141 (SIGPIPE). Covers the default `y`, a cut in the middle of a line, one and many operands joined by spaces, empty operands, spaces and a newline inside an operand, UTF-8, a 300-byte operand, `-` and `--` as operands, ignoring stdin, unknown short and long options before and after an operand, a negative number, and `POSIXLY_CORRECT` option parsing after an operand.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/yes
# yes vs yes: 21/21 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/yes --impl ./coreutils-0.12.0/yes
# 16/21: four stderr wording failures on unknown options, plus the case below
behave diff examples/yes --impl ./coreutils-0.12.0/yes --ignore-stderr
# 20/21: with POSIXLY_CORRECT set, "yes abc -x" should repeat "abc -x", uutils rejects -x
```
## `bracket/`: 25 recorded cases for GNU `[`

`[` is `test` that wants a closing `]` as its last argument. These cases stay on what is specific to that form: a missing or misplaced `]`, no arguments at all, `--help`, `--version`, `-n` and `!` read as plain strings when they come before `]`, `]` itself as an operand, empty and non-empty strings, string and integer comparisons, a non-integer with `-eq`, `-a` and `-o`, parentheses (balanced and not), an extra argument, and `-f` / `-d` on files in the work dir.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/bracket
# [ vs [: 25/25 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0 (a symlink named `[` pointing at the multicall binary):

```sh
behave diff examples/bracket --impl ./coreutils-0.12.0/[
# 24/25: for "[ x y ]" GNU says "missing argument after 'y'", uutils says "extra argument 'y'"
behave diff examples/bracket --impl ./coreutils-0.12.0/[ --ignore-stderr
# 25/25
```
## `cmp/`: 24 recorded cases for GNU `cmp`

Identical and differing files, a difference on a later line, EOF on a shorter or empty file, `-s`, `-l`, `-b` and `-lb`, `-n` with a plain number and with a `KiB` suffix, `-i` with one and two skips, skip operands after the file names, `-` and a single operand reading stdin, a file compared with itself, a missing file, no operands, an unknown option and a bad `-n` value.
Recorded with GNU diffutils 3.10. Four cases are tagged `gnu-3.12`: from that release GNU quotes file names in EOF messages, so skip them with `--skip-tag gnu-3.12` on a newer GNU.

```sh
behave run examples/cmp
# cmp vs cmp: 24/24 passed, 0 failed, 0 skipped
```

Against uutils diffutils 0.6.0 (a symlink named `cmp` pointing at the multicall binary):

```sh
behave diff examples/cmp --impl ./diffutils-0.6.0/cmp
# 17/24: file names in EOF messages are quoted ('a' vs a, as GNU 3.12 also does), usage and unknown option errors are worded differently
behave diff examples/cmp --impl ./diffutils-0.6.0/cmp --ignore-stderr
# 23/24: "cmp -n 1KiB a b" exits 2 with "invalid --bytes value", GNU takes the suffix
```

## `diff/`: 26 recorded cases for GNU `diff`

Identical and differing files in normal, unified, context, ed and RCS output, `--label`, `-U 1`, `-q` and `-s`, the whitespace and case options `-i`, `-w`, `-b` and `-B`, a missing newline at the end of a file, `-` reading stdin, `-y` with `-W 30`, `--strip-trailing-cr`, `-t`, a file with a NUL byte, a missing file, no operands, one operand and an unknown option.
Recorded with GNU diffutils 3.10. `--label` keeps the file dates out of the unified and context headers. The no-operands case is tagged `gnu-3.12`: from that release GNU names the program as `diff` in the missing operand message instead of the path it was run as, so skip it with `--skip-tag gnu-3.12` on a newer GNU.

```sh
behave run examples/diff
# diff vs diff: 26/26 passed, 0 failed, 0 skipped
```

Against uutils diffutils 0.6.0 (a symlink named `diff` pointing at the multicall binary):

```sh
behave diff examples/diff --impl ./diffutils-0.6.0/diff
# 7/26: --label, -i, -w, -b, -B and --strip-trailing-cr are unrecognized options (exit 2)
behave diff examples/diff --impl ./diffutils-0.6.0/diff --ignore-stderr
# 10/26: a one-line add is written as "4a5,5", -e writes hunks first to last,
# a file with a NUL byte gets a text diff instead of "Binary files a and b differ"
```

The one-line range and the ed hunk order are already fixed on uutils diffutils main after 0.6.0.

## `diff3/`: 24 recorded cases for GNU `diff3`

Three-way comparisons where nothing changed, only one side changed, both sides made the same change, and both sides changed the same line. Also `-e` with and without `-i`, `-m` with and without conflicts, `-L` labels on conflict markers, `-A`, `-E`, `-x`, `-X`, `-3` and `-T`, `-` reading the older file from stdin, a missing newline at the end, `--strip-trailing-cr`, a missing file, two operands, no operands and an unknown option.
Recorded with GNU diffutils 3.10.

```sh
behave run examples/diff3
# diff3 vs diff3: 24/24 passed, 0 failed, 0 skipped
```

uutils diffutils has no `diff3` yet (0.6.0 ships `cmp` and `diff`), so this spec is there for when it does. The no-operands case is tagged `gnu-3.12` like the one in `diff/`.

## `sdiff/`: 20 recorded cases for GNU `sdiff`

Side-by-side output for identical files, changed, added and deleted lines, and an empty first file. Also `-w 30`, `-l`, `-s`, the whitespace and case options `-i`, `-W`, `-b` and `-B`, tabs with and without `-t`, a missing newline at the end, `--strip-trailing-cr`, `-` reading stdin, a missing file, one operand, no operands and an unknown option. Only the non-interactive mode is covered; `-o` asks questions on the terminal.
Recorded with GNU diffutils 3.10.

```sh
behave run examples/sdiff
# sdiff vs sdiff: 20/20 passed, 0 failed, 0 skipped
```

uutils diffutils has no `sdiff` yet. The no-operands case is tagged `gnu-3.12`.
