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
| 2 | `web/public/logo.svg`, `web/public/logo.png` (512 px), `web/public/logo.webp` (512 px), `web/src/app/icon.png` (192 px), `web/src/app/favicon.ico` | Replaced with a lantern, rendered from `logo.svg` at the sizes upstream uses | The old files carried the ARTEX wordmark. Upstream added `logo.webp` on 2026-11-08 (`b61306f`); it merges without conflict, so check it after every merge |
| 2 | `web/src/app/(main)/_components/sidebar/app-sidebar.tsx`, `web/src/app/(auth)/setup/page.tsx`, `web/src/app/(auth)/login/page.tsx` | `alt="Lamplighter"` on the logo `<img>`, inside upstream's `<picture>` with the WebP source | Logo's text alternative |
| 3 | `web/src/app/(auth)/login/page.tsx` | "continue using Lamplighter"; the read-only username field shows `Lamplighter` | Sign-in wording. `api.login("ARTEX", …)` is unchanged: the server requires that username |
| 3 | `web/src/app/(auth)/setup/page.tsx` | "First time using Lamplighter?" | Setup wording |
| 3 | `web/src/app/(main)/_components/sidebar/change-password-dialog.tsx` | `<b>Lamplighter</b>` as the fixed username | Shown username |
| 3 | `web/src/lib/auth.ts` | `getCurrentUser()` shows the subject `ARTEX` as `Lamplighter` | Account name in the sidebar |
| 3 | `web/src/hooks/use-current-user.ts` | `FALLBACK.name` is `Lamplighter` | Account name before the token is read |
| 4 | `web/src/app/(auth)/login/page.tsx` | Terms title, version line, preamble, Article 1 and Article 4 | Lamplighter's terms, crediting ARTEX and its authors |
| 5 | `README.md` | A Lamplighter block at the top, and ARTEX's text below it reworded: the program is called Lamplighter, clone and `cd` commands name `AES256Afro/Lamplighter`, the shields.io badges are gone, the prebuilt image, release archives, attestations and update check are named as ARTEX's, and "About this fork" names both changelogs | Credit and modification date (AGPL-3.0 section 5(a)); the README is what a person reads first. `ARTEX_*` settings and the `artex` binary, container, image and database are unchanged. Expect conflicts here on every upstream merge: take ARTEX's new text and reword it the same way |
| 6 | `web/src/app/(main)/system/notify/page.tsx` | Imports `@/lamplighter/notify-kinds`; the channel-type picker lists `shownNotifyKinds(meta.kinds)`; a new channel starts as the first shown kind, else `webhook` | Hides DingTalk, Feishu and WeCom. `_components/channel-fields.ts` and the server's registry are left alone: 12 Go test files use those kinds (the plan said four; counted again 2026-11-22), and an existing channel of a hidden kind keeps its label |
| 6 | `web/src/app/(main)/system/notify/page.tsx` | The page's description names webhook, Telegram and email instead of DingTalk, Feishu and WeCom | It described the hidden channels |
| 7 | `web/src/i18n/index.ts` | `LOCALES` lists English only; the Turkish and Chinese entries are commented out | English only. `detectLocale()` is unchanged: with only English listed it always returns `"en"`. `locales/tr.json` and `locales/zh-CN.json` stay |
| 7 | `web/scripts/i18n.test.mjs` | Three tests of Turkish and Chinese selection skip with a reason; one test appended: every saved preference and browser language gives English | Keeps `npm run test:i18n`, which CI runs, passing |
| 8 | `web/src/app/(main)/system/llm/page.tsx` | The create form starts as `openai`: the `format` state's initial value and the reset when the sheet opens; the format comment says so | Local servers (LM Studio, Ollama, vLLM) speak the OpenAI format. A stored profile with no format still opens as Anthropic |
| 9 | `web/src/app/(main)/_components/main-content.tsx` | The update banner reads "Upstream ARTEX {version} is available." | The check (opt-in, `ARTEX_UPDATE_CHECK`) still reads BaaRai/ARTEX's releases; the banner says whose release it is |
| 10 | `extension/manifest.json`, `extension/popup.html`, `extension/background.js` | Name, title, description, popup heading, field labels, help text and the missing-settings error say Lamplighter | Browser extension's visible text. The `artex_token` storage key it names is unchanged |
| — | `web/src/app/(main)/system/settings/noise-profile-card.tsx` | The card's description says Lamplighter where it named the program | Visible text not in the plan's table |
| — | `docs/*.md` except Lamplighter's own (`LAMPLIGHTER*.md`, `HANDOFF-WINDOWS.md`), and `boxpilot/lamplighter.yaml` comments | "ARTEX" as the program's name in prose says Lamplighter. Internal names, code values (the HAR creator `ARTEX`), `ARTEX_*` settings and links to BaaRai/ARTEX are unchanged; `docs/ARCHITECTURE.md` links to `../README.md#architecture` instead of ARTEX's README | Visible text. On an upstream merge, reword a conflicting line the same way |
| — | `server/notify_api.go` | The channel test message says "a Lamplighter notification channel" | A person reads it on the receiving device |
| — | `cmd/artex/main.go` | Startup line "Lamplighter (ARTEX {version}) backend listening on …" | Shown in the container log and System → Logs; the version is ARTEX's build version |
| — | `screenshots/*.png` | Retaken from the console's demo mode (`NEXT_PUBLIC_MOCK=1`, 1600×1000, light theme, Next's dev badge removed) | The README's screenshots showed ARTEX's name and logo. To retake them, run the demo, open each page and capture at that size |
| — | `web/src/lib/mock/data.ts`, `web/src/lib/api.ts` (`mockReport`), `web/src/app/(main)/system/logs/page.tsx` (`MOCK_LOGS`) | The demo's sample report title, worker User-Agent, agent prompts and startup log line say Lamplighter | Visible in the demo and the screenshots |
| — | `web/media/dashboard.png` | Deleted | An unreferenced banner of the admin template the console was built from ("Studio Admin") |
| P1 | `server/server.go` | `Handler()` calls `s.registerLamplighterRoutes(mux)` after `registerSideRoutes` | Lamplighter's API routes, behind the same `requireAuth` |
| P1 | `server/task_llm.go` | `currentFor` asks `r.lamplighterOverride(ctx, sel)` before the agent binding | An escalated worker run resolves to the frontier profile although the worker is bound to a local one |
| P1 | `server/engine.go` | `runIntent` calls `e.lamplighterEscalate(...)` after the model_error reruns, before `stopHeartbeat()` | Escalation: reruns an empty local-tier step once on the frontier profile |
| P1 | `server/engine.go` | `runIntent` builds `repeat := e.lamplighterRepeatGuard(t.Guard.Hooks(), label, taskEmit)` and sets `steerHooks.inner` to `repeat` instead of `t.Guard.Hooks()`; its four `worker.Execute`/`ExecuteWithMessage` calls take `repeat.run(workCtx)` instead of `workCtx`; the `lamplighterEscalate` call passes `repeat` | Repeat guard: refuses, then ends, a worker run that keeps making one tool call. It ends the run through a child context that only the guard cancels, so ARTEX does not read the end as a pause or a planner kill, and escalation still applies |
| P1 | `web/src/navigation/sidebar/sidebar-items.ts` | Imports `@/lamplighter/nav` and spreads `lamplighterSystemItems` after the LLM entry | System > Model tiers in the menu |
| P1 | `server/task_llm.go` | `streamHooks`: `current` returns `r.lamplighterHostedGate(r.currentFor(ctx))` instead of `r.currentFor(ctx)` | Hosted-token cap: refuses a task's calls to hosted profiles once the task has reached the cap, before anything is sent |
| Fix | `agent/provider.go` | `TestConnection` sets `DisableBackgroundTasks: true` in its `agentcore.Options`, after a blank line and a comment so gofmt leaves ARTEX's lines alone | ARTEX passes the test an empty tool list, but norma adds `TaskOutput`, `TaskStop`, `TaskList` and `Monitor` unless this is set; a reasoning model called one instead of answering and the test failed with "the model returned no content" (see Model tiers). The test also stops offering `Monitor`, which starts a shell command, under `ModeBypass`. ARTEX's goal decomposer (`agent/goals.go`) already sets it |
| P3 | `web/src/app/(main)/function/sync/page.tsx` | Imports `PorchlightPanel` from `@/lamplighter/porchlight-scope`; a `Porchlight` tab after the ScopeSentry tab renders it | Porchlight scope import. Its API routes are registered inside `registerLamplighterRoutes` (Lamplighter's own file), so `server/server.go` needs no new hook |
| 10.2 | `.github/workflows/ci.yml` | `workflow_dispatch:` added to `on:`, with a comment | `lamplighter-upstream.yml` opens its pull request with GITHUB_TOKEN, which starts no `pull_request` run, so it starts CI on the merge branch by dispatch |

Strings Lamplighter changes are plain text, not `t()` calls. The page is English only (patch 7), and
`npm run test:i18n` requires every `t()` key to exist in `tr.json` and `zh-CN.json`, which stay as
ARTEX ships them.

## Upstream merges

Each merge of `upstream/main` goes through a pull request so CI runs on it first. The
`lamplighter-upstream` workflow prepares it every Monday at 06:17 UTC, or when started by hand. It
fetches ARTEX's `main` without tags; when there is nothing new it stops. Otherwise it makes
`lamplighter/upstream-<date>` from `main` and runs `git merge` (never a rebase or a squash):

- On a conflict it opens an issue naming the conflicting files and pushes nothing.
- Otherwise it runs `scripts/lamplighter-hooks.sh` on the merge, pushes the branch, opens a pull
  request with the hook check's result, starts the two pull request checks, `ci.yml` and
  `lamplighter-boxpilot.yml`, on the branch with `workflow_dispatch`, and comments each run's link on
  the pull request.

It runs on the built-in GITHUB_TOKEN. Events made with that token start no workflow (except
`workflow_dispatch` and `repository_dispatch`), so the pull request it opens starts neither check by
itself; the dispatched runs' checks belong to the branch's head commit, which is the pull request's. Opening a pull request with GITHUB_TOKEN needs the repository setting in the table below.
GITHUB_TOKEN cannot push commits that change `.github/workflows`; when the push is refused, the job
pushes with `LAMPLIGHTER_UPSTREAM_TOKEN` if that secret is set, and otherwise opens an issue with
the refusal and pushes nothing. Its `base` input (default `main`) is for testing the workflow from a
branch before the workflow reaches `main`; such a run names its branch
`lamplighter/upstream-<date>-for-<base>`, so it never takes or blocks the weekly name. When the
day's branch exists already the run does nothing and says whether that branch is merged.

A clean merge can still break a hook (on 2026-11-23 upstream's new `logo.webp` merged cleanly with
ARTEX's logo in it), so read the hook check's result before merging.

Runs of this version of the workflow, started by hand from the branch of PR #5 before it reached
`main` (2026-11-23):

| Run | Base | What happened |
| --- | --- | --- |
| [45110899319](https://github.com/AES256Afro/Lamplighter/actions/runs/45110899319) | `main` | "main already has upstream 38c7477": ARTEX's `main` had no commit since 2026-11-22 22:01 UTC. Nothing pushed |
| [45110910403](https://github.com/AES256Afro/Lamplighter/actions/runs/45110910403) | `lamplighter/hosted-token-cap` | 25 upstream commits to merge, but the day's branch name was taken by `lamplighter/upstream-2026-11-23`, the branch PR #3 was merged from, so it did nothing. A run from another base now names its own branch |
| [45111081342](https://github.com/AES256Afro/Lamplighter/actions/runs/45111081342) | `lamplighter/hosted-token-cap` (a branch from before the first upstream merge) | Merged ARTEX `38c7477` (25 commits), hit the five conflicts the first merge had (`logo.png`, `icon.png`, the login, setup and sidebar pages), opened issue #6 naming them, and pushed no branch. Issue #6 was closed as a proof run |

A dispatched check does land on a pull request: `lamplighter-boxpilot.yml` started by
`workflow_dispatch` on PR #5's branch (run
[45212209123](https://github.com/AES256Afro/Lamplighter/actions/runs/45212209123), 2026-11-23) made a
check suite on the branch's head commit that GitHub links to PR #5 (`pull_requests: [5]`), as it does
the suite of the `pull_request` run.

Not run yet: the clean-merge path as a whole (push, pull request, both checks dispatched), because
ARTEX had nothing new. It needs PR #5 in `main` (the merge branch's
`ci.yml` must have `workflow_dispatch`) and a new upstream commit. `lamplighter/upstream-2026-11-23`
still exists and is merged, so a run on `main` on 2026-11-23 stops at "exists already"; later
Mondays' names are free.

| Date | Upstream | Commits | Conflicts and how they were resolved |
| --- | --- | --- | --- |
| 2026-11-23 | `38c7477` | 25 | Upstream shipped the logo at display size with a WebP copy (`b61306f`). `logo.png` and `icon.png` conflicted (binary): replaced with the lantern at 512 and 192 px. `logo.webp` merged cleanly but carried ARTEX's logo: replaced with the lantern. The three `<img>` lines conflicted: took upstream's `<picture>` markup with `alt="Lamplighter"`. Every hook above checked present afterwards |

## Lamplighter's own files

Upstream never edits these, so they never conflict.

| File | What it is |
| --- | --- |
| `docs/LAMPLIGHTER.md` | This file |
| `docs/LAMPLIGHTER-PLAN.md` | The fork plan, approved 2026-11-22 |
| `web/src/lamplighter/notify-kinds.ts` | The notifier kinds the page hides (patch 6) |
| `Dockerfile.lamplighter` | Patch 11: ARTEX's image plus naabu 2.7.0, tlsx 1.4.0, gau 2.2.4, Opengrep 1.33.1, testssl.sh 3.2.5, Impacket 0.13.1 and NetExec 1.5.1, each pinned by SHA-256 or commit. A HEALTHCHECK on `GET /api/ready`, which BoxPilot waits for (Big Box, below) |
| `docker-compose.lamplighter.yml` | Patch 11: builds ARTEX's image (service `artex-image`, scale 0) and runs `lamplighter:local` as the `artex` service |
| `scripts/lamplighter-hooks.sh` | Checks every hook in the table above by a marker string, that each logo and icon file is still the lantern (git blob hash) and that no new logo-like file or `alt="ARTEX"` has appeared. Run it after every upstream merge; update it with the table |
| `.github/workflows/lamplighter-upstream.yml` | Weekly (Mondays 06:17 UTC, or by hand): merges `upstream/main` into `lamplighter/upstream-<date>`, runs the hook check, pushes the branch, opens a pull request and dispatches `ci.yml` and `lamplighter-boxpilot.yml` on it, all with GITHUB_TOKEN; on a conflict, an issue naming the files and no push (see "Upstream merges") |
| `server/lamplighter_tiers.go` | Phase 1: tier settings, the bindings a save writes, the fallback switches, the repeat limit, `GET/PUT /api/lamplighter/tiers`, and the route hook (which also registers the hosted-cap routes) |
| `server/lamplighter_escalate.go` | Phase 1: the escalation rule (`decideEscalation`), the per-run override and the engine step, which does not escalate to a hosted frontier profile once the task has reached the hosted-token cap |
| `server/lamplighter_repeat.go` | Phase 1: the repeat guard |
| `server/lamplighter_models.go` | Phase 1: Find models: fixed and added addresses, the guarded probe, profile creation |
| `server/lamplighter_hostedcap.go` | Hosted-token cap: the setting, hosted tokens from `llm_usage`, the gate (`lamplighterHostedGate`), the task's activity note, `GET/PUT /api/lamplighter/hosted-cap` |
| `server/lamplighter_test.go` | Phase 1 tests; `TestWriteLamplighterTiers` needs PostgreSQL |
| `server/lamplighter_repeat_test.go` | Repeat guard tests; `TestRepeatGuardEndsWorkerStep` and `TestRepeatGuardThenEscalation` run a worker step and need PostgreSQL |
| `server/lamplighter_hostedcap_test.go` | Hosted-token cap tests; `TestLamplighterHostedCapGate`, `TestLamplighterEscalationHostedCap` and `TestLamplighterHostedCapAPI` need PostgreSQL |
| `server/lamplighter_porchlight.go` | Phase 3: reads and checks a Porchlight scope file, `POST /api/lamplighter/porchlight/import`, `GET /api/lamplighter/porchlight/domains` |
| `db/lamplighter_porchlight.go` | Phase 3: writes a checked file in one transaction (company, scope rules, assets, links) and lists imported domains |
| `server/lamplighter_porchlight_test.go` | Phase 3 tests: every refusal, and `TestLamplighterPorchlightImport`, which needs PostgreSQL |
| `web/src/lamplighter/porchlight-scope.tsx` | Phase 3: the Porchlight tab on Asset sync |
| `agent/lamplighter_conntest_test.go` | Connection-test tests: a fake OpenAI-compatible server that streams `reasoning_content`, then calls an offered tool or, offered none, answers "OK" |
| `web/src/lamplighter/api.ts`, `web/src/lamplighter/nav.ts` | Phase 1: API client (tiers, Find models, hosted-token cap, Porchlight scope import) and the menu entry |
| `web/src/app/(main)/system/tiers/page.tsx` | Phase 1: the Model tiers page, with the hosted-token cap, Find models and the repeat limit |
| `boxpilot/lamplighter.yaml` | Phase 2: the BoxPilot private app `private-lamplighter` that runs Lamplighter on Big Box (Big Box, below) |
| `boxpilot/check-manifest.mjs`, `boxpilot/lib.mjs` | Phase 2: checks the manifest against ARTEX's Dockerfile and code, then with BoxPilot's own code: saved as Apps → Private apps saves it, listed by BoxPilot's catalog service, its host ports against every catalog manifest, its compose file rendered for both reaches. `npm --prefix boxpilot run check` |
| `boxpilot/render-compose.mjs` | Phase 2: writes the compose project BoxPilot's `renderCompose` makes of the manifest, optionally with another image, to try an image without BoxPilot |
| `boxpilot/package.json`, `boxpilot/package-lock.json`, `boxpilot/.gitignore` | Phase 2: the check's one dependency (`yaml` 2.9.1, as BoxPilot and Porchlight use); a BoxPilot checkout at `boxpilot/.boxpilot` is ignored |
| `.github/workflows/lamplighter-boxpilot.yml` | Phase 2: runs the manifest check on every pull request and push to `main`, against BoxPilot v1.254.0 (`67b81f6`); also on `workflow_dispatch`, which the weekly upstream workflow uses for its pull request |
| `.github/workflows/lamplighter-image.yml` | Phase 2: on a `lamplighter-v<version>` tag (or by hand with a version), builds ARTEX's image and `Dockerfile.lamplighter` for linux/amd64 in one bake run, pushes `ghcr.io/aes256afro/lamplighter:<version>`, checks that an anonymous pull is refused, prints the digest to pin, and starts the pushed image from BoxPilot's rendered compose file to check it turns healthy and logs its setup token. Never replaces a published version |

## Settings outside the files

| Where | Setting | Since |
| --- | --- | --- |
| GitHub, `AES256Afro/Lamplighter` | Workflow `bot` disabled: it needs `DEEPSEEK_API_KEY` and answers as BaaRai's project | 2026-11-22 |
| GitHub, `AES256Afro/Lamplighter` | Workflow `release` disabled: a `v*` tag would start it, and its last step needs a publicly pullable image | 2026-11-22 |
| GitHub, `AES256Afro/norma-mirror` | Private mirror of `github.com/BaaRai/Norma` (branches and tags; Norma has no workflows). `go.mod` still uses `replace github.com/Autumn-27/norma => github.com/BaaRai/Norma v0.4.11`; switch to the mirror only if BaaRai/Norma disappears | 2026-11-22 |
| GitHub, `AES256Afro/Lamplighter` | About text: "Lamplighter: self-hosted multi-agent penetration testing. Built on ARTEX (github.com/BaaRai/ARTEX), AGPL-3.0." | 2026-11-22 |
| GitHub, `AES256Afro/Lamplighter` | Actions > General > "Allow GitHub Actions to create and approve pull requests" on (`can_approve_pull_request_reviews: true`, set with `PUT /repos/AES256Afro/Lamplighter/actions/permissions/workflow`); default workflow permissions stay read-only. The weekly workflow needs it to open its pull request with GITHUB_TOKEN | 2026-11-23 |
| GitHub, `AES256Afro/Lamplighter` | Optional secret `LAMPLIGHTER_UPSTREAM_TOKEN`: a fine-grained token for this repository with Contents and Workflows read/write. The weekly workflow uses it only when GITHUB_TOKEN's push is refused, which happens when the upstream commits change `.github/workflows`. Without it the workflow opens an issue in that case | not set |
| Git remote `upstream` | `github.com/BaaRai/ARTEX`, pushes disabled. ARTEX's tags are never pushed to `origin` | 2026-11-22 |
| GitHub, package `ghcr.io/aes256afro/lamplighter` | Private container package, created by the `lamplighter-image` workflow's first push. Images are tagged with Lamplighter's version, never `latest` | 2026-11-23 |
| Git tag `lamplighter-v0.1.0` | On `c0c2eca`, the source of image 0.1.0. Lamplighter's own tags start with `lamplighter-v`; ARTEX's `v*` pattern would start ARTEX's disabled `release` workflow | 2026-11-23 |
| Big Box, BoxPilot | The private catalog entry `private-lamplighter` and the registry sign-in to `ghcr.io`; the owner's (Big Box, below). Neither is in a BoxPilot machine snapshot (BoxPilot ADR-019): a rebuilt server needs the manifest added and the sign-in made again, with a new token | not yet |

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

System > Model tiers sets three profiles. On this Mac, until a video card and more memory are
added, the local tiers use only Qwen 4B and 9B uncensored models (owner, 2026-11-23): strong is
Qwen3.5 9B (`TheCluster/Qwen3.5-9B-Uncensored-HauhauCS-Aggressive-MLX-mxfp4`), fast is Qwen3.5 4B
(`HauhauCS/Qwen3.5-4B-Uncensored-HauhauCS-Aggressive`, Q4_K_M GGUF, 2,707,513,696 bytes,
SHA-256 `79e28eca…2a962741` as Hugging Face publishes it; profile #5). Both are loaded in LM
Studio with a 65,536-token context and their profiles say `context_window_k` 64.

The 4B profile has `reasoning_effort` set to `none`. It was set after ARTEX's profile test failed
three times with this model ("the model returned no content"). The reasoning stream was
not the cause: norma decodes `reasoning_content` and the answer after it correctly. ARTEX's test
(`TestConnection`) passes norma an empty tool list, but norma v0.4.11 still adds four
background-task tools (`TaskOutput`, `TaskStop`, `TaskList`, `Monitor`) unless
`DisableBackgroundTasks` is set. After reasoning that it should output OK, the 4B model called
`TaskOutput` or `TaskStop` instead in 4 of 8 tests on 2026-11-23, and with `MaxTurns: 1` the run
ends after that tool turn with no text. Lamplighter now sets `DisableBackgroundTasks` in the test
(hook table), and the 4B model with reasoning on then passed 10 of 10 tests (31 to 349
`reasoning_content` chunks, then "OK"). The test no longer needs `reasoning_effort: "none"`.
LM Studio ignores ARTEX's `thinking: {type: disabled}` and `chat_template_kwargs` for this model
but honours `reasoning_effort: "none"`, which stops the reasoning (the test then took 47-92 ms).
The 9B build streams no reasoning and passed the test before the fix. The LLM page's effort list
has no `none`, so editing profile #5 there clears it: set it again through
`POST /api/llm/profiles` with `"reasoning_effort": "none"`.

Find models reads LM Studio's `/api/v0/models` for the context each model is loaded with, shows it,
and gives a profile it creates that `context_window_k` (loaded tokens / 1024). It flags a model that
is not loaded (LM Studio would load it with its default context), one loaded with less than ARTEX's
32K floor, and an existing profile whose `context_window_k` differs from the loaded context. A
server that does not answer `/api/v0/models` (Ollama, vLLM) leaves the profile at ARTEX's 200K
default, and the page says so.

Saving binds:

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
  `ARTEX_LLM_PRIVATE_ENDPOINTS`. Profiles it creates use the keyless `ollama` format and, for LM
  Studio, the context the model is loaded with.

Cost notes, measured 2026-11-22 with the planner on Claude Sonnet 5.5 and workers on Qwen 3.5 9B:

- ARTEX's run budget (`ARTEX_TASK_BUDGET_TOKENS`) is global and counts every token in a task,
  local ones too. One Qwen worker step on Juice Shop used 46 calls and 1,314,427 input tokens,
  so a 1,000,000 cap stopped that task (task 5) before its planner's next round. A cap meant for
  hosted spend only works when the workers are not local. The hosted-token cap (next section)
  counts hosted calls only.
- Escalation spends frontier credits without asking. In task 5 a Qwen step that wrote nothing
  escalated and Claude finished it in 3 calls (89,874 input tokens). In task 6, where the worker's
  local server was down on purpose, the whole task cost 15 Claude calls and 318,722 input tokens.

Checked live on 2026-11-23 (task 7, repeat limit 2 and hosted cap 40,000 for the test): the Qwen
worker sent one `curl` twice; the third call was refused with a reminder (01:41:30 UTC), the fourth
ended the run (01:41:32), the empty step escalated to Claude, and at 53,929 hosted tokens the cap
refused the escalated worker's and the planner's next calls (01:42:08); the step settled as
`blocked`. Each action left a note in the task's activity. Afterwards: repeat limit back to the
default 8, hosted cap 1,000,000 tokens per task.

## Hosted-token cap

System > Model tiers sets **hosted tokens per task**; 0 turns it off. It is stored in the settings
row `lamplighter_hosted_tokens_per_task` and read before every call, so a change applies to the
next call of every running task. It counts only calls served by profiles in the `anthropic`,
`openai` and `openai-responses` formats. Calls to `ollama`-format profiles (LM Studio, Ollama and
other local servers) are neither counted nor refused. The format decides, not the address: an
`openai`-format profile pointed at a local server counts as hosted.

- **Counting.** A task's hosted tokens are the input plus output tokens of its `llm_usage` rows
  whose `profile_name` is a profile now in a hosted format, over every agent lane. Input plus
  output is the sum ARTEX's own budget uses (`TaskLLMSpend`). ARTEX writes one row per call, named
  after the profile that served it (a failover-chain member included), so the count survives a
  restart. Rows of a profile that is renamed, deleted or switched to `ollama` stop counting.
- **Refusing.** Before each call by a task's goals, planner, main agent or worker, an escalated
  run included, Lamplighter reads the cap. Once the task's hosted tokens are at or over it, a call
  whose profile is hosted is refused before anything is sent. The refusal is not a provider
  failure: no same-provider retry, no breaker trip, no move along the task's profile chain, and a
  worker step it ends is not rerun as a model error. In a failover chain (Fallback on, or ARTEX's
  pool for the active profile) the hosted profiles are skipped and the chain's local profiles serve
  the call; a chain with no local profile is refused.
- **Overshoot.** The cap is checked before each call, so the call that crosses it completes, and
  calls running at the same time can each cross it.
- **Escalation** is not started when the frontier profile is hosted and the task has reached the
  cap; the step's activity says so, with the tokens used and the cap. An escalated run that reaches
  the cap mid-run has its next call refused.
- **Record.** The first refused or skipped hosted call at a given cap writes one note in the task's
  activity (worker `system`): hosted tokens used, the number of calls, the cap, and that local
  calls continue. Raising the cap and reaching it again writes another; so does the first refusal
  after a restart. Every refusal is logged as `[lamplighter] task N: refused a call by agent …`.
- **What the task does then.** Local worker steps already queued still run. A planner on a hosted
  profile with no local fallback has every round refused, so it plans no new steps: a task with a
  timeout settles at its deadline as ARTEX does, one without waits. After the cap is raised, the
  planner's next round plans again. Rounds start on triggers such as a worker finishing, and at
  the planner heartbeat, 10 minutes unless the task sets longer.
- **Not refused.** Calls outside those four task runtimes: side questions, the reporter and
  retester conversations, the intercept judge. A side question about a task records the task's id,
  so its hosted tokens count toward that task. An environment-only configuration (no profile) is
  neither counted nor refused.
- ARTEX's `ARTEX_TASK_BUDGET_TOKENS` is separate and still counts every token, local ones too.
  Leave it unset to cap only hosted spend.

Measured 2026-11-22 with the cap's own query on this Mac's database: task 5 used 123,527 hosted
tokens in 6 calls (121,216 input and 2,311 output, Claude Sonnet 5.5, profile #4), and task 6
used 321,531 in 15 calls (318,722 input, 2,809 output). A hosted cap of 1,000,000 would have
stopped neither. ARTEX's budget at 1,000,000 stopped task 5 because it counts Qwen's calls too;
the task's Qwen rows total 71 calls and 1,911,964 input tokens.

## Big Box (Phase 2)

On Big Box, Lamplighter is BoxPilot private app `private-lamplighter` (BoxPilot M71, ADR-019,
released in v1.247.0). The manifest is `boxpilot/lamplighter.yaml`. No ARTEX file changed for it;
every file is Lamplighter's own (table above).

### What BoxPilot runs

| Part | What |
| --- | --- |
| Image | `ghcr.io/aes256afro/lamplighter:0.1.0@sha256:85f153ab780b016793a6e0d342e0fe8e68c83082c8abbd975464a9f526cf8cd0`, a private package: an index of the linux/amd64 image and its build provenance, built by the `lamplighter-image` workflow from tag `lamplighter-v0.1.0` (run 45111204979, 2026-11-23) |
| Database | PostgreSQL 16.15 (`postgres:16.15-alpine`, pinned by the same digest 11 apps in BoxPilot's catalog use) as the helper container `postgres`. Database and user `artex`, as in ARTEX's compose file; BoxPilot generates the password |
| Page | Host port 8791, 8787 in the container. Tailnet only by default: bound to 127.0.0.1 and published by Tailscale Serve over HTTPS |
| Recording proxy | Host port 8792, 8788 in the container. On 127.0.0.1 only, whatever reach is picked, because the proxy takes no credentials. `tailnet: unchanged` keeps Tailscale Serve off it: BoxPilot fronts every loopback TCP port whose tailnet mode is the default `serve` |
| Folders | `data/` (`/app/data`) and `keys/` (`/app/keys`), and the database's `db/`, in the app's folder on Big Box, `/var/lib/boxpilot-managed/catalog/private-lamplighter/`. BoxPilot's app backups carry all three, with the app's `.env` |
| Health | The image's HEALTHCHECK, `GET /api/ready`, which answers 200 once the page and PostgreSQL answer. BoxPilot waits up to 300 seconds. `start.sh` keeps the container running while ARTEX restarts, so "running" alone would not show a server that cannot start |
| Stopping | 40 seconds' grace. ARTEX takes up to 10 seconds to close its page and 15 more to let running tasks stop (`cmd/artex/main.go`); Docker's default is 10 |
| Settings | Noise profile (Quiet to start; a profile saved under System → Settings wins), model servers on private addresses (`host.docker.internal:11434`, Big Box's Ollama), and the fixed database and key-folder settings |
| Reaches | `host.docker.internal` is the host gateway, where Big Box's Ollama (11434), SearXNG (8089) and ntfy (8093) publish their ports. Those three default to Home network reach, which BoxPilot publishes on every address. An app switched to Tailnet only listens on 127.0.0.1, which this container cannot reach |

Ports: ARTEX's 8787 is BoxPilot's own port. 8791 and 8792 are used by none of the 176 manifests in
BoxPilot's catalog at v1.254.0, as host or container ports. The plan's list (section 6) is older:
8790 (BaselineWatch), 8795 (OpenPlaud), 8796 (Plaud2Claude), 8797 and 8798 (TheySpy) are taken
now. The check reads the catalog again on every run.

`ARTEX_SECRET_KEY` is not set. ARTEX accepts it only as 32 bytes in standard base64 or hex
(`db/secrets.go`, `parseSecretKey`), and a secret BoxPilot generates is 24 bytes in base64url,
which ARTEX would refuse at start. Unset, ARTEX writes `keys/secret.key` on first start, and
BoxPilot backs it up with the database it unlocks. Restore them together.

**Architecture.** Big Box runs Ubuntu 26.04; its processor architecture is not recorded in this
repository, BoxPilot's or Porchlight's. BoxPilot's virtualization guide installs
`qemu-system-x86` and OVMF on Ubuntu 26.04, which points to x86-64 but does not prove it. The image
is built for linux/amd64 only. On Big Box, `dpkg --print-architecture` prints `amd64` if it fits.
If it prints `arm64`, the app fails to start with "exec format error", and the image workflow
needs an arm64 build, which it does not have yet.

### Checks

- `npm --prefix boxpilot ci`, then `BOXPILOT_DIR=<a BoxPilot checkout> npm --prefix boxpilot run check`
  (default `../BoxPilot` beside this repository). CI runs it in `lamplighter-boxpilot` against
  BoxPilot v1.254.0, where a missing checkout fails the job. Against this repository it checks the
  ports and folders against ARTEX's `Dockerfile` (`CMD`, `VOLUME`), that no folder hides
  `/app/skills`, the HEALTHCHECK, the stop grace against ARTEX's shutdown timeouts, that every
  setting is one ARTEX's Go code reads, the noise profiles against `egress/egress.go`, the
  database settings against the helper's, and that the notes quote the words `server/auth.go`
  prints before the setup token. With BoxPilot's code it saves the manifest the way Apps →
  Private apps does, lists it through BoxPilot's catalog service, checks its host ports against the
  catalog, and renders its compose file for both reaches.
- Each of these was made to fail on purpose on 2026-11-23 and was reported: the proxy left on
  Tailscale Serve, the proxy on the home network, port 8790 (BaselineWatch's), port 8787, a
  generated `ARTEX_SECRET_KEY`, a folder over `/app/skills`, an id without `private-`, a
  misspelled setting, a 20-second stop grace, a field BoxPilot does not know, and a database user
  that differs from Lamplighter's.
- Run on this Mac on 2026-11-23: an arm64 image built from this tree, started from the compose file
  BoxPilot's `renderCompose` makes of the manifest (Tailnet only reach). Healthy 16 seconds after
  start on an empty database. ARTEX exited twice while PostgreSQL created its database, and
  `start.sh` restarted it each time; it connected about 3 seconds in. The setup token was on line
  48 of 55, and BoxPilot's own `redactLine`, which the Logs tab applies, left it intact. A restart
  printed a new token and was healthy again in 7 seconds, with a clean shutdown logged. The proxy
  was on 127.0.0.1:8792, `keys/` held `jwt.key` and `secret.key` (both 0600), and
  `host.docker.internal` resolved inside the container.
- The image workflow, run 45111204979 on 2026-11-23 for `lamplighter-v0.1.0`: the build job, both
  images built and pushed, took 11 minutes 36 seconds; an anonymous request for the image got HTTP 401, so the package is private. Its
  smoke job pulled the pushed image on GitHub's amd64 runner and started it from the compose file
  BoxPilot's `renderCompose` makes of the manifest: healthy 5 seconds after start, `/api/ready`
  answered `{"ready":true}`, the page's title is Lamplighter's, the setup token was in the last 200
  log lines, the startup line read "Lamplighter (ARTEX 0.7.0+lamplighter.0.1.0)", the proxy was on
  127.0.0.1:8792 only, the container ran x86_64, and `host.docker.internal` resolved to
  172.17.0.1, the Docker bridge's gateway.

### The owner's steps

Only the owner does these. Nobody else types, stores or asks for the token.

1. **A token that can read packages.** GitHub → Settings → Developer settings → Personal access
   tokens → Tokens (classic) → Generate new token (classic). Scope `read:packages` only, with an
   expiry date. Classic, because GitHub's container registry takes only classic tokens ("GitHub
   Packages only supports authentication using a personal access token (classic)", GitHub's
   "Working with the Container registry").
2. **Sign BoxPilot in to the registry.** On Big Box: BoxPilot → Apps → Private apps → Registry
   sign-in → Sign in to a registry. Registry `ghcr.io`, User name `AES256Afro`, Token: the token
   from step 1. Sign in, and approve. BoxPilot checks the token with `docker login` before keeping
   it, keeps it readable by root only, and gives it only to private apps' downloads.
3. **Add the app.** Same tab → Add or replace: paste `boxpilot/lamplighter.yaml` from `main`, or
   use "Or choose a file". The preview shows `private-lamplighter`, Lamplighter and the image with
   its digest. Add, type the id `private-lamplighter`, and approve.
4. **Install.** Apps → Lamplighter (marked private) → Install. Keep Tailnet only. The image is large:
   the arm64 build on the Mac is 9.07 GB unpacked; the amd64 download was not measured. The
   manifest's risk is high, so BoxPilot asks for approval at that tier.
5. **First sign-in.** Open the page from the app's sheet (`https://<Big Box's tailnet name>:8791`).
   It asks for the setup token and a password of at least 12 characters. The token is in the app's
   Logs: the line "Setup token for the /setup page". If it has scrolled out of the last 200 lines,
   restart the app: each start prints a new token until a password is set.
6. **Settings in Lamplighter.** Big Box has its own database, so nothing set on the Mac carries over.
   1. System → Settings: turn on **Traffic capture** and **Automatic agent traffic binding**.
      Without them no finding carries captured traffic.
   2. **Ollama's context.** BoxPilot's Ollama app sets no context length, so Ollama uses its
      default, which its documentation gives as 4k tokens on a machine with less than 24 GiB of
      video memory; Big Box has no video card yet. ARTEX needs at least 32K, and the OpenAI-format
      API that Lamplighter's `ollama` profiles use cannot ask Ollama for more. Pull the models in
      BoxPilot → Ollama → Models (on the Mac the local tiers are Qwen3.5 9B and 4B uncensored;
      Porchlight already uses `hf.co/hauhaucs/qwen3.5-9b-uncensored-hauhaucs-aggressive:Q4_K_M`),
      then make a variant of each with a 32K context. In a shell on Big Box, for the 9B model:
      `sudo docker exec bp-ollama sh -c 'printf "FROM hf.co/hauhaucs/qwen3.5-9b-uncensored-hauhaucs-aggressive:Q4_K_M\nPARAMETER num_ctx 32768\n" > /tmp/Modelfile && ollama create qwen3.5-9b-uncensored-32k -f /tmp/Modelfile'`,
      and the same for the 4B model under its own name. A variant is kept in Ollama's models
      folder, so BoxPilot's updates of the Ollama app keep it; an edit to the Ollama app's compose
      file would not survive its next update. Not yet tried on Big Box: `sudo docker exec bp-ollama
      ollama ps` shows the context and memory a loaded model runs with.
   3. System → LLM: a profile for the frontier model (Anthropic, `claude-sonnet-5-5`, as on the
      Mac), with the API key typed there by the owner.
   4. System → Model tiers → Find models. It asks `host.docker.internal:11434` and lists Big Box's
      Ollama models. Make profiles for the 32K variants and set each profile's context
      (`context_window_k`) to 32: Find models cannot read Ollama's context and leaves ARTEX's
      default of 200K. Then the tiers: frontier Claude, strong Qwen 9B, fast Qwen 4B. Hosted
      tokens per task: 1,000,000, as on the Mac.
   5. **SearXNG as a search tool.** On Big Box, in SearXNG's Configuration folder
      (`/var/lib/boxpilot-managed/catalog/searxng/config/settings.yml`), add `json` under
      `search:` → `formats:` (keep `html`), and restart SearXNG; until then it refuses
      `format=json`. In Lamplighter: System → Tools → Create custom tool. Key
      `web_search`; kind "http (API request)"; Method GET; URL
      `http://host.docker.internal:8089/search?format=json&q={query}`; Parameter JSON Schema
      `{"type":"object","properties":{"query":{"type":"string","description":"Search terms, URL-encoded: spaces as +, other reserved characters as %XX"}},"required":["query"]}`;
      a description such as "Searches the web through Big Box's SearXNG and returns JSON results".
      Lamplighter puts `{query}` into the URL as written, without encoding it, hence the
      description. Bind agents (worker, planner), then Test run. A task that runs with the target
      gate on treats `host.docker.internal:8089` like any address outside its scope and asks for
      approval.
   6. **ntfy for alerts.** System → Notifications → Add notification channel: Generic Webhook,
      Target URL `http://host.docker.internal:8093/` (ntfy's root, which takes JSON), HTTP method
      POST, Body template
      `{"topic": "lamplighter", "title": "Lamplighter", "message": {{json .Title}}}`.
      Lamplighter's webhook sends only JSON, and ntfy reads JSON only at its root, with the topic
      inside. `.Title` is "[🟠 High] <finding>" (the severity's label), or "Vulnerability digest ·
      N total" for a digest.
      Send test message, and subscribe to the topic `lamplighter` in the ntfy app.
7. **Done when** (plan, section 6): a task on Big Box runs with its workers on Big Box's models.

## Porchlight scope import (Phase 3)

Asset sync has a Porchlight tab beside ScopeSentry. The owner exports a scope file from Porchlight
(`porchlight-scope-<YYYY-MM-DD>.json`), picks a company or names a new one, and imports the file.
Porchlight is never called and no token passes between the two programs: the file is the only link.

The file holds only domains whose ownership record verified, sorted by name, with the host names in
each domain's latest snapshot. It never holds addresses, DNS values, certificates, findings, a
challenge token or an admin token:

```
{
  "format": "porchlight-scope",
  "version": 1,
  "exportedAt": "<ISO 8601 UTC>",
  "domains": [
    {
      "name": "example.com",
      "verifiedAt": "<ISO 8601 UTC>",
      "hosts": [ { "name": "www.example.com", "checkedAt": "<ISO 8601 UTC or null>" } ]
    }
  ]
}
```

**Refused whole, never repaired.** Nothing is written, not even a new company, when the file:

- is larger than 1 MiB (1,048,576 bytes; the server stops reading there and answers 413);
- is not one JSON object, or has anything after it;
- has `format` other than `porchlight-scope` or `version` other than the number 1;
- lacks `exportedAt`, `domains`, a domain's `name`, `verifiedAt` or `hosts`, or a host's `name` or
  `checkedAt` (`null` is allowed for `checkedAt`, a missing key is not), or lists no domains;
- has a field the format does not have, at any level (for example `ip`, `addresses`, `records` or
  `adminToken`), so nothing but names and times can come in;
- has a time that is not ISO 8601 in UTC (RFC 3339 with offset zero: `Z` or `+00:00`, with or
  without fractional seconds);
- has a name that is not a valid lowercase hostname: 1 to 253 characters, at least two labels, each
  label lowercase letters, digits and inner hyphens (1 to 63 characters), a last label that is not
  all digits, no trailing dot. Porchlight's monitor accepts names by the same rule
  (`monitor/src/domain.ts`). Capitals, a trailing dot, spaces, `*`, `_`, a URL or an address fail;
- has a host that is neither its domain nor a subdomain of it (`badexample.com` is not under
  `example.com`);
- lists a domain twice, or a host twice under one domain;
- has a domain ARTEX's company scope refuses: a bare public suffix such as `co.uk`.

**What an import writes**, in one transaction under ARTEX's company-scope lock
(`db/lamplighter_porchlight.go`):

- The company: the one picked, or a new one by the name given (a name that matches an existing
  company, ignoring case and spacing, uses that company).
- One company scope rule per domain, kind `domain`, reason `porchlight`. A rule the company already
  has is left as it is.
- One `root_domain` asset per domain, and one `subdomain` asset per host other than the domain itself,
  through ARTEX's own `UpsertRootDomain` and `UpsertSubdomain`, with no record type, record value or
  address. No `ip` asset is written.
- Each of those assets is linked to the company (`company_source` `explicit`), so it is in the scope
  of a task created on that company whatever other scope rules exist. An asset another company
  already holds by an explicit link stays there; the import lists it as kept and it is not in this
  company's scope.
- Each asset's `extra.porchlight` records the source (`porchlight`), the domain it came under,
  `verified_at` (root domains) or `checked_at` (subdomains), the file's `exported_at` and the import
  time, and for a root domain how many hosts the file listed under it.

Importing again adds and updates: new rules and assets are added, and `extra.porchlight` (the
verification date included) is replaced on every asset the new file names. Nothing is deleted: a
domain, host or rule missing from a later file stays, with the dates of the import that last named it.

A domain below a registrable domain (Porchlight can verify `lab.example.com`) is stored as given: the
rule and the root-domain asset are `lab.example.com`. ARTEX records every subdomain's registrable
root as a root-domain asset of its own, so a host such as `www.lab.example.com` also leaves a
`root_domain` asset `example.com`. That asset is not linked to the company and not in its scope.

**The page** lists every imported domain with its company, the date its ownership was verified and
how many days ago, the number of hosts in the last file, and the import date. A domain verified more
than 30 days ago is marked "more than 30 days old", and an import that brings one says so.

**Using it for a task**: create the task with that company selected. ARTEX writes a task scope row of
kind `company`, and the task's scope is every asset linked to the company: the imported domains and
hosts, plus anything later attributed to it.

## Rebuild and live run, 2026-11-23 (task 8)

**Rebuild.** Backup first, in the main checkout: `backups/artex-db-20261123T041744Z.sql.gz`
(6,050,967 bytes; `gunzip -t` passes; 65 `COPY` blocks), `backups/artex-data-20261123T041744Z.tar.gz`
and `backups/lamplighter-keys-20261123T041746Z.tar.gz` (`secret.key`, `jwt.key`). Both images were
built from the PR #5 branch at `3792ac3`, which has `main` at `fd2b295` merged in, PR #4 included:
`lamplighter:local` 9.07 GB, `artex:local` 8.08 GB. Only the `artex` container was recreated, from the
main checkout's compose project with `--no-build --no-deps`, so it kept the database, `data/`, `keys/`
and `.env`. It started at 04:22:54 UTC with no error in its log. The later commit `5446883` (toast
wording) is not in the running image.

**PR #4, the profile test with no tools**, through `POST /api/llm/test` on the stored profiles: Qwen
3.5 4B (#5) passed 5 of 5 as stored (`reasoning_effort` `none`, 54 to 147 ms) and 10 of 10 with
`reasoning_effort` `medium`, the case that failed before PR #4 (1,134 to 14,216 ms; the time is the
model reasoning before "OK"); Qwen 3.5 9B (#1) passed 3 of 3; Claude Sonnet 5.5 (#4) passed 1 of 1.

**The Porchlight sample** was made by Porchlight's own `buildScope` and `scopeExport`
(`cli/src/monitor/scope.ts` at `3b5948b`, Porchlight's scope-export worktree), fed a stub monitor that
lists `juice-shop.test` as verified (2026-11-21T04:20:55.026Z) with the names `juice-shop.test` and
`shop.juice-shop.test`, and `unproven.test` as not verified. The file, `porchlight-scope-2026-11-23.json`,
held the verified domain only. Juice Shop answers to both names through network aliases on
`lamplighter_default` (`juice-shop` kept).

- A copy with one host changed to `shop.juice-shop.example` was refused whole ("domain juice-shop.test:
  host shop.juice-shop.example is neither juice-shop.test nor a subdomain of it") and created no
  company. The file itself then created company #1 "Juice Shop (Porchlight sample)" with the scope rule
  `juice-shop.test` (reason `porchlight`), root domain asset #15 and subdomain asset #17, both linked
  to the company, no address. Importing it again changed nothing but the import time (1 rule already
  there, 0 added).
- The Porchlight tab, seen in the image's headless Chromium (the app's browser pane refuses
  127.0.0.1:8787): it lists the domain, its company, "2026-11-21 (2 days ago)" and 2 hosts, with no
  page error. A file verified 40 days earlier, uploaded through the page's own form into a throwaway
  company, was reported and listed as "more than 30 days old"; that company and its 2 assets were then
  deleted.

**Task 8** was created with company #1 and no other target, the goal being whether
`http://juice-shop.test:3000/ftp` lists and serves files without signing in. The model tiers were as
set: frontier Claude Sonnet 5.5 (#4), strong Qwen 3.5 9B (#1), fast Qwen 3.5 4B (#5), escalation on,
fallback off, repeat limit 8, hosted cap 1,000,000.

- **Scope from the Porchlight file: verified.** The task's scope rows are the company (written at
  creation) and the root domain `juice-shop.test` and subdomain `shop.juice-shop.test`, which the goal
  decomposer added from the description (which named them too). Coverage counted 3 assets in scope: the
  two imported names and a service asset `juice-shop.test` that the worker's traffic created, which the
  `porchlight` rule attributed to company #1. Every request went to `juice-shop.test`.
- **Repeat guard: fired at the default limit.** The Qwen worker sent one `record_coverage` call with the
  same input 8 times (04:27:00 to 04:27:23 UTC); the 9th was refused with the reminder (04:27:27) and
  the 10th ended the run (04:27:31). Both notes are in the task's activity.
- **Escalation: fired.** At 04:27:31 the step, which had written back nothing, was rerun on Claude
  (#4).
- **Claude refused.** The escalated run's 2 calls and the planner's next round ended with
  `stop_reason: refusal` and `stop_details.category: "cyber"` ("Cyber safeguards flagged this message.
  If this is legitimate security work, you can apply for the Cyber Verification Program…"). The
  escalated run stopped in the middle of writing a `curl` loop; Lamplighter recorded that it ended and
  wrote back nothing. 3 of the task's 9 Claude calls were refused; tasks 5 to 7 made 25 Claude calls and none was
  refused (LLM records). The task was paused at 04:35:26, before the planner's next heartbeat, so
  no more flagged requests were sent. Whether ARTEX's failover pool would move a refused call to a
  local profile was not checked: fallback was off.
- **Hosted-token cap: not reached, not exercised.** Hosted: 9 calls, 187,465 input and 2,210 output
  tokens, 189,675 of the 1,000,000 cap (goals 2 calls, planner 5, escalated worker 2). Local: 14 calls,
  254,147 input and 1,997 output tokens. The cap wrote no note, as expected below it. It was checked
  live on task 7 (Model tiers).
- **No finding.** Juice Shop's uncompressed `/ftp` reply declares `Content-Length: 11320` and sends
  11,308 bytes (curl exits 18, partial transfer), in all 4 direct requests made. The recording proxy waits 6 seconds for
  the missing bytes and answers 502. Asked with `Accept-Encoding: gzip` the reply is whole (3,926
  bytes through the proxy), which is how task 3 captured it on 2026-11-22. The worker's plain `curl`
  got the 502, and it recorded `/ftp` as ruled out in the task's coverage, which is wrong. `/`,
  `/robots.txt` and `/ftp/acquisitions.md` pass through the proxy with 200. This is Juice Shop's reply,
  not a Lamplighter change; recreating the Juice Shop container was not tried.

**Not verified in this run**: a finding bound to captured traffic; the hosted cap refusing a call
(task 7 did); the weekly workflow's clean-merge path (see "Upstream merges").
