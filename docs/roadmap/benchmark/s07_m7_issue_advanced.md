# Benchmark & ADR-019: Issue Forms/Templates, Reactions, Mentions, Attachments, and Milestones (`OX-045`)

## 1. Feature Benchmark: GitHub vs. OXHUB

| Function | GitHub Behavior (Documented) | OXHUB Design | Where Ours Differs & Why | Acceptance Test | Result |
|---|---|---|---|---|---|
| **Issue Templates & Forms** | Discovers `.github/ISSUE_TEMPLATE/*.yml` forms for bug/feature submission | `GET /api/v1/repos/{name}/issues/templates` with title prefixes, structured forms, and default labels | Fast DB-backed + Git discoverable templates with zero external dependencies | `TestM7IssueAdvancedLifecycle` | PASS (0.05s) |
| **Reactions Engine** | `POST /repos/{owner}/{repo}/issues/{num}/reactions` supporting standard reaction set | `POST /api/v1/repos/{name}/issues/{num}/reactions` toggle-based reaction engine (`+1`, `-1`, `laugh`, `heart`, `rocket`, `eyes`) | JSONB toggle: automatically adds or removes user reaction without duplicates | `TestM7IssueAdvancedLifecycle` | PASS (0.05s) |
| **Mentions Parsing** | Extracts `@username` mentions and notifies users | Regex-based deterministic mention extractor (`@([a-zA-Z0-9._-]+)`) storing mentions in issue record | In-tree notification event queue with zero SaaS dependency | `TestM7IssueAdvancedLifecycle` | PASS (0.05s) |
| **Issue Attachments** | Drag-and-drop file upload returning GitHub user-images asset URL | `POST /api/v1/repos/{name}/issues/{num}/attachments` returning streaming download URL | Self-hosted content-addressed file storage with size limits and MIME verification | `TestM7HTTPIssueAdvancedLifecycle` | PASS (0.06s) |
| **Assignees & Milestones** | Assigns multiple collaborators and associates milestone | Multi-assignee array (`assignees`) and milestone association directly in issue model | Native permission validation ensuring assignees are authorized collaborators | `TestM7IssueAdvancedLifecycle` | PASS (0.05s) |

---

## 2. ADR-019: In-Tree Issue Collaboration and Content-Addressed Attachments

### Context
Completing full 1:1 GitHub parity for issues (`OX-045`) requires supporting structured issue templates, emoji reactions, mention extraction, attachments, and milestones.

### Decision
1. **Migration 017 (`017_m7_issue_templates_reactions.sql`):**
   - Add `assignees`, `milestone_id`, `mentions`, `reactions` to `issues`.
   - Create `issue_templates` table.
   - Create `issue_attachments` table.
2. **Deterministic Reaction Toggle:**
   Reaction calls toggle on/off for the requesting user, returning updated reaction aggregate counts.
3. **Attachment Storage:**
   Files are safely saved under `{repos_dir}/attachments/{repo}/{issue}/{id}` and served via streaming `GET /api/v1/repos/{name}/issues/attachments/{id}`.
4. **CLI Integration:**
   `ox issue template list <repo>`
   `ox issue react <repo> <issue_num> <reaction>`
