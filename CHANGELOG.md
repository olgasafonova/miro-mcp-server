# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- **`miro_create_mindmap_node` no longer warns that Miro ignored the side when Miro kept it.** With `direction` set, every answer ended with "requested direction 'start' but Miro reported 'none'", also when Miro had put the node on that side (found 29-12-2026 on a live board). Miro's answer to a create leaves the side out, and the server took that for "ignored". It now reads the node back, one extra request and only when you ask for a side, and warns only when the side really differs. If that read fails, the message says so and still gives the node's ID. The tool description now also says that a position on the other side wins over `direction`, and that `left` without `x` and `y` puts the node on top of the root (both seen on the same board).

## [1.27.0] - 2026-12-29

### Changed

- **A yellow, green, blue or pink sticky now gets the full color, not the light one.** If you ask for one of these four names, your new stickies look different from 1.26.0. Miro has a full and a light version of each, and the server turned the plain name into the light one: `miro_bulk_create` with `green` gave five `light_green` stickies (seen 28-12-2026). `miro_create_sticky`, `miro_bulk_create`, `miro_create_sticky_grid`, `miro_create_from_svg` and new stickies in `miro_update_from_svg` now send the name you pass, as `miro_update_sticky` already did. Ask for `light_yellow`, `light_green`, `light_blue` or `light_pink` to keep the pale look. The board prompts name plain colors, so their stickies change too. `purple` still becomes `violet` and `grey` still becomes `gray`, because Miro does not have those names.

### Fixed

- **The item type filter no longer offers a type Miro refuses.** `miro_list_items` and `miro_list_all_items` listed `connector`, but Miro answers that filter with HTTP 400 (checked live 29-12-2026). Both now point to `miro_list_connectors`, and a call with `type: connector` gets an error that names that tool instead of a bare "Bad Request". The four tools that filter on the same endpoint each listed a different set of types. `miro_list_items`, `miro_list_all_items` and `miro_get_frame_items` now list the same eleven; `app_card`, `doc_format` and `data_table_format` are new in all three. `miro_search_board` lists ten, docs included: it leaves out only `data_table_format`, because Miro returns no text for a table (checked live 29-12-2026). `preview` is in Miro's spec but also gets HTTP 400, so no tool lists it.
- **Text in a new shape is centered, as the tool says.** `miro_create_shape` promises `center` and `middle` when `text_align` and `text_align_vertical` are left out, but the server sent nothing and Miro put the text top left (seen 28-12-2026 with `miro_bulk_create`). Both tools now send the defaults. Shapes from `miro_generate_diagram` without `use_stencils`, `miro_create_from_svg` and new shapes in `miro_update_from_svg` are created the same way, so they get them too. Updates are unchanged: a field you leave out keeps what the shape has.
- **An endpoint works again after a Miro outage.** After five failures in a row the server stops calling an endpoint for 30 seconds and then lets one test request through. If that request failed, got a 4xx answer or was cancelled, the endpoint stayed blocked until the server was restarted, with "too many requests in half-open state" (found 29-12-2026). A failed test now starts a new 30-second pause, and a test request that never reports back is replaced after 30 seconds.
- **`miro_create_sticky_grid` says when Miro refuses stickies.** It answered "Created 0 stickies" as a success when Miro refused every one, and kept quiet about the ones that failed in a larger grid (found 29-12-2026). It now returns an error with Miro's reason when none could be created. When some were, the message gives both numbers and the new `failed_items` field lists the rest by their position in `contents`.
- **`miro_delete_group` with `delete_items=true` sends the parameter Miro documents.** The server sent `deleteItems`; Miro's spec says `delete_items` and keeps the items by default, so they probably stayed on the board while the tool said they were deleted (found 29-12-2026 against the spec, not tried on a live board). **The items are now really deleted.** They also leave the server's cache at once.
- **A flowchart whose arrows lead back to an earlier step no longer hangs `miro_generate_diagram`.** With a loop in it, such as `Check -->|no| Login`, the layout usually never finished: the call gave no answer and kept a processor core busy until the server was stopped (found 29-12-2026). If every step had an arrow pointing to it, the server picked a random step to start from, so the same chart either hung or came out with the steps of the loop in one row. A loop next to a separate chart did not hang, but its steps also ended up in one row. The arrow that closes the loop is now drawn without moving the step it points to. A chart that is nothing but a loop starts at the step its first arrow leaves from, and the same code always gives the same layers. Charts without a loop get the same layers as before.
- **`miro_get_item` works after `miro_get_image` or `miro_get_document` on the same item.** The three share a cache entry, and for a minute after the first call `miro_get_item` failed with an internal error, because it found an answer of another type there (found 29-12-2026). It now asks Miro again.
- **The board export tools use the names Miro documents.** The server sent `requestId` and `format`, and read `id`, `status` and `data`; Miro's spec and its own Node client use `request_id` in the address, `boardFormat`, `jobId`, `jobStatus` and `results` (found 29-12-2026). By the spec, no export could start, and a finished job never showed a link. Status is now `CREATED`, `IN_PROGRESS`, `CANCELLED` or `FINISHED`. `miro_get_export_job_results` gives each board its own `status`, with a link or with `error_message` and `error_type`. Fields that Miro does not send, such as `progress`, `board_name` and the dates, are left out instead of empty. Export needs an Enterprise plan, so this has not been tried live.
- **Shortened text no longer ends in half a letter.** Text was cut by bytes, and a letter such as `ø` takes two, so a label, search snippet, code preview or message could end in `�` (found 29-12-2026). Text is now cut by whole characters. A search in text with rare letters that take more bytes in lower case could also fail with an internal error; that is fixed too.
- **Stopping the HTTP server lets running requests finish.** The server was meant to give them 10 seconds, but the program ended as soon as the shutdown began, so they got no answer (found 29-12-2026). It now waits for them. A second Ctrl-C ends it at once.
- **The docs no longer say that you can share boards within your own email domain by default.** `CONFIG.md` and `SECURITY.md` promised it, but Miro does not tell the server which email address a token belongs to, so `miro_share_board` has always refused every invitation until `MIRO_SHARE_ALLOWED_DOMAINS` or `MIRO_SHARE_ALLOWED_EMAILS` is set (found 29-12-2026). Sharing itself is unchanged. `CONFIG.md` now lists both variables.
- **Homebrew installs the server on Linux with an ARM processor, and `brew test` passes.** The formula had only the Intel build for Linux, although every release has an ARM build too. Its test ran `--version`, a flag the server does not have, and expected exit code 1 where the server gives 2, so `brew test` failed on every system (found 29-12-2026). The test now runs `--help`.

## [1.26.0] - 2026-12-23

### Added

- **Mind map branch side.** `miro_create_mindmap_node` takes `direction`: `left` or `start` puts a direct child of the root on the left (top in a vertical map), `right` or `end` on the right (bottom). Create, get and list return the `direction` Miro reports. Miro's spec lists the field on reads only and has no update endpoint for mind map nodes, so a create whose side Miro did not apply says so in its message, and the side cannot be changed afterwards. Thanks to @jmcdn2, who built this in a fork.
- **Connector anchors: choose where each end of a connector attaches.** `miro_create_connector` and `miro_update_connector` take `start_snap_to` / `end_snap_to` (a side: auto, top, right, bottom, left) or `start_position` / `end_position` (an exact point such as `{"x": "50%", "y": "0%"}`), set per end. A side and a position on the same end are refused, as is a percentage outside 0% to 100%; a bare number such as `"50"` is read as `"50%"`. An update can move one end and leave the other alone. `miro_get_connector` and `miro_list_connectors` now return the attach points Miro reports. Thanks to @jmcdn2 and David Laing (@mrdavidlaing), who built versions of this in their forks.
- **Optional usage analytics, off by default.** With `POSTHOG_PROJECT_TOKEN` set, each tool call sends its name, timing and outcome to that PostHog project. Tool arguments, results and error text are never sent, and tests now check that. Without a token nothing is sent. The README lists every field.
- **OpenTelemetry export, off by default.** With `OTEL_EXPORTER_OTLP_ENDPOINT` set, the server sends its traces and metrics to that collector, as OTLP over HTTP. The README listed tracing and metrics as built in, but the server had no way to send them anywhere (found 23-12-2026). Tool arguments, results and error text are never sent, and tests check that. Without the variable nothing is sent. Data that is still waiting goes out when the server stops, also when the client stops it with a signal. The README lists every field.

### Changed

- **The download is about twice the size of 1.25.1.** On Apple Silicon it goes from 13.5 to 26.2 MB, also when the new features are off. OpenTelemetry export adds 9 MB, because its trace exporter brings gRPC code along even when it sends over HTTP. Usage analytics add 3 MB.
- **Tool descriptions no longer carry a `VOICE-FRIENDLY` sample reply.** 72 descriptions had a line such as `VOICE-FRIENDLY: "Created 5 items on the board"`. It was sent with every request and steered reply wording for clients that are not voice clients. Every `USE WHEN`, `NOT FOR`, `PARAMETERS` and `RETURNS` section is unchanged, and the server instructions keep their voice tips. Measured with `go run ./cmd/token-count/` on 22-12-2026: the full profile is about 20,948 tokens and `essentials` about 3,020. `CONSTITUTION.md` Article VII was amended to match.
- **`miro_tool_search` and the docs now say what the `essentials` profile does.** With `MIRO_TOOLS_PROFILE=essentials` the server registers 15 tools and only those can be called. `miro_tool_search` lists matches from all 110, but a tool outside the 15 needs the server restarted with `MIRO_TOOLS_PROFILE=full`. The README, CONFIG.md, the tool description and the server instructions used to say agents could reach the rest through the search. No behaviour changed.
- **The weekly API-tracking scripts are now Go** (`cmd/spec-diff`, `cmd/live-probe`), replacing `api-tracking/diff-spec.py` and `live-probe.py`. The spec-diff report is byte-identical to the Python one on six spec pairs, including the real baseline history and the current upstream spec. The live probe now sends its requests in parallel.

### Fixed

- **The audit log keeps its last records when the server is stopped.** Records were written to disk 100 at a time, or when the server closed normally. A client that stops its servers with a signal lost the rest: three calls followed by SIGINT left 0 records on disk (found 23-12-2026). Each record is now written at once. `MIRO_AUDIT_BUFFER_SIZE` still turns batches on.
- **CONFIG.md names the audit setting that works.** It said to set `MIRO_AUDIT_FILE`, which nothing reads, so no audit log reached the disk (found 23-12-2026). The setting is `MIRO_AUDIT_PATH`, and it takes a folder. The server now logs a warning when `MIRO_AUDIT_FILE` is set. The size limit was documented wrong too: the default is `100M`, and `10MB` was never a valid value.
- **The audit cleanup deletes only audit files.** It removed every file older than 30 days in the audit folder, also files the server had not written (found 23-12-2026). It now looks only at `audit-*.jsonl`.
- **`MIRO_LOG_LEVEL` sets the log level.** CONFIG.md listed it, but nothing read it, so only the `-verbose` flag changed what was logged (found 23-12-2026). The server now follows `debug`, `info`, `warn` and `error`. An unknown value gives `info` and a warning, and `-verbose` still means `debug`.
- **`miro_create_sticky` no longer says x=0 is the canvas left.** Miro's REST API puts `x: 0`, `y: 0` at the center point of the board, and an item's position is its own center. The `x` argument text and the `miro-workflow` skill said "canvas left" and "top-left". Checked against Miro's OpenAPI spec and developers.miro.com/docs/boards on 22-12-2026. No behaviour changed.
- **Bulk create survives an empty 403.** Miro sometimes refuses a request with a 403 that has no error details when many arrive quickly. The client now retries those, and `miro_bulk_create` repeats the whole batch up to twice, 5 seconds apart. A 403 with Miro's own error details is a real permission failure and is still reported at once.
- **`miro_search_board` finds text in card and app card descriptions.** Cards keep their body text in `data.description`, which search never read, so a word that appeared only there came back as "No items found". Search now matches the description too; a match's `content` is still the card title (or the description for an untitled card), and its `snippet` comes from the field that matched. Card titles were already searched. Thanks to David Laing (@mrdavidlaing), who fixed this in a fork.
- **Every tool now says whether it is destructive** (#151). MCP treats a tool that does not say so as destructive, and 50 tools did not (found 20-11-2026). A client that asks before destructive calls could therefore ask before creating a sticky note. The 28 tools that only add something are now marked as not destructive. The 37 that delete, overwrite or share something are marked as destructive, which includes every update tool.
- **A deleted app card no longer shows up in lists** (#149). `miro_delete_app_card` left the cached item lists in place, so the card could still be returned for up to a minute (found 14-11-2026). It now clears them, as `miro_delete_item` does.

- **A network or input error no longer files a false api-tracking issue.** The Python scripts crashed with exit 1 on an unreachable API or an unreadable file, which the workflow read as "changes found". Both commands now exit 2 for those errors; the spec-diff step fails the job, and the live-probe step reports no drift as it already did for a missing token.

## [1.25.1] - 2026-11-14

### Fixed

- **A request could be sent to the wrong Miro API version when tool calls ran at the same time** (#137). The v1 and experimental request paths overwrote the client's shared base URL for the length of their call. MCP tool calls run concurrently, so a v2 request issued during a mindmap, comment, code-widget or token-introspection call could go to `v2-experimental` or `v1`: in the reproducing test, `GET /boards/b2` went to `https://api.miro.com/v2-experimental/boards/b2`. Each request now carries its own base URL.

- **`make install` works without `GOPATH` exported and no longer leaves a binary that macOS kills at launch** (#138). The install directory now comes from `go env GOPATH` (overridable with `INSTALL_DIR`), and the old binary is removed before the new one is copied.

### Security

- **The Docker image carries current CA certificates** (#147). The eMudhra intermediate CA keys leaked on 19-10-2026, and Alpine published `ca-certificates` 20261020-r0 the next day. An image keeps the certificates it was built with, and the `latest` image from 1.25.0 predates the leak. The certificate install step now runs on every build, and the runtime base moves from `alpine:3.20`, which is past end of life, to `alpine:3.24`.

### Internal

- `tools/definitions.go` split into per-category files with an unchanged tool list (#142), duplicate helpers removed (#137, #139), and test coverage added for the OAuth login flow (#143).

## [1.25.0] - 2026-09-18

### Fixed

- **Board listing stopped at the first page and said that was all of it.** `has_more` was computed as `resp.Offset > 0 && len(data) >= limit`, but Miro echoes back the offset of the page it just served rather than the next one, so page one always carries `offset=0` and the condition was unconditionally false. Verified against the live API rather than inferred from the spec — a request for `offset=1` answers `offset=1` — and reproduced end to end on a 13-board account at `limit=5`, where page one returned `Count=5 HasMore=false Offset=""`. An agent listing boards was told those five were everything, with an empty cursor and no way to continue. Reported by a user as "cannot search multiple boards", which is what the defect looks like from outside.

  A second defect sat underneath, masked by the first: because the echoed offset names the current page, it was also handed back as the next cursor, so following it refetched the same page forever. Removing the `> 0` guard alone would have turned a silent truncation into an infinite loop. The next cursor is now derived from the offset we *requested* plus the rows received, which is correct regardless of what the API echoes. `total` was already parsed and discarded; it now decides `has_more` and is surfaced on the result.

- **`miro_search_board` read one page of the board and reported the rest as absent.** It fetched a single page, filtered client-side, and never followed the cursor — so a match past the first page came back as a confident "No items found matching X", indistinguishable from a genuinely empty board. The caller's `limit` was also forwarded as the API page size, making it govern how much of the board was *scanned* rather than how many matches returned; one board and one query gave 5 matches at `limit=10` and 13 at `limit=20`. Search now pages until the match cap fills, the board is exhausted, or a scan cap is reached, and reports `items_scanned` and `truncated` so an exhaustive absence is distinguishable from a partial one.

- **Any page size below 10 was a hard 400 on four call paths.** Miro enforces a minimum of 10 on the items, connectors and groups endpoints (`2.0703`, "minimum items page size is 10"), and `miro_search_board`, `miro_list_items`, `miro_get_frame_items` and `miro_list_groups` forwarded the caller's limit unclamped. An agent asking for the top five matches got a bare "Bad Request" with nothing naming the cause. `clampConnectorLimit` already carried this floor, so the minimum was known for one endpoint and never generalised. The members endpoint has no such floor and deliberately keeps none, with a test asserting the items floor does not leak onto it.

- **Four list results advertised `has_more` with no way to act on it.** `ListBoardMembers`, `GetItemsByTag`, `GetGroupItems` and `ListComments` each accepted a `limit` and an offset or cursor as *input* while returning no cursor at all — the input side of pagination was implemented and the output side was not. `GetGroupItems` computed `has_more` from a cursor that was in scope on that very line and then dropped it, while `ListGroups` twenty lines above returned it correctly. `ListBoardMembers` additionally carried the same wrong `has_more` expression as board listing. All four now return what the caller needs, with `total` where the API provides it.

- **`GetItemsByTag` reported a full final page as evidence of another page.** It inferred `has_more` from `len(items) >= limit`, which false-positives on every exact multiple of the page size. The tags endpoint returns `total`, so the test is now exact.

- **`miro_list_tags` could not be paged past its first page at all.** It sent a `limit` and parsed only `data` — no `total`, no `offset`, no `has_more`, and no offset input — so a board with more tags than one page silently presented as having only that page. This also corrected `loadTagContexts`, which fed board summaries from a first page it treated as the complete tag set.

- **`miro_find_board` searched only the first 20 matches, and reported a guess as a find.** The name lookup was pinned to `Limit: 20` with no paging, so an exact match beyond the first page lost to a weaker partial match on it. Separately, when nothing matched any tier the tool returned the first board of page one wrapped in `Found board '<name>'` — a board that matched nothing, described as a hit. The result now carries `match` (`exact`, `prefix`, `contains` or `none`) and the message tells the truth in each case, including naming the tier on a success so a caller that wanted an exact board can tell it got a substring match instead. Worth stating precisely: Miro's `query` filters by name substring, so the no-match path is close to unreachable today and this is a latent wrong answer rather than one firing in production.

- **Four tools advertised a maximum page size the API rejects.** `miro_list_items`, `miro_list_connectors`, `miro_get_frame_items` and `miro_list_mindmap_nodes` all documented `max 100` while every one of those endpoints answers 400 above 50 — the items endpoint's usable window is exactly `[10, 50]`. The clamps had been corrected to 50 in the previous cycle; the advertised values had not, so the schemas kept claiming something the API refuses. `collectAllItems` also requested 100 on every call and worked only because `buildListItemsPath` silently downgraded it, an invalid request made valid by accident; it now asks for a size the endpoint accepts. `MaxOrgAuditLimit` is the fifth of these and is now labelled unverified in place: `/audit/logs` answers 403 on scope before it validates the limit, so its ceiling is unreachable without an Enterprise token.

- **Connector reads work against the live API.** `miro_list_connectors` and `miro_get_connector` parsed the connected item's id from a `"item"` key the API never sends (endpoint ids came back empty), and typed the endpoint's relative anchor as numbers when the wire carries percentage strings (`"x": "100%"`) — so any connector attached to an item failed the whole call with a parse error. Both found 18-08-2026 while porting the SVG dialect to miro-cli: the unit fixtures encoded the imagined wire shape, so tests passed while every live read was broken. Fixtures now mirror a captured live response. Consequence fixed along the way: `miro_read_board_svg` and the board-summary connector enrichment swallow connector errors as best-effort, so connectors silently never appeared in either — they render now.

- **Page-size caps corrected to the API's real maximum of 50.** Connectors, frame items, and mindmap nodes all clamped requested limits to 100, but the live endpoints answer 400 to anything above 50 (`limit=51` and `limit=100` both verified 18-08-2026). Affected paths either errored outright (`miro_get_frame_items`, `miro_list_mindmap_nodes` with a large limit) or silently degraded (the frame-scoped SVG read's child listing, the connector fetches above). All clamps now cap at 50, matching the `MaxItemLimit` the plain items listing already enforced.

- **`miro_update_from_svg` accepts minimal deletion markers and deletes connectors.** A bare `<rect data-miro-id="X" data-deleted="true"/>` was skipped as degenerate geometry (an empty `<text>` marker likewise as empty content) — deletion needs identity, not geometry, so markers now bypass those checks. And a `<line>` deletion routed to the generic items endpoint, which answers 404 for connectors; it now routes to the connectors endpoint. Both found by the miro-cli port's live smoke test and fixed in both codebases.

### Changed

- **New fields on paginated responses.** `total`, `has_more` and `offset` where the endpoint supports them, `cursor` on group items, `match` on board lookup, and `items_scanned` plus `truncated` on board search. All additive; no field was renamed or removed.

- **Observable behaviour changes that are bug fixes rather than breaks.** `ListComments` reports `has_more: true` on a full page where it previously said `false`; `miro_find_board`'s message text changed in all four outcomes; and a negative offset now returns an error on `GetItemsByTag` and `ListComments` instead of being silently dropped and serving page one. A consumer parsing message strings would notice the second.

### Internal

- Offset pagination is now one implementation (`miro/pagination_offset.go`) shared by boards, members, comments and items-by-tag, rather than four copies of a rule that was wrong in two of them. The five pagination test suites share one harness, which added coverage rather than removing it: the exact-multiple boundary existed only in the tags suite and now runs against every offset endpoint.

- Every file touched in this cycle is at CodeScene Code Health 10.0, with the change-set gate reporting zero findings.


## [1.24.0] - 2026-08-18

### Added

- **`miro_list_diagrams` + `miro_get_diagram` (2)**: read native diagram items via `GET /v2/boards/{id}/diagrams`, an endpoint that answers real data on a plain personal access token but appears in neither Miro's OpenAPI spec baseline nor the docs — a live probe on 15-08-2026 is the evidence. The surface is read-only: `POST` returns 405 `methodNotSupported`, so diagram creation stays with Miro's UI and hosted tooling (the official connector's `diagram_create_mermaid`). Returns item metadata (id, title, position, size, parent frame, timestamps); the diagram's internal nodes and edges are not exposed by the API.

  Distinct from `miro_generate_diagram`, which parses Mermaid locally and draws regular shapes and connectors — those never show up as native diagram items, and both tool descriptions now say so. Tool count: 106 → 108.

- **`miro_get_org_audit_logs` (1)**: wraps Miro's organization audit log, `GET /v2/audit/logs` — who did what across the Miro workspace, including actions taken outside this server. Enterprise plan and the `auditlogs:read` scope; 403 and 404 carry a hint saying so, because on this endpoint a non-Enterprise org, a missing scope, and a genuinely absent resource are indistinguishable from the status alone. A 400 deliberately does not get the hint: that is what a malformed time window returns, and a plan hint would send the caller after the wrong problem.

  `created_after` and `created_before` are both required and validated locally, since the API has no default window and answers a missing bound with an opaque 400. The nested `context` object is flattened, so `team_id`, `team_name`, `organization_id` and `ip` sit directly on each event rather than making callers walk it. Miro retains 90 days; older events are only available via the CSV export in the admin UI, which this does not wrap. Tool count: 105 → 106.

- **`miro_who_am_i` (1)**: token introspection via `GET /v1/oauth-token` — whose token this server is running on, which team and organization it is scoped to, and which scopes it carries. The REST twin of the official connector's `user_who_am_i`, and the missing first step when debugging a 403: a token without the needed scope and a genuinely forbidden resource are indistinguishable from the status alone, so check the scopes before blaming the endpoint.

  The endpoint is the one piece of token introspection Miro never ported to v2, so the client gains a narrow v1 base-URL path (`V1BaseURL` + `requestV1`) alongside the existing v2 and v2-experimental ones. Deliberately uncached: the point of the tool is a live answer. Wire shape captured by live probe 18-08-2026 — a plain personal access token answers 200 with user, team, organization, application and scopes. Tool count: 109 → 110.

- **SVG canvas round trip: frame-scoped read, update-from-svg diff, richer create dialect.** Grounded in David Balkind's canvas-composer probe campaign (Aug 2026), which mapped the official Miro MCP's SVG surface against this server:

  - `miro_read_board_svg` gains `frame_id`: render one frame with frame-relative child coordinates (the official composer's reads are whole-board only).
  - New `miro_update_from_svg`: a diff keyed on `data-miro-id` — update in place, remove via `data-deleted`, create additively. Two failure classes: malformed XML fails the whole request; semantic errors land in a `failed` list while the rest of the batch applies. Read output is re-submittable by construction (the official composer's reads are re-escaped and are not). Tool count: 108 → 109.
  - `miro_create_from_svg` dialect extended: `data-type` sticky/frame hints, 3-point polygon → triangle, `image href`, and `line` + `data-start`/`data-end` → connector via two-pass authored-id resolution.
  - Eventual-consistency caveats added to `miro_get_board_summary` and `miro_list_items`: the REST index lags composer-created items, and interactive widgets never appear in the REST enumeration.

### Changed

- **CodeScene Code Health raised to 10.0 across the repo** (measured per file with the CodeScene CLI/MCP). 63 files refactored — structure only: test setup/assertion boilerplate extracted into local helpers, duplicated test pairs merged into table-driven tests with every case preserved as a named subtest, and five oversized files split by responsibility (`client_test.go` → utils/export/bulk/resilience, `handlers_test.go` and `mock_client_test.go` → per-area files, `oauth_test.go` → provider/store/server/flow, `audit_test.go` → memory/file/factory). No exported signature, error string, JSON tag, or API path changed. Five files stay Green at 9.38–9.68 rather than 10.0 because their remaining finding is the exported API's own string parameters (`miro/cache.go`, `tools/share_allowlist.go`, `miro/diagrams/errors.go`, `miro/diagrams/mermaid.go`, `miro/diagrams/sequence.go`) — reshaping those surfaces for a score is contortion, not health.

- **`miro_bulk_create` now issues one request instead of one per item.** It called the typed single-create endpoint N times in parallel; it now posts to Miro's native `POST /v2/boards/{board_id}/items/bulk`. `MaxBulkItems` was already 20, the endpoint's own cap, so every request this server accepts fits in a single call — 20 stickies cost 1 request rather than 20, which is the rate-limit pressure the change is for.

  The endpoint is **transactional**: if one item fails, none are created. That conflicts with this server's per-item contract, where 19 of 20 may land, so the fallback is deliberately narrow. A `400` means the batch was rejected on validation, and transactionality proves nothing was created — so it falls back to the old per-item fan-out, which cannot double-create and is the only way to report *which* item was bad. Any other failure (429, 5xx, network, timeout) leaves the outcome unknown, because the transaction may have committed with the response lost; there it does **not** fall back, and reports every item failed and retriable with a message saying the outcome is not provable. Falling back on those would be the bug that duplicates a whole batch.

  Item bodies are built by the same helpers the typed `Create*` methods use, so a bulk-created item is byte-identical to a singly-created one. That matters most for sticky notes, whose fill colours are a named enum the API rejects hex for; a hand-rolled bulk mapping is exactly where that would drift. `buildStickyCreateBody` was extracted from `CreateSticky` for this, guarded by the existing sticky tests.

- **`miro_get_audit_log`'s description now says which audit log it means.** It reads this server's local execution log, not Miro's — a distinction the name alone does not carry, and one that got easier to trip over now that both exist. Both descriptions name the other tool. The name itself is unchanged; renaming it would break existing callers for a problem that sharper wording fixes.

- **README account-compatibility table corrected.** It claimed every plan had "full access to all tools", which was already untrue for the three PDF/SVG export tools and would now also be untrue for the org audit log. It now gives 106 tools on Free/Team/Business (of 110 at release) and names the four Enterprise-only tools. `miro_get_board_picture` works on every plan and is not one of them.

### Fixed

- **A client that omits `params` on `notifications/initialized` no longer crashes the server.** MCP makes `params` optional on notifications, so this was a plain interop crash: a spec-compliant client sending `{"jsonrpc":"2.0","method":"notifications/initialized"}` took the process down with a SIGSEGV before it could answer anything else. Sending `params:{}` avoided it, which is why it went unnoticed — the Go SDK's own client always populates the field.

  The fault was in `mcp-otel-go`, fixed in v0.2.1 and picked up here. `ServerRequest[P].GetParams()` returns its typed field verbatim, so an absent `params` arrives as a non-nil interface wrapping a nil pointer; the `== nil` guard was false against it and the accessor dereferenced the nil receiver. Verified against this binary: v0.2.0 exits 2 with a SIGSEGV after answering only `initialize`, v0.2.1 exits 0 and serves `tools/list` afterwards.

- **Cache hints now cover every cacheable method, not just `tools/list`.** SEP-2549 requires `ttlMs` on cacheable results, and the SDK ships the field as an `int` with no `omitempty`, so any method nobody configured serialised `ttlMs: 0` — which the spec reads as "immediately stale". Measured on the v1.23.0 binary, `prompts/list`, `resources/list` and `resources/templates/list` all advertised `0`, so a compliant client re-fetched them every turn. All three now advertise 30 minutes, matching `tools/list`.

  `resources/read` advertises 1 minute, matching `miro.ItemCacheTTL` — the shortest cache behind its handlers. Within that window the server would serve the same bytes from its own cache anyway, so the client saves a round trip; past it the server refetches, and a longer hint would leave the client holding content the server had already replaced.

  A completeness test now fails if any method `mcp-cache-go` knows to be cacheable has no TTL configured, so a seventh cacheable result type in a future SDK cannot ship as `ttlMs: 0` unnoticed.

## [1.23.0] - 2026-08-13

### Added

- **Comment tools (5, v2-experimental)**: `miro_create_comment`, `miro_list_comments`, `miro_get_comment`, `miro_reply_comment`, `miro_resolve_comment` — comment threads on boards and items. The endpoints are live on `/v2-experimental/boards/{board_id}/comments` but absent from Miro's OpenAPI spec, so the wire shapes were captured by live probe (13-08-2026): a comment is a thread with `messages[]`, replies POST to `.../comments/{id}/messages`, resolve is `PATCH {"resolved":bool}` and works in both directions. The API ignores position coordinates on create and DELETE returns 405, so the tools expose neither. `item_id` attaches a thread to an item (`position.type` becomes `attached`). 403/404 responses carry the same experimental-availability hint as the code widget tools. Tool count: 98 → 103.

- **Canvas SVG tools (2, local transform)**: `miro_read_board_svg` renders a board's items as an SVG document computed locally from item geometry — frames as dashed outlines (drawn first, so they sit under their children), shapes and stickies as filled rects/ellipses, text as text, connectors as lines between item centers, every element tagged with `data-miro-id`/`data-miro-type`. `miro_create_from_svg` parses a constrained SVG subset (rect, circle, ellipse, text, nested `g transform="translate"`) and creates matching shapes and text items; unsupported elements are itemized as skipped with reasons, never silently dropped, and a mid-batch failure still reports every item that landed. Caps: 1 MiB source, 200 elements per call. Same local-transform philosophy as the Mermaid parser — no export job, no external service. Tool count: 103 → 105.

### Fixed

- **Shape kind now populated in full-detail item listings.** The API carries a shape's kind (`rectangle`, `circle`, ...) in `data.shape`, which the list-item parser never read, so `ItemStyleInfo.Shape` was declared but always empty. Found by the SVG round-trip test (a circle rendered as a rect); folded into `style.shape` in `detail_level=full` responses.

- **Board listings now carry owner, team and timestamps.** `miro_list_boards` and `miro_find_board` return `team_id`, `team_name`, `owner` (`id` + `name`), `created_at` and `modified_at` alongside the existing `id`, `name`, `description` and `view_link`. `GET /v2/boards` already returns all of these on every board in the page, so nothing here costs an extra request — the projection was simply dropping them. Segmenting boards by team or owner, and sorting by recency, no longer needs a `miro_get_board` per row, and `team_id` feeds straight back into the `team_id` filter.

  Absent values stay absent: a board with no owner, team or timestamps omits those keys entirely rather than emitting `null` or a zero date like `0001-01-01T00:00:00Z`.

## [1.22.0] - 2026-07-21

### Added

- **Code widget tools (6, v2-experimental)**: `miro_create_code_widget`, `miro_get_code_widget`, `miro_list_code_widgets`, `miro_update_code_widget`, `miro_move_code_widget`, `miro_delete_code_widget` — syntax-highlighted code snippets on boards, mapped 1:1 to Miro's six `/v2-experimental/boards/{board_id}/code_widgets` endpoints (detected by the api-tracking workflow on 27-04-2026). Field caps validated client-side per the spec (code ≤ 6000 chars, title ≤ 100). List responses return 80-char code previews with cursor pagination (default 50, max 100); full source via the get tool. 403/404 responses from these endpoints carry an added hint that the experimental API may be unavailable for the account or plan, since a plain 404 is ambiguous there. Delete supports `dry_run=true` and is annotated `Destructive`. Tool count: 92 → 98. Closes bead `miro-mcp-server-yl6`.

## [1.21.1] - 2026-05-09

### Changed

- **Internal code-health pass: 6 files lifted from Yellow to Green on the CodeScene scale.** No behavior change for MCP callers; same tool list, same response shapes, same error wording. Release exists so existing users on `@latest` pick up the cleaner code on their next reinstall. Files: `miro/shape.go` (8.54 → 9.38), `miro/cache.go` (8.47 → 9.38), `miro/desirepath/normalizers.go` (8.81 → 9.68), `miro/audit/memory.go` (8.72 → 9.68), `miro/boards_summary.go` (8.53 → 9.61), `miro/diagrams.go` (8.62 → 9.68), `miro/diagrams/sequence.go` (8.74 → 9.09).

### Decomposition recipes applied
- Brain `Parse` / `GenerateDiagram` / `GetBoardContent` methods (cc 35–38, 150–206 LoC) decomposed into per-phase helpers: argument normalization → input aggregation → result assembly → optional enrichment → message build. Same shape as the v1.20.1 `mermaid.go` lift.
- Five-argument `applyOptionalEnum` / `applyOptionalEnumPtr` collapsed to three by bundling `{styleKey, errorTag, allowed}` into an `enumField` value object; `shapeTextAlignField` / `shapeTextAlignVerticalField` promoted to package-level enums so call sites no longer pass primitive triplets.
- Duplicate `args → shapeCoreBody` mapping between `CreateShape` and `CreateShapeExperimental` replaced by per-args `toCoreBody()` methods plus a shared `validateShapeCreateArgs` validator.
- Brain Method `evictOldest` (cc 12, depth 4) split into `findExpiredKeys` / `findOldestAccessKeys` / `evictionTargetCount` / `removeEntries` / `rebuildAccessList`, preserving the expired-first then ~10%-of-oldest-accessed eviction order.
- Sequence-diagram `Parse` line dispatch extracted to `parseState` + `dispatchLine` + per-pattern `tryParse*` handlers, with output-side helpers (`buildParticipantNode`, `buildMessageEdge`, `messageStyleForArrow`, `applyArrowStyleForMessage`, `setSequenceDimensions`) split out of the parser.

### Documentation

- README: added `miro_get_desire_paths` to the **All 92 Tools** category listing (the tool was registered in `tools/definitions.go` but missing from the README); health-check JSON example bumped from `1.15.2` to current.

After this pass, only `miro/diagrams/layout.go` (8.18) remains in Yellow; the Sugiyama-style layered-graph layout algorithm is intrinsically high-cyclomatic and was deferred until golden-file tests can guard the output against drift.

## [1.21.0] - 2026-05-09

### Added
- **Text alignment on shapes**: `miro_create_shape` and `miro_update_shape` now accept `text_align` (left/center/right) and `text_align_vertical` (top/middle/bottom). Previously, text on shapes rendered with the API's default alignment, which was particularly visible on triangles, hexagons, and other non-rectangular shapes where the bounding-box center is not the visual centroid. The new fields are validated against the allowed enums; invalid values fail at the SDK boundary with a clear error.
- **`text_color` + alignment on `miro_bulk_create` shape items**: the bulk schema now accepts `text_color`, `text_align`, and `text_align_vertical` on shape items, closing the gap where these fields worked on single-create but were rejected by `bulk_create` validation.
- **Mindmap child node positions**: `miro_create_mindmap_node` now accepts explicit `x`/`y` for child nodes (previously root-only). Without this, multiple siblings created via the API stacked at the same default position. Supplying explicit coordinates lets agents lay out children spatially.
- **`miro_bulk_update` type-dispatch**: bulk updates now accept an optional `type` field on each item (`shape`, `sticky_note`, `text`). When set, the update routes to the type-specific endpoint (`UpdateShape` / `UpdateSticky` / `UpdateText`) and accepts type-specific fields like `text_align`, `text_color`, and sticky color names. Backward-compatible: items without `type` still go through the generic `/items/{id}` endpoint with no behavior change.

### Fixed
- **`miro_bulk_delete` and `miro_delete_item` now work transparently on mindmap node IDs**: when the generic `/items/{id}` endpoint returns 400 or 404, the client retries via the experimental `/mindmap_nodes/{id}` endpoint before giving up. Previously, mindmap nodes had to be deleted through `miro_delete_mindmap_node`; bulk delete on a mixed-type list of IDs would fail entirely on any mindmap node. The fallback is gated to 4xx so that 5xx errors don't trigger silent endpoint-swapping.
- **`miro_create_mindmap_node` description corrected**: removed the misleading "bubble" `node_view` value (the underlying API rejects it with 400). Documented that only `text` is reliably supported and noted the new explicit-positioning workflow for child nodes.
- **`miro_create_frame` color description clarified**: explicitly states that frames use a smaller palette than stickies. Sticky-only names like `light_yellow` and `light_green` now have a clear "not valid for frames" hint instead of producing a generic palette error.

## [1.20.1] - 2026-05-09

### Changed

- **Internal code-health pass: 8 files lifted from Yellow to Green/Optimal on the CodeScene scale.** No behavior change for MCP callers; same tool list, same response shapes, same error wording. Release exists so existing users on `@latest` pick up the cleaner code on their next reinstall. Files: `main.go` (8.30 → 10.0), `miro/appcards.go` (8.34 → 10.0), `miro/items.go` (8.62 → 10.0), `miro/bulk.go` (8.26 → 9.38), `miro/diagrams/mermaid.go` (7.91 → 9.38), `miro/tags.go` (8.47 → 9.38), `miro/shape.go` (8.82 → 9.38), `miro/upload.go` (8.33 → 9.09).
- **Auth-subcommand CLI error prefixes lowercased** (`Login failed:` → `login failed:`, `Logout failed:` → `logout failed:`) to satisfy Go's staticcheck ST1005 convention. CLI-only; never reaches MCP clients or LLM transcripts.

### Decomposition recipes applied
- Brain `Update*` methods (cc 19–24) → per-section body builders + shared `buildUpdatePosition` / `buildUpdateGeometry` / `updateParentPayload` helpers (preserving the empty-string-nulls-parent semantic).
- Sibling `Create*` / `Update*` methods → shared validation, shared body skeletons, type-specific result wrappers preserved at the public-API boundary.
- Inline anonymous JSON structs → named `raw*` types so parse helpers can be split out (`parseItemSummary` 81 LoC → `minimalItemSummary` + `addItemFullDetails`).
- Per-call regex compilation and per-call map literals promoted to package-level (`edgeLabelPattern`, `tagColorAliases`).

## [1.20.0] - 2026-05-03

### Security

- **Panic in any tool now surfaces as a structured error to the MCP caller.** Previously, if a tool handler panicked, the deferred recover only logged — the MCP caller received what looked like a successful empty response, with no error signal and no audit-log entry. After: the caller gets a clear error with a correlation ID; the panic value is logged server-side only and never reaches the agent. **Behavior change**: clients that observed the old "empty success on panic" should re-review their error handling.
- **API errors no longer include the raw HTTP response body.** During Miro incidents or CDN/edge errors that return HTML pages, `ParseAPIError` previously echoed up to several KB of response body verbatim into the caller-facing error string (internal hostnames, request IDs, `nginx/X.Y.Z` strings could leak into agent transcripts). Now non-JSON or malformed-JSON responses fall back to `http.StatusText(StatusCode)`. JSON errors with a usable `message` field are unchanged.
- **`board_id`, `item_id`, and `org_id` now validated at every Miro API call site.** A prompt-injected agent could previously send `board_id="valid?team_id=victim"` and Go's URL parser would silently split it into a path-pivot to a different endpoint with attacker-controlled query params. Validators now reject any ID outside `^[a-zA-Z0-9_=\-]+$` (max 100 chars) before the request is constructed. Real Miro IDs match this regex; no legitimate workflow regresses. Invalid IDs now get `board_id contains invalid characters` instead of an opaque Miro 4xx after a wasted request. Resource handlers (`miro://board/...`) also validate.

These three fixes close regressions of hard gates graduated 2026-04-25 (`rules/review-patterns.md`: HG-1 dispatcher panic recovery, HG-2 error sanitization, path-injection class). Found by an autonomous-vulnerability-research sweep across the MCP portfolio.

## [1.19.0] - 2026-04-26

### Added
- **`miro_tool_search` discovery tool**. Server-side keyword search across all tool names, titles, categories, and descriptions. Returns up to 50 matches with short description excerpts so the agent can pick a tool to call. Use when you don't know which tool to reach for, or to scope to a category before browsing. Tool count: 91 → 92.
- **`MIRO_TOOLS_PROFILE=full|essentials` env var**. Default `full` registers all 92 tools (preserves existing behavior). `essentials` registers `miro_tool_search` plus 14 high-frequency tools (boards, list/find, search, sticky/text/frame/connector creation, list/get/update/delete items); agents reach the long tail via the discovery tool. Saves ~13K tokens of preload (~84.5% reduction, measured). See [CONFIG.md](CONFIG.md) for details. Unknown values fall back to `full` with a logged warning.

### Fixed
- Translate color names to hex in write paths (#41). Some Miro APIs accept named colors (e.g. `yellow`), others require hex (`#FFEB3B`); this normalizes at the SDK boundary so agents don't need to know the difference.

## [1.18.0] - 2026-04-25

### Added
- **Companion skill**: `skills/miro-workflow/` ships alongside the MCP server. Five workflows (sprint board, retrospective, brainstorm, story map, kanban) compose the 91 atomic tools into common board layouts with documented spatial defaults and color conventions. Skill files organized as SKILL.md + workflows/ + references/ per the agentskills.io spec convention. Description includes negative triggers to disambiguate against `/diagram` and `/feature-scoping`. README updated with a Companion Skill section.

### Fixed
- **Tool descriptions corrected**: `parent_id`, `x`, `y`, and `color` jsonschema descriptions for `miro_create_sticky`, `miro_create_shape`, and `miro_bulk_create` were misleading. Coordinates are frame-**TOP-LEFT** origin with item-**CENTER** placement (previously documented as "frame center", which produced overflowing layouts). Sticky `color` now enumerates the named-only enum; shape `color` clarifies hex requirement. No behavior change at the API level; only the docs clients see.

## [1.17.0] - 2026-04-25

### Security
- **Action required for `miro_share_board` users:** the tool now enforces a server-side allowlist via `MIRO_SHARE_ALLOWED_DOMAINS` (comma-separated). When unset, the server falls back to the domain of the authenticated user's email; when neither is available, all sharing is rejected with a clear error. This prevents prompt-injected agents from exfiltrating board access by inviting attacker-controlled emails. See `SECURITY.md` and `CONFIG.md`.
- `miro_share_board` marked `Destructive: true` so MCP clients prompt before invocation. USE WHEN / DO NOT USE clauses in the tool description constrain agent triggering to direct user instructions.
- `miro_update_board_member` marked `Destructive: true` to prevent silent role escalation (viewer → editor) from prompt-injected agents processing board content.

### Changed
- Bumped `go.opentelemetry.io/otel` to v1.43.0.
- Bumped `github.com/modelcontextprotocol/go-sdk`.

### Documentation
- Documented `MIRO_SHARE_ALLOWED_DOMAINS` in `CONFIG.md` (env-var table) and `SECURITY.md` (Board Sharing Allowlist section).
- Footnoted the destructive sharing tools in the README Board Members table.
- Recorded scope decision: allowlist enforces at the MCP-handler boundary; direct library consumers of `miro.Client.ShareBoard` bypass it intentionally.
- Improved parent-relative coordinate guidance in schema tags.

### Infrastructure
- Added deslop baseline for cloud-routine code-health regression detection.
- Added `CODEOWNERS` to protect workflow files from spam PRs.
- Added `bd` merge driver for `.beads/issues.jsonl` to prevent JSONL conflicts on concurrent PRs.

## [1.16.2] - 2026-04-05

### Changed
- Tool description quality audit: added RETURNS to 55 tools, USE WHEN to 30 tools, FAILS WHEN to 10 tools
- Rewrote `miro_generate_diagram` and `miro_get_export_job_status` descriptions with full USE WHEN / RETURNS / FAILS WHEN / PARAMETERS sections

## [1.16.1] - 2026-04-04

### Fixed
- Server now starts in inspection mode when `MIRO_ACCESS_TOKEN` is not set, allowing MCP registries (Glama, Smithery) to enumerate tool definitions. Tool calls return a clear configuration error instead of crashing at startup.

## [1.16.0] - 2026-03-23

### Added
- **New Tools (3)**: 91 tools total (up from 88)
  - `miro_update_doc` - Update doc format item content (full replacement or find-and-replace)
  - `miro_list_tables` - List tables (data_table_format) on a board
  - `miro_get_table` - Get table metadata by ID

### Notes
- Doc update uses delete+recreate internally (Miro REST API does not support PATCH on doc_format). Item ID changes after update; position is preserved.
- Table tools return metadata only (ID, position, size, timestamps). The Miro REST API does not expose table column definitions or row data; full table content requires the Miro UI or Miro's hosted MCP server.

## [1.15.2] - 2026-03-03

### Fixed
- Suppress pre-initialize `notifications/tools/list_changed` from go-sdk, preventing intermittent connection failures when many MCP servers start simultaneously

## [1.14.1] - 2026-02-16

### Fixed
- Release workflow: eliminated race condition where 5 parallel `softprops/action-gh-release` calls collided during release finalization
- Release workflow: separated build matrix (upload-artifact) from release upload (single `gh release upload` job)
- Release workflow: added `fail-fast: false` so one build failure doesn't cancel all platforms
- MCP Registry: republished with correct SHA256 hashes (v1.14.0 hashes were stale from failed builds)

## [1.14.0] - 2026-02-16

### Added
- **New Tools (6)**: 86 tools total (up from 80)
  - `miro_create_doc` - Create Markdown documents on boards (Doc Format API)
  - `miro_get_doc` - Get doc format item content
  - `miro_delete_doc` - Delete doc format items (with dry_run support)
  - `miro_get_items_by_tag` - Get all items with a specific tag
  - `miro_upload_image` - Upload local image files via multipart form
  - `miro_create_flowchart_shape` - Create flowchart shapes (experimental API)
- **API Tracking**: Weekly GitHub Action to diff Miro's OpenAPI spec and open issues on changes
  - `api-tracking/diff-spec.py` - Python script to diff two OpenAPI specs
  - `api-tracking/spec-baseline.json` - Pinned baseline spec
  - `.github/workflows/api-tracking.yml` - Runs every Monday 09:00 UTC
- **Tool Descriptions**: Added RELATED cross-references between tools for better LLM tool selection
- **Multipart Upload**: New `requestMultipart` client method for file-based endpoints

### Changed
- Updated official Miro MCP comparison table with February 2026 data (15 tools, DSL diagrams, AI context)

## [1.11.1] - 2026-01-05

### Added
- **MCP Registry**: Server now listed on official MCP Registry
- `server.json` metadata for registry integration
- GitHub Actions workflow for automatic registry publishing on release
- MCP label in Docker image for OCI validation
- Support for both Docker/OCI and MCPB binary distribution

### Fixed
- Release workflow homebrew job syntax error

## [1.11.0] - 2026-01-05

### Added
- **New Tool**: `miro_get_board_content` - Get comprehensive board data for AI analysis (77 tools total)
  - Returns structured content with frames, items, connectors, and tags
  - Designed for AI agents to analyze and document boards
- **Diagrams**: `output_mode` parameter to return created items for compound diagrams
- **Diagrams**: `use_stencils` parameter for professional flowchart shapes
  - Uses Miro's flowchart stencil shapes (`flow_chart_terminator`, `flow_chart_decision`, `flow_chart_process`, etc.)
  - Professional color coding with matching border colors
- **Responses**: `detail_level` parameter for rich response mode across tools
- **Responses**: Deep links added to all create operation responses
- **Developer**: Inline examples in tool descriptions for better LLM understanding
- **Developer**: CLAUDE.md for Claude Code guidance

### Fixed
- Lint warning for bool comparisons in GetBoardContent (staticcheck S1002)

### Changed
- Updated comparison with official Miro MCP server (now has ~5 tools with AI-based diagram generation)

## [1.8.0] - 2025-12-23

### Added
- **Reliability**: Transient error retry (502, 503, 504) with exponential backoff
- **Security**: ReDoS protection for Mermaid diagram parser
- **Validation**: `Config.Validate()` method with token/timeout/team ID validation
- **Bulk Operations**: Enhanced error recovery with categorized errors and retriable IDs
- **Health Check**: Enhanced `/health` endpoint with component status and `/health?deep=true` for API connectivity test
- **Observability**: Prometheus metrics endpoint (`/metrics`) with request counts, latencies, error rates
- **DevOps**: Dockerfile with multi-stage build (final image ~15MB)
- **DevOps**: docker-compose.yml with health checks and resource limits template
- **DevOps**: Makefile with 20+ targets (build, test, lint, docker, etc.)

### Changed
- **Dependencies**: Updated MCP SDK v1.1.0 → v1.2.0
- **Dependencies**: Updated jsonschema-go v0.3.0 → v0.4.2
- **Dependencies**: Updated golang.org/x/oauth2 v0.30.0 → v0.34.0
- **Dependencies**: Updated golang-jwt/jwt v5.2.1 → v5.3.0
- **Dependencies**: Updated Go version 1.23.0 → 1.24.0
- **Internal**: Consolidated duplicate caching mechanism (sync.Map → unified *Cache)

### Removed
- **Dead webhook code**: Removed webhook endpoints from HTTP mode (Miro sunset Dec 5, 2025)

## [1.7.0] - 2025-12-22

### Added
- **Distribution**: Homebrew tap (`brew install olgasafonova/tap/miro-mcp-server`)
- **Distribution**: Docker image (`ghcr.io/olgasafonova/miro-mcp-server`)
- **Distribution**: Linux ARM64 binary
- **Distribution**: Install script for macOS/Linux
- **66 tools total**: Complete feature set

### Changed
- Improved installation documentation
- Enhanced platform compatibility

## [1.6.0] - 2025-12-22

### Added
- **Mindmaps**: `miro_get_mindmap_node` - Get node details
- **Mindmaps**: `miro_list_mindmap_nodes` - List all mindmap nodes on board
- **Mindmaps**: `miro_delete_mindmap_node` - Delete a mindmap node
- **Frames**: `miro_get_frame` - Get frame details
- **Frames**: `miro_update_frame` - Update frame title/color/size
- **Frames**: `miro_delete_frame` - Delete a frame
- **Frames**: `miro_get_frame_items` - List items inside a frame

### Changed
- Enhanced mindmap API support with v2-experimental endpoints
- Improved frame management capabilities

## [1.5.0] - 2025-12-21

### Added
- **App Cards**: `miro_create_app_card` - Create app cards with custom fields
- **App Cards**: `miro_get_app_card` - Get app card details
- **App Cards**: `miro_update_app_card` - Update app card fields/status
- **App Cards**: `miro_delete_app_card` - Delete an app card
- **Tags**: `miro_update_tag` - Update tag name/color
- **Tags**: `miro_delete_tag` - Delete a tag
- **Connectors**: `miro_list_connectors` - List all connectors on board
- **Connectors**: `miro_get_connector` - Get connector details
- **Connectors**: `miro_update_connector` - Update connector style/caption
- **Connectors**: `miro_delete_connector` - Delete a connector
- **Groups**: `miro_list_groups` - List all groups on board
- **Groups**: `miro_get_group` - Get group details
- **Groups**: `miro_get_group_items` - List items in a group
- **Groups**: `miro_delete_group` - Delete a group
- **Members**: `miro_get_board_member` - Get member details
- **Members**: `miro_update_board_member` - Update member role
- **Members**: `miro_remove_board_member` - Remove member from board

### Changed
- Expanded from 50 to 66 tools
- Enhanced CRUD coverage across all domains

## [1.4.2] - 2025-12-21

### Fixed
- **CRITICAL: Sequence diagram layout**: Fixed major bug where flowchart layout algorithm was being applied to sequence diagrams, destroying participant positions and causing chaotic rendering
- Sequence diagrams now correctly preserve parser-set positions (participants horizontal, messages vertical)
- Added support for `startX`/`startY` offset in sequence diagrams

## [1.4.1] - 2025-12-21

### Fixed
- **Sequence diagram visibility**: Lifelines now visible at 10px width (was 4px)
- **Anchor appearance**: Anchors now match lifeline color (#90CAF9) instead of white
- **Miro API compliance**: Anchor size increased to 8px (Miro minimum requirement)

## [1.4.0] - 2025-12-21

### Added
- **Sequence diagram rendering**: Full Miro output for sequence diagrams
  - Participant headers (rectangle or circle for actors)
  - Vertical lifelines below each participant
  - Horizontal message arrows with labels
  - Support for sync (`->>`) and async (`-->>`) messages
  - Proper Y positioning for message ordering
- **New sequence converter tests**: 10 comprehensive tests for sequence diagram rendering

### Changed
- `ConvertToMiro` now auto-detects diagram type and uses appropriate converter
- Edge struct extended with Y position for sequence message placement
- Improved diagrams package coverage: 71.2% → 73.4%

### Technical
- Sequence messages rendered via anchor shapes + connectors
- Lifelines as thin vertical rectangle shapes
- Maintains flowchart compatibility (no breaking changes)

## [1.3.0] - 2025-12-21

### Added
- **Verbose logging**: Added `--verbose` flag for debug logging
- **Diagram benchmarks**: Comprehensive performance benchmarks for Mermaid parsing and layout algorithms
- **Improved error messages**: Diagram parsing errors now include helpful suggestions and hints
- **New diagram error types**: Structured DiagramError with error codes, line numbers, and actionable suggestions

### Changed
- Updated to 50 tools total
- Enhanced diagram validation with early input checking
- Improved test coverage across packages:
  - miro/: 71.9%
  - miro/audit: 78.2%
  - miro/diagrams: 71.2%
  - miro/oauth: 46.6% (up from 31.3%)
  - miro/webhooks: 53.2% (up from 40.8%)

### Fixed
- Various test compilation errors in client_test.go

## [1.2.0] - 2025-12-XX

### Added
- Mermaid diagram generation with `miro_generate_diagram` tool
- Flowchart and sequence diagram parsing
- Sugiyama-style auto-layout algorithm
- Support for multiple node shapes (rectangle, rounded, diamond, circle, hexagon)

## [1.1.0] - 2025-12-XX

### Added
- OAuth 2.1 with PKCE flow
- Token auto-refresh
- Audit logging (file and memory backends)
- Webhook support with SSE streaming
- Export tools for Enterprise plans

## [1.0.0] - 2025-12-XX

### Added
- Initial release with 48 core tools
- Board management (list, create, copy, delete)
- Item creation (sticky notes, shapes, text, connectors, frames, cards, images)
- Bulk operations
- Tag management
- Rate limiting and caching
- Dual transport (stdio and HTTP)
