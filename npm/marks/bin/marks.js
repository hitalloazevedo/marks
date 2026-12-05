#!/usr/bin/env node
"use strict";

// Runs the prebuilt marks binary that npm installed for this platform
// (one of the optionalDependencies of this package).

const { spawn } = require("child_process");

const target = `${process.platform}-${process.arch}`;
const pkg = `@hitalloazevedo/marks-${target}`;
const exe = process.platform === "win32" ? "marks.exe" : "marks";

let bin;
try {
  bin = require.resolve(`${pkg}/bin/${exe}`);
} catch {
  console.error(
    `marks: no prebuilt binary for ${target} (package ${pkg} is not installed).\n` +
      "If you installed with --no-optional or --omit=optional, reinstall without it.\n" +
      "Otherwise this platform may not be supported: see https://github.com/hitalloazevedo/marks#installation"
  );
  process.exit(1);
}

const child = spawn(bin, process.argv.slice(2), { stdio: "inherit" });

// Pass signals on and wait for the binary to clean up and exit. In a terminal
// Ctrl+C reaches the binary directly too; marks ignores the repeat. On Windows
// child.kill would end it abruptly, and Ctrl+C reaches it anyway.
for (const sig of ["SIGINT", "SIGTERM", "SIGHUP"]) {
  process.on(sig, () => {
    if (process.platform !== "win32") child.kill(sig);
  });
}

child.on("error", (err) => {
  console.error(`marks: ${err.message}`);
  process.exit(1);
});

child.on("exit", (code, signal) => {
  if (signal) {
    process.removeAllListeners(signal);
    process.kill(process.pid, signal);
    return;
  }
  process.exit(code ?? 1);
});
