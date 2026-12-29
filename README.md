# Miro MCP Server

Run your [Miro](https://miro.com) workshops, retros, and planning sessions from the command line. Read boards, create stickies, organize frames, and generate diagrams through Claude, Cursor, or any MCP client.

> **Community project** — Not officially affiliated with Miro. See [official options](#official-vs-community) below.

**110 tools** | **Single binary** | **All platforms** | **All major AI tools**

[![CI](https://github.com/olgasafonova/miro-mcp-server/actions/workflows/ci.yml/badge.svg)](https://github.com/olgasafonova/miro-mcp-server/actions/workflows/ci.yml)
[![lint](https://github.com/olgasafonova/miro-mcp-server/actions/workflows/lint.yml/badge.svg?branch=main)](https://github.com/olgasafonova/miro-mcp-server/actions/workflows/lint.yml)
[![CodeScene Average Code Health](https://codescene.io/projects/82990/status-badges/average-code-health)](https://codescene.io/projects/82990)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Reference](https://pkg.go.dev/badge/github.com/olgasafonova/miro-mcp-server.svg)](https://pkg.go.dev/github.com/olgasafonova/miro-mcp-server)
[![codecov](https://codecov.io/gh/olgasafonova/miro-mcp-server/branch/main/graph/badge.svg)](https://codecov.io/gh/olgasafonova/miro-mcp-server)
[![MCP context](badges/mcp-tokens.svg?v=2)](#token-efficiency)

<video src="https://github.com/user-attachments/assets/a27c535e-f3b5-4a3a-ac3c-bea5fe7ebd0b" width="100%" autoplay loop muted playsinline></video>

---

## Documentation

| Document | Description |
|----------|-------------|
| [QUICKSTART.md](QUICKSTART.md) | Get running in 2 minutes |
| [SETUP.md](SETUP.md) | Full setup for all AI tools |
| [CONFIG.md](CONFIG.md) | Configuration reference |
| [PERFORMANCE.md](PERFORMANCE.md) | Optimization guide |
| [CHANGELOG.md](CHANGELOG.md) | Version history |
| [ERRORS.md](ERRORS.md) | Error handling & troubleshooting |

---

## Quick Start

### 1. Install

**Homebrew (macOS/Linux):**
```bash
brew tap olgasafonova/tap && brew install miro-mcp-server
```

**One-liner (macOS/Linux):**
```bash
curl -fsSL https://raw.githubusercontent.com/olgasafonova/miro-mcp-server/main/install.sh | sh
```

**Docker:**
```bash
docker pull ghcr.io/olgasafonova/miro-mcp-server:latest
```

**Manual download:** See [SETUP.md](SETUP.md) for all platforms

### 2. Get a Miro Token

1. Go to [miro.com/app/settings/user-profile/apps](https://miro.com/app/settings/user-profile/apps)
2. Create an app with `boards:read` and `boards:write` permissions
3. Install to your team and copy the token

### 3. Configure Your AI Tool

**Claude Code:**
```bash
claude mcp add miro -e MIRO_ACCESS_TOKEN=your-token -- miro-mcp-server
```

**Claude Desktop / Cursor / VS Code:** See [SETUP.md](SETUP.md)

**Cursor Marketplace:**
```bash
/add-plugin miro
```

> **Not working?** [Tell us what made it hard](https://github.com/olgasafonova/miro-mcp-server/issues/new?template=bug_report.yml) — even one sentence helps.

---

## What You Can Do

| Category | Examples |
|----------|----------|
| **Boards** | Create, copy, delete, update, share, list members |
| **Items** | Sticky notes, shapes, text, cards, app cards, images, documents, frames, docs |
| **Diagrams** | Generate flowcharts and sequence diagrams from Mermaid; list and inspect native diagram items |
| **Docs** | Create and manage Markdown documents on boards |
| **Upload** | Upload and replace local image and document files on boards |
| **Tables** | Discover and inspect tables on boards |
| **Mindmaps** | Create mindmap nodes with parent-child relationships, and pick the side of the root each branch grows on |
| **Code Widgets** | Syntax-highlighted code snippets on boards (v2-experimental) |
| **Bulk Ops** | Create multiple items at once, sticky grids |
| **Tags** | Create, attach, update, and organize with tags |
| **Groups** | Group, list, and manage item groups |
| **Connectors** | Connect items with styled arrows |
| **Export** | Board thumbnails, PDF/SVG export (Enterprise) |

### Voice Examples

- *"Add a yellow sticky saying 'Review PRs'"*
- *"Create a flowchart: Start → Decision → End"*
- *"What boards do I have?"*
- *"Share the Design board with jane@example.com"*
- *"Create a mindmap with 'Project Ideas' as root"*

---

## Companion Skill: `miro-workflow`

[![Validated by SkillCheck Pro](https://img.shields.io/badge/Validated%20by-SkillCheck%20Pro-047857)](https://getskillcheck.com)

For Claude clients that support skills (Claude Code, Claude Desktop), this repo includes a [`miro-workflow`](skills/miro-workflow/) skill that describes how to assemble a few common board layouts from the atomic create-item tools.

Five layouts are covered:

| Workflow | Trigger phrase examples |
|----------|------------------------|
| **Sprint Board** | "set up a sprint board for sprint 42" |
| **Retrospective** | "create a retro board for our team" |
| **Brainstorm** | "brainstorm board for [topic]" |
| **Story Map** | "map the user journey for [product]" |
| **Kanban** | "kanban for our backlog" |

Each one specifies frame sizes, gap math, sticky placement, color conventions (the Miro API takes hex for frame fills and named values for stickies; two different vocabularies), and the tool-call order to follow. For single-tool calls ("add one sticky") or read-only inspection, the atomic tools are usually enough on their own.

The skill is new and likely needs adjustment as more layouts get exercised against real boards. Files live under [`skills/miro-workflow/`](skills/miro-workflow/). Claude Code auto-discovers skills from `~/Projects/claude-code-config/skills/`; for other hosts, follow your client's skill installation docs.

The badge above is awarded by [SkillCheck Pro](https://getskillcheck.com); this skill currently scores 92/100 with zero Critical issues and zero Warnings. Skills in this repo earn the badge at ≥90/100 with zero Critical and zero Warnings; below that bar, the badge is dropped until the skill passes again.

---

## Companion CLI: `miro-cli`

For shell-first usage, this server has a sibling: [`miro-cli`](https://github.com/olgasafonova/miro-cli). Same author, same Miro API coverage, different runtime. One verb per endpoint, JSON in and out, plus a local SQLite mirror for offline search. Reach for it when you're scripting Miro in CI, bulk-migrating stickies between boards, or querying boards offline without burning API quota.

The MCP server and the CLI overlap deliberately. Use the MCP server when an agent runtime is in the loop (Claude Code, Claude Desktop, Cursor). Use the CLI when bash, Makefiles, or CI are. Use both if you want.

Install:

```bash
brew install olgasafonova/tap/miro-cli
# or
go install github.com/olgasafonova/miro-cli/cmd/miro-cli@latest
```

---

## Companion MCP Apps server: `miro-mcp-apps`

If you want Miro data to render as interactive **UI** in the chat (cards, tables, color clusters, SVG graphs) instead of streamed JSON, there's a TypeScript sibling: [`miro-mcp-apps`](https://github.com/olgasafonova/miro-mcp-apps). Eleven tools built on the [MCP Apps extension](https://github.com/modelcontextprotocol/ext-apps) (SEP-1865), reusing the same `MIRO_ACCESS_TOKEN`. The two servers run side-by-side: this one for the 110-tool CRUD surface, that one for visual at-a-glance views.

| You want… | Use |
|---|---|
| Programmatic control: create/update/move/connect items, generate diagrams | `miro-mcp-server` (this repo) |
| Visual board summaries, sticky color clusters, connector graphs rendered inline | [`miro-mcp-apps`](https://github.com/olgasafonova/miro-mcp-apps) |
| Same in bash, CI, or a Makefile | [`miro-cli`](https://github.com/olgasafonova/miro-cli) |

The MCP Apps pattern is TypeScript-only today (Go SDK has no `ext-apps` helpers), which is why this companion lives in a separate repo instead of bolting onto the Go server.

---

## Token Efficiency

The full tool surface (110 tools) costs roughly **21.0K tokens** of preload; the `essentials` profile trims that to ~3.0K. For sessions where that footprint matters, set `MIRO_TOOLS_PROFILE=essentials` in your client config; the server then registers a curated 14-tool subset (boards, list/find/search, sticky/text/frame/connector creation, list/get/update/delete items) plus one discovery meta-tool. Only those 15 tools can be called in that session. `miro_tool_search` still lists matches from all 110, so an agent can see what else exists, but calling a tool outside the 15 needs the server restarted with `MIRO_TOOLS_PROFILE=full` (or the variable unset, since `full` is the default).

| Profile | Tools | Preload tokens (est.) |
|---|---|---|
| `full` (default) | 110 | ~21,039 |
| `essentials` | 15 | ~3,035 |

Savings: **~18,004 tokens (85.6% reduction)** when you opt into `essentials`. Description tokens are exact (JSON-marshaled); schema cost is estimated at 200 bytes per tool. Reproduce locally with `go run ./cmd/token-count/`.

`miro_tool_search(query?, category?, limit?)` is registered in both profiles. It lists tools; it does not register them. It searches tool names, titles, descriptions, and categories with weighted keyword scoring (name 3×, title 2×, category 2.5×, description 1×), returns up to 50 matches, and never recommends itself. Use it when you don't know which tool to reach for, or to scope to a category before browsing. Empty query plus a category returns the category's tools alphabetically.

See [CONFIG.md](CONFIG.md) for the full env-var reference.

---

## All 110 Tools

<details>
<summary><b>Board Management (9)</b></summary>

| Tool | Description |
|------|-------------|
| `miro_list_boards` | List accessible boards with owner, team, and timestamps |
| `miro_find_board` | Find board by name, with the same metadata as the listing |
| `miro_get_board` | Get board details |
| `miro_get_board_summary` | Get board stats and item counts |
| `miro_get_board_content` | Get all board content for AI analysis |
| `miro_create_board` | Create a new board |
| `miro_copy_board` | Copy an existing board |
| `miro_update_board` | Update board name/description |
| `miro_delete_board` | Delete a board |

</details>

<details>
<summary><b>Board Members (5)</b></summary>

| Tool | Description |
|------|-------------|
| `miro_list_board_members` | List users with access |
| `miro_get_board_member` | Get member details |
| `miro_share_board` | Share board via email *(requires `MIRO_SHARE_ALLOWED_DOMAINS`; fail-closed by default)* |
| `miro_update_board_member` | Update member role *(Destructive: prompts before role escalation)* |
| `miro_remove_board_member` | Remove member from board |

> Sharing and role-change tools are guarded for prompt-injection safety. See [`SECURITY.md`](SECURITY.md#board-sharing-allowlist) and [`CONFIG.md`](CONFIG.md#environment-variables).

</details>

<details>
<summary><b>Create Items (18)</b></summary>

| Tool | Description |
|------|-------------|
| `miro_create_sticky` | Create a sticky note |
| `miro_create_sticky_grid` | Create stickies in a grid layout |
| `miro_create_shape` | Create a shape (rectangle, circle, etc.) |
| `miro_create_flowchart_shape` | Create flowchart shape (experimental API) |
| `miro_create_text` | Create text element |
| `miro_create_frame` | Create a frame container |
| `miro_create_card` | Create a card with due date |
| `miro_create_app_card` | Create app card with custom fields |
| `miro_create_image` | Add image from URL |
| `miro_upload_image` | Upload local image file |
| `miro_upload_document` | Upload local document file (PDF, DOCX, etc.) |
| `miro_create_doc` | Create Markdown document |
| `miro_create_document` | Add document from URL |
| `miro_create_embed` | Embed YouTube, Figma, etc. |
| `miro_create_connector` | Connect two items with arrow; optionally pick the side or exact point each end attaches to |
| `miro_create_group` | Group items together |
| `miro_create_mindmap_node` | Create mindmap node (optional branch side: left or right) |
| `miro_bulk_create` | Create multiple items at once |

</details>

<details>
<summary><b>Frames (4)</b></summary>

| Tool | Description |
|------|-------------|
| `miro_get_frame` | Get frame details |
| `miro_update_frame` | Update frame title/color/size |
| `miro_delete_frame` | Delete a frame |
| `miro_get_frame_items` | List items inside a frame |

</details>

<details>
<summary><b>Mindmaps (3)</b></summary>

| Tool | Description |
|------|-------------|
| `miro_get_mindmap_node` | Get node details |
| `miro_list_mindmap_nodes` | List all mindmap nodes |
| `miro_delete_mindmap_node` | Delete a mindmap node |

</details>

<details>
<summary><b>Code Widgets (6, v2-experimental)</b></summary>

| Tool | Description |
|------|-------------|
| `miro_create_code_widget` | Add a syntax-highlighted code snippet |
| `miro_get_code_widget` | Get full source and settings |
| `miro_list_code_widgets` | List widgets with code previews |
| `miro_update_code_widget` | Change code, language, title, or size |
| `miro_move_code_widget` | Move to a new position |
| `miro_delete_code_widget` | Delete a code widget |

</details>

<details>
<summary><b>Comments (5, v2-experimental)</b></summary>

| Tool | Description |
|------|-------------|
| `miro_create_comment` | Open a comment thread, optionally attached to an item |
| `miro_list_comments` | List threads with messages and resolved state |
| `miro_get_comment` | Get one thread with its full message history |
| `miro_reply_comment` | Append a reply to a thread |
| `miro_resolve_comment` | Resolve a thread, or reopen with resolved=false |

</details>

<details>
<summary><b>Canvas SVG (3, local transform)</b></summary>

| Tool | Description |
|------|-------------|
| `miro_read_board_svg` | Render board items as an SVG document (computed locally); `frame_id` scopes the render to one frame |
| `miro_create_from_svg` | Create items from SVG: shapes, text, stickies and frames (`data-type` hints), triangles, images, connectors (`line` with `data-start`/`data-end`) |
| `miro_update_from_svg` | Apply an SVG diff keyed on `data-miro-id`: update in place, delete (`data-deleted`), create additively; read output is re-submittable |

</details>

<details>
<summary><b>Read Items (9)</b></summary>

| Tool | Description |
|------|-------------|
| `miro_list_items` | List items on a board |
| `miro_list_all_items` | Get ALL items with auto-pagination |
| `miro_get_item` | Get item details |
| `miro_get_image` | Get image details and Miro-hosted URL |
| `miro_get_document` | Get document details and Miro-hosted URL |
| `miro_get_app_card` | Get app card details |
| `miro_get_doc` | Get Markdown document content |
| `miro_search_board` | Search items by content |
| `miro_who_am_i` | Introspect the access token: user, team, organization, application, scopes |

</details>

<details>
<summary><b>Update & Delete Items (18)</b></summary>

| Tool | Description |
|------|-------------|
| `miro_update_item` | Update item content/position/color |
| `miro_update_sticky` | Update sticky note (shape, color) |
| `miro_update_shape` | Update shape (fill, text color, type) |
| `miro_update_text` | Update text element |
| `miro_update_card` | Update card fields |
| `miro_update_image` | Update image properties |
| `miro_update_image_from_file` | Replace image file on existing item |
| `miro_update_document` | Update document properties |
| `miro_update_document_from_file` | Replace document file on existing item |
| `miro_update_embed` | Update embed properties |
| `miro_update_group` | Update group properties |
| `miro_update_app_card` | Update app card fields |
| `miro_bulk_update` | Update multiple items at once |
| `miro_delete_item` | Delete an item |
| `miro_delete_app_card` | Delete an app card |
| `miro_update_doc` | Update document content (full or find-and-replace) |
| `miro_delete_doc` | Delete a Markdown document |
| `miro_bulk_delete` | Delete multiple items at once |

</details>

<details>
<summary><b>Tags (9)</b></summary>

| Tool | Description |
|------|-------------|
| `miro_create_tag` | Create a tag |
| `miro_list_tags` | List all tags on board |
| `miro_get_tag` | Get tag details by ID |
| `miro_attach_tag` | Attach tag to item |
| `miro_detach_tag` | Remove tag from item |
| `miro_get_item_tags` | Get tags on an item |
| `miro_get_items_by_tag` | Get all items with a specific tag |
| `miro_update_tag` | Update tag name/color |
| `miro_delete_tag` | Delete a tag |

</details>

<details>
<summary><b>Connectors (4)</b></summary>

| Tool | Description |
|------|-------------|
| `miro_list_connectors` | List all connectors |
| `miro_get_connector` | Get connector details |
| `miro_update_connector` | Update connector style, caption, color or attach points |
| `miro_delete_connector` | Delete a connector |

</details>

<details>
<summary><b>Groups (4)</b></summary>

| Tool | Description |
|------|-------------|
| `miro_list_groups` | List all groups on board |
| `miro_get_group` | Get group details |
| `miro_get_group_items` | List items in a group |
| `miro_delete_group` | Delete or ungroup a group |

</details>

<details>
<summary><b>Export (4)</b></summary>

| Tool | Description |
|------|-------------|
| `miro_get_board_picture` | Get board thumbnail |
| `miro_create_export_job` | Export to PDF/SVG (Enterprise) |
| `miro_get_export_job_status` | Check export progress |
| `miro_get_export_job_results` | Get download links |

</details>

<details>
<summary><b>Tables (2)</b></summary>

| Tool | Description |
|------|-------------|
| `miro_list_tables` | List tables (data_table_format) on a board |
| `miro_get_table` | Get table metadata by ID |

</details>

<details>
<summary><b>Discovery (1)</b></summary>

| Tool | Description |
|------|-------------|
| `miro_tool_search` | Find the right tool by keyword or category; registered in both profiles. In `essentials` mode it lists tools from the full set, but only the 15 registered ones are callable; the rest need `MIRO_TOOLS_PROFILE=full` |

</details>

<details>
<summary><b>Diagrams & Audit (6)</b></summary>

| Tool | Description |
|------|-------------|
| `miro_generate_diagram` | Create diagram from Mermaid syntax |
| `miro_list_diagrams` | List native diagram items on a board |
| `miro_get_diagram` | Get native diagram metadata by ID |
| `miro_get_audit_log` | Query THIS SERVER's local execution log |
| `miro_get_org_audit_logs` | Query MIRO's org-wide audit log (Enterprise; `auditlogs:read`) |
| `miro_get_desire_paths` | Query agent normalization patterns (what agents sent vs. what got auto-corrected) |

</details>

---

## Diagram Generation

Create flowcharts and sequence diagrams from Mermaid syntax:

**Flowchart:**
```
flowchart TB
    A[Start] --> B{Decision}
    B -->|Yes| C[Success]
    B -->|No| D[Retry]
    D --> B
```

**Sequence Diagram:**
```
sequenceDiagram
    Alice->>Bob: Hello Bob!
    Bob-->>Alice: Hi Alice!
```

**Supported:** `flowchart`/`graph`, `sequenceDiagram`, directions (TB/LR/BT/RL), shapes (`[]` rectangle, `{}` diamond, `(())` circle), labeled edges.

---

## Why This Server?

| Feature | This Server | TypeScript alternatives |
|---------|-------------|------------------------|
| **Runtime** | Single binary | Requires Node.js |
| **Size** | ~27MB | 100MB+ with node_modules |
| **Startup** | ~50ms | 500ms-2s |
| **Memory** | ~30MB idle | ~50MB idle |
| **Diagram generation** | Built-in Mermaid parser | AI-based |
| **Rate limiting** | Automatic with backoff | Manual |
| **Caching** | 2-minute TTL | None |
| **Circuit breaker** | Yes | No |

---

## Official vs Community

Miro opened a beta of their [official MCP server](https://miro.com/ai/mcp/) in December 2025, with around 10 tools, and has grown it substantially since. Comparison refreshed 29-12-2026 by enumerating the **48 tools** the hosted server actually registers for the claude.ai connector, rather than counting the [documented set](https://developers.miro.com/docs/miro-mcp-prompts) — the docs lag the deployment in both directions, and the surface moves fast enough that a count is perishable: 65 on 13-08-2026, 63 on 18-08, 61 on 09-09, 45 on 18-09, 42 on 07-11, 48 on 29-12.

Since 07-11-2026 four tools are new: `blog_post_create`, `blog_post_list` and `blog_post_update` write and read posts on a space's overview page, and `import-claude-board-from-url` turns a Claude whiteboard into a Miro board. `board_search_boards` is gone; `content_search` finds boards instead. Three more tools are listed again after being counted as removed on 18-09: `board_show`, `import-claude-design-from-url` and `record_ui_feedback`. They may never have left: the counts of 18-09 and 07-11 were read through a direct Claude Code connection and the others through the claude.ai connector, and the two can list different tools.

Between 18-09 and 07-11-2026 the official server dropped two whole families and added five tools. **Gone:** all three prototype tools (`prototype_create`, `prototype_read`, `prototype_get_upload_url`), four of the five table tools (`table_create`, `table_list_rows`, `table_sync_rows`, `table_update_view`; only `table_get_latest_update_history` remains) and `preview_resource_poll`. **New:** `content_search` searches boards, spaces and video call recordings, including the text inside boards; `create_boardcast` records a narrated, replayable walkthrough of a board with generated voice; `get_brand_context` returns the organization's brand theme and guidelines; `user_search_organization_users` resolves people by name before sharing; and `canvas_get_html_upload_url` uploads HTML widgets of up to 1 MB out of band. On 07-11 every official tool also asked the calling agent to report `is_repository`, whether it is running inside a source-control repository; on 29-12 that question was gone from the 11 tools checked.

The September drop is a consolidation rather than attrition. Thirteen of the sixteen tools counted as removed are content read or write paths superseded by the `canvas_*` family, and all thirteen are still gone on 29-12 — `board_list_items`, `context_explore`, `context_get`, all three `diagram_*`, all three `doc_*`, all four `layout_*` — and the server's own connection instructions now lead with Canvas Composer SVG as "Miro's unified interaction/representation protocol for the canvas". The 09-09 pass saw it coming: `layout_*` were still registered but already self-describing as deprecated in favour of canvas. Earlier churn: `board_trash` and `space_delete`, present on 17-08-2026, were gone the next day, leaving the surface with no hard-destructive verbs; all five `code_widget_*` tools present on 18-08 were gone by 09-09, while `canvas_search`, `canvas_load_format_skill` and `content_item_list_roles` arrived. Recent additions come from their changelogs on [new MCP tools](https://developers.miro.com/changelog/new-miro-mcp-server-tools-create-items-boards-code-widgets-read-comments-and-more) and [code widget endpoints](https://developers.miro.com/changelog/new-endpoints-create-and-manage-code-widgets).

| Feature | This Server | Official Miro MCP |
|---------|-------------|-------------------|
| **Tools** | 110 (or 15 in `essentials` profile) | 48 |
| **Transport** | stdio + HTTP | HTTPS only (hosted at mcp.miro.com) |
| **Self-hosting** | Yes | No |
| **Offline mode** | Yes | No |
| **Auth** | Token + OAuth2 | OAuth 2.1, dynamic client registration (Enterprise orgs need admin enablement) |
| **Board list metadata** | id, owner, team, created/modified timestamps | name, URL and the matching text (`content_search`) |
| **Diagram generation** | Mermaid, parsed locally; native diagram items readable via `miro_list_diagrams`/`miro_get_diagram` | None since 18-09-2026 (`diagram_create_mermaid`, `diagram_update_mermaid` and `diagram_get_mermaid_instructions` removed; diagrams now go through the canvas SVG tools) |
| **AI context** | No | None since 18-09-2026 (`context_explore` and `context_get` removed) |
| **Layout DSL** | Composed from bulk create + the [`miro-workflow`](skills/miro-workflow/) skill | None since 18-09-2026 — all four `layout_*` tools removed, having self-described as deprecated in favour of the canvas tools on 09-09 |
| **Canvas as SVG** | Read + create + update (`data-miro-id` diff; local geometry transform; spatial approximation). Reads scope to a single frame via `frame_id`, and read output is directly re-submittable to the update tool | Yes (read, create, update from SVG). Reads scope to a rectangle or a `widget_ids` list and refuse areas above 500 widgets; `canvas_search` (pattern and regex over the SVG) narrows the scope first. Read output is re-escaped, so it cannot be fed back to the update tool verbatim. HTML widgets up to 1 MB via `canvas_get_html_upload_url` |
| **Spaces & sections** | No | Yes (10 tools) — workspace-level grouping of boards, not board content. Three more tools (`blog_post_*`) write and read posts on a space's overview page |
| **Comments** | Yes (create, list, get, reply, resolve; v2-experimental) | Yes (create, list, reply, resolve) |
| **Prototypes** | No | None since 07-11-2026 (`prototype_create`, `prototype_read` and `prototype_get_upload_url` removed) |
| **Code widgets** | 6 tools incl. position move (v2-experimental) | None since 09-09-2026 (5 tools on 18-08-2026) |
| **Docs & Tables** | Doc formats + table read | Table row-update history only (`table_get_latest_update_history`); table create, list-rows, sync and view tools removed by 07-11-2026, all three `doc_*` tools on 18-09-2026 |
| **Images** | Create, upload, update from file | Create, upload URL, get data/URL |
| **Bulk operations** | Yes | No (`table_sync_rows`, its only bulk path, removed by 07-11-2026) |
| **Search** | Within a board (`miro_search_board`) and board names (`miro_find_board`) | Across boards, spaces and video call recordings, including text inside boards (`content_search`), plus `canvas_search` within a board |
| **Narrated walkthroughs** | No | Yes (`create_boardcast`: talktrack-style recording with generated voice) |
| **Brand context** | No | Yes (`get_brand_context`: organization theme, typography and guidelines) |
| **Mindmaps** | Yes | No |
| **Tags & Groups** | Yes | No |
| **Connectors CRUD** | Yes | No |
| **Item-level CRUD** | Yes (sticky, shape, text, card, image, document, embed, frame) | Canvas SVG, not per-item verbs |
| **Board sharing / members** | Yes (allowlist-gated) | Sharing, role updates, `content_item_list_roles` for the read side and `user_search_organization_users` to find people; no member CRUD |
| **Export** | Yes (PDF/SVG) | No |
| **Current user** | Derived from board owner | Yes (`user_who_am_i`) |
| **MCP Resources** | 3 | No |
| **MCP Prompts** | 5 workflows | Bundled agent skills (browse, code-review, diagram, doc, table) |
| **Runtime** | Single Go binary | Hosted (closed-source) |
| **Rate limiting** | Adaptive | N/A (hosted) |
| **Caching** | Built-in (2min TTL) | N/A |
| **Metrics** | Prometheus | No |
| **OpenTelemetry** | Traces and metrics to your own collector, [off by default](#opentelemetry-export-off-by-default) ([mcp-otel-go](https://github.com/olgasafonova/mcp-otel-go), [OTel Registry](https://opentelemetry.io/ecosystem/registry/?language=go&search=mcp)) | No |

**Where the differences come from.** Spaces, sections and canvas-SVG have no endpoints in the [public REST API v2](https://developers.miro.com/reference/api-reference) — checked 13-08-2026 against the 114-path OpenAPI spec tracked in `api-tracking/`, and re-checked by probing the live API, since the spec omits endpoints Miro does ship. Those run on Miro-internal APIs. The reverse also holds: mindmaps, tags, groups, connectors and export are public REST surfaces the official server has not wrapped.

Board context used to be a design difference rather than a gap, and as of 18-09-2026 it is neither: `context_get` returned a server-side AI summary of a board and has been removed along with `context_explore`. `miro_get_board_content` returns the structured content itself — items by type, frame hierarchy, connectors and tags — and lets the model already in your session do the summarizing, with no second inference hop.

**When to use the official server:** You want zero-setup via plugin marketplace, OAuth 2.1 enterprise security, spaces and sections, comments, SVG workflows, search across all your Miro content, narrated boardcasts, or your organization's brand styling. Board context extraction is no longer among them — those tools were removed on 18-09-2026.

**When to use this server:** You need full REST coverage (110 tools, or a tunable 15-tool `essentials` mode), offline/self-hosted operation, richer board listing metadata, bulk ops, mindmaps, tags, connectors, or export.

Both can coexist — use different MCP server names in your config.

---

## Performance

- **Caching:** 2-minute TTL reduces API calls
- **Rate limiting:** Adapts to Miro's rate limit headers
- **Circuit breaker:** Isolates failing endpoints
- **Parallel bulk ops:** Creates items concurrently
- **Token validation:** Fails fast on startup with clear error
- **Transient error retry:** Auto-retries 502/503/504 with backoff
- **OpenTelemetry:** Traces and metrics, [sent only when you switch it on](#opentelemetry-export-off-by-default), via [mcp-otel-go](https://github.com/olgasafonova/mcp-otel-go) ([OTel Registry](https://opentelemetry.io/ecosystem/registry/?language=go&search=mcp))

See [PERFORMANCE.md](PERFORMANCE.md) for optimization tips and benchmarks.

---

## Usage Analytics (off by default)

The server sends nothing to any analytics service unless you set `POSTHOG_PROJECT_TOKEN`. The released binary contains no token, so analytics run only for the person who sets one, and the events go to that person's own [PostHog](https://posthog.com) project.

With a token set, each tool call sends one event, and a failed call sends a second error event. They hold:

- the tool's name and description, how long the call took, and whether it failed
- on failure, the error type and the fixed text `Tool <name> returned an error`
- the MCP client's name, version and capabilities, and the protocol version
- this server's name and version, the operating system and the Go version
- a random session ID, new for every session

Tool arguments, tool results and error text are never sent, because they can hold board content. PostHog's location lookup and person profiles are turned off. `analytics_test.go` checks the no-token case and the missing arguments, results and error text against a local stand-in for PostHog.

| Variable | Default | Description |
|----------|---------|-------------|
| `POSTHOG_PROJECT_TOKEN` | - | PostHog project token. Unset or blank means no analytics. |
| `POSTHOG_HOST` | `https://us.i.posthog.com` | PostHog ingestion host. Use `https://eu.i.posthog.com` for an EU project. |

---

## OpenTelemetry Export (off by default)

The server can send traces and metrics to an [OpenTelemetry](https://opentelemetry.io) collector that you choose. It sends nothing unless you set `OTEL_EXPORTER_OTLP_ENDPOINT`:

```bash
claude mcp add miro -e MIRO_ACCESS_TOKEN=your-token -e OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318 -- miro-mcp-server
```

Set it on the server itself, as above. Claude Code [does not pass its own `OTEL_*` variables](https://code.claude.com/docs/en/monitoring-usage) on to MCP servers.

Each request and notification from the client becomes one span, and a histogram counts them and their duration. They hold:

- the MCP method and the name of the tool or prompt; for a resource only `miro://`, without the board ID
- when it started, how long it took, whether it failed, and the error's type or code
- the client's trace ID, if the client sends one, so that the spans join its trace
- this server's name and version, the telemetry library's name and version, and a random ID for each server process

Tool arguments, tool results and error text are never sent, because they can hold board content. `telemetry_test.go` checks that, and that nothing is sent by default, against a local stand-in for a collector.

When the server stops, it first sends what is still waiting. A collector that does not answer delays the stop by at most 2 seconds.

| Variable | Default | Description |
|----------|---------|-------------|
| `OTEL_EXPORTER_OTLP_ENDPOINT` | - | The collector's HTTP address, usually port 4318. Unset or blank means no export. OTLP over gRPC, usually port 4317, is not supported. |
| `OTEL_EXPORTER_OTLP_HEADERS` | - | Headers to add, such as an API key: `x-api-key=abc123`. |
| `OTEL_TRACES_EXPORTER`, `OTEL_METRICS_EXPORTER` | `otlp` | `none` switches one of the two off. Jaeger, for example, takes only traces. |
| `OTEL_SERVICE_NAME` | `miro-mcp-server` | The name shown in your tracing tool. |
| `OTEL_SDK_DISABLED` | `false` | `true` switches the export off. |

The other [standard OTLP variables](https://opentelemetry.io/docs/specs/otel/protocol/exporter/), for timeouts, certificates and compression, work too.

---

## HTTP Mode Endpoints

When running with `-http :8080`:

| Endpoint | Description |
|----------|-------------|
| `/` | MCP protocol (Streamable HTTP) |
| `/health` | Health check (JSON) |
| `/health?deep=true` | Deep health check (tests Miro API) |
| `/metrics` | Prometheus metrics |
| `/.well-known/mcp-server-card` | [SEP-2127](https://github.com/modelcontextprotocol/modelcontextprotocol/pull/2127) Server Card (JSON) via [mcp-servercard-go](https://github.com/olgasafonova/mcp-servercard-go) |

**Health check response:**
```json
{
  "status": "healthy",
  "server": "miro-mcp-server",
  "version": "1.21.0",
  "uptime": "2h30m",
  "components": {
    "config": {"status": "healthy"},
    "miro_api": {"status": "healthy", "latency": "145ms"}
  }
}
```

---

## Development

```bash
# Build
make build

# Run tests
make test

# Run with coverage
make test-cover

# Lint
make lint

# Build for all platforms
make build-all

# See all targets
make help
```

---

## Docker Deployment

**Quick start:**
```bash
# Using Docker Compose
export MIRO_ACCESS_TOKEN=your-token
docker compose up -d

# Or build and run manually
docker build -t miro-mcp-server .
docker run -e MIRO_ACCESS_TOKEN=xxx -p 8080:8080 miro-mcp-server
```

**docker-compose.yml features:**
- Health checks configured
- Resource limits template
- Environment variable passthrough

---

## Debugging with MCP Inspector

Test and debug the server interactively with [MCP Inspector](https://modelcontextprotocol.io/docs/tools/inspector):

```bash
# Install and run (no setup required)
npx @modelcontextprotocol/inspector miro-mcp-server

# With environment variables
MIRO_ACCESS_TOKEN=your-token npx @modelcontextprotocol/inspector miro-mcp-server
```

Open `http://localhost:6274` to:
- Browse all 110 tools with their schemas
- Test tool calls interactively
- View raw JSON-RPC messages
- Debug parameter validation

See [SETUP.md](SETUP.md#debugging) for more debugging options.

---

## Supported Platforms

| Platform | Binary |
|----------|--------|
| macOS (Apple Silicon) | `miro-mcp-server-darwin-arm64` |
| macOS (Intel) | `miro-mcp-server-darwin-amd64` |
| Linux (x64) | `miro-mcp-server-linux-amd64` |
| Linux (ARM64) | `miro-mcp-server-linux-arm64` |
| Windows (x64) | `miro-mcp-server-windows-amd64.exe` |
| Docker | `ghcr.io/olgasafonova/miro-mcp-server` |

---

## Supported AI Tools

| Tool | Status |
|------|--------|
| Claude Code | Tested |
| Claude Desktop | Tested |
| Cursor | Tested |
| VS Code + GitHub Copilot | Supported |
| Windsurf | Supported |
| Replit | Supported |
| Any MCP-compatible client | Supported |

See [SETUP.md](SETUP.md) for configuration guides.

---

## Account Compatibility

| Account Type | Support |
|--------------|---------|
| Free | 106 tools |
| Team | 106 tools |
| Business | 106 tools |
| Enterprise | All 110 tools |

Four tools need an Enterprise plan and fail with a hint saying so: the three PDF/SVG export tools (`miro_create_export_job`, `miro_get_export_job_status`, `miro_get_export_job_results`) and `miro_get_org_audit_logs`, which additionally needs the `auditlogs:read` scope. `miro_get_board_picture` works on every plan. Everything else works on any plan.

The 6 code widget tools and 5 comment tools use Miro's v2-experimental API; availability may vary by account or plan, and the endpoints may change before GA.

---

## Like This Project?

If this server saved you time, consider giving it a ⭐ on GitHub. It helps others discover the project.

---

## More MCP Servers

Check out my other MCP servers:

| Server | Description | Stars |
|--------|-------------|-------|
| [gleif-mcp-server](https://github.com/olgasafonova/gleif-mcp-server) | Access GLEIF LEI database. Look up company identities, verify legal entities. | ![GitHub stars](https://img.shields.io/github/stars/olgasafonova/gleif-mcp-server?style=flat) |
| [mediawiki-mcp-server](https://github.com/olgasafonova/mediawiki-mcp-server) | Connect AI to any MediaWiki wiki. Search, read, edit wiki content. | ![GitHub stars](https://img.shields.io/github/stars/olgasafonova/mediawiki-mcp-server?style=flat&v=2) |
| [nordic-registry-mcp-server](https://github.com/olgasafonova/nordic-registry-mcp-server) | Access Nordic business registries. Look up companies across Norway, Denmark, Finland, Sweden. | ![GitHub stars](https://img.shields.io/github/stars/olgasafonova/nordic-registry-mcp-server?style=flat) |
| [productplan-mcp-server](https://github.com/olgasafonova/productplan-mcp-server) | Talk to your ProductPlan roadmaps. Query OKRs, ideas, launches. | ![GitHub stars](https://img.shields.io/github/stars/olgasafonova/productplan-mcp-server?style=flat) |
| [tilbudstrolden-mcp](https://github.com/olgasafonova/tilbudstrolden-mcp) | Nordic grocery deal hunting. Find offers, plan meals, track spending. | ![GitHub stars](https://img.shields.io/github/stars/olgasafonova/tilbudstrolden-mcp?style=flat) |
| [mcp-servercard-go](https://github.com/olgasafonova/mcp-servercard-go) | Go library for SEP-2127 Server Cards. Pre-connect discovery for MCP servers. | ![GitHub stars](https://img.shields.io/github/stars/olgasafonova/mcp-servercard-go?style=flat) |

---

## License

MIT

---

<p align="center">
  Built for the <a href="https://miro.com">Miro</a> and <a href="https://modelcontextprotocol.io">MCP</a> communities.
  <br>
  <sub>Miro is a trademark of Miro Inc. This project is not affiliated with or endorsed by Miro.</sub>
</p>
