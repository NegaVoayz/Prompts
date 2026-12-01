---
id: documentation
title: Documentation
description: Defines concise, reader-focused technical documentation and when architectural content requires a diagram.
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

## File-level documentation

File-level documentation is the source of truth for each file's responsibility, public contract, invariants, dependencies, failure modes, and non-obvious behavior. Its physical location follows the project's convention, and each fact must have one authoritative location.

Keep file-level documentation synchronized with the code and with any broader project documentation that references the same contract.

## Prioritize clarity

Clear, concise, and understandable expression is the primary requirement. Every guidance below is a means of reducing unnecessary cognitive load for the reader, not a formatting quota. If applying a preference would make the document harder to understand, keep the clearer form.

Include the information a reader needs to understand, use, or change the subject. Preserve contracts, constraints, failure modes, and the rationale for non-obvious decisions. Omit obvious restatements, implementation history, and details whose only effect is to lengthen the document without adding meaning.

## Avoid unnecessary negation

Identify the intended audience and what they need before drafting. Do not restate common knowledge, announce information the reader does not need, or deny an interpretation that a competent reader is unlikely to hold.

Statements such as "dispatch does not use a long `if` chain" or "`eval` does not read a dataset" usually add no information. Delete them unless the contrast prevents a plausible misunderstanding, distinguishes real behaviors, or carries safety or operational consequences.

Do not generalize a constraint from your own machine or environment. State the measurement, the condition under which it applies, and the action available to the reader. Instead of saying that more than 1024 environments will exhaust an RTX 5070, write that VRAM usage is about 7 MiB per environment and that parallelism should be chosen from available VRAM while leaving headroom against exhaustion.

## Choose the simplest clear form

Choose the form that best conveys the material with the least reader effort. Prose is usually best for decisions and constraints, and a table is often best for repeated comparisons or mappings.

Architecture-level documentation requires a diagram when it describes system or module boundaries, component relationships, data or control flow, deployment, lifecycle, or state transitions. Include a new architecture diagram when the document defines a new design.

Diagrams are optional for content without structural relationships, such as a narrowly scoped explanation or a mathematical derivation. Use one when it clarifies the material and the medium can represent the relationships faithfully.

A diagram complements the text and must not be the only place where essential constraints appear.

Describe each file's responsibility in one sentence, and keep any documented module responsibility to one sentence.

## Write for the page, not a code editor

Do not hard-wrap paragraphs to a column width. Put each paragraph on a single source line and separate logical paragraphs with blank lines. The 80-character limit belongs to source code, not Markdown or other prose documentation.

Use lists when they make information easier to scan. Their limits are heuristics, not hard constraints. Keep each list focused on one subject, and do not split a coherent set merely to keep every line short.

## Use numbers deliberately

Include a number when it is a fixed design constant, an operational limit, or evidence needed to make or verify a decision. Give the metric, unit, scope, and measurement conditions when they affect interpretation. Keep raw datasets outside the document and link to their authoritative source when needed.

Do not imply precision that the evidence does not support.

## Check before finishing

Verify that names, paths, commands, interfaces, and stated behavior match the current sources. When a statement would surprise a reader who knows the subject, add the missing context; when it merely restates the obvious, remove it.
