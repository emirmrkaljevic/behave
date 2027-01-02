---
title: behave commands, spec format and CI notes
description: Command reference, the YAML spec layout, how recordings stay deterministic, and notes on the example CI jobs.
---

# Commands, spec format and CI notes

This page is the CLI reference for [behave](https://github.com/emirmrkaljevic/behave/blob/main/README.md): every command, the YAML spec layout, how recordings stay deterministic, and notes on the example CI jobs.

## Commands

| command | what it does |
|---|---|
| `behave probe <cmd>` | discover flags, generate and record cases (`--arg`, `--inputs text\|json\|both`, `--max`, `--skip-flag`, `--env`, `--unset-env`, `--normalize`, `--replace`, `--sample-files`, `--runs`, `--dry-run`) |
| `behave record <spec>` | re-record expectations from the original (`--missing`, `--runs`, `--tag`, `--skip-tag`, `--case regexp`) |
| `behave add <spec> -- ARGS` | add one hand-written case (`--name`, `--stdin`, `--file`, `--file-from`, `--mode`, `--mtime`, `--env`, `--unset-env`, `--cwd`, `--normalize`, `--replace`, `--tag`, `--timeout`, `--runs`) |
| `behave run <spec>` | replay against the original (takes the same filters as `diff`) |
| `behave diff <spec> --impl <bin>` | replay against another implementation (`--ignore-stderr`, `--ignore-exit`, `--tag`, `--skip-tag`, `--case regexp`, `--timeout MS`, `--json`, `--junit file`, `--markdown file`, `-v`) |
| `behave list <spec>` | list the cases in a spec without running them: file, recorded exit code, name, command line, flaky marker (`--tag`, `--skip-tag`, `--case regexp`, `--flaky`, `--unrecorded`, `--json`) |
| `behave coverage <spec>` | which documented flags (from `--help`/man) and listed flag values the cases exercise (`--min PCT`, `--all`, `--help-arg`, `--json`) |
| `behave normalizers` | list built-in normalizers |
| `behave mcp` | serve the same features over stdio (see [MCP](mcp.md)) |

`run` and `diff` exit with 1 when any case fails, so they drop straight into CI. Pass `--junit report.xml` to write a JUnit XML report for CI dashboards. `--timeout MS` gives every case the same timeout for one replay, which helps with a debug or sanitizer build of the rewrite that runs slower than the original. The spec files stay unchanged.

`--markdown file` appends the summary and the failing cases (each in a collapsed block with its command and diff) as Markdown. On GitHub Actions, `--markdown "$GITHUB_STEP_SUMMARY"` puts it on the run's summary page. `--max-failures` limits how many cases it lists, `-v` lists all of them.

`--impl` also takes a program with leading arguments, split on spaces, for multi-call binaries and scripts run by an interpreter:

```sh
behave diff examples/sed --impl "busybox sed"
behave diff examples/cut --impl "python3 ./mycut.py"
```

A path that exists as written, spaces included, is run as one program. The same applies to the command in `behave.yaml` and to `impl` in the MCP `behave_diff` tool.

For tools that need a positional argument, pass samples with `--arg`:

```sh
behave probe jq --arg . --arg '.a' --arg keys
```

`--skip-flag` and `--max` cut the set down when a tool is large or unsafe to probe in full.

When the help text lists the values a flag accepts, `probe` adds one case per value next to the invalid-value cases. It understands GNU style (`WHEN can be: auto, always, never`), clap's `[possible values: ...]`, argparse's `{json,yaml}` and `<fast|safe>`. It only keeps plain lowercase lists it can tie to that flag. `--dry-run` shows what it found:

```
$ behave probe ls --dry-run
       --color                      WHEN  {always,auto,never}
       --sort                       WORD  {none,size,time,version,extension,name,width}
```

`coverage` tells you what a spec doesn't test yet. It reads flags the same way `probe` does, understands `--long=value`, unambiguous long prefixes and clustered short flags (`-sf1`), and exits 1 with `--min 80` when coverage drops below 80%:

```
$ behave coverage examples/cut
cut: 27 cases exercise 7 of 12 documented flags (58%)
not exercised (5): -n --zero-terminated --help --version -M
used but not in help: --no-such-flag
```

When the help text lists the values a flag accepts, `coverage` also counts which of them the cases pass (exact or unique prefix, so `--round=near` counts as `nearest`). `--all` lists the fully covered flags too, and `--json` adds `values` and `missing_values` per flag:

```
$ behave coverage examples/numfmt
numfmt: 41 cases exercise 14 of 17 documented flags (82%)
not exercised (3): --debug --help --version
listed values: 12 of 19 exercised (63%)
  --from                       missing none
  --invalid                    missing abort fail
  --round                      missing up from-zero
  --to                         missing none auto
used but not in help: --bogus
```

## Spec format

A spec is a directory you can commit and review:

```
behave-cut/
  behave.yaml           # command, timeout, env/unset_env, normalizers, recorded_from (--version line)
  cases/
    0001-help.yaml
    0135-flag-output-delimiter-value-1-arg-f1.yaml
    ...
```

```yaml
name: flag --output-delimiter, value -1, arg -f1
args: [--output-delimiter, "-1", -f1]
stdin: |
  hello
tags: [flag-value, "flag:--output-delimiter"]
expect:
  exit: 0
  stdout: |
    hello
  stderr: ""
```

`behave.yaml` can set spec-wide `env` and `unset_env` defaults for every case; individual cases can override or unset them. Cases can also set `env`, `unset_env` (a list of default variables such as `TZ`, `HOME` or `NO_COLOR` to remove, so the tool runs as if they were never set; a name that is also in `env` keeps that value), `files` (created in a fresh temp dir), `modes` (initial octal modes for input files or directories), `mtimes` (initial modification times for input files or directories, as UTC RFC3339 timestamps such as `"2020-01-02T03:04:05Z"`), `cwd`, per-case `normalize` / `replace`, `timeout_ms`, and `stdout_limit` (keep only the first N bytes of stdout and close the pipe, as `| head -c N` would, so a command that never stops writing such as `yes` ends on SIGPIPE with exit 141 instead of timing out). Add your own with `behave add behave-cut --stdin 'a,b' -- -d, -f2`. `behave.yaml` stores the version of the tool you recorded (`recorded_from`), and `run` / `diff` print it next to the version being replayed.

Files the command writes are part of the result. A case that creates or changes files in its temp dir gets them under `expect.files` (name and content), and input files it deletes under `expect.removed`, so `split`, `csplit`, `tee` or `sed -i` are checked on what they write, not only on what they print. Binary files are stored as their size and SHA-256, symlinks as `[symlink -> target]` (which can also be used under input `files` to seed symlinks), empty directories as `[dir]` (keys ending in `/`, which can also be used under input `files` to seed empty directories), named pipes as `[fifo]` (which can also be used under input `files` to seed FIFOs), hard links can be seeded under input `files` with `[hardlink -> target]`, binary input files with `[base64: ...]` (`behave add --file-from NAME=PATH` writes it for you from a file on disk), and text over 64 KiB is cut. Non-default permission bits (4-digit octal, for regular files and FIFOs other than `0644` and directories other than `0755`) are recorded under `expect.modes`, so tools like `chmod` are checked on permissions too. Explicit non-current modification times (UTC RFC3339 timestamps set away from the run time and different from an input's seeded time) are recorded under `expect.mtimes`, so tools like `touch` are checked on timestamps too. Hard-link groups (two or more paths sharing an inode) are recorded under `expect.links`, so tools like `link` or `ln` are checked on shared inodes too. Files, modes, mtimes, and hard links are compared only when the expectation lists some, so specs recorded with older versions replay as before; record again to pick them up. The spec's normalizers also apply to file names and contents.

Loading a spec fails on unknown fields in `behave.yaml` or in a case, including nested `expect` and `replace` fields, and names the file and line. Fix the misspelled field or remove it; YAML comments are still ignored. Binary `stdin`, `stdout` and `stderr` are written as `{base64: ...}`.

## How recordings stay deterministic

- every case runs in a new temp directory with a fixed environment (`LC_ALL=C.UTF-8`, `TZ=UTC`, `NO_COLOR=1`, `HOME`=temp dir)
- input files get fixed modification times, and tools that read the current directory (`ls`, `du`, `rg`; help text mentions "current directory" or recursion) get a small sample tree (`--sample-files auto|on|off`) whose names, sizes and extensions sort differently, so `ls --sort=size`, `ls -t`, `du --time` and `du -S` produce output worth comparing
- each case is recorded 3 times; anything that changes between runs is marked `flaky` and skipped (for example `sort --random-sort`). Output that only changes now and then, like `shuf` on two lines, can pass 3 runs by luck; `--runs 10` on `probe`, `record` or `add` makes that unlikely, and `--runs 1` turns the check off. When the runs of a flaky case differ only in something a built-in normalizer handles (the work dir, a duration, a timestamp, line order), `probe` and `record` name that normalizer so you can add it to `normalize:` in behave.yaml and record again; the MCP `behave_probe` tool returns the same as `flaky_fixes`. `--runs` takes 1 to 50; the MCP tools `behave_probe` and `behave_add_case` take the same range as a `runs` argument
- when a failing case of `diff` differs only in something a built-in normalizer that the spec does not use would remove (curly vs straight quotes, trailing spaces, CRLF, line order), the summary says so, and `--json` lists it under `normalizer_fixes`. That difference can still be a real one, so read the cases before turning the normalizer on
- normalizers remove noise before comparing: `ansi`, `workdir`, `cmd` (`jq:` vs `gojq:`), `timestamp`, `hexaddr`, `duration`, `pid`, `quotes` (curly ‘x’ vs plain 'x'), `sortlines` (for tools that print the same lines in another order, like `find` and `bfs`), `trailspace` (spaces or tabs some tools pad the end of a line with), `crlf` (CRLF line endings from a Windows build, turned into LF), `uuid` (random ids some tools print on every run), `tmpname` (the random `tmp.XXXXXXXXXX` names `mktemp` creates), plus your own regex rules in `behave.yaml` (or on an individual case when only that case needs them)
- timeouts kill the whole process group

## CI notes

GitHub Actions runs `go vet`, `go test -race`, a smoke `probe`/`run` on `wc`, then most of the committed example specs. On runners where the default tools are uutils, the workflow puts GNU coreutils first on PATH so those examples replay against GNU.

A few cases depend on a newer GNU than the runner's GNU coreutils:

- since GNU coreutils 9.5, `base32`/`base64` `-d` accepts input without padding. Those cases are tagged `gnu-9.5` and skipped in CI: `behave run examples/base32 --skip-tag gnu-9.5` (same for `base64`)
- `ptx -t` output changed after GNU 9.7, so that case is tagged `gnu-9.12` and skipped in CI
- `env` shell-quotes printed values since GNU 9.12 and gained `-a` in 9.5, so those cases are tagged `gnu-9.12` or `gnu-9.5` and skipped in CI
- `fmt` fills multibyte words and `-w 20 -g 20` differently after GNU 9.7, so those two cases are tagged `gnu-9.12` and skipped in CI

`examples/sysctl` needs the sbin directories on `PATH`. There is also a small self-check: `behave run examples/behave`.

The `cksum`, `md5sum` and `tail` example specs are in the repo but are not part of the CI workflow yet.

## Guides

A longer walk-through of the probe / run / diff flow, including how to keep the recording in CI, is in [Test a rewrite against the original](guides/rewrite-compatibility.md). If you want snapshot tests for a tool you already own, rather than a comparison against a second binary, the same recording is enough: see [Golden tests from --help](guides/golden-tests-cli.md).

[Back to behave](index.md) · [Source on GitHub](https://github.com/emirmrkaljevic/behave)
