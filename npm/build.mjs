#!/usr/bin/env node
// Builds the npm packages for a release into npm/dist:
//
//   npm/dist/marks-<os>-<cpu>/   one package per platform, holding the binary
//   npm/dist/marks/              the main package: a launcher that runs the
//                                binary from the matching platform package
//
// Usage: node npm/build.mjs <version>    (e.g. 1.2.0 or v1.2.0)
//
// Publish the platform packages first, then the main package.

import { execFileSync } from "node:child_process";
import { copyFileSync, cpSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

// npm os/cpu → Go GOOS/GOARCH
const PLATFORMS = [
  { os: "darwin", cpu: "arm64", goos: "darwin", goarch: "arm64" },
  { os: "darwin", cpu: "x64", goos: "darwin", goarch: "amd64" },
  { os: "linux", cpu: "arm64", goos: "linux", goarch: "arm64" },
  { os: "linux", cpu: "x64", goos: "linux", goarch: "amd64" },
  { os: "win32", cpu: "arm64", goos: "windows", goarch: "arm64" },
  { os: "win32", cpu: "x64", goos: "windows", goarch: "amd64" },
];

const npmDir = dirname(fileURLToPath(import.meta.url));
const root = dirname(npmDir);
const dist = join(npmDir, "dist");

const version = (process.argv[2] ?? "").replace(/^v/, "");
if (!/^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$/.test(version)) {
  console.error("usage: node npm/build.mjs <version>   (e.g. 1.2.0)");
  process.exit(2);
}

const main = JSON.parse(readFileSync(join(npmDir, "marks", "package.json"), "utf8"));
const writeJSON = (file, data) => writeFileSync(file, JSON.stringify(data, null, 2) + "\n");

rmSync(dist, { recursive: true, force: true });

for (const p of PLATFORMS) {
  const name = `${main.name}-${p.os}-${p.cpu}`;
  const dir = join(dist, `marks-${p.os}-${p.cpu}`);
  const exe = p.os === "win32" ? "marks.exe" : "marks";
  mkdirSync(join(dir, "bin"), { recursive: true });

  console.log(`building ${name}`);
  execFileSync("go", ["build", "-trimpath", "-ldflags=-s -w", "-o", join(dir, "bin", exe), "."], {
    cwd: root,
    stdio: "inherit",
    env: { ...process.env, CGO_ENABLED: "0", GOOS: p.goos, GOARCH: p.goarch },
  });

  writeJSON(join(dir, "package.json"), {
    name,
    version,
    description: `The ${p.os} ${p.cpu} binary for ${main.name}`,
    repository: main.repository,
    license: main.license,
    os: [p.os],
    cpu: [p.cpu],
    files: ["bin"],
    preferUnplugged: true,
  });
  writeFileSync(join(dir, "README.md"), `# ${name}\n\nThe ${p.os} ${p.cpu} binary for [${main.name}](https://www.npmjs.com/package/${main.name}). Install that package instead.\n`);
  copyFileSync(join(root, "LICENSE"), join(dir, "LICENSE"));
}

const mainDir = join(dist, "marks");
cpSync(join(npmDir, "marks"), mainDir, { recursive: true });
writeJSON(join(mainDir, "package.json"), {
  ...main,
  version,
  optionalDependencies: Object.fromEntries(
    PLATFORMS.map((p) => [`${main.name}-${p.os}-${p.cpu}`, version])
  ),
});
copyFileSync(join(root, "README.md"), join(mainDir, "README.md"));
copyFileSync(join(root, "LICENSE"), join(mainDir, "LICENSE"));

console.log(`\nnpm packages for ${version} are in ${dist}`);
