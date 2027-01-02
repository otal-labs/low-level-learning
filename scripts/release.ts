// Makes a release: bun run release <version> [--rehearsal]
//
// It needs a clean main that is the same as on GitHub, a "## <version>" section in CHANGELOG.md, gh signed in, and the key that signs
// updates: LOW_LEVEL_LEARNING_UPDATER_PRIVATE_KEY, or else the file ~/.config/low-level-learning/mygo-update.key. Installed apps take only
// what this key signed, so losing it strands them.
//
// It sets the version, runs the checks, builds and signs, uploads a draft, makes and installs the packages, checks that the draft has
// what every system needs, commits and tags the version, and publishes the draft. Until the last two steps nobody sees anything.
//
// --rehearsal works from any branch and any tree. It does everything up to the packages and leaves what it made in build/. Nothing is
// uploaded, committed or tagged.
//
// Each system that the app runs on is an entry in `systems`. Linux needs Docker: the package for Arch is made in Arch, and the packages
// are installed in clean systems. Windows needs NSIS for its installer, which mygo build leaves out without a word. The Mac's files are
// built by .github/workflows/macos.yml on a Mac of GitHub's and signed for updates here, so the key never leaves this computer. A
// rehearsal leaves the Mac out when GitHub does not have the commit.
import { spawn, spawnSync } from "node:child_process";
import { createHash, createPrivateKey, createPublicKey, sign } from "node:crypto";
import { appendFileSync, existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { homedir } from "node:os";
import { join, resolve } from "node:path";
import config from "../mygo.config";

const configFile = "mygo.config.ts";
const keyFile = join(homedir(), ".config", "low-level-learning", "mygo-update.key");

function fail(message: string): never {
  console.error(`release: ${message}`);
  process.exit(1);
}

/** What a command printed. It ends the release when the command fails. */
function run(...[command, ...args]: [string, ...string[]]): string {
  const out = spawnSync(command, args, { encoding: "utf8", stdio: ["ignore", "pipe", "inherit"] });
  if (out.status !== 0) fail(`${command} ${args.join(" ")} failed`);
  return out.stdout.trim();
}

/** Runs a long command, whose output is shown, and says whether it worked. */
const works = (command: string, args: string[], env: Record<string, string> = {}) => spawnSync(command, args, { stdio: "inherit", env: { ...process.env, ...env } }).status === 0;

if (process.platform !== "linux" || process.arch !== "x64") fail("releases are made on 64-bit Linux");
const args = process.argv.slice(2);
const rehearsal = args.includes("--rehearsal");
const version = args.find((a) => !a.startsWith("--")) ?? "";
if (!/^\d+\.\d+\.\d+$/.test(version)) fail("usage: bun run release <version> [--rehearsal], for example 0.2.0");
const tag = `v${version}`;
const repo = config.updates?.github ?? fail(`${configFile} does not name the repository`);

interface System {
  /** As in build/, and with a slash for mygo build. */
  target: string;
  /** Built somewhere else, so mygo build is not asked for it here. */
  elsewhere?: boolean;
  /** How the files end that a release has to have for it. */
  files: string[];
  /** Makes what mygo build does not, in the target's folder, and returns the names of those files. */
  more?(folder: string): string[];
  /** Ends the release when something that was made does not work. */
  check?(folder: string): Promise<void>;
}

const systems: System[] = [
  {
    target: "linux-amd64",
    files: ["install.sh", "update-linux-amd64.json", `-${version}-linux-amd64.tar.gz`, `_${version}_amd64.deb`, `-${version}-1.x86_64.rpm`, `-${version}-1-x86_64.pkg.tar.zst`],
    more: archPackage,
    check: installs,
  },
  {
    target: "windows-amd64",
    files: ["install.ps1", "update-windows-amd64.json", `-${version}-windows-amd64.tar.gz`, `-setup-${version}-amd64.exe`],
  },
  {
    target: "darwin-universal",
    elsewhere: true,
    files: ["install.sh", "update-darwin-universal.json", `-${version}-darwin-universal.tar.gz`, `-${version}.dmg`],
    more: macFiles,
  },
];

/** Starts the build on a Mac of GitHub's and returns the number of its run. */
function startMac(ref: string): string {
  const sent = ["-f", `ref=${ref}`, "-f", `inputs[version]=${version}`, "-F", "return_run_details=true", "-q", ".workflow_run_id"];
  return run("gh", "api", "-X", "POST", `repos/${repo}/actions/workflows/macos.yml/dispatches`, ...sent);
}

/** Fetches what the Mac built and signs it for updates, as mygo build does where it has the key. */
function macFiles(folder: string): string[] {
  console.log("release: waiting for the Mac");
  run("gh", "run", "watch", macRun, "-R", repo, "--exit-status", "--interval", "15");
  if (run("gh", "run", "view", macRun, "-R", repo, "--json", "headSha", "-q", ".headSha") !== run("git", "rev-parse", "HEAD")) fail("the Mac built another commit");
  rmSync(folder, { recursive: true, force: true });
  mkdirSync(folder, { recursive: true });
  run("gh", "run", "download", macRun, "-R", repo, "-n", "release", "-D", folder);
  // One install.sh is for both systems, and a release has room for one.
  if (readFileSync(join(folder, "install.sh"), "utf8") !== readFileSync("build/linux-amd64/install.sh", "utf8")) fail("install.sh of the Mac is not the one of Linux");

  const names = readdirSync(folder).filter((name) => name !== "install.sh");
  const archive = names.find((name) => name.endsWith(".tar.gz")) ?? fail("the Mac made no archive");
  const data = readFileSync(join(folder, archive));
  const digest = createHash("sha256").update(data).digest();
  // See Statement in MyGo's internal/update/update.go.
  const statement = `mygo-update-file-2\napp ${config.identifier}\nkind archive\ntarget darwin-universal\nversion ${version}\nfrom \nsha256 ${digest.toString("hex")}\n`;
  const { notes, changelog, date } = JSON.parse(readFileSync("build/linux-amd64/update-linux-amd64.json", "utf8"));
  const manifest = {
    version, notes, changelog, date, url: `https://github.com/${repo}/releases/download/${tag}/${archive}`, size: data.length,
    signature: signed(digest), signature2: signed(Buffer.from(statement)),
  };
  writeFileSync(join(folder, "update-darwin-universal.json"), JSON.stringify(manifest, null, 2));
  return [...names, "update-darwin-universal.json"];
}

/** Signs with the key for updates, whose first half is Ed25519's seed. */
function signed(data: Buffer): string {
  const seed = Buffer.from(key, "base64").subarray(0, 32);
  const secret = createPrivateKey({ key: Buffer.concat([Buffer.from("302e020100300506032b657004220420", "hex"), seed]), format: "der", type: "pkcs8" });
  const ours = createPublicKey(secret).export({ format: "der", type: "spki" }).subarray(-32).toString("base64");
  if (ours !== config.updates!.publicKey) fail("the key does not belong to updates.publicKey");
  return sign(null, data, secret).toString("base64");
}

const inDocker = (folder: string, image: string, script: string) => ["run", "--rm", "--pull", "always", "-v", `${folder}:/made:ro`, image, "sh", "-ec", script];

/** The package for pacman, out of the PKGBUILD that mygo build wrote. */
function archPackage(folder: string): string[] {
  const script = `{ pacman -Syu --noconfirm --needed fakeroot binutils debugedit; useradd -m packer; cp /made/* /home/packer; chown -R packer /home/packer
    cd /home/packer; su packer -c "PACKAGER='${config.linux!.maintainer}' makepkg -d"; } >&2; cat /home/packer/*.pkg.tar.zst`;
  const made = spawnSync("docker", inDocker(folder, "archlinux:latest", script), { stdio: ["ignore", "pipe", "inherit"], maxBuffer: 1 << 30 });
  if (made.status !== 0) fail("the package for Arch could not be made");
  const name = `${config.name!.toLowerCase()}-${version}-1-x86_64.pkg.tar.zst`;
  writeFileSync(join(folder, name), made.stdout);
  return [name];
}

/** Installs the packages in clean systems, all at once, and builds and runs a program with each sanitizer there. */
async function installs(folder: string) {
  const sanitizers = `ls /opt/*/${config.name!.toLowerCase()}; cd /tmp; echo 'int main() { return 0; }' > a.cpp
    for s in address,undefined thread; do g++ -fsanitize=$s a.cpp -o a; setarch -R ./a; done; make --version; cmake --version; gdb --version; perl -v`;
  const deb = `apt-get update; DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends /made/*_${version}_amd64.deb; ${sanitizers}`;
  const rpm = `/made/*-${version}-1.x86_64.rpm`;
  const images: [string, string][] = [
    ["ubuntu:24.04", deb],
    ["debian:13", deb],
    ["archlinux:latest", `pacman -Syu --noconfirm; pacman -U --noconfirm /made/*-${version}-1-x86_64.pkg.tar.zst; ${sanitizers}`],
    ["fedora:latest", `dnf install -y --setopt=install_weak_deps=False ${rpm}; ${sanitizers}`],
    ["opensuse/tumbleweed:latest", `zypper -n install --no-recommends --allow-unsigned-rpm ${rpm}; ${sanitizers}`],
  ];
  const bad = await Promise.all(
    images.map(([image, script]) => {
      // setarch needs more than Docker allows.
      const child = spawn("docker", inDocker(folder, image, script).toSpliced(1, 0, "--security-opt", "seccomp=unconfined"), { stdio: ["ignore", "pipe", "pipe"] });
      let said = "";
      child.stdout.on("data", (data) => (said += data));
      child.stderr.on("data", (data) => (said += data));
      return new Promise<string>((done) =>
        child.on("close", (code) => {
          console.log(`release: the package ${code ? "does not work" : "works"} in ${image}`);
          done(code ? `${image}:\n${said.slice(-3000)}` : "");
        }),
      );
    }),
  );
  if (bad.some(Boolean)) fail(bad.join("\n"));
}

/** What an installed app and a new learner need of a release. */
function checkFiles(files: string[], where: string) {
  const missing = systems.flatMap((s) => s.files).filter((end) => !files.some((name) => name.endsWith(end)));
  if (missing.length) fail(`${where} has no ${missing.join(", no ")}`);
}

const headings = readFileSync("CHANGELOG.md", "utf8").split("\n");
if (!headings.some((line) => line === `## ${version}`)) fail(`CHANGELOG.md has no "## ${version}"`);
const key = process.env["LOW_LEVEL_LEARNING_UPDATER_PRIVATE_KEY"]?.trim() || (existsSync(keyFile) ? readFileSync(keyFile, "utf8").trim() : fail(`there is no key to sign with in ${keyFile}`));

if (!rehearsal) {
  if (run("git", "rev-parse", "--abbrev-ref", "HEAD") !== "main") fail("releases are made from main");
  if (run("git", "status", "--porcelain")) fail("there are changes that are not committed");
  run("git", "fetch", "origin", "main");
  if (run("git", "rev-parse", "HEAD") !== run("git", "rev-parse", "origin/main")) fail("main is not the same as origin/main");
  if (run("gh", "release", "list", "-R", repo, "--limit", "100", "--json", "tagName", "-q", ".[].tagName").split("\n").includes(tag)) fail(`${tag} exists already in ${repo}. Delete it if it is a draft that was left`);
}

const before = readFileSync(configFile, "utf8");
const after = before.replace(/version: "[^"]*"/, `version: "${version}"`);
if (!after.includes(`version: "${version}"`)) fail(`${configFile} has no version`);
writeFileSync(configFile, after);
let done = false;
process.on("exit", () => done || writeFileSync(configFile, before));

if (!works("bun", ["run", "check"])) fail("the checks failed");
const pushed = run("git", "branch", "-r", "--contains", "HEAD", "--format", "%(refname:lstrip=3)").split("\n").filter((name) => name && name !== "HEAD");
const ref = rehearsal ? pushed[0] : "main";
if (!ref) {
  console.log("release: GitHub does not have this commit, so the Mac is left out");
  systems.splice(systems.findIndex((s) => s.target === "darwin-universal"), 1);
}
const macRun = ref ? startMac(ref) : "";
const env = { MYGO_UPDATER_PRIVATE_KEY: key, ...(rehearsal ? {} : { GH_TOKEN: run("gh", "auth", "token") }) };
if (!works("bun", ["run", "kit"])) fail("the compiler for Windows could not be put together");
if (!works("bun", ["run", "build", "-platform", systems.filter((s) => !s.elsewhere).map((s) => s.target.replace("-", "/")).join(","), ...(rehearsal ? [] : ["-upload"])], env)) fail("the build failed, and nothing was published");

const made: string[] = [];
for (const { target, more, check } of systems) {
  const folder = resolve("build", target);
  for (const name of more?.(folder) ?? []) {
    made.push(join(folder, name));
    appendFileSync("build/SHA256SUMS", `${createHash("sha256").update(readFileSync(join(folder, name))).digest("hex")}  ${name}\n`);
  }
  await check?.(folder);
  if (target === "windows-amd64" && !existsSync(join(folder, "kit/bin/clang.exe"))) fail("the app for Windows has no compiler in it");
}

if (rehearsal) {
  checkFiles(systems.flatMap((s) => readdirSync(join("build", s.target))), "build");
  console.log(`\nThe rehearsal of ${tag} worked. What it made is in build/.`);
} else {
  run("gh", "release", "upload", tag, "-R", repo, "--clobber", "build/SHA256SUMS", ...made);
  const draft = JSON.parse(run("gh", "release", "view", tag, "-R", repo, "--json", "isDraft,assets")) as { isDraft: boolean; assets: { name: string }[] };
  if (!draft.isDraft) fail(`${tag} is public already`);
  checkFiles(draft.assets.map((a) => a.name), `the draft ${tag}`);
  done = true;
  if (after !== before) run("git", "commit", "-m", `Release ${version}`, configFile);
  run("git", "tag", tag);
  run("git", "push", "--atomic", "origin", "main", tag);
  run("gh", "release", "edit", tag, "-R", repo, "--draft=false", "--latest");
  console.log(`\nPublished ${tag} in ${repo}.`);
}
