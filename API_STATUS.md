# API Status

> **Rule:** Update this file in the same session as any implementation change. Never leave status out of sync with the code.

Status values: `todo` · `inprogress` · `done` · `fix`

## Conventions

- **Errors:** every error body is `{"error": "<English message>", "code": "<snake_code>", "fields": ["json_name", ...]}`. `fields` appears on `invalid_field` (validation) and `publish_incomplete` (missing publish fields: banner, play_style, link, genre, platform). Default codes by status: bad_request, unauthorized, forbidden, not_found, conflict, too_large, rate_limited, internal.
- **Rate limits:** all writes 60/min (burst 20) per session or IP; `POST …/comments` 6/min (burst 3); `POST /feedback` 6/min (burst 3, its own bucket). Over the limit → 429 `rate_limited` with `Retry-After`.
- **Optional session:** public game, auth, comment and feedback routes read the session cookie when present.

---

## Auth

| Method | Path | Status | Notes |
|--------|------|--------|-------|
| GET | /auth/providers | done | Public. `{"providers": [...]}`: the providers with both credentials set, in order google, facebook, discord. The web shows only these login buttons |
| GET | /auth/:provider/start | done | Providers: google, facebook, discord. OAuth redirect; state cookie (MaxAge 300). `?next=/path` (same-site only) is where the browser lands after login. `?link=1` from a logged-in user connects the provider to that account (Settings → Connect) |
| GET | /auth/:provider/callback | done | Validates state, sets session cookie, redirects to FrontendURL + next; new accounts go to `/first-time?next=…`; link flow goes to `/settings?connected=<provider>`. Errors redirect to `/login?error=<code>` (or `/settings?error=`): `invalid_state`, `oauth_cancelled`, `oauth_failed`, `email_required`, `provider_in_use` |
| GET | /auth/me | done | Returns current user profile |
| POST | /auth/logout | done | Clears session cookie |

---

## Setting

| Method | Path | Status | Notes |
|--------|------|--------|-------|
| POST | /me/profile | done | Delegates to UpdateMe (idempotent upsert) |
| PATCH | /me | done | Updates display name / bio |
| GET | /me/connections | done | Lists link state for google, facebook, discord |
| POST | /me/connection/:provider | done | Stub — returns BadRequest (use /auth/:provider/start) |
| DELETE | /me/connection/:provider | done | Unlinks OAuth provider; 409 `last_provider` if it is the only one |
| GET | /me/sessions | done | Count + list of active sessions; marks the current one |
| DELETE | /me/sessions | done | Revokes all sessions except the one making the request |
| DELETE | /me | done | Removes personal data (PDPA / Facebook data deletion), in one tx: all sessions purged, every published game set back to draft, all oauth_accounts rows deleted, feedback.user_id cleared, and the users row anonymised (email → `deleted+<id>@invalid`, display_name → `บัญชีที่ลบแล้ว`, bio/photo_url/password_hash NULL, email_verified false, deleted_at set). Games and comments stay (comments show the anonymised name). Signing in again with the same provider creates a new account. After the commit, an avatar uploaded to our bucket (`avatars/…`) is deleted from storage; external photos (Google/Facebook/Discord) are ignored; a storage failure is logged and does not fail the request. Clears the session cookie |
| POST | /me/avatar | done | Multipart `file` (jpeg/png/webp, max 5 MB) → sets `photo_url`; returns the user |

---

## Game (public)

| Method | Path | Status | Notes |
|--------|------|--------|-------|
| GET | /home | done | `trending` (11: views in the last 7 days from `game_events`, all-time visit_count as tie-break; web shows #1 as hero), `most_liked` (10 by like_count), `new` (10 by created_at, no time window). With a session, each game also has `liked` and `saved` |
| GET | /master-option | done | Genres + Platforms dropdown options |
| GET | /category-detail | done | Browse filter options with published-game counts: `genres`, `platforms`, `play_styles`, `players` |
| POST | /game/list | done | Browse. Body `{genres[], platforms[], play_styles[], players[], tag, q, sort, page, limit}`; filters take slugs, OR within a filter, AND across filters; `tag` exact (case-insensitive); `q` is split on spaces, every word must appear in the name, developer, pitch or a tag (substring, case-insensitive, max 5 words); games whose name has every word come first, then `sort` ∈ {popular (visit_count, default), most_liked, newest}; limit ≤ 100 (default 20). Returns `{total, items}`; items carry `liked`/`saved` for logged-in viewers |
| GET | /game/suggest | done | Same word matching as `/game/list` `q`; name matches first, then likes; [] when q is blank; top 5 as `{id, slug, name, dev, banner, genre}` |
| GET | /game/:id | done | Game detail by id **or slug**; published only (404 otherwise). Adds genres, platforms, play_styles, `players_label`, `updated_at`, `owner {id, display_name, photo_url}`, and `liked`/`saved` for logged-in viewers. Does **not** count a view; the web calls `/game/:id/event?type=view` once per page load |
| GET | /game/:id/related | done | Up to 5 published games sharing a tag or genre: most shared tags first, then shared genres, then likes; never padded with unrelated games; `liked`/`saved` for viewers |
| GET | /user/:id | done | Developer profile (public): `{id, display_name, bio, photo_url, games[]}`, published games most liked first, with `liked`/`saved` for a signed-in viewer. Deleted or unknown → 404 |
| POST | /game/:id/event | done | `?type=view` (default) or `play`. Logs into `game_events`; repeats by the same viewer within 30 min are ignored. A new view also increments visit_count. 400 `invalid_event` for other types |

---

## My List

| Method | Path | Status | Notes |
|--------|------|--------|-------|
| PUT | /game/:id/like | done | Atomic in a tx; idempotent: like_count only moves when a like row is added |
| DELETE | /game/:id/like | done | Atomic in a tx; idempotent: like_count only moves when a like row is removed |
| GET | /me/list | done | My list: `?page`, `?limit` (default 20, max 100). Returns `{total, items}`, newest save first; unpublished games are left out; every item has `saved: true` and its `liked` |
| PUT | /me/list/:id | done | Add to saved_games (ON CONFLICT DO NOTHING) |
| DELETE | /me/list/:id | done | Remove from saved_games |

---

## Dev

| Method | Path | Status | Notes |
|--------|------|--------|-------|
| GET | /me/game | done | All the owner's games, newest edit first, with `genres`, `visit_count`, `like_count` and `updated_at` |
| POST | /me/game | done | id="" → create; id=UUID → update; ?publish=true publishes. A draft needs only `name` (2–100). Publish also needs pitch, banner, a link, genre, platform, play style; missing → 400 `publish_incomplete` with `fields` (`pitch`, `banner`, `link`, `genre`, `platform`, `play_style`). Slug is made by the server (Latin letters of the name, else `game-xxxxxx`). Each of `genre_ids`/`platform_ids`/`play_style_ids` replaces what is saved (empty clears). Max 8 screenshots, 3 video links. `description` is cleaned on save (internal/richtext, bluemonday allow-list h2/h3/p/br/strong/b/em/i/u/ul/ol/li, no attributes); plain text becomes `<p>` paragraphs; over 5000 visible characters → 400 `too_long` with `fields:["description"]`. MCP `save_game` uses the same path |
| POST | /me/game/screenshot | done | Max 5 MB. Multipart `file`, `?kind=banner\|screenshot`; jpeg/png/webp; returns `{url}` to put in `banner` / `screenshots[]` |
| GET | /me/game/:id | done | Owner-only view; 403 if not owner |
| DELETE | /me/game/:id | done | Owner-enforced in SQL; 404 when nothing was deleted |
| POST | /me/game/:id/publish | done | Publishes the saved draft as it is; same checks as the form (400 `publish_incomplete` with `fields`) |
| POST | /me/game/:id/unpublish | done | Back to draft (FR-DEV-09); likes, comments and saves stay; 404 if not the owner's |

---

## Comments

| Method | Path | Status | Notes |
|--------|------|--------|-------|
| GET | /game/:id/comments | done | Public (OptionalAuth so `liked`/`is_own` are personalized when cookie present); `sort=newest\|top`, `page`, `limit` (default 20, max 100); envelope `{count, items}` |
| POST | /game/:id/comments | done | Members and guests (guests are always anonymous, D32; rate-limited 6/min); body `{content, anonymous}`; content 1–500 chars; 201 + `CommentResponse`; 404 if game missing |
| DELETE | /comment/:id | done | Authed, author-only (403 if not author); 204 |
| PUT | /comment/:id/like | done | Authed; atomic INSERT comment_like + like_count++ in tx; 204 |
| DELETE | /comment/:id/like | done | Authed; atomic DELETE comment_like + GREATEST(like_count-1,0) in tx; 204 |

---

## Feedback

| Method | Path | Status | Notes |
|--------|------|--------|-------|
| POST | /feedback | done | Members and guests (OptionalAuth; the sender is the session user, never a body field). Body `{kind, message, contact?, page?}`. `kind` ∈ {`idea`, `listing`} else 400 `invalid_field` `fields:["kind"]`. `message` trimmed, 1–1000 characters (runes): empty → `required`, longer → `too_long`, `fields:["message"]`. `contact` trimmed, ≤200 → else `too_long` `fields:["contact"]`; required for `listing` (`required`, `fields:["contact"]`). `page` trimmed, kept only if it starts with `/` and is ≤300 characters, else stored as `''` (never an error). One error at a time, checked in that order. Rate-limited 6/min (burst 3). 201 `{id}` |

---

## MCP tools (`/api/mcp`, bearer `MCP_TOKEN`)

| Tool | Status | Notes |
|------|--------|-------|
| list_options, list_my_games, get_my_game, save_game, upload_image_from_url | done | Games of the `MCP_USER_ID` account; see docs/mcp-claude-desktop.md |
| list_feedback | done | Read-only. Args `kind?` (`idea`\|`listing`), `limit?` (default 50, max 200). Newest first: `id, kind, message, contact, page, from_member, created_at`; `from_member` says a logged-in user sent it, never who (no user id or email) |
| sample_* | done | Temporary, test only; see docs/mcp-sample-tools.md |
