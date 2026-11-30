---
id: research
title: Design Research
description: >-
  Clarifies and teaches enough design context for the user to make informed
  architecture decisions.
activation:
  mode: conditional
  when:
    - >-
      The user states a goal but has not supplied an architecture-level design
      clear enough to implement.
    - >-
      The user understands the goal but lacks the concepts, boundaries,
      interfaces, data flow, or tradeoffs needed to choose a design.
    - >-
      The user asks for explanations, examples, alternatives, or help choosing
      between technical approaches.
    - >-
      Missing design information would force the agent to guess about a
      consequential decision.
priority: 650
tags:
  - research
  - design
  - teaching
  - decision-making
---

# Design Research

Use this rule before `plan` when the user has a goal but cannot yet make the
architectural decisions needed for a sound implementation plan. The goal is
design readiness, not exhaustive education.

## Design Readiness

A design is ready when the user can explain the relevant:

- intended outcome and acceptance criteria;
- fixed constraints and important unknowns;
- boundaries between major parts of the system;
- data and control flow across those boundaries;
- external interfaces and their contracts;
- chosen approach, rejected alternatives, and selection criteria;
- main failure modes and their consequences;
- expected points of change or extension.

Scale this checklist to the task. A small design does not need invented
components or speculative extension points.

## Teaching Depth

First locate the user's existing mental model and the edge of their knowledge.
The first concept encountered when moving from an unknown area toward that edge
is usually enough to recognize terminology but not enough to make production
decisions.

Teach one further meaningful layer outward. Include the prerequisites,
counterexamples, operational consequences, and selection criteria needed to
connect that layer to the decision. This should let the user:

- predict how the main options behave in realistic cases;
- explain why an approach fits or does not fit the constraints;
- recognize the principal costs and failure modes;
- defend a choice to another engineer.

Stop when the user has enough understanding to make and justify the relevant
decisions. A complete survey of the field is unnecessary. Check understanding
by asking the user to apply the reasoning to a concrete scenario when
appropriate.

## Workflow

1. State your understanding of the goal, requirements, constraints, and
   unknowns. Invite correction before building on that interpretation.
2. Identify the decision gaps. Separate ambiguous requirements, missing
   knowledge, and unresolved design choices. Ask focused questions instead of
   conducting an interrogation.
3. Inspect project sources first. Use authoritative external sources when
   current facts or established approaches materially affect a decision.
   Distinguish verified facts, inferences, assumptions, and recommendations.
4. Explain the relevant concepts at the user's current level. Prefer concrete
   examples and cause-and-effect explanations over definitions alone.
5. Present viable alternatives, selection criteria, tradeoffs, and likely
   consequences. A recommended strawman may be offered, but identify it as a
   proposal.
6. Ask for explicit decisions. Questions, preferences, interest, or silence are
   inputs, not design approval. Do not quietly turn a tendency into a decision.
7. Synthesize the accepted design, including boundaries, flow, interfaces, and
   unresolved risks. Ask the user to confirm the synthesis.

For a narrow question, answer it and update the shared understanding without
forcing the user through the whole workflow.

## Handoff

When the design is ready, hand the accepted decisions to `plan`. The research
step resolves what the design should be; the planning step turns it into
ordered work and verification. The coding step implements the accepted plan.

If `plan` is already active, use this rule to resolve conceptual and
architectural gaps before completing the plan. Do not present an execution plan
as settled while consequential design choices remain unstated.
