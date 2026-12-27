---
type: meta
title: "Memory settings"
comment_code: public
comment_language: English
memory_updates: auto
code_map: true
sync_exclude: ["docs/design-system/qa-evidence/**", "docs/design-system/*.csv", ".pudim/**", ".claude/**", "AGENTS.md", "CLAUDE.md", "GEMINI.md"]
---

# Memory settings

Preferences agents follow in this project. Edit the properties above; the session brief shows them to every agent.

- `comment_code`: Comment the code you write? all = every class, method, function and struct; public = only the public surface; none = leave commenting to the developer.
- `comment_language`: Language for code comments? English (en) unless this project's own code policy says otherwise.
- `memory_updates`: Update the memory automatically after each implementation, or ask first?
- `code_map`: Generate a browsable code map in the vault from declarations and comments?
- `code_roots`: optional list of folders the code map covers; empty means the whole project. Change tracking always covers the whole project; narrow it with `sync_exclude`.
- `sync_exclude`: optional list of path patterns sync and watch ignore, such as `docs/generated/**`.
