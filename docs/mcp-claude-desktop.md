# Connecting the Hopbu MCP to Claude Desktop

The Hopbu backend ships a built-in MCP (Model Context Protocol) server so
Claude Desktop, Claude Code, and any other MCP client can read and write
games for a single Hopbu account over HTTP.

This guide walks through connecting Claude Desktop end-to-end.

## What you'll be able to do from Claude

- "Show me every game on my shelf" (`list_my_games`)
- "What play styles can I pick?" (`list_options`)
- "Create a game called Ember, co-op + brain, PC + web, this is the pitch,
  publish it" (`save_game` with `publish: true`)
- "Update Ember's description to … and change its banner to this URL"
  (partial `save_game`)
- "Grab this screenshot from imgur and attach it"
  (`upload_image_from_url` → paste the returned URL into `save_game`)

Everything lands under one Hopbu account — the one configured server-side
via `MCP_USER_ID`. You cannot act as another user.

## Prerequisites

1. **Claude Desktop installed.** macOS or Windows works.
   [Download it here](https://claude.ai/download).
2. **A Hopbu account** you want to use as the MCP agent. If you don't
   have one, log in to the Hopbu web UI and finish onboarding first so a
   `users` row and `display_name` exist.
3. **Your Hopbu user id (UUID)**. Fastest way: open the Hopbu web UI
   logged in as that account, run this in the browser DevTools Console
   on any page:

   ```js
   fetch('/api/auth/me', { credentials: 'include' }).then(r => r.json()).then(u => console.log(u.id))
   ```

   Save the UUID string that gets printed.
4. **A long random token.** From a terminal:

   ```bash
   openssl rand -hex 32
   ```

   Save it — you'll paste it into the staging env AND into Claude
   Desktop's config.

## Step 1 — Turn the MCP endpoint on (server-side, one-time)

The MCP endpoint is **off by default**. You enable it by setting two
secrets on the environment where Hopbu runs (staging or prod), then
redeploying.

The GitHub Actions deploy workflow reads them from the GitHub
**environment** (not the repo-level secrets), so each environment can
have its own token.

### On GitHub

1. Open `github.com/Jarimnark/sugar-cane-service` → **Settings** →
   **Environments** → pick `staging` (or `production`).
2. **Environment secrets → New secret**
   - Name: `MCP_TOKEN`
   - Value: the token you generated with `openssl rand -hex 32`
3. **Environment variables → New variable**
   - Name: `MCP_USER_ID`
   - Value: the Hopbu user UUID from the Prerequisites step
4. Push any commit to `develop` (for staging) or `main` (for production),
   or hit **Re-run jobs** on the last deploy. The job appends both lines
   to `.env` on the droplet and restarts the `app` container.

Verify it took:

```bash
ssh -i ~/.ssh/id_ed25519_do deploy@<droplet-ip> \
  "docker logs sugarcane-staging-app-1 2>&1 | grep -i 'mcp endpoint'"
# should print: INFO mcp endpoint enabled path=/mcp
```

### Local dev (optional)

```bash
export MCP_TOKEN=$(openssl rand -hex 32)
export MCP_USER_ID=<your-dev-user-uuid>
make run
```

## Step 2 — Add the MCP to Claude Desktop

Claude Desktop reads MCP servers from `claude_desktop_config.json`.

### macOS

```bash
mkdir -p ~/Library/Application\ Support/Claude
open -a TextEdit ~/Library/Application\ Support/Claude/claude_desktop_config.json
```

### Windows

Open `%APPDATA%\Claude\claude_desktop_config.json` in Notepad.

### Paste this and edit the two placeholders

```json
{
  "mcpServers": {
    "hopbu-staging": {
      "type": "streamable-http",
      "url": "http://152-42-174-244.sslip.io/api/mcp",
      "headers": {
        "Authorization": "Bearer PASTE_YOUR_MCP_TOKEN_HERE"
      }
    }
  }
}
```

- Replace `http://152-42-174-244.sslip.io/api/mcp` with the host your
  Hopbu backend runs on. The path is always `/api/mcp` (Caddy strips the
  `/api/` prefix before forwarding to the Go app's `/mcp` route).
- Replace `PASTE_YOUR_MCP_TOKEN_HERE` with the exact `MCP_TOKEN` value
  you set in Step 1.
- The key `hopbu-staging` is just a local label. Use `hopbu-prod` for a
  second entry pointing at production — Claude Desktop can hold multiple
  MCP servers side by side.

### Restart Claude Desktop

Quit it completely (⌘Q on macOS / "Exit" from the tray on Windows) and
reopen. The MCP shows up in Settings → Developer → MCP Servers.

## Step 3 — Prove it works

Open a new chat in Claude Desktop and try:

> "Use the Hopbu tools to list my games."

Claude should call `list_my_games` and come back with a table of every
game owned by the configured user id.

Then try:

> "Create a Hopbu draft called Ember. Pitch: 'A tiny roguelike about
> keeping a lantern lit'. Platforms: Web game, PC game. Play styles:
> Casual, Brain. Players: single-player. Don't publish yet."

Claude will call `save_game` with `publish: false` and come back with a
new game id. Reload the Hopbu web UI → your dropdown → **My games** and
the draft should be sitting there, ready to publish.

## Tool reference

| Tool | What it does | Notes |
|---|---|---|
| `list_options` | Returns the canonical genre / platform / play style / player count lists with their UUIDs and slugs. | Call this first if the LLM needs to pick values by id instead of name. |
| `list_my_games` | Returns a compact list of every game owned by `MCP_USER_ID`. | Drafts AND published. |
| `get_my_game` | Full editor view of one game by id. | Use this before a partial `save_game` so the model sees the current state. |
| `save_game` | Create or update one game. Omit `id` to create; include `id` to update. Send `publish: true` when ready; the server enforces the publish rules (banner + ≥1 link + ≥1 genre + ≥1 platform + 1..3 play styles). | Genres, platforms, and play styles accept names, slugs, or UUIDs. |
| `upload_image_from_url` | Server downloads a public JPG/PNG/WebP (up to 2 MB) and stores it in S3/MinIO, returns the URL to paste back into `save_game`. | Refuses private/internal IPs; use a public URL. |
| `list_feedback` | Read-only. Lists what visitors sent through the site's feedback form, newest first: `id`, `kind` (`idea` / `listing`), `message`, `contact`, `page`, `from_member`, `created_at`. | Optional `kind` and `limit` (default 50, max 200). Never shows who sent it. |
| `sample_list_game_stats` | **Temporary, test only.** Lists games with `like_count`, `visit_count` and 7-day views. | Use it to choose which games to change. |
| `sample_adjust_likes` | **Temporary, test only.** `game` (id or slug), `action` (`add`/`remove`), `count`: changes `like_count` on any game (Most liked). | Creates no rows in `game_likes`. Counts never go below 0. |
| `sample_adjust_visits` | **Temporary, test only.** Same arguments plus optional `spread_hours`: changes `visit_count` (Popular) and adds or deletes `game_events` views with `viewer_key='mcp-sample'` (Trending). | How to remove them: [mcp-sample-tools.md](mcp-sample-tools.md). |

## Troubleshooting

**Claude says "I don't have a Hopbu tool."**
- Config file syntax error. Validate the JSON; `jq . claude_desktop_config.json` returns nothing on success.
- You edited the file but didn't fully quit + reopen Claude Desktop.

**Claude calls a tool and gets a 401.**
- The `MCP_TOKEN` in Claude Desktop's config doesn't match the one on
  the droplet. Regenerate on the droplet, update both places, redeploy.

**Claude gets a 404 on `/api/mcp`.**
- The server didn't log `mcp endpoint enabled` on last boot, which
  means `MCP_TOKEN` is unset in that environment's `.env`. Redo Step 1.

**Publish fails with `cannot publish; missing: [banner]` (or similar).**
- Not an MCP bug — the API's publish rules apply equally to MCP calls.
  Save as draft first (`publish: false`), use `upload_image_from_url`
  to attach a banner, then call `save_game` again with `publish: true`.

**Uploads fail with `host not allowed`.**
- `upload_image_from_url` refuses private-network addresses by design.
  Host the image somewhere publicly reachable (imgur, your own HTTPS
  bucket, etc.) or upload it through the web UI instead.

## Security notes

- The token is a static shared secret. Rotate it (regenerate, update the
  GitHub environment secret, redeploy, update Claude Desktop) if you
  ever paste it somewhere public.
- Every MCP call is owned by the server-configured `MCP_USER_ID`. The
  LLM cannot act as a different user even if it knows another user id.
- The MCP endpoint is unauthenticated when `MCP_TOKEN` is blank — it
  simply refuses to serve. Don't leave a half-configured deploy.

## Also connecting Claude Code (CLI)

The same endpoint also works from Claude Code:

```bash
claude mcp add --transport http hopbu http://152-42-174-244.sslip.io/api/mcp \
  --header "Authorization: Bearer $MCP_TOKEN"
```

Verify with `claude mcp list`.
