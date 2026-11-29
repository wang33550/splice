# Golden Fixtures (`testdata/`)

This directory stores sanitized real-world samples from supported host agents
(Claude Code and Codex) so `splice` tests stay grounded in actual wire schemas
instead of hand-invented JSON alone.

## Rules Before Committing Any Fixture

1. **Sanitize all sensitive content**:
   - Replace machine usernames and local workspace paths with neutral
     placeholders (e.g. `/workspace/project` or `C:\Users\dev\project`).
   - Strip or replace any tokens, API keys, emails, domains, or private code
     snippets inside `output` or `arguments`.
   - Use synthetic or truncated session/call IDs where needed while keeping the
     structural shape verbatim.
2. **Keep fixtures minimal**: extract only the lines/events needed to reproduce
   a schema shape, compaction boundary, or regression case.
3. **Document provenance**: note the host tool and version (e.g. `codex-cli
   0.137.0`, `claude 2.1.330`) in the accompanying test or comment.
