# Using Lamplighter

A plain-language guide to running a test with Lamplighter, from opening the page to reading what it found. For how the fork is built and what it changes in ARTEX, see `docs/LAMPLIGHTER.md`; for the plan behind it, `docs/LAMPLIGHTER-PLAN.md`.

## What Lamplighter does

You give Lamplighter a target and a goal, such as "find and prove one injection flaw on the shop". A **planner**, a language model, breaks the goal into small steps. **Workers**, also language models, carry out those steps with real tools (a shell, nmap, nuclei, sqlmap and others) and write down what they learn. The planner reads that, decides the next steps, and stops when the goal is proven, ruled out, or out of budget.

Every request a worker sends through Lamplighter's recording proxy is kept, so a finding can show the exact request and response that prove it.

Lamplighter is built on [ARTEX](https://github.com/BaaRai/ARTEX) (AGPL-3.0). Most of what you see on screen is ARTEX's; Lamplighter adds model tiers, cost and loop guards, the Porchlight scope import, and packaging for Big Box and Windows.

> **Test only what you own or have written permission to test.** Lamplighter acts: it scans, sends attack payloads and runs commands. Pointed at someone else's system, that is an attack. Start with OWASP Juice Shop running on your own computer.

## Words you will see

| Word | What it means |
| --- | --- |
| **Task** | One test: a description, a goal and the scope it may touch. It runs until the goal is met or it stops |
| **Goal** | What counts as success, for example "prove one SQL injection" |
| **Intent** | One small step the planner hands to a worker, such as "request /rest/products/search with a quote in q" |
| **Planner** | The model that decides which intents to send next |
| **Worker** | A model that takes one intent, runs tools, and writes back facts, assets or findings |
| **Main agent** | The model you talk to in Chat |
| **Finding** | A vulnerability, with a severity, a status and, ideally, captured traffic as proof |
| **Asset** | Something that exists: a domain, subdomain, IP, service, app or endpoint |
| **Company** | A group of assets that belong together. A task's scope is a company's assets |
| **Traffic** | The HTTP requests and responses the recording proxy kept |
| **Profile** | One model Lamplighter can use: its format, address, model name and context size |
| **Tier** | Lamplighter's grouping of profiles: frontier, local strong, local fast |

## Where to open it

| Where it runs | Address |
| --- | --- |
| This Mac (Docker) | http://localhost:8787 |
| Big Box (BoxPilot) | `https://<Big Box's tailnet name>:8791`, from the app's sheet in BoxPilot |
| blackbox (Windows) | http://localhost:8787 in a Windows browser |

The first time, the page asks for a **setup token** and then a password. The token is printed in Lamplighter's log ("Setup token for the /setup page"): `docker compose … logs artex` on the Mac or blackbox, the app's Logs in BoxPilot. Every copy has its own database, so settings and tasks made on one computer don't appear on another.

## First-time setup

Do these once per copy, in this order.

1. **Turn on traffic capture.** System Settings → **Traffic capture** and **Automatic agent traffic binding**. Both are off by default; without them, no finding carries proof.
2. **Keep the noise low.** System Settings → **Target noise** → Quiet: at most 2 requests a second to any one host from Lamplighter's own tools.
3. **Add models.** System → **Model tiers** → **Find models**. It looks for LM Studio and Ollama on this computer and on the host Docker runs on, plus any address you add, and offers to make a profile for each model it finds. Set each profile's context size to what the model is loaded with (64 for 64K tokens in LM Studio; 32 for the 32K Ollama variants on Big Box).
4. **Choose the tiers.** On the same page:
   - **Local, strong**: your 9B model. Runs the workers and the retester, which do most of the work.
   - **Local, fast**: your 4B model. Writes reports and answers side questions.
   - **Frontier**: a hosted model such as Claude, if you have a key. Runs the planner, goal decomposition and the main agent. With no frontier profile, the strong local model plans too.
   - **Hosted tokens per task**: 1,000,000 caps what one task may spend on the hosted model. Local tokens don't count.
5. **Optional:** notifications (System → Notifications), web search (System Settings → Web search, or a SearXNG tool on Big Box). The Big Box steps are in `docs/LAMPLIGHTER.md`, "Big Box (Phase 2)".

## Your first test

### 1. Give it a target

Start Juice Shop next to Lamplighter, on the same Docker network:

```bash
docker run -d --name juice-shop --network lamplighter_default bkimminich/juice-shop
```

(The network is named after the folder Lamplighter is in, plus `_default`; `docker network ls` lists it.) Lamplighter reaches it at `http://juice-shop:3000`.

### 2. Give it a scope

A task linked to a company explores only that company's assets. Scope rules name domains or address ranges.

- **For Juice Shop:** skip this step. Leave the company empty and name the target in the task's description.
- **For your own domains:** export the scope from Porchlight (Domains → **Export scope…**) and import the file in Asset Sync → **Porchlight**. Only domains Porchlight has proven you own are in that file, so the scope can't include anything else. Re-import after you add a domain in Porchlight; importing never deletes.

### 3. Create the task

Tasks → **New task**:

| Field | What to put |
| --- | --- |
| Name | Optional; something you will recognise later |
| Description | What the target is: "OWASP Juice Shop at http://juice-shop:3000, a deliberately vulnerable shop running locally" |
| Goal | One narrow, checkable outcome: "Prove one SQL injection, with the request and response that show it" |
| Linked company asset scope | Empty for Juice Shop; the company from step 2 for your domains |
| LLM config chain | Leave it; the tiers decide. Turn on multi-LLM worker rotation only if you have several worker models |

Narrow goals finish faster and cost less than "find everything".

### 4. Watch it

Open the task. The tabs you will use most:

| Tab | What it shows |
| --- | --- |
| **Sessions** | Each model's conversation: the planner, each worker and every tool call with its output |
| **Overview** | Progress against the goal, spend, and the planner's heartbeat |
| **Exploration graph** | Goal → intents → facts → findings, and how each led to the next |
| **Findings** | What this task found |
| **Asset coverage** | Which in-scope assets have been tested and which haven't |
| **Interception approval** | Tool calls waiting for your yes or no |
| **Report** | A write-up of the task |

**Pause** (top right) stops new steps; resume it later from the same place.

### 5. Read the findings

Findings (sidebar) lists every task's findings by severity. Open one to see its description, the asset, and **Traffic evidence**: the bound requests and responses. A finding is only as good as its evidence; one with none is a lead, not a proof.

- **Status:** Pending, Confirmed, Fixed and so on. Set it as you review.
- **Retest:** after a fix, the retester repeats the proof and records Still reproducible, Fixed or Cannot confirm.
- **Deepen:** asks for more work on that finding.

## Talking to it

- **Chat** (sidebar): a conversation with the main agent. Type `@` to point at a finding, asset or record. It can suggest new directions to the planner.
- **Side question** (in a task's Sessions tab): ask about the task without interrupting it, for example "what has been tried on the login page?".

## Staying in control

- **Interception Rules** (System): make a kind of tool call wait for your approval. Rules match a string, a regular expression or the start of a command (for example `["sqlmap"]`).
- **Approval Records**: every decision, and who made it: you, a rule, the model or the system. Pending ones also show as a badge in the sidebar.
- **Asset Interception**: refuse destinations outright.
- **Budgets**: the hosted-token cap per task (Model tiers); ARTEX's own token and turn budgets (`.env`) count local tokens too.

Lamplighter adds two guards of its own:

- **Repeat guard**: a worker that makes the same call more than 8 times in a row is stopped, and its step ends.
- **Escalation**: a step a local model finished without writing anything back is tried once more on the frontier tier. It spends hosted tokens without asking, within the cap.

**Hosted models can decline.** Claude's API refuses some offensive-security requests under Anthropic's usage policy, with `category: "cyber"`. When that happens Lamplighter records the refusal; pause the task and decide. Anthropic's Cyber Verification Program is the route for legitimate security testing with Claude; otherwise run the task on local models only (leave the frontier tier empty).

## The other pages

| Page | Use it for |
| --- | --- |
| Dashboard | Totals across tasks |
| Traffic | Every recorded request: filter, search, replay one, link one to a finding |
| Tool Execution | Every command the agents ran, with output |
| LLM Recording | Every model call, with tokens and cost |
| Assets | Companies, their scope, and the asset graph |
| Asset Sync | Import scope from Porchlight or ScopeSentry |
| Workspace | Files the agents wrote |
| LLM, Agent | Profiles, and which agent uses which profile (Model tiers sets these for you) |
| MCP, Skill, Tools | Extra tools and playbooks the agents can use |
| Logs | The server's own log |

## Keeping it safe

- It listens on 127.0.0.1 on the Mac and blackbox, and on the tailnet only on Big Box. Keep it that way: anyone who reaches the page can make it attack things.
- API keys go in System → LLM, typed by you; never in `.env`, a file or a chat.
- **Back up** the database, `data/` and `keys/` together: `scripts/backup.sh --with-data`, then `tar -czf backups/lamplighter-keys-$(date +%Y%m%d-%H%M%S).tar.gz keys`. Without `keys/secret.key`, stored API keys can't be read back.

## When something goes wrong

| What you see | What to do |
| --- | --- |
| A finding has no traffic | Traffic capture or Automatic agent traffic binding is off (System Settings) |
| Find models finds nothing | The model server isn't reachable from Docker. Check its address is in `ARTEX_LLM_PRIVATE_ENDPOINTS` and, for LM Studio on another machine, that "Serve on Local Network" is on |
| The model forgets or rambles mid-task | Its context is too small or the profile's context size is wrong. Load the model with 64K (LM Studio) or use the 32K variant (Ollama) and set the profile to match |
| A worker keeps doing the same thing | The repeat guard ends it after 8 identical calls; narrow the goal |
| Requests to Juice Shop's `/ftp` fail with 502 | Juice Shop sends 12 bytes fewer than it declares there, and the recording proxy refuses it. Pick another part of the shop |
| "Claude refused … cyber" | See "Hosted models can decline" above |
| A task stopped early | Look at Overview for the budget or cap it reached |

## More

- `docs/GUIDE.md` is this guide.
- `docs/LAMPLIGHTER.md`: every change Lamplighter makes to ARTEX, settings, measurements, and the Big Box steps.
- `docs/HANDOFF-WINDOWS.md`: running it on Windows.
- ARTEX's `README.md`: the full reference for its features and environment variables.
