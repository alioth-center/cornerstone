# AGENTS.md

## Design and Development Guidelines

When designing a solution or writing code, first ask yourself the following questions and make sure you have thought each one through:

1. Is there over-implementation or over-design? Are you over-defending against scenarios that can never occur in real use and are only reachable by extreme test cases (for example, someone manually editing the database)?
2. Is the LOC ROI of the implementation high enough? Is there an obviously better, minimal implementation? Excessive LOC seriously reduces the accuracy of human review and hurts later maintainability and readability.
3. Is the code readable enough? Is the human-factors experience of reviewing it good enough?
   - Reading must flow smoothly. Do not split small pieces of functionality into separate functions without need: jumping to another function breaks a human reviewer's context just as a compaction would.
   - A reviewer should be able to see what the code does at a glance. Are method and struct names intuitive?
4. Does the change ignore existing coding conventions? Did you split files or duplicate an implementation on your own initiative? Enterprise projects have more than one developer, and violating team conventions imposes a heavy explanation cost on humans.

## Git Commit & PR Guidelines

1. Format: follow Conventional Commits, `<type>(<scope>): <subject>`.
   - Commit subjects use the English imperative mood, with no trailing period.
   - PR titles are in English as well, keeping the `<type>(<scope>): <summary>` format.
2. No extra commit message content: keep only a single-line subject, one blank line, and a single `Co-Authored-By` trailer. Do not add a body or supplementary notes.
3. `Co-Authored-By` trailer:
   - Exactly one `Co-Authored-By` trailer is required, and adding more than one is forbidden.
   - Use the actual model name and the vendor's noreply email, in the format `Co-Authored-By: <model name> <vendor noreply email>` (for example, Google models use `noreply@google.com`).
   - Do not use generic names such as `Antigravity` or `Orchestrator` in place of the model name.
4. Ask when unsure: if you are unsure of the commit author (`Name <email>`), the exact model name, or the vendor's email, you must ask the user first. Do not guess or fall back to the environment's default identity.
5. Prefer rebase: use `rebase` (not `merge`) when syncing the latest `main` or resolving branch conflicts.

Example:

```text
feat(hotkeys): support left/right single modifiers and double-tap

Co-Authored-By: <model name> <vendor noreply email>
```
