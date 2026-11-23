# Lamplighter: fork plan

Lamplighter is a private fork of ARTEX (`github.com/BaaRai/ARTEX`, AGPL-3.0). It keeps ARTEX's history and follows its upstream, says plainly that it is built on ARTEX, and carries its own name on everything a person sees. It keeps every ARTEX feature except three chat notifiers and two languages. Lamplighter's own work goes in new files beside ARTEX's code: model tiers that mix a hosted model with models on this computer and on Big Box, extra tools, and a bridge from Porchlight.

Written 2026-11-22 from ARTEX at commit `94757c5`, norma at `facbfad`, ScopeSentry at its latest commit (2026-10-11), BoxPilot's catalog as it stands in `~/Projects/BoxPilot`.

**Approved by the owner on 2026-11-22**, all of it, in their words: "I agree with all the things, decisions, everything you suggest … Let's do your path. Let's do yours. 100%." This covers every step below, including the GitHub repository settings and the tools in section 8.

## 1. Decisions

| Question | Decision (owner, 2026-11-22) |
| --- | --- |
| Relation to upstream | Keep ARTEX's history; merge upstream weekly |
| Credit | Open: "Built on ARTEX (AGPL-3.0)" in the README, the About text and the login terms. No effort spent hiding the lineage |
| Name | Lamplighter, on every screen |
| Internal names | ARTEX's stay (module path, `ARTEX_*` settings, database, login subject): nobody sees them and renaming them would conflict on every merge |
| Repository | Private, on the owner's GitHub account |
| Features | All of ARTEX's. Hidden: DingTalk, Feishu, WeCom notifiers; Turkish and Simplified Chinese pages |
| Kept on purpose | Brave, Tavily, Keenable search; ScopeSentry sync; all 11 skills; hosted model providers |
| Models | Tiers: a hosted model for the hardest decisions, local models for bulk work, from any source: this computer, Big Box through BoxPilot, servers on the network, hosted APIs. Until a video card and more memory are added, local tiers use only Qwen 4B and 9B uncensored models, not the ~30B the strong tier calls for in section 5 (owner, 2026-11-23) |
| Where it runs | Built on this computer; run for real on Big Box under BoxPilot, tailnet only. Later also on Windows, not only macOS and Linux (owner, 2026-11-22; section 13) |
| ScopeSentry server | Not at the start (section 9) |

## 2. Upstream, measured

| Measure | Value |
| --- | --- |
| Commits since 2026-09-01 | 1,069 |
| Commits in November 2026 (to the 22nd) | 741 |
| Commits in the last 7 days | 485 |
| Main authors since September | BaaRai 720, Autumn-27 133 (plus 21 as "Autumn"), Coff0xc 40, protonmatter 20 |
| Original upstream `Autumn-27/ARTEX` | "Repository not found" (`git ls-remote`, 2026-11-22) |

## 3. Where changes go

1. **Lamplighter's own features live in new files**: new Go files and packages, new pages under `web/src/app`, `Dockerfile.lamplighter` (built `FROM` ARTEX's image) for extra tools, and Lamplighter's own workflows. Upstream never edits them, so they never conflict.
2. **Edits to ARTEX's files are hooks**: the smallest change that connects a new file (a route, a menu entry, a registry line). Each hook is listed in `docs/LAMPLIGHTER.md` with its file and reason; after a merge, that list is what to check.
3. **Hide or unregister, do not delete** files upstream still edits.
4. **Settings before files**: turn workflows off in GitHub's settings; connect SearXNG and ntfy through ARTEX's own custom-tool and webhook features.

Every later choice then stays an addition or a setting: stop merging upstream, add ScopeSentry, swap a tier's model, move hosts, add a tool. The only choice that could not be undone, a clean break from ARTEX's history, is not taken.

## 4. Phase 0: fork and brand, on this computer

This computer: Apple M5 Pro, 48 GB memory, Docker 29.7.2, LM Studio serving on port 1234 (`qwen3.5-9b`, `gemma-4-e4b`), Ollama installed but not running. Go and a PostgreSQL client are not installed and are not needed for the Docker setup.

### Repository

1. **Done 2026-11-22.** The owner ran `git init` and `gh repo create AES256Afro/lamplighter --private --source . --remote origin` in `~/Projects/Lamplighter`.
2. **Done 2026-11-22.** ARTEX added as `upstream` with pushes disabled (`git remote set-url --push upstream DISABLED`); `main` started from `upstream/main` at `94757c5` (1,343 commits) and pushed to `origin`. ARTEX's tags were not pushed: a `v*` tag would start the `release` workflow.
3. GitHub's fork button would have made a public fork; this keeps the shared history in a private repository.
4. Turn off in the repository's settings: `bot` (a triage bot that needs `DEEPSEEK_API_KEY` and answers as BaaRai's project) and `release` (its last step requires a publicly pullable image): `gh workflow disable bot`, `gh workflow disable release`. `ci` stays on; it ran on the first push.
5. Mirror `github.com/BaaRai/Norma` (the agent SDK, Apache-2.0, imported by 137 files) into a private `AES256Afro/norma-mirror`. The build keeps upstream's `replace` line; switch to the mirror only if BaaRai/Norma disappears.

### Patch set

| # | Change | Files |
| --- | --- | --- |
| 1 | Name and copyright | `web/src/config/app-config.ts` |
| 2 | Logo | `web/public/logo.svg`, `logo.png`; `alt` text in `app-sidebar.tsx`, `(auth)/setup/page.tsx`, `(auth)/login/page.tsx` |
| 3 | Login and setup wording; the read-only username field's shown value. The request keeps sending `ARTEX`, which `server/auth.go:648` requires | `(auth)/login/page.tsx`, `(auth)/setup/page.tsx`, `sidebar/change-password-dialog.tsx` |
| 4 | Terms of use: Lamplighter's, crediting ARTEX and its authors | `(auth)/login/page.tsx` |
| 5 | "Lamplighter is built on ARTEX (github.com/BaaRai/ARTEX), modified from 2026-11-22. AGPL-3.0" (AGPL-3.0 section 5(a)) | `README.md`, new `docs/LAMPLIGHTER.md` |
| 6 | DingTalk, Feishu, WeCom removed from the page's channel list; the server's registry is left alone (four test files use those kinds) | `system/notify/_components/channel-fields.ts` (lines 10-12) and its picker |
| 7 | English only: `LOCALES` lists English, `detectLocale()` returns `"en"`; dictionaries stay | `web/src/i18n/index.ts` |
| 8 | New model profiles default to the OpenAI format | `system/llm/page.tsx:339` |
| 9 | Update banner reads "Upstream ARTEX {version} is available"; the check stays opt-in and pointed at BaaRai/ARTEX | `_components/main-content.tsx:61` |
| 10 | Browser extension's name and title | `extension/manifest.json`, `popup.html` |
| 11 | `Dockerfile.lamplighter`: `FROM` the ARTEX build, adding Impacket, NetExec, naabu, tlsx, gau, Opengrep and testssl.sh (section 8) | new file; `docker-compose.lamplighter.yml` points at it |

### Run it

1. `.env` (git-ignored):
   ```
   POSTGRES_PASSWORD=<openssl rand -base64 24>
   ARTEX_BIND_ADDR=127.0.0.1
   ARTEX_LLM_PRIVATE_ENDPOINTS=host.docker.internal:1234,host.docker.internal:11434
   ARTEX_NOISE_PROFILE=quiet
   ANTHROPIC_API_KEY=
   OPENAI_API_KEY=
   ```
2. `docker compose -f docker-compose.yml -f docker-compose.lamplighter.yml up -d --build`; open http://localhost:8787; setup token from the `artex` container's log.
3. Model profile: format OpenAI, `http://host.docker.internal:1234/v1`, no key, `qwen3.5-9b`. Workers per task: 1 or 2.
4. First target: OWASP Juice Shop (`bkimminich/juice-shop`) in Docker on this computer.
5. Back up `keys/` with the database (`scripts/backup.sh --with-data`).

**Done when** a task against Juice Shop records a finding bound to captured traffic, with no hosted key set, and `go test ./...` (in a `golang:1.26.11` container) and `scripts/verify.sh` pass.

Scope rule: only targets the owner owns or has written permission to test.

## 5. Phase 1: model tiers

### What ARTEX already has

- **Profiles** in four formats: Anthropic, OpenAI, OpenAI Responses, Ollama. Any OpenAI-compatible server (LM Studio, Unsloth Studio, vLLM, llama.cpp) works through the OpenAI format; the ↻ button loads a server's model list.
- **A model per agent**: System → Agents binds an agent to a profile. The lookup is agent binding, then the task's chain, then the global default (`server/task_llm.go`, `db/config.go` `SetAgentLLMProfile`).
- **Failover**: a task's chain of profiles, with health tracking that skips a failing one (`llmpool/`).
- **Worker rotation**: workers alternate across the chain's profiles.

### What Lamplighter adds

1. **Tier presets.** Three tiers, each set to a profile once:

   | Tier | Model | Agents bound to it |
   | --- | --- | --- |
   | Frontier | A hosted API, such as Claude | Planner, goal decomposition, main agent |
   | Local, strong | About 30B parameters at 4-bit (about 18-20 GB), on this computer or Big Box | Workers, retester |
   | Local, fast | 4B to 9B (already in LM Studio) | Reporter, side questions |

   A page that writes the bindings ARTEX already stores, plus a fallback order (a local tier falls back to frontier when its server is down). New page and route; one menu hook.
2. **Find models.** One button checks, in order: this computer's LM Studio (`:1234/v1/models`) and Ollama (`:11434/api/tags`); `host.docker.internal` on the same ports, which is Big Box's Ollama when Lamplighter runs under BoxPilot; and each address the owner adds for another server on the network (Unsloth Studio, vLLM, a second machine). It lists what it finds and makes profiles on request. It only checks addresses it is given or these fixed ones; it never sweeps the network.
3. **Escalation.** A worker step on a local tier that ends with nothing written back (no fact, asset or finding) is queued once more, pinned to the frontier tier, and the step records why. A hook where a worker's run ends; the rule lives in a new file.

The task in the owner's screenshot used 1.3M input and 96k output tokens, most of them by workers. Workers on local models remove most of that cost; escalation covers the steps they cannot finish.

**Done when** one task runs its planner on Claude and its workers locally, and a deliberately failed local step finishes on Claude.

## 6. Phase 2: Big Box, through BoxPilot

1. **A BoxPilot app** (`boxpilot/lamplighter.yaml`, schema version 2, validated the way Porchlight's is): Lamplighter's image with its own PostgreSQL, `defaultExposure: tailnet`, `extraHosts: ["host.docker.internal:host-gateway"]`, a connection to the `ollama` app.
2. **Ports.** ARTEX's 8787 is BoxPilot's own port. Taken in the catalog: 4747 (Porchlight), 8088 (Open WebUI), 8089 (SearXNG), 8115 (AnythingLLM), 8420 (LLMCoach), 8790 (BaselineWatch), 8797 (TheySpy), 11434 (Ollama), 5432 (PostgreSQL). Pick two free ports for the page and the recording proxy.
   Chosen 2026-11-23: 8791 for the page and 8792 for the proxy, on 127.0.0.1 only. By then the catalog had 176 manifests, and 8795, 8796 and 8798 were taken too (docs/LAMPLIGHTER.md, "Big Box").
3. **Models.** BoxPilot's `ollama` and `open-webui` apps declare `modelRunner: ollama` and publish port 11434. BoxPilot has no discovery API for apps (its manifest `connections` are labels), so Find models checks `host.docker.internal:11434`.
4. **Search.** SearXNG on Big Box as an ARTEX custom HTTP tool (System → Tools), calling its JSON search. Configuration only.
5. **Alerts.** ntfy on Big Box through ARTEX's generic webhook notifier. Configuration only.
6. **Archives.** BoxPilot's MinIO as the S3 store, if task archives outgrow the disk.
7. **With a GPU and a public address**: hashcat, and a self-hosted interactsh (section 8).

**Done when** Lamplighter runs on Big Box and a task's workers use Big Box's models.

## 7. Phase 3: the Porchlight bridge

- Porchlight exports a JSON file: each proven domain, when its ownership was last verified, and the hosts its monitor has seen. A Porchlight change, under its invariants.
- Lamplighter imports it on its Asset Sync page, beside ScopeSentry, using `server/sync_scopesentry.go` (513 lines) as the pattern, in new files.
- No code passes between them and no token is shared.

**Done when** a task's scope comes from Porchlight's export alone.

## 8. Tools to add

Each runs as its own program, so each keeps its own licence. Licences read from each repository on 2026-11-22. None is in ARTEX's image today.

| Project | Adds | Licence | When |
| --- | --- | --- | --- |
| Impacket, NetExec | Windows and Active Directory testing over SMB, LDAP and Kerberos; ARTEX's own demo uses Impacket's psexec and secretsdump | Impacket's (Apache 1.1 based); BSD-2-Clause | Phase 0 |
| naabu, tlsx | Fast port discovery; TLS facts | MIT | Phase 0 |
| gau | Past URLs from web archives | MIT | Phase 0 |
| Opengrep | Flaws in source code, for the codeaudit skill | LGPL-2.1 | Phase 0 |
| testssl.sh | Thorough TLS configuration checks | GPL-2.0 | Phase 0 |
| hashcat | Cracking captured hashes; needs a GPU to be fast | MIT | Phase 2 |
| interactsh, self-hosted | Callbacks that prove blind SSRF, XSS and code execution. Without it nuclei uses ProjectDiscovery's public servers. Needs a domain and a public address | MIT | Phase 2 |
| OWASP ZAP | Active scanner and JavaScript-aware spider, by API | Apache-2.0 | Later |
| Metasploit Framework | Exploit modules | BSD-3-Clause | Later |
| BloodHound CE | Active Directory attack-path graphs | Apache-2.0 | Later |
| Greenbone OpenVAS | Known-vulnerability scanning across networks | GPL-2.0 | Later |
| GhidraMCP | Ghidra for the rea skill, over MCP | Apache-2.0 | Later |
| MobSF | Android and iOS app analysis | GPL-3.0 | Later |

To read for ideas: Strix (Apache-2.0) and Shannon (AGPL-3.0), other open-source AI penetration-testing agents.

Copying code into Lamplighter: MIT, BSD, Apache-2.0, LGPL, GPL-3.0 and AGPL-3.0 code may be copied in; GPL-2.0-only code may not (its programs can still run beside Lamplighter).

## 9. ScopeSentry

- **What it is**: a server, Go scan nodes and a Vue page over MongoDB and Redis, discovering and watching assets across many targets continuously, with plugins and several scan nodes.
- **Licence**: no LICENSE file; its README states AGPL-3.0 with added terms. Commercial use needs a separate licence, and companies, organisations and for-profit entities must obtain one before using, distributing or modifying it. Individuals and non-profits may use it free. Its compose file pulls prebuilt images from Docker Hub, and its plugin search calls `api.scope-sentry.top`.
- **Decision: not at the start.** Lamplighter's tasks already run bbot, subfinder, httpx, katana and nuclei; Porchlight's monitor already watches the owner's domains. ScopeSentry pays off with many targets watched around the clock across scan nodes.
- **The path doesn't change**: Lamplighter keeps ARTEX's ScopeSentry sync, so adding it later is configuration. If it is ever used for paid work through a business, its commercial licence applies.

## 10. Keeping up with upstream

1. Weekly: `git fetch upstream && git merge upstream/main`; resolve against `docs/LAMPLIGHTER.md`; run the tests; rebuild. Migrations run on start; back up first.
2. A Lamplighter workflow that opens a pull request merging `upstream/main` each week, so CI runs on the merge first. A new file; no conflicts.
3. When upstream raises norma's version, update `norma-mirror`.

## 11. Licence obligations

A reading of the licences, not legal advice.

- Keep `LICENSE` and the copyright notices; state the modification and its date (patch 5).
- While only the owner uses it, nothing has to be published. If others use a modified Lamplighter over a network, they must be offered its source (AGPL-3.0 section 13).
- ARTEX code cannot move into Porchlight unless Porchlight takes AGPL-3.0. Porchlight's code may go into Lamplighter; the owner holds its copyright.
- nmap in the image: Nmap Public Source License, free to use, with conditions on shipping it inside a commercial product.

## 12. Later

ScopeSentry; the heavier tools in section 8; a worker model trained by LLMCoach on Big Box from Lamplighter's recorded worker sessions; Lamplighter's logo from Porchlight's brand work; publishing.

## 13. Phase 4: Windows

Added 2026-11-22 at the owner's request: Lamplighter should eventually run on Windows, not only on macOS and Linux.

### What ARTEX has today

- **Native build.** `build.sh` and the `release` workflow build `artex.exe` for windows/amd64, and `start.bat` relaunches it after a crash.
- **What the native build lacks.** Agent processes are not isolated outside Unix: `server/execpriv_other.go` (`//go:build !unix`) stubs out the privilege drop and fails closed if it is turned on. Environment sealing is Linux-only (`server/envseal_other.go`, `//go:build !linux`). The scanner toolchain (nuclei, httpx, subfinder, katana, ffuf, dalfox, sqlmap, bbot, Playwright, and Lamplighter's additions) exists only in the Docker image.
- **Docker.** The images are Linux images. `Dockerfile` and `Dockerfile.lamplighter` pin digests for amd64 and arm64, so an x86 Windows PC builds the same image as this computer.
- **Line endings.** `.gitattributes` keeps `*.sh` at LF and `*.bat` at CRLF, so a checkout on Windows does not break `start.sh` inside the image.

### The route

Docker Desktop on Windows 11 with the WSL2 backend, running the same `docker compose -f docker-compose.yml -f docker-compose.lamplighter.yml up -d --build`. That keeps isolation and the toolchain, which the native `artex.exe` does not have. The native build stays available but is not the supported way to run Lamplighter.

### To check on a Windows PC

Step by step, for the owner's PC blackbox: `docs/HANDOFF-WINDOWS.md`. It clones inside WSL rather than with Git for Windows, so file permissions and LF line endings hold.

1. Clone with Git for Windows; confirm `start.sh` and `scripts/*.sh` stay LF (`git ls-files --eol`).
2. Build and start under Docker Desktop; open http://localhost:8787.
3. Models on that PC: LM Studio or Ollama for Windows on ports 1234 and 11434, reached as `host.docker.internal`, which Docker Desktop provides on Windows as on macOS. Find models (section 5) checks those addresses already.
4. `scripts/backup.sh` is a shell script: run it from WSL or Git Bash, or add a PowerShell equivalent as a new file.
5. A task against Juice Shop in Docker on that PC, as in Phase 0.

**Done when** a task started on a Windows 11 PC under Docker Desktop records a finding bound to captured traffic, with its workers on a model running on that PC or on the network.
