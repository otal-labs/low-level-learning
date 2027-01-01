import type { Palette } from "../mygo";

/** The finished themes: for the day, then for the night. The first of each is the one that the page begins with, also in style.css. */
export const finished: Palette[] = [
  { id: "paper", name: "Paper", dark: false, corners: "", depth: "", fill: "", ground: "#f3f0ea", text: "#34302a", accent: "#1d6168", c: "#2365a8", cpp: "#a44c03",
    code: { keyword: "#8f2c86", type: "#0a6570", function: "#2354a6", string: "#3c6420", escape: "#a33d00", number: "#b0264b", constant: "#6a45b5", directive: "#7d5200", operator: "#5b564d", comment: "#6b6659" } },
  { id: "mist", name: "Mist", dark: false, corners: "small", depth: "flat", fill: "line", ground: "#edf0f3", text: "#2a3139", accent: "#005d83", c: "#455eaa", cpp: "#aa4429",
    code: { keyword: "#554da0", type: "#096868", function: "#065da0", string: "#006e30", escape: "#933d08", number: "#a3206f", constant: "#96353b", directive: "#7a5103", operator: "#495057", comment: "#5e646a" } },
  { id: "meadow", name: "Meadow", dark: false, corners: "", depth: "tinted", fill: "full", ground: "#ebf0e6", text: "#2b3329", accent: "#23643f", c: "#2365a8", cpp: "#8c5a03",
    code: { keyword: "#883b6a", type: "#0b6677", function: "#34589d", string: "#476706", escape: "#8b4501", number: "#6b45ad", constant: "#a82840", directive: "#735601", operator: "#4a5147", comment: "#61655e" } },
  { id: "blush", name: "Blush", dark: false, corners: "", depth: "tinted", fill: "", ground: "#f6eae9", text: "#3a2c2e", accent: "#8d2e4b", c: "#5d56a7", cpp: "#a74519",
    code: { keyword: "#933451", type: "#006774", function: "#5c4a9e", string: "#2c6b1c", escape: "#864900", number: "#1f5c9e", constant: "#8a2f8f", directive: "#775300", operator: "#584a4c", comment: "#695f5f" } },
  { id: "charcoal", name: "Charcoal", dark: true, corners: "", depth: "", fill: "", ground: "#242220", text: "#dcd7cd", accent: "#86c9c4", c: "#6ab0f6", cpp: "#f6a14f",
    code: { keyword: "#d79fe3", type: "#6fc9c6", function: "#8fbaf5", string: "#adce82", escape: "#f5b15f", number: "#f79fb4", constant: "#b4a9f7", directive: "#dfba6a", operator: "#bdb7ab", comment: "#a19b8f" } },
  { id: "harbour", name: "Harbour", dark: true, corners: "square", depth: "deep", fill: "", ground: "#1e2630", text: "#d2dae0", accent: "#6ec6db", c: "#57b5f1", cpp: "#e6ac3d",
    code: { keyword: "#ceacf7", type: "#59d4cd", function: "#82c5fe", string: "#88d9a5", escape: "#e3b667", number: "#f49ac1", constant: "#ff9f8f", directive: "#d4bd67", operator: "#b5bdc4", comment: "#9399a0" } },
  { id: "moss", name: "Moss", dark: true, corners: "small", depth: "deep", fill: "line", ground: "#202821", text: "#d8dbd0", accent: "#95c78a", c: "#5bb4f3", cpp: "#dab33a",
    code: { keyword: "#efa3c7", type: "#64d1d7", function: "#75caf2", string: "#afd28c", escape: "#e4b572", number: "#c0b0fa", constant: "#ff9f93", directive: "#d2bd70", operator: "#bbbeb4", comment: "#959c96" } },
  { id: "plum", name: "Plum", dark: true, corners: "", depth: "tinted", fill: "full", ground: "#2c212c", text: "#e1d8dd", accent: "#e89dc0", c: "#9ca1f8", cpp: "#ff9a64",
    code: { keyword: "#f4a0c8", type: "#57d4d4", function: "#b7b5fd", string: "#96d798", escape: "#e7b369", number: "#8cc8fa", constant: "#ff9d8a", directive: "#d9bb66", operator: "#c4bbc1", comment: "#9c969c" } },
];
