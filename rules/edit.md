---
id: edit
title: Code Changes
description: Defines the scope, file-level documentation, design, quality, and completion checks for code changes.
activation:
  mode: conditional
  when:
    - The task will create, modify, move, or delete code or configuration.
    - The task implements decisions accepted in plan mode.
priority: 500
tags:
  - implementation
  - architecture
  - documentation
  - verification
---

# Code Changes

## Declare Scope First

Before editing, list every file or directory expected to change. For each code file, identify its file-level documentation and the module that owns the change. If there are too many files, summarize them at the directory level. If the change crosses two or more modules, ask the user where the change should belong before proceeding.

The goals of a change are:

- Treat file-level documentation as the source of truth for each file's responsibility, public contract, invariants, dependencies, failure modes, and non-obvious behavior.
- Keep file-level documentation and code synchronized in the same change.
- Minimize dependencies between files and modules.
- Give each file one responsibility expressible in one sentence, and keep the module design simple.
- Avoid creating similar logic that will require another rewrite in the future.

## Document First

Before changing code in a way that could make documentation and code inconsistent, update the file-level documentation governing each affected file. If documentation for a file does not yet exist, create it using the project's convention before changing behavior that needs explanation.

Any edit to project documentation requires the user's permission. If the change affects architecture or changes a design invariant and the harness is not in plan mode, ask the user to enter plan mode before implementation.

Before finishing, verify that the code and file-level documentation still match.

## Preserve File Contracts

Design invariants and public contracts are defined in file-level documentation. Treat any change to them as a high-risk design change that requires plan mode and user approval.

An instruction to change a design invariant is not approval to bypass plan mode.

## Respect Dependencies

Follow the dependency direction declared by file-level documentation, and keep the dependency surface small. Record every new cross-file dependency in the owning file's documentation.

## Respect File and Module Boundaries

File responsibilities and module boundaries are defined by file-level documentation. Follow them strictly.

Each file's responsibility must be expressible in one sentence. If it cannot be, split the file. Treat that split as a design change that requires plan mode and user approval.

## Avoid Duplication

Before adding a feature or patch, determine whether the same logic can be reused safely elsewhere. If it can, place it at the appropriate shared layer so that future changes do not require rewriting the same logic in multiple places.

## Enforce Code Simplicity Limits

After completing a code file and confirming that it works as intended:

1. Check its functions with `omen`.
2. Keep each function under 80 lines.
3. Keep each code line under 80 characters, including spaces. This limit applies to code, not Markdown or other prose documentation.
4. Keep each function's cyclomatic complexity below 4.
5. Review any new `switch` statements, `if` chains, or lookup tables. Prefer a refactor; if one must remain, tell the user where it is and why it is necessary.
6. Keep each file under 300 lines. If a file reaches 300 lines, split it into at least two files instead of making a small change merely to stay below the limit.

## Completion

When finished, briefly report:

- What changed.
- Why it changed.
- The effect on the code.
- The effect visible to users.
- How the result was verified.

Commit the completed change unless the user has said that the work is on a public machine or must not be committed.
