This project stores harness-agnostic rule sources and generates prompt packages
for coding-agent harnesses. The goal is for each agent to receive task-relevant
rules instead of an undifferentiated, oversized instruction file.

`rules/` is the only source of truth. Each rule is a Markdown document with YAML
front matter describing its identity, activation conditions, and priority. Keep
rule behavior independent of any particular harness.

A Go generator reads the rules and formats them for each supported harness. Run
`go run ./cmd/promptgen build` from the repository root. Write all generated
output to `build/<harness>/`; for example, Codex output belongs in
`build/codex/`. `build/` is ignored by Git. Use stable, lowercase harness
identifiers and never write output from multiple harnesses into one directory.

`rules/README.md` is the rule-authoring guide, not a rule. Every other Markdown
file at the top level of `rules/` must contain valid YAML front matter and is
treated as a rule.

Generated prompts are deliberately static. Do not use skills, path-scoped rules,
or other model-optional mechanisms for mandatory conditional rules:

- Inline every selected rule when the complete prompt fits the harness budget.
- When it does not fit, inline all `always` rules and replace conditional rules
  with a mandatory lookup table and self-contained rule files.
- If the always rules plus the lookup table exceed the budget, fail the build.

Do not hand-edit files under `build/`. Change the canonical rules or the harness
adapter, then regenerate the output so every build remains reproducible.
