# Prompt Rules

This repository converts harness-agnostic Markdown rules into deployable prompt packages for several coding-agent harnesses.

## Rule Sources

Rules live at the top level of `rules/` and contain YAML front matter followed by Markdown instructions. See [rules/README.md](rules/README.md) for the format. That file is documentation and is never loaded as a rule.

Every other `rules/*.md` file must be valid. The generator fails instead of silently skipping malformed rules.

## Build

Run all harness adapters:

```powershell
go run ./cmd/promptgen build
```

Select harnesses or conditional rules:

```powershell
go run ./cmd/promptgen build `
  --harness codex,claude-code `
  --include plan,edit
```

Use `--include none` to generate only `always` rules. The selected conditional rules use exact IDs, and unknown IDs fail the build.

Other options:

```text
--rules-dir PATH
--build-dir PATH
--inline-limit BYTES
```

`--inline-limit 0` uses each harness's default budget.

## Output

| Harness          | Root prompt                        | Default budget |
| ---------------- | ---------------------------------- | -------------: |
| Codex            | `build/codex/AGENTS.md`            |         32 KiB |
| Claude Code      | `build/claude-code/CLAUDE.md`      |         32 KiB |
| DeepSeek Harness | `build/deepseek-harness/AGENTS.md` |         64 KiB |
| OpenCode         | `build/opencode/AGENTS.md`         |         32 KiB |

When the complete prompt fits, every rule is inlined. Otherwise, `always` rules remain inline and conditional rules become a mandatory lookup table under `build/<harness>/rules/`. The build fails if the always rules and table still exceed the budget.

`build/` is generated, ignored by Git, and must not be edited by hand.

## Verify

```powershell
go test ./...
go vet ./...
```
