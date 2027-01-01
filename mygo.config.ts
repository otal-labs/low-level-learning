import { defineConfig } from "mygo-cli";

export default defineConfig({
  // The app's name, set only here: the window title, the builds and the data folder follow it.
  name: "LowLevelLearning",
  identifier: "dev.onik.lowlevellearning",
  version: "0.1.7",
  // `mygo dev` runs devCommand and loads devUrl; `mygo build` runs
  // buildCommand and embeds frontendDist into the app.
  devUrl: "http://localhost:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "dist",
  bindings: "src/mygo.ts",
  out: "build",
  // The app and the release script read the repository of the releases here. Installed apps take only what is signed with the other half of this key, and only for this identifier.
  updates: { publicKey: "nkZ1obaiTbV/XeFy8/CJrFPIPOEBwsRvWy6Y+47UmIA=", github: "otal-labs/low-level-learning" },
  macos: {
    minimumSystemVersion: "14.0",
    // macOS shows it when it asks the first time.
    infoPlist: { NSMicrophoneUsageDescription: "So that the tutor hears you in a call. Your voice stays on this computer." },
  },
  // The uninstaller also removes the Linux system that runs the programs on Windows.
  windows: { installerInclude: "scripts/installer.nsh" },
  // The archive with install.sh is always made too: it is the way that updates itself, which an app that a package put into /opt cannot.
  // The package that only the voice needs is recommended in internal/app/mygo-plugin.json.
  linux: {
    formats: ["deb", "rpm", "pkgbuild"],
    maintainer: "LowLevelLearning <otal-labs@users.noreply.github.com>",
    comment: "Learn C and C++ with a tutor",
    categories: ["Education", "Development"],
    depends: {
      deb: ["g++ (>= 4:13)", "make", "cmake", "gdb"],
      // The sanitizers by what is in them: Fedora and openSUSE name their packages differently.
      rpm: ["gcc-c++ >= 13", "libasan.so.8()(64bit)", "libubsan.so.1()(64bit)", "libtsan.so.2()(64bit)", "make", "cmake", "gdb", "/usr/bin/perl", "util-linux"],
      arch: ["gcc", "make", "cmake", "gdb", "perl"],
    },
  },
});
