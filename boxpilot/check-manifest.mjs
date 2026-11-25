// Checks boxpilot/lamplighter.yaml, Lamplighter's BoxPilot private app (docs/LAMPLIGHTER.md, "Big Box").
//
// First against this repository: the manifest's ports, folders, settings and health check agree
// with what ARTEX's image and code do. Then with BoxPilot's own code, from a checkout at BOXPILOT_DIR
// (relative to this repository's root; default ../BoxPilot beside it):
// - it is saved the way Apps → Private apps → Add saves a manifest (createPrivateCatalogStore().save,
//   which runs validateManifest and the private-app rules), into a temporary folder;
// - the catalog service BoxPilot's web service and helper share lists it, with no problem;
// - no manifest in BoxPilot's catalog uses its host ports, as a host or a container port;
// - renderCompose renders it for both reaches, and the ports bind where they should.
// Without a checkout those are skipped, unless BOXPILOT_REQUIRED=1 (as in CI), when that fails.
// Nothing here runs Docker. The temporary folder is removed.
import { readFileSync, readdirSync } from "node:fs";
import { mkdtemp, rm } from "node:fs/promises";
import os from "node:os";
import path from "node:path";
import YAML from "yaml";
import { loadBoxPilot, boxpilotDir, manifestFile, root } from "./lib.mjs";

const text = readFileSync(manifestFile, "utf8");
const raw = YAML.parse(text);
const read = (file) => readFileSync(path.join(root, file), "utf8");
const problems = [];
const problem = (message) => problems.push(message);

const port = (id) => (raw.ports ?? []).find((entry) => entry.id === id);
const volume = (id) => (raw.volumes ?? []).find((entry) => entry.id === id);
const env = (name) => (raw.env ?? []).find((entry) => entry.name === name);
const sidecar = (id) => (raw.sidecars ?? []).find((entry) => entry.id === id);
const optionValues = (entry) => (entry?.options ?? []).map((option) => (typeof option === "string" ? option : option.value));

// ------------------------------------------------------- against this repository ---

if (raw.id !== "private-lamplighter") problem(`id is ${raw.id}: BoxPilot keys the installed app, its data and its backups by id, so it stays private-lamplighter`);
if (raw.risk !== "high") problem("risk must be high: its agents run shell commands and scanners from the server");
if (raw.defaultExposure !== "tailnet") problem("defaultExposure must be tailnet");

const image = /^ghcr\.io\/aes256afro\/lamplighter:(\d+\.\d+\.\d+)@sha256:([a-f0-9]{64})$/.exec(String(raw.image?.reference ?? ""));
if (!image) problem(`image.reference must be ghcr.io/aes256afro/lamplighter:<version>@sha256:<digest>; it is ${raw.image?.reference}`);
else {
  if (raw.image.version !== image[1]) problem(`image.version is ${raw.image.version}, but the reference's tag is ${image[1]}`);
  if (/^0+$/.test(image[2])) problem(`image.reference has no digest yet: pin the one the lamplighter-image workflow printed for ${image[1]}`);
}

// Ports and folders, against ARTEX's Dockerfile: CMD ["-addr", ":8787", "-proxy", ":8788"] and
// VOLUME ["/app/data", "/app/keys"]. A VOLUME left unmounted would land in an anonymous Docker
// volume that BoxPilot neither names nor backs up.
const dockerfile = read("Dockerfile");
const cmd = JSON.parse(/^CMD (\[.*\])$/m.exec(dockerfile)?.[1] ?? "[]");
const listensOn = (flag) => (cmd.includes(flag) ? Number(String(cmd[cmd.indexOf(flag) + 1]).replace(/^.*:/, "")) : null);
const web = port("web");
const proxy = port("proxy");
if (web?.container !== listensOn("-addr")) problem(`port web is ${web?.container} in the container; ARTEX's CMD serves the page on ${listensOn("-addr")}`);
if (proxy?.container !== listensOn("-proxy")) problem(`port proxy is ${proxy?.container} in the container; ARTEX's CMD runs the proxy on ${listensOn("-proxy")}`);
const declared = JSON.parse(/^VOLUME (\[.*\])$/m.exec(dockerfile)?.[1] ?? "[]");
const mounted = (raw.volumes ?? []).map((entry) => entry.container);
for (const folder of declared) if (!mounted.includes(folder)) problem(`ARTEX's image declares VOLUME ${folder}, and no volume mounts it`);
if (mounted.includes("/app/skills")) problem("no volume may mount /app/skills: an empty folder there hides the skills built into the image");

// The proxy takes no credentials (traffic/pace.go), so it stays on 127.0.0.1. BoxPilot fronts every
// loopback TCP port whose tailnet mode is serve with Tailscale Serve (server/ops/apps.mjs), so a
// loopback port alone would still be published on the tailnet.
if (proxy?.exposure !== "loopback") problem("port proxy must have exposure: loopback, because ARTEX's recording proxy takes no credentials");
if ((proxy?.tailnet ?? "serve") === "serve") problem("port proxy must not have tailnet mode serve: BoxPilot would publish it on the tailnet with Tailscale Serve");
if (web?.exposure === "loopback") problem("port web must not be loopback-only: it is the page the owner opens");
for (const entry of raw.ports ?? []) if ((entry.host ?? entry.container) === 8787) problem(`port ${entry.id} uses host port 8787, BoxPilot's own`);

// Health: BoxPilot waits for the image's HEALTHCHECK, which must probe the page's port.
const healthcheck = /^HEALTHCHECK .*$/m.exec(read("Dockerfile.lamplighter").replace(/\\\n\s*/g, " "))?.[0] ?? "";
if (raw.health?.kind === "healthcheck" && !healthcheck.includes(`http://127.0.0.1:${web?.container}/api/ready`)) problem(`health.kind is healthcheck, but Dockerfile.lamplighter's HEALTHCHECK does not probe http://127.0.0.1:${web?.container}/api/ready`);

// Stopping: ARTEX's shutdown waits for its page, then for running tasks (cmd/artex/main.go).
const shutdown = /log\.Println\("shutting down\.\.\."\)([\s\S]*?)FlushLLMHealth/.exec(read("cmd/artex/main.go"))?.[1] ?? "";
const shutdownSeconds = [...shutdown.matchAll(/WithTimeout\(context\.Background\(\), (\d+)\*time\.Second\)/g)].reduce((sum, match) => sum + Number(match[1]), 0);
const grace = /^(\d+)([sm])$/.exec(String(raw.stopGracePeriod ?? ""));
const graceSeconds = grace ? Number(grace[1]) * (grace[2] === "m" ? 60 : 1) : 10;
if (!shutdownSeconds) problem("could not read ARTEX's shutdown timeouts from cmd/artex/main.go");
else if (graceSeconds <= shutdownSeconds) problem(`stopGracePeriod gives ${graceSeconds} seconds; ARTEX's shutdown can take ${shutdownSeconds}`);

// Settings. LAMPLIGHTER_SECRET_KEY: ARTEX takes 32 bytes in standard base64 or hex (db/secrets.go), and a
// secret BoxPilot generates is 24 bytes of base64url, which ARTEX refuses at start.
if (env("LAMPLIGHTER_SECRET_KEY")?.generate) problem("LAMPLIGHTER_SECRET_KEY must not be generated by BoxPilot: ARTEX would refuse the value and not start. Left unset, ARTEX keeps its key in keys/secret.key");
const password = env("LAMPLIGHTER_PG_PASSWORD");
if (password?.type !== "password" || password?.generate !== true) problem("LAMPLIGHTER_PG_PASSWORD must be a password BoxPilot generates");
for (const name of ["LAMPLIGHTER_PG_HOST", "LAMPLIGHTER_PG_PORT", "LAMPLIGHTER_PG_USER", "LAMPLIGHTER_PG_DBNAME", "LAMPLIGHTER_PG_SSLMODE", "LAMPLIGHTER_JWT_KEY_DIR"]) {
  if (env(name)?.fixed !== true) problem(`${name} must be a fixed setting`);
}
if (env("LAMPLIGHTER_JWT_KEY_DIR")?.default !== volume("keys")?.container) problem(`LAMPLIGHTER_JWT_KEY_DIR is ${env("LAMPLIGHTER_JWT_KEY_DIR")?.default}; the keys volume is mounted at ${volume("keys")?.container}`);
const database = sidecar(env("LAMPLIGHTER_PG_HOST")?.default);
if (!database) problem(`LAMPLIGHTER_PG_HOST is ${env("LAMPLIGHTER_PG_HOST")?.default}, which names no sidecar`);
else {
  const expected = { POSTGRES_USER: env("LAMPLIGHTER_PG_USER")?.default, POSTGRES_DB: env("LAMPLIGHTER_PG_DBNAME")?.default, POSTGRES_PASSWORD: "${LAMPLIGHTER_PG_PASSWORD}" };
  for (const [name, value] of Object.entries(expected)) if (database.env?.[name] !== value) problem(`sidecar ${database.id} sets ${name} to ${database.env?.[name]}; Lamplighter connects with ${value}`);
  if (env("LAMPLIGHTER_PG_PORT")?.default !== "5432") problem("LAMPLIGHTER_PG_PORT must be 5432, PostgreSQL's port in its container");
  if (!/@sha256:[a-f0-9]{64}$/.test(String(database.image))) problem(`sidecar ${database.id}'s image must be pinned by digest`);
  const major = /^\s*image:\s*postgres:(\d+)/m.exec(read("docker-compose.yml"))?.[1];
  if (!String(database.image).startsWith(`postgres:${major}.`)) problem(`sidecar ${database.id} must run PostgreSQL ${major}, as ARTEX's docker-compose.yml does; it runs ${database.image}`);
  if (!(database.volumes ?? []).some((entry) => entry.container === "/var/lib/postgresql/data")) problem(`sidecar ${database.id} must keep /var/lib/postgresql/data in a folder BoxPilot manages`);
}
if (!(raw.extraHosts ?? []).includes("host.docker.internal:host-gateway")) problem("extraHosts must map host.docker.internal to the host gateway, where Ollama, SearXNG and ntfy publish their ports");
const privateEndpoints = String(env("LAMPLIGHTER_LLM_PRIVATE_ENDPOINTS")?.default ?? "").split(",").map((entry) => entry.trim());
if (!privateEndpoints.includes("host.docker.internal:11434")) problem("LAMPLIGHTER_LLM_PRIVATE_ENDPOINTS must include host.docker.internal:11434, this server's Ollama");
const egress = read("egress/egress.go");
const profiles = ["off", ...[...egress.matchAll(/^\s*"([a-z]+)":\s*\{Name: "\1"/gm)].map((match) => match[1])];
const offered = optionValues(env("LAMPLIGHTER_NOISE_PROFILE"));
if ([...offered].sort().join() !== [...profiles].sort().join()) problem(`LAMPLIGHTER_NOISE_PROFILE offers ${offered.join(", ")}; ARTEX knows ${profiles.join(", ")} (egress/egress.go)`);
if (env("LAMPLIGHTER_NOISE_PROFILE")?.default !== "quiet") problem("LAMPLIGHTER_NOISE_PROFILE must start as quiet");

// Every setting must be one ARTEX reads: its name as a string in ARTEX's Go code, tests aside.
const skip = new Set([".git", "node_modules", "web", "boxpilot", "docs", "extension", "screenshots", "skills"]);
const goText = readdirSync(root, { recursive: true, withFileTypes: true })
  .filter((entry) => entry.isFile() && entry.name.endsWith(".go") && !entry.name.endsWith("_test.go"))
  .filter((entry) => !skip.has(path.relative(root, entry.parentPath).split(path.sep)[0]))
  .map((entry) => readFileSync(path.join(entry.parentPath, entry.name), "utf8"))
  .join("\n");
// A LAMPLIGHTER_ name is read as its ARTEX_ name (config.ApplyLamplighterEnv), or under its own.
const goNames = (name) => [name, name.replace(/^LAMPLIGHTER_/, "ARTEX_")].map((n) => `"${n}"`);
for (const entry of raw.env ?? []) if (!goNames(entry.name).some((n) => goText.includes(n))) problem(`${entry.name} is not read anywhere in ARTEX's or Lamplighter's Go code`);

// The notes send the owner to the log for the setup token; the words must be the ones printed.
const printed = /"\[auth\] no admin password is set\. (Setup token for the \/setup page):"/.exec(read("server/auth.go"))?.[1];
if (!printed) problem("server/auth.go no longer prints \"Setup token for the /setup page:\"; the notes tell the owner to look for it");
else if (!String(raw.notes ?? "").includes(`"${printed}"`)) problem(`the notes must quote "${printed}", the words the log prints before the setup token`);


// ------------------------------------------------------------------- with BoxPilot ---

const boxpilot = await loadBoxPilot();
let summary = "";
if (!boxpilot) {
  if (process.env.BOXPILOT_REQUIRED === "1") problem(`BoxPilot's code is required (BOXPILOT_REQUIRED=1), and there is no BoxPilot checkout at ${boxpilotDir()}`);
  else summary = `Skipped BoxPilot's own checks: no BoxPilot checkout at ${boxpilotDir()} (set BOXPILOT_DIR).`;
} else {
  const { version, catalogDirectory, loadCatalog, createCatalogService, createPrivateCatalogStore, resolveValues, renderCompose } = boxpilot;
  const temp = await mkdtemp(path.join(os.tmpdir(), "lamplighter-boxpilot-"));
  try {
    const directory = path.join(temp, "private-catalog");
    const builtInIds = async () => new Set((await loadCatalog({ directory: catalogDirectory })).manifests.map((manifest) => manifest.id));
    const store = createPrivateCatalogStore({ directory, groupId: () => null, builtInIds });
    try {
      await store.save({ id: raw.id, text });
    } catch (error) {
      problem(`BoxPilot ${version} refuses it as a private app: ${error.message}`);
    }
    const listing = await createCatalogService({ directory: catalogDirectory, privateDirectory: directory, ttlMs: 0 }).all();
    for (const entry of listing.problems.filter((entry) => String(entry.file).startsWith("private/"))) problem(`BoxPilot ${version} lists ${entry.file} as a problem: ${entry.errors.join("; ")}`);
    const ours = listing.manifests.find((manifest) => manifest.id === raw.id && manifest.source === "private");
    const builtIn = listing.manifests.filter((manifest) => manifest.source === "catalog");
    if (!ours) problem(`BoxPilot ${version}'s catalog service does not list ${raw.id}`);
    else {
      const taken = new Map();
      for (const manifest of builtIn) {
        for (const entry of manifest.ports) for (const number of new Set([entry.host, entry.container])) taken.set(number, [...(taken.get(number) ?? []), `${manifest.id}:${entry.id}`]);
      }
      for (const entry of ours.ports) if (taken.has(entry.host)) problem(`host port ${entry.host} (${entry.id}) is used in BoxPilot's catalog by ${taken.get(entry.host).join(", ")}`);

      // What Docker is asked to bind, for each reach the owner can pick. `served` is the filter
      // BoxPilot uses to choose the ports Tailscale Serve fronts (server/ops/apps.mjs, app.install).
      const expectBind = { tailnet: { web: "127.0.0.1", proxy: "127.0.0.1" }, lan: { web: "0.0.0.0", proxy: "127.0.0.1" } };
      const expectServed = { tailnet: ["web"], lan: [] };
      for (const exposure of ["tailnet", "lan"]) {
        const { values, errors } = resolveValues(ours, { exposure });
        if (!values) { problem(`BoxPilot ${version} refuses the default install values (${exposure}): ${errors.join("; ")}`); continue; }
        const rendered = renderCompose(ours, values, { lanAddress: "0.0.0.0", tailnetAddress: "100.64.0.1" });
        const service = rendered.compose.services[ours.id];
        const binds = Object.fromEntries((service.ports ?? []).map((spec) => {
          const [bind, host] = spec.split(":");
          return [ours.ports.find((entry) => entry.host === Number(host))?.id, bind];
        }));
        for (const [id, bind] of Object.entries(expectBind[exposure])) if (binds[id] !== bind) problem(`with ${exposure} reach, port ${id} binds ${binds[id]}, not ${bind}`);
        const served = rendered.hostPorts.filter((entry) => entry.protocol !== "udp" && entry.exposure === "loopback" && (entry.tailnet ?? "serve") === "serve").map((entry) => entry.id);
        if (served.join() !== expectServed[exposure].join()) problem(`with ${exposure} reach, Tailscale Serve would front ${served.join(", ") || "nothing"}, not ${expectServed[exposure].join(", ") || "nothing"}`);
        if (service.environment?.LAMPLIGHTER_PG_PASSWORD !== "${LAMPLIGHTER_PG_PASSWORD}") problem("the rendered compose file must pass LAMPLIGHTER_PG_PASSWORD from .env, not inline");
        if (rendered.compose.services.postgres?.environment?.POSTGRES_PASSWORD !== "${LAMPLIGHTER_PG_PASSWORD}") problem("the rendered PostgreSQL helper must take its password from .env");
        if (!/^LAMPLIGHTER_PG_PASSWORD=/m.test(rendered.envFile)) problem("the rendered .env holds no LAMPLIGHTER_PG_PASSWORD");
        if (!(service.extra_hosts ?? []).includes("host.docker.internal:host-gateway")) problem("the rendered compose file maps no host.docker.internal");
        if (!(service.security_opt ?? []).includes("no-new-privileges:true")) problem("the rendered compose file must keep no-new-privileges, as ARTEX's docker-compose.yml does");
      }
      summary = `BoxPilot ${version} saves and lists ${ours.id}; host ports ${ours.ports.map((entry) => entry.host).join(" and ")} are used by none of the ${builtIn.length} manifests in its catalog; the compose file renders for tailnet and lan reach.`;
    }
  } finally {
    await rm(temp, { recursive: true, force: true });
  }
}

if (problems.length) {
  console.error(`boxpilot/lamplighter.yaml:\n- ${problems.join("\n- ")}`);
  process.exit(1);
}
console.log(`boxpilot/lamplighter.yaml: the checks against this repository pass. ${summary}`);
