# behave

[![Indexed on TensorBlock MCP Index](https://mcp-index.tensorblock.co/v1/servers/github-emirmrkaljevic-behave-71587885/badge.svg)](https://www.tensorblock.co/mcp/servers/github-emirmrkaljevic-behave-71587885)

[![ci](https://github.com/emirmrkaljevic/behave/actions/workflows/ci.yml/badge.svg)](https://github.com/emirmrkaljevic/behave/actions/workflows/ci.yml) ![license](https://img.shields.io/badge/license-MIT-blue) [![emirmrkaljevic/behave MCP server](https://glama.ai/mcp/servers/emirmrkaljevic/behave/badges/score.svg)](https://glama.ai/mcp/servers/emirmrkaljevic/behave)

behave records how a command-line tool actually behaves, then replays those cases against another implementation. I built it for CLI compatibility testing: checking a Rust or Go port against the original, or catching a refactor that changed visible behaviour.

It treats the tool as a black box. It reads `--help` and the man page, generates cases (flags, flag pairs, listed values, odd stdin, missing files, bad values), records stdout, stderr and the exit code, and diffs a second binary against that recording.

![behave recording GNU fmt and diffing the uutils fmt rewrite against it](docs/demo.gif)

I have used it on the Rust rewrites of GNU coreutils, findutils, sed and procps, and on bfs, GoAWK and choose. So far that has led to 49 upstream bug reports and 54 fix PRs, 41 of them merged. The full list is in [upstream findings](docs/upstream-findings.md).

## Install

Homebrew (macOS and Linux), a binary from [Releases](https://github.com/emirmrkaljevic/behave/releases), or `go install`:

```sh
brew install emirmrkaljevic/tap/behave
# or: go install github.com/emirmrkaljevic/behave/cmd/behave@latest
```

## Example

Record GNU `sort`, check that the recording is stable, then compare a rewrite:

```sh
behave probe sort
behave run behave-sort
behave diff behave-sort --impl ./target/release/sort --skip-tag meta
```

`--skip-tag meta` drops `--help` and `--version`, which a rewrite is allowed to word differently.

A failing case looks like this (abridged):

```
✗ flag --output-delimiter, value -1, arg -f1  0135-flag-output-delimiter-value-1-arg-f1.yaml
  $ cut --output-delimiter -1 -f1
  exit:
    exit: want 0, got 1
  stdout:
    - hello

flags with differences:
  --output-delimiter             2/16  cases differ
flags fully compatible: 9 of 10

cut vs ./uu/cut: 172/175 passed, 3 failed, 0 skipped  (differs in: exit 2, stdout 3)  [0.1s]
```

The recording is a directory of YAML files you can read and commit; the [commands and spec format](docs/usage.md) page covers the rest of the CLI.

## MCP (optional)

`behave mcp` exposes the same probe, record and diff flow over stdio, if you want to drive it from an editor. Setup and tools are in [MCP server](docs/mcp.md).

## Limitations

behave only runs the binaries you point it at, in a fresh temp directory. Do not probe tools that change things outside their working directory (package managers, `rm -rf` style tools) without `--skip-flag` and a sandbox.

Recordings are only as good as the original you pointed at. Record from the release the rewrite actually targets. GNU coreutils 9.12 and 9.7 already disagree on some `tail -v` headers. Cases that change between runs, such as `sort --random-sort`, are marked flaky and skipped. Some differences are deliberate design choices, not bugs.

Status: early (v0.1). The CLI works; feedback is welcome.

## Docs

A browsable copy of these pages is at [emirmrkaljevic.github.io/behave](https://emirmrkaljevic.github.io/behave/).

**Getting started**

- [Examples](docs/examples.md)
- [Commands, spec format and CI](docs/usage.md)
- [MCP server](docs/mcp.md)

**Guides**

- [Test a rewrite against the original](docs/guides/rewrite-compatibility.md)
- [Golden tests from --help](docs/guides/golden-tests-cli.md)
- [Case study: uutils coreutils](docs/guides/uutils-case-study.md)

**Results**

- [What it found upstream](docs/upstream-findings.md)

MCP Registry name: `io.github.emirmrkaljevic/behave`

## License

MIT

<p align="center"><a href="https://skintoscan.com/#packages"><img src=".github/assets/skintoscan-support.svg" width="684" alt="Support my open-source work: get a SkinToScan pack"></a><br><sub>If you find this useful, you can support me by getting a SkinToScan pack, my other project. It's a one-time purchase that directly funds my open-source work.</sub></p>
<p align="center"><a href="https://skintoscan.com/checkout/?add-to-cart=138"><img src=".github/assets/skintoscan-pack-1.svg" width="220" alt="Buy Single Picture Check, €4.49"></a> <a href="https://skintoscan.com/checkout/?add-to-cart=139"><img src=".github/assets/skintoscan-pack-5.svg" width="220" alt="Buy 5 Picture Pack, €19.99 (popular)"></a> <a href="https://skintoscan.com/checkout/?add-to-cart=140"><img src=".github/assets/skintoscan-pack-15.svg" width="220" alt="Buy 15 Picture Pack, €54.99"></a></p>
