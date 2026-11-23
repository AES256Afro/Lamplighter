// Shared by check-manifest.mjs and render-compose.mjs: where the files are, and BoxPilot's own
// catalog code, loaded from a BoxPilot checkout. BoxPilot is public (github.com/AES256Afro/BoxPilot);
// its catalog modules import only Node's own modules and `yaml`, which this folder installs, so a
// checkout needs no `npm ci` of its own when it sits inside this folder (CI puts it at .boxpilot).
import { existsSync, readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

export const here = fileURLToPath(new URL(".", import.meta.url));
/** This repository's root. */
export const root = path.resolve(here, "..");
export const manifestFile = path.join(here, "lamplighter.yaml");

/** BoxPilot's checkout: BOXPILOT_DIR, relative to this repository's root; else ../BoxPilot beside it. */
export function boxpilotDir() {
  return path.resolve(root, process.env.BOXPILOT_DIR ?? "../BoxPilot");
}

/**
 * BoxPilot's catalog code, or null when there is no checkout. Each module is the one BoxPilot itself
 * runs: schema.mjs validates a manifest and resolves an install's values, compose.mjs renders the
 * compose project, catalog/index.mjs lists the catalog, private-catalog.mjs saves a private app.
 */
export async function loadBoxPilot(dir = boxpilotDir()) {
  const file = (relative) => path.join(dir, relative);
  if (!existsSync(file("server/catalog/schema.mjs"))) return null;
  const load = (relative) => import(pathToFileURL(file(relative)).href);
  const [schema, compose, catalog, privateCatalog] = await Promise.all([
    load("server/catalog/schema.mjs"),
    load("server/catalog/compose.mjs"),
    load("server/catalog/index.mjs"),
    load("server/private-catalog.mjs"),
  ]);
  return {
    dir,
    version: JSON.parse(readFileSync(file("package.json"), "utf8")).version,
    catalogDirectory: file("catalog"),
    validateManifest: schema.validateManifest,
    resolveValues: schema.resolveValues,
    renderCompose: compose.renderCompose,
    loadCatalog: catalog.loadCatalog,
    createCatalogService: catalog.createCatalogService,
    createPrivateCatalogStore: privateCatalog.createPrivateCatalogStore,
  };
}
