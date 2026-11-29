---
id: plan
title: Planning
description: Requires an explicit, reviewable plan before design decisions or implementation proceed.
activation:
  mode: conditional
  when:
    - The task requires an implementation plan.
    - The implementation approach, scope, or architecture needs evaluation.
    - A design invariant may need to change.
priority: 600
tags:
  - planning
  - design
  - verification
references:
  - docs/design-invariants.md
---

# Planning

When this rule is active, give the user a brief explanation of what you plan to
do. Rebuild the intended structure from the implementation plan, identify gaps
or differences, and let the user decide how they should be resolved.

## Required Plan Contents

1. **Structural design:** Keep it as simple as possible and include an appropriate
   diagram.
2. **Consistency:** List all relevant constraints, whether user-defined or
   inferred by the agent.
3. **Vague instructions:** Identify every point where the user's design is
   unclear.
4. **Proposed changes:** Identify every place where the user's design will not
   work and explain why a change is needed.
5. **Verification:** State the tests and observations that will prove the result
   works.

When logic involves more than one step or relationship, present it in a diagram
or table. Use Mermaid or another diagram format supported by the active harness.

If Mermaid or a similar renderer is unavailable, write a Markdown file containing
the diagram in the task temporary directory defined by the `temp` rule and ask
the user to review it.

Whenever **Vague instructions** or **Proposed changes** is non-empty, ask the
user for a decision before implementation. If you present choices, include every
viable choice and explain each one clearly enough for the user to answer.
