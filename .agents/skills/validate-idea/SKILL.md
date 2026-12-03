---
name: validate-idea
description: Critically validate a raw product or technical idea for goto against .docs/ (product, architecture, domain-model, security, code-conventions) to evaluate fit, surface contradictions or risks, and propose concrete improvements before committing to implementation. Read-only by default.
argument-hint: "[raw idea description]"
---

# Validate raw idea

Read-only by default. Be constructively critical (anti-sycophancy): surface real tensions, hidden costs, and simpler alternatives before any code is written.

## Steps
1. **Read governing docs**: Inspect the existing `.docs/` files relevant to the idea:
   - `.docs/product.md` (commands, flags, shell UX, platform constraints)
   - `.docs/architecture.md` (layer boundaries, Exit Code 2 protocol, `Notifier`, decisions `D1..D7`)
   - `.docs/domain-model.md` (`GotoPath`, validation invariants, resolution precedence, update modes)
   - `.docs/security.md` (file permissions, temp dir symlink safety, self-update integrity, shell quoting)
   - `.docs/code-conventions.md` (Go 1.25, zero new dependencies, `VersionGoto`)
2. **Evaluate across 4 axes**:
   - **Product & CLI Fit**: Does it fit Goto's minimalist, fast CLI ethos, or duplicate/contradict existing commands or flags?
   - **Architectural & Invariant Cost**: Does it violate `D1..D7`, require a forbidden new dependency in `go.mod`, break `src/core/` framework independence, or break the Exit Code 2 shell wrapper?
   - **Security & Portability Impact**: Does it weaken `0600`/`0700` permissions, `os.Lstat` checks, `sha256:` verification, or POSIX shell compatibility?
   - **Refinement & MVP**: How can the idea be simplified or sliced for maximum value with minimal complexity?

## Output
- **Verdict**: `Proceed` | `Pivot / Adjust` | `Defer` | `Discard`
- **Alignment & Strengths** (with `.docs/` references)
- **Tensions, Risks & Contradictions** (citing specific `Dn` decisions or invariants)
- **Concrete Improvements / Suggested MVP**
- **Next Step (ask, do not auto-write)**: Offer to start `/task plan` (or `/big-plan` for multi-slice work) without modifying files automatically.
