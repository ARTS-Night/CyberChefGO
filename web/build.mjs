// Builds the static site into dist/site: TypeScript, the Go engine and the page.
import { execFileSync } from "node:child_process";
import { copyFileSync, existsSync, mkdirSync, rmSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const web = dirname(fileURLToPath(import.meta.url));
const root = join(web, "..");
const site = join(root, "dist", "site");
const run = (cmd, args, options) => execFileSync(cmd, args, { stdio: "inherit", cwd: root, ...options });

rmSync(site, { recursive: true, force: true });
mkdirSync(site, { recursive: true });
run(process.execPath, [join(web, "node_modules", "typescript", "bin", "tsc"), "-p", web]);
run("go", ["build", "-trimpath", "-ldflags=-s -w", "-o", join(site, "cyberchef.wasm"), "./cmd/wasm"], {
  env: { ...process.env, GOOS: "js", GOARCH: "wasm", CGO_ENABLED: "0" },
});

const goroot = execFileSync("go", ["env", "GOROOT"], { cwd: root, encoding: "utf8" }).trim();
// Go 1.24 moved wasm_exec.js from misc/wasm to lib/wasm.
const wasmExec = ["lib", "misc"].map((d) => join(goroot, d, "wasm", "wasm_exec.js")).find(existsSync);
copyFileSync(wasmExec, join(site, "wasm_exec.js"));
for (const file of ["index.html", "style.css", "worker/worker.js", "worker/memfs.js"]) {
  copyFileSync(join(web, file), join(site, file.split("/").pop()));
}
for (const file of ["LICENSE", "THIRD_PARTY_NOTICES.md"]) copyFileSync(join(root, file), join(site, file));
console.log(`Built ${site}`);
