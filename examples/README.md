[... earlier output omitted: 1201 lines, 51785 characters dropped from the start ...]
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

## `who/`: 20 recorded cases for GNU `who`

Every case reads an empty utmp file passed as the operand, so the output does not depend on who is logged in on the machine running it. Covers the column headings for `-H` alone and with `-u`, `-a`, `-b`, `-d`, `-l`, `-p`, `-r`, `-t`, `-T` and `-s`, `-q` and `--count`, the shorter TIME column under `LC_ALL=C`, the two-operand `am i` form, a missing file, three operands and an unknown option.
Recorded with GNU coreutils 9.7.

```sh
behave run examples/who
# who vs who: 20/20 passed, 0 failed, 0 skipped
```

Against uutils 0.12.0:

```sh
behave diff examples/who --impl ./coreutils-0.12.0/who
# 5/20: the TIME heading is padded to 10 columns in both C and C.UTF-8, where GNU uses 12 and 16,
# plus clap usage errors for the bad operand and option cases
behave diff examples/who --impl ./coreutils-0.12.0/who --ignore-stderr
# 7/20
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
