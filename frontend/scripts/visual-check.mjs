import { existsSync } from "node:fs";

const requiredPages = [
  "src/pages/LoginPage.tsx",
  "src/pages/DreamSubmitPage.tsx",
  "src/pages/DreamResultPage.tsx",
  "src/pages/DreamHistoryPage.tsx",
  "src/pages/DreamDetailPage.tsx"
];

const missing = requiredPages.filter((p) => !existsSync(new URL(`../${p}`, import.meta.url)));

if (missing.length > 0) {
  console.error("visual-check failed, missing pages:");
  for (const item of missing) {
    console.error(`- ${item}`);
  }
  process.exit(1);
}

console.log("visual-check passed");
