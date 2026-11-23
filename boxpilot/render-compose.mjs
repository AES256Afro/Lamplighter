// Renders boxpilot/lamplighter.yaml into a compose project with BoxPilot's own resolveValues and
// renderCompose, for trying an image with the manifest's wiring without BoxPilot:
//
//   node render-compose.mjs --out <folder> [--image <reference>] [--exposure tailnet|lan]
//
// Writes compose.yaml, .env (0600; the database password, generated as BoxPilot generates it) and
// the folders the manifest manages, then prints the folder. --image replaces image.reference, so a
// build can be tried before its digest is pinned. --exposure defaults to the manifest's own
// (tailnet: the page on 127.0.0.1, where Tailscale Serve would front it). BoxPilot's deployer does
// more than this (Tailscale Serve, folder ownership, its own checks); this is only its compose file.
import { mkdirSync, readFileSync, writeFileSync } from "node:fs";
import path from "node:path";
import { parseArgs } from "node:util";
import YAML from "yaml";
import { boxpilotDir, loadBoxPilot, manifestFile } from "./lib.mjs";

const { values: options } = parseArgs({ options: { out: { type: "string" }, image: { type: "string" }, exposure: { type: "string" } } });
if (!options.out) {
  console.error("usage: node render-compose.mjs --out <folder> [--image <reference>] [--exposure tailnet|lan]");
  process.exit(2);
}
const boxpilot = await loadBoxPilot();
if (!boxpilot) {
  console.error(`No BoxPilot checkout at ${boxpilotDir()} (set BOXPILOT_DIR).`);
  process.exit(1);
}

const raw = YAML.parse(readFileSync(manifestFile, "utf8"));
if (options.image) raw.image = { ...raw.image, reference: options.image };
const { manifest, errors } = boxpilot.validateManifest(raw);
if (!manifest) {
  console.error(`BoxPilot ${boxpilot.version} refuses the manifest:\n- ${errors.join("\n- ")}`);
  process.exit(1);
}
const exposure = options.exposure ?? manifest.defaultExposure;
const resolved = boxpilot.resolveValues(manifest, { exposure });
if (!resolved.values) {
  console.error(`BoxPilot ${boxpilot.version} refuses the install values:\n- ${resolved.errors.join("\n- ")}`);
  process.exit(1);
}
const rendered = boxpilot.renderCompose(manifest, resolved.values);

const out = path.resolve(options.out);
mkdirSync(out, { recursive: true });
const folders = [...manifest.volumes.map((volume) => volume.path), ...manifest.sidecars.flatMap((sidecar) => sidecar.volumes.map((volume) => volume.path))].filter(Boolean);
for (const folder of folders) mkdirSync(path.join(out, folder), { recursive: true });
writeFileSync(path.join(out, "compose.yaml"), rendered.composeYaml);
writeFileSync(path.join(out, ".env"), rendered.envFile, { mode: 0o600 });
console.log(out);
