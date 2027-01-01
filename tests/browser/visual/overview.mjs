// Build the quick reference from pixels already embedded in the offline
// report. Use desktop scenes for all cards so the layouts are comparable.
import { readFile } from "node:fs/promises";
export async function overview(page, path) {
  await page.setViewportSize({ width: 1800, height: 1000 });
  const css = await readFile(new URL("../../visual/overview.css", import.meta.url), "utf8");
  await page.evaluate(async css => {
    const { results, frames } = JSON.parse(document.getElementById("report").textContent);
    const mark = document.querySelector(".mark").cloneNode(true);
    document.querySelector("style").textContent = css;
    document.body.replaceChildren();
    function add(parent, tag, text) {
      const node = document.createElement(tag);
      if (text) node.textContent = text;
      parent.append(node);
      return node;
    }
    const header = add(document.body, "header");
    header.append(mark);
    add(header, "h1", "官方风格一览");
    add(header, "p", "12 套风格　 /　 1366 × 910 桌面实测");
    const main = add(document.body, "main");
    for (const [target, name] of [["web", "用户端"], ["admin", "管理端"], ["personal-space", "个人空间"]]) {
      const section = add(main, "section");
      const list = results.filter(r => r.target === target);
      const title = add(section, "h2", name);
      add(title, "span", String(list.length).padStart(2, "0"));
      const grid = add(section, "div");
      for (const item of list) {
        const card = add(grid, "article");
        const mode = item.id.endsWith("-night") ? "dark" : "light";
        const scene = item.scenes.find(s => s.width === 1366 && s.mode === mode);
        const image = add(card, "img");
        image.alt = item.name;
        image.src = "data:image/png;base64," + frames[scene.key];
        const label = add(card, "h3", item.name);
        add(label, "small", item.id);
        add(card, "p", item.description);
      }
    }
    await Promise.all(Array.from(document.images, img => img.decode()));
    await document.fonts.ready;
    if (document.images.length !== 12 || document.documentElement.scrollWidth > innerWidth) {
      throw new Error("incomplete style overview");
    }
  }, css);
  await page.screenshot({ fullPage: true, path });
}
