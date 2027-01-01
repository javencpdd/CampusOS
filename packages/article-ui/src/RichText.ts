import { h, type VNode, type VNodeChild } from "vue";
import { validURL, type Article } from "./model";

type Block = Article["blocks"][number];

function text(block: Block, evidence: boolean) {
  const content: VNodeChild[] = [];
  for (const value of block.spans) {
    let element: VNodeChild = value.text;
    if (value.bold) element = h("strong", [element]);
    if (value.italic) element = h("em", [element]);
    if (value.code) element = h("code", [element]);
    if (value.link && validURL(value.link)) {
      // Evidence always exposes the literal destination without navigating.
      if (evidence) {
        content.push(element, h("small", " <" + value.link + ">"));
        continue;
      }
      element = h("a", { href: value.link, target: "_blank", title: value.link, rel: "noopener noreferrer nofollow" }, [element]);
    }
    content.push(element);
  }
  return content;
}

export function RichText({ blocks, evidence = false }: { blocks: Article["blocks"]; evidence?: boolean }) {
  const nodes: VNode[] = [];
  for (let i = 0; i < blocks.length; i++) {
    const block = blocks[i];
    switch (block.kind) {
      case "heading": nodes.push(h(evidence ? "h4" : "h2", text(block, evidence))); break;
      case "quote": nodes.push(h("blockquote", text(block, evidence))); break;
      case "code": nodes.push(h("pre", [h("code", text(block, evidence))])); break;
      case "bullet": {
        const items = [h("li", text(block, evidence))];
        while (blocks[i + 1]?.kind === "bullet") items.push(h("li", text(blocks[++i], evidence)));
        nodes.push(h("ul", items));
        break;
      }
      default: nodes.push(h("p", text(block, evidence)));
    }
  }
  return h("div", { class: "prose" }, nodes);
}
