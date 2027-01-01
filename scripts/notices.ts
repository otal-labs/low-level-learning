// Writes dist/THIRD-PARTY-NOTICES.txt: everything of others that is built into the app, with its licence. Part of `bun run build:web`, after Vite.
//
// Vite says which npm packages are in the page, and `go list` which Go modules are in the program, on any system it is made for. The build fails
// when one has no licence, or one that nobody has looked at yet: then read it, and add it to `kinds` and to docs/LICENSING.md.
import { spawnSync } from "node:child_process";
import { existsSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";

type Notice = { name: string; version: string; text: string };

/** The licences that were looked at, by a sentence of each. All of them may be part of a program under the AGPL. */
const kinds: [string, RegExp][] = [
  ["Apache-2.0", /Apache License,? Version 2\.0/],
  ["MPL-2.0", /Mozilla Public License Version 2\.0/],
  ["OFL-1.1", /SIL OPEN FONT LICENSE Version 1\.1/i],
  ["CC-BY-4.0", /Creative Commons Attribution 4\.0 International Public License/],
  ["MIT", /Permission is hereby granted, free of charge, to any person obtaining a copy of this software/],
  ["ISC", /Permission to use, copy, modify, and\/or distribute this software for any purpose with or without fee is hereby granted, provided/],
  ["0BSD", /Permission to use, copy, modify, and\/or distribute this software for any purpose with or without fee is hereby granted\./],
  ["BSD", /Redistribution and use in source and binary forms, with or without modification, are permitted/],
  ["Public domain", /SQLite has been dedicated to the public domain/],
];

/** What no package says about itself. */
const byHand = [
  { name: "shadcn/ui (the components in src/components/ui), https://ui.shadcn.com", version: "copied", file: "shadcn-ui.txt" },
  { name: "Codicons by Microsoft (the icons in the editor), https://github.com/microsoft/vscode-codicons", version: "as in monaco-editor", file: "codicons.txt" },
  { name: "Public Suffix List (only in the app for Windows), https://publicsuffix.org/list/", version: "as in MyGo", file: "public-suffix-list.txt" },
];

const systems = ["linux/amd64", "linux/arm64", "windows/amd64", "windows/arm64", "darwin/amd64", "darwin/arm64"];
const isLicence = /^(licen[cs]e|copying|unlicense)/i;
const isNotice = /^(licen[cs]e|copying|unlicense|notice|patents|third.?party.?notices)/i;
const isCode = /\.(go|[cm]?[jt]s)$/;

const flat = (text: string) => text.replace(/\s+/g, " ");
export const kindsOf = (text: string) => kinds.filter(([, says]) => says.test(flat(text))).map(([kind]) => kind);

/** The files of a folder that have to go along, one after the other. */
function textsIn(folder: string, which = isNotice) {
  return readdirSync(folder, { withFileTypes: true })
    .filter((f) => f.isFile() && which.test(f.name) && !isCode.test(f.name))
    .map((f) => readFileSync(join(folder, f.name), "utf8").trim())
    .sort();
}

function go(args: string[], system = "") {
  const [GOOS, GOARCH] = system.split("/");
  const out = spawnSync("go", args, { encoding: "utf8", stdio: ["ignore", "pipe", "inherit"], maxBuffer: 1 << 26, env: { ...process.env, CGO_ENABLED: "0", ...(system && { GOOS, GOARCH }) } });
  if (out.status !== 0) throw new Error(`go ${args[0]} failed`);
  return out.stdout.trim();
}

function goModules(): Notice[] {
  const [root, version] = go(["env", "GOROOT", "GOVERSION"]).split("\n") as [string, string];
  const modules = new Map<string, { name: string; version: string; top: string; texts: Set<string> }>();
  // The tags are those of `mygo build`.
  for (const system of systems) {
    const lines = go(["list", "-deps", "-tags", "mygo_updates,mygo_nodownload,mygo_noinspector", "-f", "{{with .Module}}{{if not .Main}}{{.Path}}\t{{.Version}}\t{{.Dir}}\t{{$.Dir}}{{end}}{{end}}", "."], system);
    for (const line of new Set(lines.split("\n").filter(Boolean))) {
      const [name, version, top, folder] = line.split("\t") as [string, string, string, string];
      const m = modules.get(name) ?? { name, version, top, texts: new Set<string>() };
      modules.set(name, m);
      // A package can have a licence of its own, below that of its module.
      for (let at = folder; at.length >= top.length; at = dirname(at)) textsIn(at).forEach((text) => m.texts.add(text));
    }
  }
  for (const m of modules.values()) if (!textsIn(m.top, isLicence).length) throw new Error(`the Go module ${m.name} has no licence`);
  return [{ name: "Go and its standard library", version, text: textsIn(root).join("\n\n") }, ...[...modules.values()].map((m) => ({ name: m.name, version: m.version, text: [...m.texts].join("\n\n") }))];
}

function npmPackages(): Notice[] {
  const report = join("dist", "licences.json"); // from Vite, see vite.config.ts
  const bundled = JSON.parse(readFileSync(report, "utf8")) as { name: string; version: string; text?: string }[];
  rmSync(report);
  // Tailwind takes these in before Vite can see them.
  for (const [, name] of readFileSync("src/style.css", "utf8").matchAll(/^@import "([^."][^"]*)"/gm)) {
    const { version } = JSON.parse(readFileSync(join("node_modules", name!, "package.json"), "utf8")) as { version: string };
    bundled.push({ name: name!, version, text: textsIn(join("node_modules", name!), isLicence).join("\n\n") });
  }
  return bundled.map(({ name, version, text }) => {
    if (!text?.trim()) throw new Error(`the npm package ${name} has no licence`);
    const folder = join("node_modules", name);
    const more = existsSync(folder) ? textsIn(folder).filter((t) => flat(t) !== flat(text).trim()) : [];
    return { name, version, text: [text.trim(), ...more].join("\n\n") };
  });
}

/** One text for all that share it, and a list of everything in front. */
export function write(notices: Notice[]) {
  const line = "=".repeat(80);
  const sharing = new Map<string, Notice[]>();
  for (const n of notices) {
    const text = n.text.replaceAll("\r\n", "\n").trim();
    sharing.set(text, [...(sharing.get(text) ?? []), n]);
  }
  const title = (n: Notice) => `${n.name} ${n.version}`;
  const list = notices.map((n) => {
    const found = kindsOf(n.text);
    if (!found.length) throw new Error(`the licence of ${n.name} is one that nobody has looked at yet`);
    return `${title(n)}: ${found.join(", ")}`;
  });
  return [`This app has parts that other people made. Thank you to all of them. Their licences stand below this list.\n\n${list.join("\n")}`, ...[...sharing].map(([text, of]) => `${of.map(title).join("\n")}\n\n${text}`)].join(`\n\n${line}\n`) + "\n";
}

if (import.meta.main) {
  const own = byHand.map(({ name, version, file }) => ({ name, version, text: readFileSync(join("scripts", "notices", file), "utf8") }));
  const notices = [...goModules(), ...npmPackages(), ...own];
  writeFileSync(join("dist", "THIRD-PARTY-NOTICES.txt"), write(notices));
  console.log(`THIRD-PARTY-NOTICES.txt names ${notices.length} parts.`);
}
