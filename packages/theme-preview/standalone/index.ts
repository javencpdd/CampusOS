import "@campusos/design-tokens/tokens.css";
import "./standalone.css";
import { createApp, h } from "vue";
import { accepted, isTarget } from "@campusos/theme-schema";
import PreviewPanel from "../src/PreviewPanel.vue";

// The offline file is self-contained. Package bytes are data on an element,
// never javascript, HTML, stylesheet text, a path or a URL to fetch.
const mount = document.getElementById("theme-preview");
if (mount?.dataset.document) {
  const bytes = Uint8Array.from(atob(mount.dataset.document), ch => ch.charCodeAt(0));
  const raw = JSON.parse(new TextDecoder("utf-8", { fatal:true }).decode(bytes));
  const target = raw?.target;
  if (isTarget(target) && accepted(raw, target)) {
    const props = { pack: raw, target, brand: "CampusOS" };
    createApp({ render: () => h(PreviewPanel, props) }).mount(mount);
    mount.removeAttribute("data-document");
  }
}
