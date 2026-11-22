# Lamplighter

Lamplighter is built on ARTEX (github.com/BaaRai/ARTEX), modified from 2026-11-22. AGPL-3.0.

This file lists every change Lamplighter makes to ARTEX's files. After `git merge upstream/main`,
go through the table of hooks: each row says what to search for and why it is there. The plan
behind these changes is [LAMPLIGHTER-PLAN.md](LAMPLIGHTER-PLAN.md).

## Names

What a person reads says Lamplighter. These internal names stay ARTEX's, because nobody sees them
and renaming them would conflict on every merge:

- the Go module path `github.com/Autumn-27/artex` and the `cmd/artex` binary;
- `ARTEX_*` settings, the `artex` container and image, the `artex` database and user;
- the account's login subject `ARTEX` (`server/auth.go` signs tokens with it and refuses any
  other username at sign-in);
- HTTP headers (`X-ARTEX-HAR-*`, `X-Artex-Hook`) and the `X-Keenable-Title: ARTEX` header sent to
  Keenable;
- browser storage keys (`artex.locale`, `artex-update-dismissed` and others);
- text written for models rather than people, such as agent prompts.

## Hooks into ARTEX's files

| # | File | Change | Reason |
| --- | --- | --- | --- |
| 1 | `web/src/config/app-config.ts` | `name`, `copyright` and `meta.title` say Lamplighter | Name in the sidebar and the browser tab |
| 2 | `web/public/logo.svg`, `web/public/logo.png`, `web/src/app/icon.png`, `web/src/app/favicon.ico` | Replaced with a lantern | The old files carried the ARTEX wordmark |
| 2 | `web/src/app/(main)/_components/sidebar/app-sidebar.tsx`, `web/src/app/(auth)/setup/page.tsx`, `web/src/app/(auth)/login/page.tsx` | `alt="Lamplighter"` on the logo `<img>` | Logo's text alternative |
| 3 | `web/src/app/(auth)/login/page.tsx` | "continue using Lamplighter"; the read-only username field shows `Lamplighter` | Sign-in wording. `api.login("ARTEX", …)` is unchanged: the server requires that username |
| 3 | `web/src/app/(auth)/setup/page.tsx` | "First time using Lamplighter?" | Setup wording |
| 3 | `web/src/app/(main)/_components/sidebar/change-password-dialog.tsx` | `<b>Lamplighter</b>` as the fixed username | Shown username |
| 3 | `web/src/lib/auth.ts` | `getCurrentUser()` shows the subject `ARTEX` as `Lamplighter` | Account name in the sidebar |
| 3 | `web/src/hooks/use-current-user.ts` | `FALLBACK.name` is `Lamplighter` | Account name before the token is read |
| 4 | `web/src/app/(auth)/login/page.tsx` | Terms title, version line, preamble, Article 1 and Article 4 | Lamplighter's terms, crediting ARTEX and its authors |
| 5 | `README.md` | A Lamplighter block above ARTEX's text | Credit and modification date (AGPL-3.0 section 5(a)) |
| 6 | `web/src/app/(main)/system/notify/page.tsx` | Imports `@/lamplighter/notify-kinds`; the channel-type picker lists `shownNotifyKinds(meta.kinds)`; a new channel starts as the first shown kind, else `webhook` | Hides DingTalk, Feishu and WeCom. `_components/channel-fields.ts` and the server's registry are left alone: 12 Go test files use those kinds (the plan said four; counted again 2026-11-22), and an existing channel of a hidden kind keeps its label |
| 6 | `web/src/app/(main)/system/notify/page.tsx` | The page's description names webhook, Telegram and email instead of DingTalk, Feishu and WeCom | It described the hidden channels |
| 7 | `web/src/i18n/index.ts` | `LOCALES` lists English only; the Turkish and Chinese entries are commented out | English only. `detectLocale()` is unchanged: with only English listed it always returns `"en"`. `locales/tr.json` and `locales/zh-CN.json` stay |
| 7 | `web/scripts/i18n.test.mjs` | Three tests of Turkish and Chinese selection skip with a reason; one test appended: every saved preference and browser language gives English | Keeps `npm run test:i18n`, which CI runs, passing |
| 8 | `web/src/app/(main)/system/llm/page.tsx` | The create form starts as `openai`: the `format` state's initial value and the reset when the sheet opens; the format comment says so | Local servers (LM Studio, Ollama, vLLM) speak the OpenAI format. A stored profile with no format still opens as Anthropic |
| 9 | `web/src/app/(main)/_components/main-content.tsx` | The update banner reads "Upstream ARTEX {version} is available." | The check (opt-in, `ARTEX_UPDATE_CHECK`) still reads BaaRai/ARTEX's releases; the banner says whose release it is |
| 10 | `extension/manifest.json`, `extension/popup.html`, `extension/background.js` | Name, title, description, popup heading, field labels, help text and the missing-settings error say Lamplighter | Browser extension's visible text. The `artex_token` storage key it names is unchanged |
| — | `web/src/app/(main)/system/settings/noise-profile-card.tsx` | The card's description says Lamplighter where it named the program | Visible text not in the plan's table |
| — | `server/notify_api.go` | The channel test message says "a Lamplighter notification channel" | A person reads it on the receiving device |
| — | `cmd/artex/main.go` | Startup line "Lamplighter (ARTEX {version}) backend listening on …" | Shown in the container log and System → Logs; the version is ARTEX's build version |

Strings Lamplighter changes are plain text, not `t()` calls. The page is English only (patch 7), and
`npm run test:i18n` requires every `t()` key to exist in `tr.json` and `zh-CN.json`, which stay as
ARTEX ships them.

## Lamplighter's own files

Upstream never edits these, so they never conflict.

| File | What it is |
| --- | --- |
| `docs/LAMPLIGHTER.md` | This file |
| `docs/LAMPLIGHTER-PLAN.md` | The fork plan, approved 2026-11-22 |
| `web/src/lamplighter/notify-kinds.ts` | The notifier kinds the page hides (patch 6) |
| `Dockerfile.lamplighter` | Patch 11: ARTEX's image plus naabu 2.7.0, tlsx 1.4.0, gau 2.2.4, Opengrep 1.33.1, testssl.sh 3.2.5, Impacket 0.13.1 and NetExec 1.5.1, each pinned by SHA-256 or commit |
| `docker-compose.lamplighter.yml` | Patch 11: builds ARTEX's image (service `artex-image`, scale 0) and runs `lamplighter:local` as the `artex` service |

## Settings outside the files

| Where | Setting | Since |
| --- | --- | --- |
| GitHub, `AES256Afro/Lamplighter` | Workflow `bot` disabled: it needs `DEEPSEEK_API_KEY` and answers as BaaRai's project | 2026-11-22 |
| GitHub, `AES256Afro/Lamplighter` | Workflow `release` disabled: a `v*` tag would start it, and its last step needs a publicly pullable image | 2026-11-22 |
| GitHub, `AES256Afro/norma-mirror` | Private mirror of `github.com/BaaRai/Norma` (branches and tags; Norma has no workflows). `go.mod` still uses `replace github.com/Autumn-27/norma => github.com/BaaRai/Norma v0.4.11`; switch to the mirror only if BaaRai/Norma disappears | 2026-11-22 |
| GitHub, `AES256Afro/Lamplighter` | About text: "Lamplighter: self-hosted multi-agent penetration testing. Built on ARTEX (github.com/BaaRai/ARTEX), AGPL-3.0." | 2026-11-22 |
| Git remote `upstream` | `github.com/BaaRai/ARTEX`, pushes disabled. ARTEX's tags are never pushed to `origin` | 2026-11-22 |

## Running it

```
docker compose -f docker-compose.yml -f docker-compose.lamplighter.yml up -d --build
```

`lamplighter:local` is 8.97 GB on this computer (arm64), against 7.98 GB for ARTEX's image,
measured 2026-11-22. NetExec is built in its own stage with a Rust toolchain, because
aardwolf, which it needs, publishes no arm64 wheel; only `/opt/netexec` reaches the final image.

A model on LM Studio or Ollama needs no API key. ARTEX's `openai` format refuses a profile without
a key (`agent/provider.go`, `NeedsAPIKey`); its `ollama` format is the keyless one, speaks the
OpenAI protocol and appends `/v1` to the base URL, so it also fits LM Studio, vLLM and llama.cpp.

Two System Settings are off by default and must be on for a finding to carry captured traffic:
**traffic capture** (`traffic_capture`; without it agents get no recording proxy and nothing is
recorded) and **agent traffic binding** (`agent_traffic_binding`; without it the
`bind_finding_traffic` tool refuses).

LM Studio loads a model on first use with its default context length. Load it with a larger
window and give the profile the same size, so ARTEX compacts before the model overflows, for
example `lms load <model> -c 65536` and `context_window_k` 64.

`scripts/backup.sh --with-data` dumps the database and archives `data/`, but not `keys/`, whose
`secret.key` decrypts the API keys stored in profiles. Archive `keys/` with each backup, for
example `tar -czf backups/lamplighter-keys-<time>.tar.gz keys` (`backups/` is git-ignored).

