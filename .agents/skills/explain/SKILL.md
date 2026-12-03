---
name: explain
description: Read-only high-level explanation of a task, business flow, module, or diff in goto, grounded in real code and supported by syntax-safe Mermaid diagrams.
argument-hint: "[task, flow, module, or branch/PR]"
---

# Explain with visual diagrams

Read-only skill. Never edit files or switch branches.

## Steps
1. **Load context**: Run `load-context` for the topic's areas and read the real code (`src/cmd/`, `src/core/`, `src/gpath/`, `src/utils/`, scripts). Never guess — the code is the sole empirical truth.
2. **Synthesize the high-level view**: Focus on *why* it exists, how shell/CLI/core/storage interact, what data moves, and which domain invariants govern it.
3. **Render 1–2 syntax-safe Mermaid diagrams**:
   - Choose the best fit: `flowchart LR`/`TD` (pipeline/architecture), `sequenceDiagram` (shell-to-binary or `Notifier` interactions), `stateDiagram-v2` (lifecycle), or `erDiagram` (data layout).
   - **Syntax rules**: quote node labels containing parentheses or special characters (`id["ResolvePath (src/core)"]`); never use HTML tags inside labels; keep diagrams readable (<= 12 nodes per diagram).

## Output
1. **Executive Summary** (3–5 bullets: purpose, actors, end-to-end flow or what changed).
2. **Visual Diagram(s)** (1–2 Mermaid blocks).
3. **Key Invariants & Entry Points** (clickable file/symbol references where the user can inspect details).
