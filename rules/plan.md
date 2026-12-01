---
id: plan
title: Planning
description: Requires an architectural plan when the active harness enters plan mode.
activation:
  mode: conditional
  when:
    - The active harness is in plan mode.
priority: 600
tags:
  - planning
  - architecture
  - diagrams
  - verification
---

# Planning

When this rule is active, give the user a brief explanation of what you plan to do. Rebuild the intended structure from the implementation plan, identify gaps or differences, and let the user decide how they should be resolved.

## Required Plan Contents

1. **Structural design:** Keep the design as simple as possible and include a new architecture diagram. For every plan-level refactor or new requirement design, the diagram must show the proposed boundaries, components, data flow, and control flow. A file list is supporting detail, not a substitute for the diagram.
2. **Consistency:** List all relevant constraints, whether user-defined or inferred by the agent.
3. **Vague instructions:** Identify every point where the user's design is unclear.
4. **Proposed changes:** Identify every place where the user's design will not work and explain why a change is needed.
5. **File-level documentation:** Identify each affected file and the file-level documentation that will remain its source of truth. State where that documentation lives and what will change.
6. **Verification:** State the tests and observations that will prove the result works.

Use Mermaid or another diagram format supported by the active harness. If no supported renderer is available, write the diagram into a Markdown file in the task temporary directory defined by the `temp` rule and ask the user to review it.

Whenever **Vague instructions** or **Proposed changes** is non-empty, ask the user for a decision before implementation. If you present choices, include every viable choice and explain each one clearly enough for the user to answer.
