#!/usr/bin/env bash
# Check that Lamplighter's hooks into ARTEX's files are still in place.
#
# Usage: scripts/lamplighter-hooks.sh
#
# Run it after every merge of upstream/main. Each check below matches a row of
# the hook table in docs/LAMPLIGHTER.md; when a hook changes, change both. It
# also checks that every logo and icon file is still Lamplighter's lantern, and
# that no file has gained a new logo-like name: upstream added logo.webp on
# 2026-11-08 and it merged without a conflict, carrying ARTEX's logo.
# Exit status: 0 when every check passes, 1 otherwise.
set -uo pipefail
cd "$(dirname "$0")/.." || exit 2

FAILED=0
pass() { printf 'ok    %s\n' "$1"; }
fail() { printf 'FAIL  %s\n' "$1"; FAILED=1; }

# has FILE STRING [ROW]: FILE contains STRING literally.
has() {
  if [ ! -f "$1" ]; then
    fail "$1: file missing (wanted: $2)"
  elif grep -qF -- "$2" "$1"; then
    pass "$1: $2"
  else
    fail "$1: missing: $2"
  fi
}

# count FILE STRING N: FILE contains STRING exactly N times (one per line).
count() {
  local got
  if [ ! -f "$1" ]; then
    fail "$1: file missing (wanted $3 of: $2)"
    return
  fi
  got=$(grep -cF -- "$2" "$1")
  if [ "$got" = "$3" ]; then
    pass "$1: $3 x $2"
  else
    fail "$1: $got x $2, want $3"
  fi
}

# Patch 1
has web/src/config/app-config.ts 'name: "Lamplighter"'
has web/src/config/app-config.ts 'title: "Lamplighter — Autonomous Penetration Testing Console"'
# Patch 2: alt text inside upstream's <picture>
for f in "web/src/app/(main)/_components/sidebar/app-sidebar.tsx" "web/src/app/(auth)/setup/page.tsx" "web/src/app/(auth)/login/page.tsx"; do
  has "$f" 'alt="Lamplighter"'
done
# Patches 3 and 4
has "web/src/app/(auth)/login/page.tsx" 'continue using Lamplighter'
has "web/src/app/(auth)/login/page.tsx" 'value="Lamplighter" readOnly'
has "web/src/app/(auth)/login/page.tsx" 'api.login("ARTEX", password)'
has "web/src/app/(auth)/login/page.tsx" '"Lamplighter Terms of Use and Disclaimer"'
has "web/src/app/(auth)/login/page.tsx" 'This software (Lamplighter) is built on ARTEX (github.com/BaaRai/ARTEX)'
has "web/src/app/(auth)/setup/page.tsx" 'First time using Lamplighter?'
has "web/src/app/(main)/_components/sidebar/change-password-dialog.tsx" '<b>Lamplighter</b>'
has web/src/lib/auth.ts 'username === "ARTEX" ? "Lamplighter"'
has web/src/hooks/use-current-user.ts 'name: "Lamplighter"'
# Patch 5
has README.md 'Lamplighter is built on ARTEX (github.com/BaaRai/ARTEX), modified from 2026-11-22. AGPL-3.0.'
# Patch 6
has "web/src/app/(main)/system/notify/page.tsx" 'from "@/lamplighter/notify-kinds"'
has "web/src/app/(main)/system/notify/page.tsx" 'shownNotifyKinds(meta?.kinds ?? []).map'
has "web/src/app/(main)/system/notify/page.tsx" 'Push findings to a webhook, Telegram or email'
# Patch 7
has web/src/i18n/index.ts '// { code: "tr", label: "Türkçe" },'
has web/src/i18n/index.ts '// { code: "zh-CN", label: "简体中文" },'
has web/scripts/i18n.test.mjs 'Lamplighter lists English only and always detects it'
# Patch 8
has "web/src/app/(main)/system/llm/page.tsx" 'React.useState<ProfileFormat>("openai")'
# Patch 9
has "web/src/app/(main)/_components/main-content.tsx" 'Upstream ARTEX ${latest} is available'
# Patch 10
has extension/manifest.json '"name": "Lamplighter Traffic Capture"'
has extension/popup.html '<h1>Lamplighter Traffic Capture</h1>'
has extension/background.js 'Set the Lamplighter URL and token first.'
# Visible text outside the plan's table
has "web/src/app/(main)/system/settings/noise-profile-card.tsx" 'requests Lamplighter itself sends'
has server/notify_api.go 'a Lamplighter notification channel'
has cmd/artex/main.go 'Lamplighter (ARTEX %s) backend listening'
# The demo's visible text (it is what the README screenshots show)
has web/src/lib/api.ts '# Lamplighter Penetration Test Report'
has web/src/lib/mock/data.ts 'User-Agent: Lamplighter-worker/1.0'
has "web/src/app/(main)/system/logs/page.tsx" 'Lamplighter v0.6.0 backend listening'
# Phase 1 and its follow-ups
has server/server.go 's.registerLamplighterRoutes(mux)'
has server/task_llm.go 'r.lamplighterOverride(ctx, sel)'
has server/task_llm.go 'r.lamplighterHostedGate(r.currentFor(ctx))'
has server/engine.go 'e.lamplighterEscalate('
has server/engine.go 'repeat := e.lamplighterRepeatGuard(t.Guard.Hooks(), label, taskEmit)'
# Every worker run goes through the guard: the steering hooks wrap it, the
# four Execute/ExecuteWithMessage calls take its context, and escalation is
# handed the guard (audit A-12).
has server/engine.go 'inner:  repeat,'
count server/engine.go '(repeat.run(workCtx), name, wTaskID' 4
has server/engine.go 'reason, wrote, err, taskEmit, repeat,'
has web/src/navigation/sidebar/sidebar-items.ts '...lamplighterSystemItems'
# Connection test offers the model no tools
has agent/provider.go 'DisableBackgroundTasks: true,'
# M1: root boundary and secret leaks
has server/workspace.go 'lamplighterWSWrite(cp, []byte(req.Content))'
has server/workspace.go 'lamplighterWSMkdir(cp)'
has server/workspace.go 'lamplighterWSRemove(cp)'
has server/workspace.go 'lamplighterSaveUpload(hdr, dest)'
has traffic/traffic.go 'lamplighterTightenIndexPerms(filepath.Join(dir, "_index"))'
has agent/capture.go 'shown := lamplighterRedactToolText(ev.ToolUse.Name, in)'
has agent/capture.go 'shown := lamplighterRedactToolText(toolNames[ev.ToolResult.ToolUseID], out)'
has server/server.go 'lamplighterConsoleHeaders(w.Header())'
has web/src/components/markdown.tsx '[image: {alt || src}]'
has scripts/backup.sh 'umask 077'
# M2: backups, restore and key rotation
has update.sh '. scripts/lamplighter-compose.sh'
has db/secrets.go 'lamplighterRekey(ctx, conn, box)'
has README.md 'scripts/lamplighter-restore.sh <timestamp|latest>'
has docs/OPS.md 'LAMPLIGHTER_SECRET_KEY_PREVIOUS'
# M3: approval gates that fail closed
has intercept/argv_compound.go 'command, ok := lamplighterShellCommand(toolName, input)'
has intercept/intercept.go 'unchecked = lamplighterUncheckedDecision(r, toolName, input)'
has intercept/intercept.go '!lamplighterAllowRefused(toolName, input)'
has intercept/closed_judge.go 'lamplighterExfiltrationDecision(by)'
has intercept/closed_judge.go '{QExfiltration, '
has intercept/closed_judge.go 'return "ask", "ask no_pentest_signal'
has guard/guard.go 'g.lamplighterTargetOnly(ctx, ev, cmd)'
has guard/guard.go 'intercept.IsLamplighterApprovalTool(ev.ToolName)'
has guard/guard.go 'g.interceptor.LamplighterMatchPersistence(ev.ToolName, ev.Input)'
has agent/toolrag.go '"save_task_credential": true, "list_task_credentials": true,'
has hardening/intercept-rules.sql '/proc/[^/\s"\\]+/environ'
# M4: sessions and network exposure
has server/auth.go 'if s.lamplighterSessionRevoked(token) {'
has server/auth.go 'if !lamplighterAuthBodyOK(r) {'
has server/auth.go 'if !s.lamplighterScopeAllows(tok, r) {'
has server/auth.go 'ip := lamplighterLimitKey(clientIP(r, s.trustedProxies))'
has server/server.go 'if origin := lamplighterCORSOrigin(r); origin != "" {'
has server/lamplighter_tiers.go 's.registerLamplighterSessionRoutes(mux)'
has traffic/socks5.go 'return lamplighterSOCKS5Remote(conn, hasUserPass)'
has notify/email.go 'lamplighterPlaintextAllowed(cfg, host)'
has install.sh '-p 127.0.0.1:5432:5432'
has dev.sh '-addr 127.0.0.1:8787'
has web/src/lib/auth.ts 'window.location.protocol === "https:" ? "; Secure" : ""'
has "web/src/app/(main)/_components/sidebar/nav-user.tsx" 'await signOut();'
has "web/src/app/(main)/_components/sidebar/account-switcher.tsx" 'await signOut();'
has "web/src/app/(main)/system/notify/_components/channel-fields.ts" 'key: "allow_plaintext"'
has extension/manifest.json '"optional_host_permissions"'
# M5: fork correctness
has llmrec/llmrec.go 'lamplighterNoteServed(ctx, r.prof)'
# M6: merge safety and supply chain
has .github/workflows/ci.yml '# Lamplighter (audit B-9): every job reads only.'
has .gitattributes 'web/src/components/exploration-graph.tsx diff'
# M7: data integrity and honest reports
has db/finding_traffic.go 'in.Severity = NormalizeSeverity(in.Severity)'
has report/report.go 'in.Findings, setAside = lamplighterTriage(in.Findings, in.Quality)'
has report/report.go 'b.WriteString(lamplighterExcludedSection(setAside))'
has report/report.go 'lamplighterRank(fs[i].Severity) < lamplighterRank(fs[j].Severity)'
has report/report.go 'lamplighterCodeBlock(f.PoC)'
has report/findings.go 'ri, rj := lamplighterRank(fs[i].Severity), lamplighterRank(fs[j].Severity)'
count report/findings.go 'lamplighterCodeBlock(e)' 2
has server/server.go 'findings, err := lamplighterReportFindings(t.Store)'
has server/server.go 'counts, err := lamplighterTaskAssetCounts(s.m.pg, taskID)'
has notify/notify.go 'severityRank[strings.ToLower(strings.TrimSpace(severity))]'
has db/task_archives.go '{"finding_retests", lamplighterArchiveRetestsQuery, []any{taskID}}'
has db/task_archives_restore.go 'lamplighterRestoreRetests(tx, remappedTables["finding_retests"])'
has db/asset_dsl.go 'IS DISTINCT FROM'
has db/asset_dsl.go '!isKnownField(field) && !lamplighterLooksLikeField(s, i)'
has notify/render.go 'return lamplighterDropOpenLink(cut)'
has .gitattributes '*.sql text eol=lf'
# M8: reliability and bounded growth
has cmd/artex/main.go 'httpSrv.BaseContext = func(net.Listener) context.Context { return baseCtx }'
has cmd/artex/main.go 'endStreams := time.AfterFunc(2*time.Second, cancelBase)'
has docker-compose.lamplighter.yml 'stop_grace_period: 30s'
has start.sh 'Lamplighter (audit B-11)'
has server/server.go 'go s.lamplighterRunRetention(s.ctx)'
has agent/filetools.go 'w.OpenFile(rel, os.O_RDONLY|lamplighterOpenFlags, 0)'
has agent/filetools.go 'return lamplighterReadOpened(f)'
has agent/filetools.go 'if scanned > lamplighterGrepMaxBytes {'
count mcphttp/client.go 'line, err := lamplighterReadSSELine(r)' 2
has mcphttp/client.go 'case <-c.streamDone:'
has agent/bbot_ingest_tool.go 'intel := lamplighterCapIntel(res.Intel, out)'
has traffic/hookvm/stdlib.go 'e.lamplighterCheckReplaceString('
has traffic/hookvm/stdlib.go 'e.lamplighterCheckReplaceBytes('
has traffic/hookvm/stdlib.go 'e.lamplighterCheckReplaceRegexp('
has egress/egress.go 'if lamplighterIdleHost(h) {'
has server/server_mgmt.go '(isMultipart(r) && lamplighterUploadRoute(r))'
has server/server_mgmt.go 'lamplighterSwapSkill(tmp, skillPath, overwrite)'
has config/config.go 'net.JoinHostPort(host, strconv.Itoa(port))'
# The rename: LAMPLIGHTER_* settings, the lamplighter program, service and database
has cmd/artex/main.go 'config.ApplyLamplighterEnv()'
has cmd/artex-archive-check/main.go 'config.ApplyLamplighterEnv()'
has server/env_scrub.go '"LAMPLIGHTER_SECRET_KEY_PREVIOUS",'
has start.sh 'BIN=./lamplighter'
has start.bat 'set "BIN=lamplighter.exe"'
has Dockerfile.lamplighter 'RUN mv /app/artex /app/lamplighter && ln -s lamplighter /app/artex'
has update.sh 'docker compose build lamplighter'
has update.sh 'scripts/lamplighter-rename.sh'
has install.sh '-o lamplighter ./cmd/artex'
has scripts/backup.sh 'PGUSER_NAME="${POSTGRES_USER:-lamplighter}"'
has reset-password.sh '${POSTGRES_USER:-lamplighter}'
has .env.example 'COMPOSE_FILE=docker-compose.lamplighter.yml'

# The lantern, by git blob hash. A changed hash means the file is no longer the
# lantern (or was re-rendered on purpose: then update the hash here).
lantern() {
  local want="$1" file="$2" got
  if [ ! -f "$file" ]; then fail "$file: file missing"; return; fi
  got=$(git hash-object "$file")
  if [ "$got" = "$want" ]; then pass "$file: the lantern"; else fail "$file: not the lantern (blob $got)"; fi
}
lantern 3f599fc19d455e00c063f429fb83a43bf387ebc7 web/public/logo.svg
lantern 48159e2580f97bc17e53647a2cad8710669ad573 web/public/logo.png
lantern 2fee2bbbf5e531bd1380812b8c787f9652a89762 web/public/logo.webp
lantern 3b43bbf1ba8819a3fc595a2c868a2feaefe954af web/src/app/icon.png
lantern e76f8dd5f5c4165542bea79a6fbaa2b7a2ce70f9 web/src/app/favicon.ico

# No new logo-like file (Next.js also picks up apple-icon.* and opengraph-image.*).
known="web/public/logo.png web/public/logo.svg web/public/logo.webp web/src/app/favicon.ico web/src/app/icon.png"
while IFS= read -r f; do
  case " $known " in
    *" $f "*) ;;
    *) fail "$f: new logo-like file; make it the lantern and add it here" ;;
  esac
done < <(find web/public web/src/app -maxdepth 1 -type f \( -name 'logo*' -o -name 'icon*' -o -name 'favicon*' -o -name 'apple-icon*' -o -name 'opengraph-image*' -o -name 'twitter-image*' \) | sort)

# No ARTEX logo text alternative anywhere in the page's source.
if grep -rn 'alt="ARTEX' web/src >/dev/null 2>&1; then
  fail "web/src: alt=\"ARTEX…\" found: $(grep -rln 'alt="ARTEX' web/src | tr '\n' ' ')"
else
  pass 'web/src: no alt="ARTEX"'
fi

printf '\n'
if [ "$FAILED" -ne 0 ]; then
  printf 'Lamplighter hook check FAILED: fix the rows above against docs/LAMPLIGHTER.md\n'
  exit 1
fi
printf 'Lamplighter hook check passed\n'
