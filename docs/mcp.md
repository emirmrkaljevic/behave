---
title: behave MCP server
description: Run behave probe, record and diff over stdio from an MCP client.
---

# MCP server

[behave](https://github.com/emirmrkaljevic/behave/blob/main/README.md) can also run over stdio as an MCP server. `behave mcp` serves the same features as the CLI, for editor or MCP-client integrations that want to grow a spec while a port is being written, then check it after a change.

```json
{
  "mcpServers": {
    "behave": { "command": "behave", "args": ["mcp"] }
  }
}
```

The MCP Registry name is `io.github.emirmrkaljevic/behave`. The repo ships a multi-stage Dockerfile that builds the binary and starts `behave mcp` on stdio, for registries that build from a Dockerfile.

| tool | what it does |
|---|---|
| `behave_exec` | run a command once in a temp dir (`args`, `stdin`, `env`, `unset_env`, `files`), return exit/stdout/stderr and the files it wrote or removed (exploration) |
| `behave_probe` | generate and record a spec from `--help` (`env` and `unset_env` set spec-wide defaults, `normalize` adds spec-wide normalizers to the default set and `replace` adds spec-wide regex replacements; `runs` sets how many times each case is recorded, 1 to 50, default 3) |
| `behave_add_case` | add a case (`args`, `stdin`, `env`, `unset_env`, `files`, `modes`, `mtimes`, `cwd`, `normalize`, `replace`, `timeout_ms`, `stdout_limit`, `tags`, `runs`) and record the original's behavior, including files it writes |
| `behave_list_cases` | list cases, optionally filtered by `tag`, `flaky`, or `unrecorded` |
| `behave_diff` | replay against an implementation, return failing cases with diffs and `normalizer_fixes` (`tags`, `skip_tags`, and a `case` regexp narrow the run; `timeout_ms` replaces every case timeout for this replay) |
| `behave_coverage` | which documented flags (and listed flag values) no case exercises yet |

[Back to behave](index.md) · [Source on GitHub](https://github.com/emirmrkaljevic/behave)
