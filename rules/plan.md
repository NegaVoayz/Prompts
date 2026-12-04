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
5. **Module documentation:** Identify each affected module and its documentation folder under `docs/<module-path>/`. When module boundaries or connections change, state how `docs/README.md` will change. Identify the affected module `README.md` or topic files. Describe these changes at the architecture level, without field lists, type signatures, or code paths.
6. **Verification:** State the tests and observations that will prove the result works.

Use Mermaid for every diagram even when the active harness appears to lack Mermaid rendering support. Do not substitute SVG, ASCII art, HTML, or another diagram format because another renderer is available. If no supported renderer is available, write the Mermaid diagram into a Markdown file in the task temporary directory defined by the `temp` rule and ask the user to review it. The root architecture diagram links to module documentation folders; each module's responsibility and incoming and outgoing connections remain in its `README.md`.

Whenever **Vague instructions** or **Proposed changes** is non-empty, ask the user for a decision before implementation. If you present choices, include every viable choice and explain each one clearly enough for the user to answer.
