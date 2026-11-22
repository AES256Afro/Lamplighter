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
| P1 | `server/server.go` | `Handler()` calls `s.registerLamplighterRoutes(mux)` after `registerSideRoutes` | Lamplighter's API routes, behind the same `requireAuth` |
| P1 | `server/task_llm.go` | `currentFor` asks `r.lamplighterOverride(ctx, sel)` before the agent binding | An escalated worker run resolves to the frontier profile although the worker is bound to a local one |
| P1 | `server/engine.go` | `runIntent` calls `e.lamplighterEscalate(...)` after the model_error reruns, before `stopHeartbeat()` | Escalation: reruns an empty local-tier step once on the frontier profile |
| P1 | `server/engine.go` | `runIntent` builds `repeat := e.lamplighterRepeatGuard(t.Guard.Hooks(), label, taskEmit)` and sets `steerHooks.inner` to `repeat` instead of `t.Guard.Hooks()`; its four `worker.Execute`/`ExecuteWithMessage` calls take `repeat.run(workCtx)` instead of `workCtx`; the `lamplighterEscalate` call passes `repeat` | Repeat guard: refuses, then ends, a worker run that keeps making one tool call. It ends the run through a child context that only the guard cancels, so ARTEX does not read the end as a pause or a planner kill, and escalation still applies |
| P1 | `web/src/navigation/sidebar/sidebar-items.ts` | Imports `@/lamplighter/nav` and spreads `lamplighterSystemItems` after the LLM entry | System > Model tiers in the menu |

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
| `server/lamplighter_tiers.go` | Phase 1: tier settings, the bindings a save writes, the fallback switches, the repeat limit, `GET/PUT /api/lamplighter/tiers`, and the route hook |
| `server/lamplighter_escalate.go` | Phase 1: the escalation rule (`decideEscalation`), the per-run override and the engine step |
| `server/lamplighter_repeat.go` | Phase 1: the repeat guard |
| `server/lamplighter_models.go` | Phase 1: Find models: fixed and added addresses, the guarded probe, profile creation |
| `server/lamplighter_test.go` | Phase 1 tests; `TestWriteLamplighterTiers` needs PostgreSQL |
| `server/lamplighter_repeat_test.go` | Repeat guard tests; `TestRepeatGuardEndsWorkerStep` and `TestRepeatGuardThenEscalation` run a worker step and need PostgreSQL |
| `web/src/lamplighter/api.ts`, `web/src/lamplighter/nav.ts` | Phase 1: API client and the menu entry |
| `web/src/app/(main)/system/tiers/page.tsx` | Phase 1: the Model tiers page, with Find models and the repeat limit |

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

## Model tiers (Phase 1)

System > Model tiers sets three profiles. Saving binds:

| Tier | Agents |
| --- | --- |
| Frontier | `planner`, `goals`, `mainagent` |
| Local, strong | `worker`, `retester` |
| Local, fast | `reporter` |

These are the same bindings System > Agents edits (`agents.llm_profile_id`), so ARTEX's order at
run time is unchanged: agent binding, then the task's chain, then the active profile. A tier set to
none unbinds its agents. Side questions choose a profile per question and have no binding.

- **Fallback** turns on ARTEX's failover pool and its bound-agent fallback
  (`llm_pool_enabled`, `llm_pool_bind_fallback`) and makes the frontier profile the active one.
  ARTEX's pool then tries the active profile first when a bound profile fails. Agents outside the
  tiers (`auto`, `pentest`, custom ones) follow the active profile, so they use the frontier too.
- **Escalation**: when a worker step ends with no fact, asset or finding written, the worker is
  bound to a local tier's profile, and the run was not paused, cancelled, stopped by the planner,
  settled by a timeout or driven by a human message, the step runs once more with every call pinned
  to the frontier profile. The step gets two activity notes: why it escalated, and what the
  escalated run wrote back. The rerun resumes the step's transcript (ARTEX resumes a re-run
  intent), compacted to the local profile's context window, so the frontier model sees what was
  tried.
- **Repeat guard** (on by default): within one worker run, the guard counts identical tool calls in
  a row, meaning the same tool with the same input, compared as JSON with its keys sorted. With the
  default limit, 8, calls 1 to 8 run and call 9 is refused with a reminder to change course or write
  back and finish. The next call refused that way in the same run, whether it repeats the same call
  or ends a later streak, ends the run. Waiting calls (`sleep`, `TaskOutput`, `TaskList`) are not
  counted and do not break a streak. Each run of a step (the first run, a model_error rerun, the
  escalated run) starts from zero. A run the guard ends that wrote nothing back on a local tier is
  escalated like any other empty step; otherwise the step settles `blocked`, ARTEX's state for a run
  that ended with an error. The step's activity records the refusal and the end, and the run's
  result names the guard as the cause. The limit is `repeat_limit` in the tiers setting: 0 (empty
  on the page) is the default, -1 turns the guard off, otherwise 2 to 1000. It covers worker runs
  only: the planner, the main agent and the retester do not pass through it. On 2026-11-22 a Qwen
  3.5 9B worker sent one curl command 99 times in a row and was stopped only by its run limit
  (`run_seconds`, 1200); the guard refuses the 9th such call and, if the 10th repeats it, ends the
  run.
- **Find models** asks `/v1/models`, then Ollama's `/api/tags`, at four fixed addresses
  (`127.0.0.1` and `host.docker.internal`, ports 1234 and 11434) and at addresses the owner adds
  (at most 32). The fixed ones are dialled as code-owned exact `host:port`, as ARTEX does for its
  default Ollama address; added ones pass ARTEX's model URL guard, so a private one must also be in
  `ARTEX_LLM_PRIVATE_ENDPOINTS`. Profiles it creates use the keyless `ollama` format.

Cost notes, measured 2026-11-22 with the planner on Claude Sonnet 5.5 and workers on Qwen 3.5 9B:

- ARTEX's run budget (`ARTEX_TASK_BUDGET_TOKENS`) is global and counts every token in a task,
  local ones too. One Qwen worker step on Juice Shop used 46 calls and 1,314,427 input tokens,
  so a 1,000,000 cap stopped that task (task 5) before its planner's next round. A cap meant for
  hosted spend only works when the workers are not local.
- Escalation spends frontier credits without asking. In task 5 a Qwen step that wrote nothing
  escalated and Claude finished it in 3 calls (89,874 input tokens). In task 6, where the worker's
  local server was down on purpose, the whole task cost 15 Claude calls and 318,722 input tokens.

