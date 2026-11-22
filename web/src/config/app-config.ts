import packageJson from "../../package.json";

import { t } from "@/i18n";

const currentYear = new Date().getFullYear();

export const APP_CONFIG = {
  name: "Lamplighter",
  version: packageJson.version,
  copyright: `© ${currentYear} the ARTEX authors and contributors, and the Lamplighter maintainer. AGPL-3.0.`,
  meta: {
    title: t("Lamplighter — Autonomous Penetration Testing Console"),
    description: t("Console for the LLM-driven autonomous penetration testing system"),
  },
};
