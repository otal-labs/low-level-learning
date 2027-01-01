import "@fontsource-variable/inter/wght.css";
import "@fontsource-variable/jetbrains-mono/wght.css";
import "./style.css";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

const root = document.getElementById("root");
if (!root) throw new Error("index.html has no #root");

if (import.meta.env.DEV && new URLSearchParams(location.search).has("fake")) (await import("./fake/fake")).install();
const { Safe } = await import("./shell/safe");
const { Shell, start } = await import("./shell/shell");
start();
createRoot(root).render(
  <StrictMode>
    {/* A mistake outside of the panels would leave an empty window. */}
    <Safe>
      <Shell />
    </Safe>
  </StrictMode>,
);
