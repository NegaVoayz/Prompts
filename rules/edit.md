---
id: edit
title: Code Changes
description: Defines the scope, documentation, design, quality, and completion checks for code changes.
activation:
  mode: conditional
  when:
    - The task will create, modify, move, or delete code or configuration.
    - The task requires implementation work after planning.
priority: 500
tags:
  - implementation
  - architecture
  - documentation
  - verification
references:
  - docs/design-invariants.md
  - docs/protocol-design.md
  - docs/module-design.md
---

# Code Changes

## Declare Scope First

Before editing, list every file or directory expected to change and identify the
module that owns the change. If there are too many files, summarize them at the
directory level. If the change crosses two or more modules, ask the user where
the change should belong before proceeding.

The goals of a change are:

- Treat documents as the source of truth.
- Preserve design invariants whenever possible.
- Minimize dependencies between modules.
- Describe each module's responsibility in one sentence and keep the design
  simple.
- Avoid creating similar logic that will require another rewrite in the future.

## Document First

Before changing code in a way that could make the documentation and code
inconsistent, update the relevant documents under `docs/`.

Any edit to project documents requires the user's permission. If the change is
large or affects the design, activate the `plan` rule first.

Before finishing, verify that the code and documentation still match.

## Preserve Design Invariants

The project's design invariants are defined in
`docs/design-invariants.md`. Treat any change to them as a high-risk design
change that requires planning and user approval.

Do not treat an instruction to change a design invariant as approval to bypass
the `plan` rule.

## Respect Dependencies

Module dependencies are documented in `docs/protocol-design.md`. Follow the
declared dependency direction strictly and keep the dependency surface small.

## Respect Module Boundaries

Modules and their responsibilities are defined in `docs/module-design.md`.
Follow those boundaries strictly.

Each module's responsibility must be describable in one sentence. If it cannot
be, the module must be split. Treat that split as a design change that requires
the `plan` rule.

## Avoid Duplication

Before adding a feature or patch, determine whether the same logic can be reused
safely elsewhere. If it can, place it at the appropriate shared layer so that
future changes do not require rewriting the same logic in multiple places.

## Enforce Simplicity Limits

After completing a file and confirming that it works as intended:

1. Check its functions with `omen`.
2. Keep each function under 80 lines.
3. Keep each line under 80 characters, including spaces.
4. Keep each function's cyclomatic complexity below 4.
5. Review any new `switch` statements, `if` chains, or lookup tables. Prefer a
   refactor; if one must remain, tell the user where it is and why it is
   necessary.
6. Keep each file under 300 lines. If a file reaches 300 lines, split it into at
   least two files instead of making a small change merely to stay below the
   limit.

## Completion

When finished, briefly report:

- What changed.
- Why it changed.
- The effect on the code.
- The effect visible to users.
- How the result was verified.

Commit the completed change unless the user has said that the work is on a public
machine or must not be committed.
