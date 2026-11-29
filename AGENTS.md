This project stores harness-agnostic rule sources and generates prompt packages
for coding-agent harnesses. The goal is for each agent to receive task-relevant
rules instead of an undifferentiated, oversized instruction file.

`rules/` is the only source of truth. Each rule is a Markdown document with YAML
front matter describing its identity, activation conditions, and priority. Keep
rule behavior independent of any particular harness.

A generator reads the rules and formats them for each supported harness. Write
all generated output to `build/<harness>/`; for example, Codex output belongs in
`build/codex/`. Use stable, lowercase harness identifiers and never write output
from multiple harnesses into the same directory.

Harness adapters must choose the simplest representation the harness supports:

- If the harness supports selective or dynamic rule loading, emit the metadata
  and files needed to load the applicable rules.
- If the harness does not support dynamic loading, inline every selected rule
  into its static prompt file, such as `build/codex/AGENTS.md`, when the complete
  result fits the harness's prompt budget.
- If the selected rule set is too large, emit a compact lookup table containing
  rule identifiers, activation conditions, priorities, and source paths. Use a
  lookup table only when the harness can reliably read the referenced files.
  Otherwise, generate a smaller task-specific static prompt or report that the
  harness cannot be supported safely.

Do not hand-edit files under `build/`. Change the canonical rules or the harness
adapter, then regenerate the output so every build remains reproducible.
