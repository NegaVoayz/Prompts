---
id: documentation
title: Documentation
description: Defines module documentation layout, naming, duplication boundaries, and when architectural content requires a diagram.
activation:
  mode: conditional
  when:
    - The task creates, edits, or reviews technical documentation.
    - The task must choose a document's structure, detail, or diagrams.
priority: 450
tags:
  - documentation
  - writing
  - diagrams
---

# Documentation

This rule covers project documentation and other technical prose. Code comments and commit messages follow their own conventions.

## Module documentation layout

Organize documentation by module, not by source file. The documentation tree has one global entry and one folder per module:

```text
docs/
  README.md
  <module-path>/
    README.md
    <topic>.md
```

- `docs/README.md` describes global module boundaries and the inter-module organization architecture.
- `docs/<module-path>/README.md` states the module's one-sentence responsibility, source-file ownership, architectural contracts, incoming and outgoing connections, and links to its other documents.
- Topic files describe module-internal designs that would make the module `README.md` harder to understand.

Describe incoming and outgoing connections directly in the module `README.md`, omitting either section when the module has no corresponding connection. Keep both descriptions brief. Do not create a separate file merely to hold a few lines about a module boundary.

Keep module documentation synchronized with the code. Each contract has one authoritative location: connection behavior belongs in the receiving module's `README.md`, while the producing module's `README.md` declares only the outgoing payload and links to the receiving connection.

If a connection cannot be explained concisely in the module `README.md`, first reconsider whether the module's responsibility or boundary is too broad or unclear. Split or simplify the module before introducing a dedicated document.

All module documentation stays at the architecture level. Name data by conceptual role rather than implementation fields. Describe boundaries, responsibilities, dependencies, and data flow. Leave concrete fields, types, function signatures, validation rules, and code paths to the code.

## Prioritize clarity

Clear, concise, and understandable expression is the primary requirement. Every guidance below is a means of reducing unnecessary cognitive load for the reader, not a formatting quota. If applying a preference would make the document harder to understand, keep the clearer form.

Include the information a reader needs to understand, use, or change the subject. Preserve contracts, constraints, failure modes, and the rationale for non-obvious decisions. Omit obvious restatements, implementation history, and details whose only effect is to lengthen the document without adding meaning.

## Avoid unnecessary negation

Identify the intended audience and what they need before drafting. Do not restate common knowledge, announce information the reader does not need, or deny an interpretation that a competent reader is unlikely to hold.

Avoid statements whose only effect is to deny an interpretation a competent reader would not hold. Keep contrasts that prevent a plausible misunderstanding, distinguish real behaviors, or carry safety or operational consequences.

Do not generalize a constraint from your own machine or environment. State the metric, unit, scope, measurement conditions, and available action so the reader can choose safe limits.

## Prefer diagrams

Choose the form that best conveys the material with the least reader effort. Treat diagrams as a primary form of documentation with no less authority or credibility than prose. Prefer a diagram for any information that has structure, dependencies, sequence, state, or multiple related constraints.

An essential constraint, decision, or invariant may appear only in a diagram when the diagram communicates it clearly. Do not duplicate it in prose merely to make the prose self-contained.

Use prose only for information that a diagram cannot express clearly. A table is often best for repeated comparisons or mappings.

Architecture-level documentation requires a diagram when it describes system or module boundaries, component relationships, data or control flow, deployment, lifecycle, or state transitions. Include a new architecture diagram when the document defines a new design.

Diagrams are optional only when no structural relationship needs to be shown. Use one when it clarifies the material and the medium can represent the relationships faithfully.

Describe each module's responsibility in one sentence.

Use Mermaid for every diagram, including diagrams required by this rule. Always write Mermaid as a fenced `mermaid` block.

Use Mermaid even when the active renderer appears unsupported. Do not replace Mermaid with SVG, ASCII art, HTML, or another diagram format because another renderer, such as Pandoc, is available. If Mermaid rendering fails, keep the Mermaid source and report the rendering limitation separately.

## Write for the page, not a code editor

Do not hard-wrap paragraphs to a column width. Put each paragraph on a single source line and separate logical paragraphs with blank lines. The 80-character limit belongs to source code, not Markdown or other prose documentation.

Use lists when they make information easier to scan. Their limits are heuristics, not hard constraints. Keep each list focused on one subject, and do not split a coherent set merely to keep every line short.

## Use numbers deliberately

Include a number when it is a fixed design constant, an operational limit, or evidence needed to make or verify a decision. Give the metric, unit, scope, and measurement conditions when they affect interpretation. Keep raw datasets outside the document and link to their authoritative source when needed.

Do not imply precision that the evidence does not support.

## Check before finishing

Verify that names, paths, commands, interfaces, and stated behavior match the current sources. When a statement would surprise a reader who knows the subject, add the missing context; when it merely restates the obvious, remove it.
