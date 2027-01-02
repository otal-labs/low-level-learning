// Puts the compiler and the tools for Windows into resources/windows-amd64/kit, where MyGo takes them from for the app for Windows: there the
// learner's computer has none of its own. Everything is pinned, and stays in the cache. `bun run kit` does it, on Linux, before the app is built for
// Windows. The release does so by itself.
import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { copyFileSync, cpSync, existsSync, mkdirSync, readdirSync, readFileSync, renameSync, rmSync, statSync, writeFileSync } from "node:fs";
import { homedir } from "node:os";
import { basename, join } from "node:path";

const llvm = "20261215";
const cmake = "4.5.2";
const mingw = `https://github.com/mstorsjo/llvm-mingw/releases/download/${llvm}`;
const windows = { url: `${mingw}/llvm-mingw-${llvm}-ucrt-x86_64.zip`, sha: "3a8a99a53ba23f48e8f9c41214e3170a97aeb1b0b7d9dd2eb4e2c514669a2797" };
/** The same compiler for this computer, which makes what of ours goes into the learner's programs. */
const here = { url: `${mingw}/llvm-mingw-${llvm}-ucrt-ubuntu-22.04-x86_64.tar.xz`, sha: "7f4e94c4c3a22644d55d161c15c3c0cb4aae2373a83af87e460bb8c0af7058be" };
const maker = { url: `https://github.com/Kitware/CMake/releases/download/v${cmake}/cmake-${cmake}-windows-x86_64.zip`, sha: "146cb18047db605762c0ac1297fc52236d6d03ac0b866a40bbd680534d96d01d" };

/** Cygwin, for the lessons about processes, signals and sockets: its library and headers, what g++ has beside itself there, and a shell with its commands. */
// The mirrors of Cygwin throw old versions away, so what the kit takes stays with our releases, and the source of everything in it under a GPL too.
const kept = "https://github.com/otal-labs/low-level-learning/releases/download/windows-kit-1/";
const packages: [path: string, sha512: string][] = [
  ["x86_64/release/bash/bash-5.2.21-1.tar.xz", "c3a5594f1c248dd27a3b5aa10c31fb1651072eae878479d3d8cab09c28354ce4509a2fe230f176ad200a6484a561bc10c2dc9c74c4e9f03164190dac2e683d65"],
  ["x86_64/release/coreutils/coreutils-9.0-1.tar.xz", "530f47640d878f5953580f3556c492a93786191abe573322026b70206a46c7f17d05927784db3e7f2c044d1555f35941880316f7288b887eaec770a9eda4c687"],
  ["x86_64/release/cygwin/cygwin-3.6.12-1-x86_64.tar.xz", "c2ceaed3f6fb6c52c30c3fc06fe0ace4b5d9c452dc0a20fd31ffbeb46fd3f98cdea82136ff2feb6d889cb56731336808925f93b85bd9315f5fd544848a2bc582"],
  ["x86_64/release/cygwin/cygwin-devel/cygwin-devel-3.6.12-1-x86_64.tar.xz", "923b4b3215f4432a444d1e77170eaea4cbfb08b537942cc2df29f6137c7bc49543131fd09a6d49c874bf4b4dec06fb2b3f55b203df5842dbc81505181af4bf8a"],
  ["x86_64/release/gcc/gcc-core/gcc-core-14.4.0-1-x86_64.tar.zst", "c463f27075353dbbbb05878a3695c2651a81da0032f75b71f121dece745aa3d646b7f03180618844aa5372be358d5dc2e0efc0fffde80f9216eae3ef5b3d963e"],
  ["x86_64/release/gcc/gcc-g++/gcc-g++-14.4.0-1-x86_64.tar.zst", "1d316bbe5dab14ee65366e2e3381e3863dd3e48bf6a9deae2ca4acd6628360377c4099071b7195ef25aa44e63b8b383a1d424d36835c6eef6954148949addd50"],
  ["x86_64/release/grep/grep-3.12-1-x86_64.tar.xz", "2ba28b5d93c352bc3f3f0f232e2052e6651b71cc535841f4ff8cedb23e61e9e4c030d7d5516ed9c797074e1a59cbf3a56732ca678cb0e986e86dcbbf25955976"],
  ["x86_64/release/attr/libattr1/libattr1-2.5.2-2-x86_64.tar.xz", "345b8f84b9c4df2eeea5e211dbaff5e0382aaee788435e1f4cc69f546e1603bbb45e9baec02a37d935674fcd55fb782d924c3a1540d2f829bde4969c96945ce4"],
  ["x86_64/release/gcc/libgcc1/libgcc1-14.4.0-1-x86_64.tar.zst", "5ac8a56e5eee285efcd6dbd05a473e795e181021d7194b8a98dfe2fa201a71f0abe2908e0b4c81490eb5ef472efaeac8e56a61a5f289eee4ad6e90e52a844ff8"],
  ["x86_64/release/gmp/libgmp10/libgmp10-6.3.0-1.tar.zst", "947cd56e1945ddf180622b453f17e6655b4ee3e79fcc91238370a8826b88cd07c31d939f1ed7b87d91344d46fee90af2560105267a9207dcca800cba72459191"],
  ["x86_64/release/libiconv/libiconv2/libiconv2-1.19-2-x86_64.tar.xz", "a1b23e24e0a495e7163923bcf40a4b933403e0826cfc0d9bde785bc92c909b8c4fb94b1e6b2c0242f4328a723855e72ff3baab9f557ef855b7fe7a7d901b0943"],
  ["x86_64/release/gettext/libintl8/libintl8-0.26-2-x86_64.tar.xz", "0c3fd1d1ff836e2b0dbfb4e7396c3b0edc55d3c09fb053c8a512340b197ebb5e751a146e40c42caee96df2ea097a4755dc2cf2aebbab9a688dcd7767b5bb62e5"],
  ["x86_64/release/ncurses/libncursesw10/libncursesw10-6.5+20240427-1.tar.xz", "08102f7a7083cb5663fecc46d819f2ece4123444a8f94c42300f03f7eebd40395f556c44b22ab58bf57321b44d9b8fb8b19358e535c7500d36e52d48b05dcca8"],
  ["x86_64/release/pcre2/libpcre2_8_0/libpcre2_8_0-10.50-1-x86_64.tar.zst", "954ee21424eabc5b204e54db2a8e9389c34f829fa2dc141e49e93af2e17c52c505821bb08e8310e675cc54400c8a94c0257d7e182b8909cca8965ae7c37036d5"],
  ["x86_64/release/readline/libreadline7/libreadline7-8.2-2.tar.xz", "1d27576cf49b056f35f90ad933e39c5d946bc271ddcd109daa98f95b97123b428256827889ff45ca8a76409cdb1afd0146e99c9b70150b302538356512acfe38"],
  ["x86_64/release/gcc/libstdc++6/libstdc++6-14.4.0-1-x86_64.tar.zst", "3d86409193c952618eee7e2dea32bdeb97f22ee800e13cc46f98b5095d4d0b1b31ac4336dc5819abb2d553ad1c2151619e9f6f337dfe921ba80fda1323f6f4e3"],
  ["x86_64/release/sed/sed-4.10-1-x86_64.tar.xz", "da5475344a1693f90fb560773ccca48eaf13af0e6bbcada9dcea658862bf7f46043b2d7365de0e2e235fb9a874fe784ad83bc29eb2fdbf3207cd8ad5e127b8b9"],
  ["x86_64/release/gettext/libintl-devel/libintl-devel-0.26-2-x86_64.tar.xz", "c3d1677a96073d4d6cb244da5046abf069842a422a8f75f0dd1806648e3a61cb8686f9d1700e033e65551c4de2ca1971a70f6c2232d5171ff5ddf50a1cb86543"],
];

const kit = "resources/windows-amd64/kit";
const cache = join(homedir(), ".cache", "low-level-kit");

const sha256 = (data: Buffer) => createHash("sha256").update(data).digest("hex");
const sha512 = (data: Buffer) => createHash("sha512").update(data).digest("hex");

function run(name: string, ...args: string[]) {
  if (spawnSync(name, args, { stdio: "inherit" }).status !== 0) throw new Error(`${name} failed`);
}

/** The folder of an unpacked archive. */
async function fetched({ url, sha }: { url: string; sha: string }) {
  const file = join(cache, basename(url));
  const folder = file.replace(/\.(zip|tar\.xz)$/, "");
  if (existsSync(join(folder, ".whole"))) return folder;
  if (!existsSync(file) || sha256(readFileSync(file)) !== sha) {
    console.log(`kit: downloading ${basename(url)}`);
    const data = Buffer.from(await (await fetch(url)).arrayBuffer());
    if (sha256(data) !== sha) throw new Error(`${url} is another file than the one that was looked at`);
    writeFileSync(file, data);
  }
  rmSync(folder, { recursive: true, force: true });
  if (file.endsWith(".zip")) run("unzip", "-q", file, "-d", cache);
  else run("tar", "-xf", file, "-C", cache);
  writeFileSync(join(folder, ".whole"), "");
  return folder;
}

/** The packages of Cygwin, unpacked over one another. */
async function unixFetched() {
  const [folder, here] = [join(cache, "cygwin/root"), join(cache, "cygwin/pkg")];
  mkdirSync(here, { recursive: true });
  const files = await Promise.all(
    packages.map(async ([path, sha]) => {
      const file = join(here, basename(path));
      if (!existsSync(file) || sha512(readFileSync(file)) !== sha) {
        const data = Buffer.from(await (await fetch(kept + basename(path))).arrayBuffer());
        if (sha512(data) !== sha) throw new Error(`${path} is another file than the one that was looked at`);
        writeFileSync(file, data);
      }
      return file;
    }),
  );
  rmSync(folder, { recursive: true, force: true });
  mkdirSync(folder, { recursive: true });
  for (const file of files) run("tar", "-xf", file, "-C", folder);
  return folder;
}

/** Is what the kit is made of still what it was made of? */
const sources = ["scripts/kit.ts", "windows/start.c", "windows/race.c", "windows/start-unix.c", "windows/terminal.sh", "windows/SOURCES.txt", "windows/utf8.manifest"];
const made = sha256(Buffer.concat(sources.map((file) => readFileSync(file))));
const mark = join(kit, "made");
if (existsSync(mark) && readFileSync(mark, "utf8") === made) process.exit(0);

mkdirSync(cache, { recursive: true });
const [from, tools, builder] = [await fetched(windows), await fetched(here), await fetched(maker)];
const staging = `${kit}.new`;
rmSync(staging, { recursive: true, force: true });
mkdirSync(join(staging, "bin"), { recursive: true });

// Other processors, other ways to the same program, and what no lesson has a use for stay out.
const other = /(aarch64|arm64ec|armv7|i686|i386)[-.\w]*$/;
const programs =
  /^(clang(\+\+)?|clang-23|gcc|g\+\+|cc|c\+\+|clangd|ld\.lld|llvm-(ar|ranlib|nm|objdump|readelf|size|strings|strip|objcopy|addr2line|symbolizer)|ar|ranlib|nm|readelf|size|strings|strip|addr2line|lldb|lldb-server|lldb-argdumper|mingw32-make)\.exe$|^(libLLVM-23|libclang-cpp|liblldb|libpython3(\.14)?|libc\+\+|libunwind|libwinpthread-1|libclang_rt\.asan_dynamic-x86_64)\.dll$|^(x86_64-w64-windows-gnu|mingw32-common)\.cfg$/;
const copy = (path: string, keep: (path: string) => boolean) => cpSync(join(from, path), join(staging, path), { recursive: true, filter: (file) => keep(file.slice(from.length + 1)) });
copy("bin", (path) => path === "bin" || programs.test(basename(path)));

// Of the headers and libraries for Windows itself those stay that C and C++ need, and what a beginner finds in a tutorial: windows and buttons, drawing,
// sound, files, the console, the network. A header brings along whatever it includes.
const plain =
  "assert complex conio crtdbg ctype direct dirent dos errno fcntl fenv float getopt intrin inttypes io iso646 libgen limits locale malloc math mbctype mbstring memory new process pthread sched search semaphore setjmp share signal stdarg stddef stdint stdio stdlib string strings tchar time uchar unistd utime wchar wctype";
const everyday =
  "windows windowsx bcrypt commctrl commdlg dbghelp dwmapi icmpapi initguid iphlpapi knownfolders lmcons mmsystem mstcpip objbase psapi richedit setupapi shellapi shlobj shlwapi synchapi timeapi tlhelp32 userenv uxtheme versionhelpers wincrypt winhttp wininet winsock2 winspool ws2tcpip wtsapi32 xinput";
const libraries =
  "advapi32 bcrypt c++ c++abi c++experimental comctl32 comdlg32 crypt32 dbghelp dwmapi gdi32 imm32 iphlpapi kernel32 m mingw32 mingwex moldname msimg32 msvcrt mswsock ntdll ole32 oleaut32 psapi pthread rpcrt4 setupapi shell32 shlwapi synchronization ucrt ucrtbase unwind user32 userenv uuid uxtheme version winhttp wininet winmm winpthread winspool ws2_32 wtsapi32 xinput";
const headers = new Map(readdirSync(join(from, "include")).map((name) => [name.toLowerCase(), name])); // they include each other in any case
const wanted = new Set<string>();
function want(name: string) {
  const file = headers.get(name.toLowerCase());
  if (!file || wanted.has(file) || !file.endsWith(".h")) return;
  wanted.add(file);
  wantIncluded(join(from, "include", file));
}
function wantIncluded(file: string) {
  for (const [, name] of readFileSync(file, "latin1").matchAll(/^\s*#\s*include(?:_next)?\s*[<"]([^>"]+)[>"]/gm)) want(name!);
}
for (const name of `${plain} ${everyday}`.split(" ")) want(`${name}.h`);
for (const folder of ["sys", "psdk_inc"]) for (const file of readdirSync(join(from, "include", folder))) wantIncluded(join(from, "include", folder, file));
copy("include", (path) => /^include(\/(c\+\+|sys|psdk_inc)(\/|$)|$)/.test(path) || wanted.has(path.slice("include/".length)));
copy("lib", (path) => !other.test(path) && !/-arm\.a$/.test(path) && !/\/lib\/linux$|(fuzzer|stats|orc_rt|profile_rocm|loop_detect)/.test(path));
const linked = new Set(libraries.split(" "));
copy("x86_64-w64-mingw32/lib", (path) => !/\.(l?a)$/.test(path) || linked.has(basename(path).replace(/^lib|(\.dll)?\.l?a$/g, "")));
copyFileSync(join(staging, "bin/mingw32-make.exe"), join(staging, "bin/make.exe")); // so it is called in the lessons, and in Makefiles
// A manifest beside a program counts as its own. With it make understands the paths of somebody whose name is not plain English.
for (const name of ["make", "mingw32-make"]) copyFileSync("windows/utf8.manifest", join(staging, `bin/${name}.exe.manifest`));
copyFileSync(join(builder, "bin/cmake.exe"), join(staging, "bin/cmake.exe"));
cpSync(join(builder, "share"), join(staging, "share"), { recursive: true, filter: (path) => !/\/(Help|bash-completion|emacs|vim|aclocal|include)$/.test(path) });

// What goes into every program is in the compiler's own settings, so that make, cmake and a terminal take it along too.
run(join(tools, "bin/x86_64-w64-mingw32-clang"), "-std=c17", "-O2", "-Wall", "-Wextra", "-Werror", "-c", "windows/start.c", "-o", join(staging, "lib/start.o"));
run(join(tools, "bin/x86_64-w64-mingw32-clang"), "-std=c17", "-O2", "-mcx16", "-Wall", "-Wextra", "-Werror", "-c", "windows/race.c", "-o", join(staging, "lib/race.o"));
const settings = join(staging, "bin/x86_64-w64-windows-gnu.cfg");
writeFileSync(settings, `${readFileSync(settings, "utf8").trimEnd()}\n-D_assert=lesson_assert\n$<CFGDIR>/../lib/start.o\n$-Wl,--stack,8388608\n`);

const gcc14 = "usr/lib/gcc/x86_64-pc-cygwin/14";
const unix = await unixFetched();
const both = (path: string, to = path, keep = (_: string) => true) => cpSync(join(unix, path), join(staging, "unix", to), { recursive: true, verbatimSymlinks: true, filter: (file) => keep(file) });
both("usr/include", "usr/include", (file) => !/\/usr\/include\/(w32api|rpc\/|ncurses)/.test(file));
both(`${gcc14}/include`);
for (const file of ["crtbegin.o", "crtend.o", "libgcc.a", "libgcc_s.dll.a", "libstdc++.dll.a"]) both(`${gcc14}/${file}`);
for (const file of ["crt0.o", "libcygwin.a"]) both(`usr/lib/${file}`);
// Without a dll of its own beside it nothing here starts, and the lessons' programs start these commands.
both("usr/bin", "bin", (file) => !file.includes("/usr/bin/") || (/\.(exe|dll)$/.test(file) && !/(gcc|g\+\+|c\+\+|cpp|gcov|lto|gfortran|strace|cygcheck|dumper|ldd|cygpath-|ssp|profiler|gmondump|minidumper|regtool|setfacl|getfacl|mkgroup|mkpasswd|passwd|pldd|ldh|gencat|locale|iconv|tzset|umount|mount|chattr|lsattr|getconf|setmetamode|ps)[-.\w]*\.exe$/.test(file)));
copyFileSync(join(staging, "unix/bin/bash.exe"), join(staging, "unix/bin/sh.exe"));
mkdirSync(join(staging, "unix/tmp"));
writeFileSync(join(staging, "unix/tmp/.keep"), "");
mkdirSync(join(staging, "unix/etc"));
copyFileSync("windows/terminal.sh", join(staging, "unix/etc/terminal.sh"));
run(join(tools, "bin/clang"), "--no-default-config", "--target=x86_64-pc-cygwin", `--sysroot=${unix}`, "-O2", "-Wall", "-Wextra", "-Werror", "-c", "windows/start-unix.c", "-o", join(staging, "unix/usr/lib/start.o"));

// Everybody's licence, and where the source is.
const licences = join(staging, "licences");
mkdirSync(licences);
copyFileSync(join(from, "LICENSE.TXT"), join(licences, "llvm-mingw.txt"));
cpSync(join(from, "x86_64-w64-mingw32/share"), join(licences, "mingw-w64"), { recursive: true });
copyFileSync(join(from, "python/LICENSE.txt"), join(licences, "python.txt"));
cpSync("windows/licences", licences, { recursive: true });
// CMake's own, and those of the libraries inside of it.
cpSync(join(builder, "doc/cmake"), join(licences, "cmake"), { recursive: true, filter: (path) => !/\/html$|\.(html|qch)$/.test(path) });
copyFileSync("windows/SOURCES.txt", join(licences, "SOURCES.txt"));
for (const name of readdirSync(join(unix, "usr/share/doc")))
  for (const file of readdirSync(join(unix, "usr/share/doc", name)))
    if (/^(COPYING|LICEN[CS]E|CYGWIN_LICENSE|AUTHORS)/.test(file)) cpSync(join(unix, "usr/share/doc", name, file), join(licences, name, file));

// A library can ask for another one by itself, and then a program only fails where it is used.
for (const folder of ["lib", "x86_64-w64-mingw32/lib"])
  for (const file of readdirSync(join(staging, folder), { recursive: true, encoding: "utf8" }).filter((name) => /\.[ao]$/.test(name)))
    for (const [, name] of readFileSync(join(staging, folder, file), "latin1").matchAll(/DEFAULTLIB:"?([\w-]+)/gi))
      if (!linked.has(name!.toLowerCase())) throw new Error(`${file} needs the library ${name}, which is left out`);

writeFileSync(join(staging, "made"), made);
rmSync(kit, { recursive: true, force: true });
renameSync(staging, kit);
console.log(`kit: ${Math.round(Number(spawnSync("du", ["-sk", kit], { encoding: "utf8" }).stdout.split("\t")[0]) / 1024)} MB in ${kit}, ${statSync(join(kit, "lib/start.o")).size} bytes of ours`);
