// Builds the program that runs the lessons' programs in the app's Linux system on Windows, for the app to take along. See internal/distro.
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { gzipSync } from "node:zlib";

const folder = mkdtempSync(join(tmpdir(), "helper-"));
const file = join(folder, "helper");
const env = { ...process.env, GOOS: "linux", GOARCH: "amd64", CGO_ENABLED: "0" };
const built = spawnSync("go", ["build", "-trimpath", "-ldflags", "-s -w", "-o", file, "./cmd/helper"], { stdio: "inherit", env });
if (built.status === 0) writeFileSync("internal/distro/helper/helper.gz", gzipSync(readFileSync(file), { level: 9 }));
rmSync(folder, { recursive: true });
process.exit(built.status ?? 1);
