---
title: Test a Rust rewrite of a CLI against the original
description: How to check that a Rust or Go port of a command-line tool matches the original's output, errors and exit codes, using recorded black-box cases.
redirect_from:
  - /rewrite-compatibility.html
  - /rewrite-compatibility
---

# Test a Rust (or Go) rewrite of a CLI against the original

[behave](https://github.com/emirmrkaljevic/behave/blob/main/README.md) records how an original command-line tool behaves, then diffs a Rust or Go port against that recording. Rewriting a well known CLI is mostly about the long tail: the exact error message, the exit code for a missing file, how a flag that takes a value starting with `-` is parsed. Users and scripts depend on all of it, and most of it is not written down anywhere.

behave builds that specification for you by observing the original tool.

## 1. Record the original

```sh
behave probe sort
```

This reads `sort --help` and the man page, generates cases for every flag, flag pairs and invalid input, runs each one in a fresh temp directory with a fixed environment, and writes them to `./behave-sort/` as plain files you can commit.

## 2. Check the recording is stable

```sh
behave run behave-sort
```

Cases that depend on time, randomness or the machine get flagged so they do not create noise later.

## 3. Diff your port

```sh
behave diff behave-sort --impl ./target/release/sort
```

Every case where your build differs is listed with the expected and actual stdout, stderr and exit code. Use `--skip-tag` to ignore groups such as `meta` (version and help text) that are expected to differ.

## 4. Keep it in CI

The recorded case directory is ordinary text. Commit it and run `behave run` or `behave diff` in CI so a regression in an edge case fails the build.

## Does this find real bugs?

Run against the Rust rewrites of GNU coreutils, findutils, sed and procps, and against bfs, GoAWK and choose, it has led to 49 upstream bug reports and 54 fix PRs, 41 of them merged as of 16 Dec 2026. See the [full list](../upstream-findings.md) and the [uutils case study](uutils-case-study.md).

[Guides](README.md) · [Back to behave](../index.md) · [Source on GitHub](https://github.com/emirmrkaljevic/behave)
