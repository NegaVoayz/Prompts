# Rule Format

Each rule is a Markdown file with one YAML front matter block followed by the rule body. `README.md` is documentation and is not a rule. The generator ignores this file by name, even if it contains front matter.

```yaml
---
id: unique-rule-id
title: Human-readable title
description: One-sentence description used for rule discovery.
activation:
  mode: conditional
  when:
    - A concrete condition that activates the rule.
priority: 500
tags:
  - example
references:
  - docs/example.md
---
```

## Fields

| Field             | Required         | Meaning                                                      |
| ----------------- | ---------------- | ------------------------------------------------------------ |
| `id`              | yes              | Stable identifier. It must match the filename without `.md`. |
| `title`           | yes              | Short human-readable name.                                   |
| `description`     | yes              | One-sentence summary used during rule selection.             |
| `activation.mode` | yes              | Either `always` or `conditional`.                            |
| `activation.when` | conditional only | Non-empty list of concrete activation conditions.            |
| `priority`        | yes              | Integer precedence; higher values load first.                |
| `tags`            | yes              | Non-empty list used for filtering and prompt composition.    |
| `references`      | no               | Project-relative files that define or support the rule.      |

YAML strings containing `:`, `#`, brackets, or leading/trailing spaces must be quoted. Use two spaces per indentation level and avoid duplicate keys.

Do not hard-wrap Markdown paragraphs to a column width. Keep each prose paragraph on one source line and separate logical paragraphs with blank lines.

## Composition

A prompt builder should:

1. Load `always` rules.
2. Evaluate conditional rules against the current task.
3. Include active rules after sorting them by descending `priority`, breaking ties by ascending `id`.
4. Exclude `README.md`.

Every other top-level Markdown file is a rule and must contain valid front matter. Invalid or missing metadata must fail the build rather than silently excluding the file.

The Markdown body is the rule itself. It must be understandable without relying on a specific harness, so activation logic belongs in front matter and behavior belongs in the body.
