# Clyr live chat AI + knowledge base

Native **AI Assistants** answer on every **live chat** inbox when a customer starts a conversation. Knowledge comes from the Help Center synced from [clyr-knowledge](https://github.com/CartysIO/clyr-knowledge).

## Admin (staging, then production)

1. **AI → Providers:** completion via **xAI (Grok)** (`https://api.x.ai/v1`); embedding via **OpenAI** `text-embedding-3-small` (1536). Test both.
2. **AI → Assistants:** enable assistant, **Include article references**, instructions/guardrails, **fallback team** for handoff, max turns ~3–5.
3. **Doppler:** `LIBREDESK_AI__CLYR_KNOWLEDGE_PUBLIC_URL=https://knowledge.clyr.io` so AI citation links use Starlight paths (`/{collection}/{article-slug}/`). The live site stays on the **clyr-knowledge** Railway service; leave Help Center **custom domain** empty and do not pass `--kb-custom-domain` on sync.
4. **Live chat** widget: `userJWT` for signed-in Clyr users.

## Config (Doppler / `config.toml`)

```toml
[ai]
# Prefer the assistant users.id in production (Doppler LIBREDESK_AI__LIVECHAT_ASSISTANT_USER_ID).
# 0 only works when exactly one enabled ai_assistant exists.
livechat_assistant_user_id = 0
# Citation links for help center slug "clyr" → https://knowledge.clyr.io/{collection}/{article-slug}/
clyr_knowledge_public_url = "https://knowledge.clyr.io"
```

Ensure no **new conversation** automation on live chat assigns a human before the auto-assign hook runs (automation runs first).

## Sync KB → Help Center

From a machine with DB access and a clone of `clyr-knowledge`:

```bash
git clone https://github.com/CartysIO/clyr-knowledge.git /tmp/clyr-knowledge
libredesk --kb-sync --kb-source=/tmp/clyr-knowledge
libredesk --kb-sync --kb-source=/tmp/clyr-knowledge --dry-run  # plan only
```

Flags: `--kb-help-center-slug` (default `clyr`), `--kb-locale` (`en`), `--kb-public-url` (link rewriting in bodies only), `--kb-author-id` (default first `@clyr.io` agent). Do not set `--kb-custom-domain` unless Libredesk serves a separate public hostname.

## CI (clyr-knowledge)

On merge to `main`, run `libredesk --kb-sync` against staging, smoke the live chat inbox, then production. Use `workflow_dispatch` on production. Example job steps:

1. Checkout `clyr-knowledge` and build/pull Libredesk image with this fork.
2. Run `--kb-sync` with `LIBREDESK_DB__*` secrets.
3. Notify if sync fails.

## Smoke checklist

- New live chat message gets an AI reply on the first turn.
- Answer cites `https://knowledge.clyr.io/{collection}/{article-slug}/` when content exists (after `kb-sync` + `clyr_knowledge_public_url`).
- Unknown question → handoff note + fallback team.