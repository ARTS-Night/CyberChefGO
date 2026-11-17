// Generate a compact catalogue (name + category only) from the official
// CyberChef Categories.json snapshot. Run with: node tools/gen_catalog.mjs
import { readFileSync, writeFileSync, mkdirSync } from "node:fs";

const categories = JSON.parse(readFileSync(new URL("./data/Categories.json", import.meta.url), "utf8"));
const seen = new Set();
const ops = [];
for (const category of categories) {
    if (category.name === "Favourites") continue;
    for (const name of category.ops) {
        if (seen.has(name)) continue;
        seen.add(name);
        ops.push({ name, category: category.name });
    }
}
mkdirSync(new URL("../internal/catalog/", import.meta.url), { recursive: true });
writeFileSync(
    new URL("../internal/catalog/official_ops.json", import.meta.url),
    JSON.stringify(ops, null, 1) + "\n"
);
console.log(`Generated ${ops.length} official operations in ${categories.length} categories`);
