# Lamplighter on Windows: handoff for blackbox

Phase 4 of `docs/LAMPLIGHTER-PLAN.md` (section 13), carried out on the owner's Windows PC, blackbox. Written 2026-11-23 against `main` at `03a09a4`.

The route is the plan's: Docker Desktop with the WSL2 backend, running the same images as on the Mac. The native `artex.exe` exists but lacks process isolation and the scanner toolchain, so it is not used.

**Done when** a task started on blackbox records a finding bound to captured traffic, with its workers on a model running on blackbox or elsewhere on the owner's network.

## 0. Have these ready before starting

Everything the owner has to do in person, gathered up front so the rest can run without stopping:

| Needed | Why | Who |
| --- | --- | --- |
| Windows 11, an administrator account, one reboot | WSL2 and Docker Desktop install with admin rights | Owner |
| About 40 GB free on the drive that holds WSL's disk | ARTEX's image is 7.98 GB and Lamplighter's 8.97 GB on the Mac (they share layers), plus the build cache and PostgreSQL | Owner |
| Signing in to GitHub (`gh auth login`, browser) | `AES256Afro/lamplighter` is private | Owner |
| LM Studio for Windows, with the same models as the Mac | Local tiers: Qwen 3.5 9B uncensored (strong) and a Qwen 4B uncensored (fast). The owner's rule: no 27B or larger model until a video card and more memory are added | Owner downloads; Claude may load them |
| Lamplighter's first sign-in (the setup token from the log, then a password) | Claims the admin account | Owner |
| The Claude API key, if the frontier tier is wanted | Typed by the owner into System → LLM, never into a file or a chat | Owner |

## 1. Install WSL2, Docker Desktop and LM Studio

In PowerShell as administrator:

```powershell
wsl --install -d Ubuntu-24.04
```

Reboot, then finish Ubuntu's first start (a Linux user name and password).

- **Docker Desktop for Windows:** Settings → General → "Use the WSL 2 based engine" on; Settings → Resources → WSL integration → on for Ubuntu-24.04.
- **LM Studio for Windows:** download the two models, then Developer → start the server on port 1234.

## 2. Clone inside WSL, not on `C:`

Open the Ubuntu-24.04 terminal. The clone must live in WSL's own disk (`~`), not under `/mnt/c`:

- Lamplighter writes `keys/` and its traffic files as owner-only (0600, folders 0700). On a Windows drive seen through WSL those permissions do not hold.
- Docker builds from WSL's disk much faster than from `/mnt/c`.
- Scripts keep their LF line endings.

```bash
sudo apt update && sudo apt install -y git gh openssl
gh auth login
gh repo clone AES256Afro/lamplighter ~/lamplighter
cd ~/lamplighter
git remote add upstream https://github.com/BaaRai/ARTEX.git
git remote set-url --push upstream DISABLED
git ls-files --eol -- '*.sh' | grep -v 'w/lf' || echo "all shell scripts are LF"
```

If `apt` has no `gh`, install it from GitHub's own package repository (cli.github.com).

## 3. Configure `.env`

```bash
cp .env.example .env
sed -i "s|^POSTGRES_PASSWORD=.*|POSTGRES_PASSWORD=$(openssl rand -hex 24)|" .env
sed -i "s|^ARTEX_BIND_ADDR=.*|ARTEX_BIND_ADDR=127.0.0.1|" .env
sed -i "s|^ARTEX_LLM_PRIVATE_ENDPOINTS=.*|ARTEX_LLM_PRIVATE_ENDPOINTS=host.docker.internal:1234,host.docker.internal:11434|" .env
grep -q '^ARTEX_NOISE_PROFILE=' .env || echo 'ARTEX_NOISE_PROFILE=quiet' >> .env
```

Leave `ANTHROPIC_API_KEY` and `OPENAI_API_KEY` empty. A key belongs in a profile, typed on the page.

## 4. Check the model server is reachable before building

```bash
curl -s http://host.docker.internal:1234/v1/models | head -c 300; echo
docker run --rm curlimages/curl -s http://host.docker.internal:1234/v1/models | head -c 300; echo
```

Both should list the two Qwen models. If the second fails:

1. In LM Studio, turn on "Serve on Local Network".
2. Allow port 1234 in Windows Defender Firewall for **private networks only**.
3. Try again.

## 5. Build and start

```bash
docker compose -f docker-compose.yml -f docker-compose.lamplighter.yml up -d --build
docker compose -f docker-compose.yml -f docker-compose.lamplighter.yml logs artex | grep "Setup token"
```

- The first build fetches the scanners and builds NetExec with a Rust toolchain, so it takes a while.
- Open http://localhost:8787 in a Windows browser. The owner enters the setup token and sets the password.
- Once Phase 2 has published the private image `ghcr.io/aes256afro/lamplighter` (amd64), pulling it can replace the build. That needs `docker login ghcr.io` with a token that can read packages, which the owner types.

## 6. Settings on the page

1. **System → Settings:** turn on **traffic capture** and **agent traffic binding**. Both are off by default, and without them no finding carries captured traffic.
2. **Context length:** in a Windows terminal, load each model with a larger context, for example `lms load <model> -c 65536`, and give its profile `context_window_k` 64.
3. **System → Model tiers → Find models:** it checks `host.docker.internal:1234` and `:11434`. Make profiles for the two Qwen models.
4. **Tiers:**
   - Local, strong = Qwen 3.5 9B
   - Local, fast = Qwen 4B
   - Frontier = Claude Sonnet 5.5, if the owner added the key
   - Hosted-token cap: 1,000,000 tokens per task
5. **Models elsewhere** (Big Box's Ollama, or LM Studio on the Mac over the tailnet): add the address in Find models and to `ARTEX_LLM_PRIVATE_ENDPOINTS`, then restart. Tailnet addresses are in 100.64.0.0/10, which ARTEX treats as private.

## 7. The test: Juice Shop on blackbox

```bash
docker network ls | grep _default
docker run -d --name juice-shop --network lamplighter_default bkimminich/juice-shop
```

The network is `<folder>_default`, so `lamplighter_default` for a clone at `~/lamplighter`. Start a task whose target is `http://juice-shop:3000`, the address the Mac's run used, with a narrow goal such as proving one injection flaw.

Done when the task records a finding with captured traffic bound to it, and the task's sessions show the workers on the local model.

Scope: only Juice Shop on blackbox, or something else the owner owns.

## 8. Back up

Inside WSL:

```bash
scripts/backup.sh --with-data
tar -czf backups/lamplighter-keys-$(date +%Y%m%d-%H%M%S).tar.gz keys
```

`backup.sh` does not include `keys/`, whose `secret.key` decrypts stored API keys; the second line does. From Windows Explorer the files are under `\\wsl$\Ubuntu-24.04\home\<user>\lamplighter\backups`.

## 9. Record the result

On a branch `lamplighter/windows-phase-4`, add a "Windows (Phase 4)" section to `docs/LAMPLIGHTER.md` and open a PR to `main`. Record:

- Windows build, Docker Desktop and WSL versions;
- build time and image size;
- where each model ran;
- the Juice Shop task and its finding;
- what was not verified.

Never push to `upstream`, and never push ARTEX's tags.

## 10. Keeping it current

`git pull` on `main`, then step 5's `up -d --build`, with a backup first (migrations run on start). Upstream merges happen on GitHub through the weekly workflow's PRs; blackbox only pulls `main`.

## When something goes wrong

| Symptom | Cause and fix |
| --- | --- |
| Permission errors on `keys/` or `data/` | The clone is under `/mnt/c`. Clone again inside `~` |
| A script fails with `$'\r': command not found` | The clone was made by Git for Windows with CRLF conversion. Clone again inside WSL |
| The build is killed or the machine stalls | WSL2 has too little memory. Set `%UserProfile%\.wslconfig` to `[wsl2]` and `memory=16GB` (or what the PC can spare), then `wsl --shutdown` |
| Out of disk during the build | `docker system df`, then `docker builder prune`. Grow the disk in Docker Desktop → Resources |
| Find models finds nothing | Step 4's checks: LM Studio's "Serve on Local Network", the firewall rule, `ARTEX_LLM_PRIVATE_ENDPOINTS` |
| http://localhost:8787 doesn't open | `docker compose … ps`; port 8787 may be in use on Windows |

## Running this with Claude Code on blackbox

Run Claude Code inside the Ubuntu-24.04 terminal, in `~/lamplighter`, so it works on the Linux clone. Give it:

> Read `docs/HANDOFF-WINDOWS.md` and section 13 of `docs/LAMPLIGHTER-PLAN.md`, then carry out Phase 4 on this PC. First list everything you need from me (sections 0 and 1), then do the rest without stopping. Record the result as section 9 says, on a branch with a pull request.
