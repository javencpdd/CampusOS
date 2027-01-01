"use strict";
(() => {
  const byId = id => document.getElementById(id);
  const { browser, results = [], operations, frames, guides } = JSON.parse(byId("report").textContent);
  const dialog = document.querySelector("dialog");
  const variants = {
    campus: "校园三栏", portal: "门户", reader: "阅读", gallery: "画廊", forum: "论坛", stream: "信息流",
    split: "双栏", stack: "单栏", dock: "底部导航", drawer: "抽屉", center: "居中",
    sidebar: "侧栏", top: "顶部导航", rail: "紧凑侧栏",
  };
  const imageURL = key => "data:image/png;base64," + frames[key];
  let target = guides?.[0].id ?? "web", width = 1366, mode = "light", index = 0;
  const records = () => {
    if (guides) return operations.filter(item => item.target === target);
    return target === "operations" ? operations : results.filter(r => r.target === target);
  };
  const press = (group, property, value) => {
    for (const button of byId(group).querySelectorAll("button")) {
      button.setAttribute("aria-pressed", String(button.dataset[property] === String(value)));
    }
  };
  function open(item, title) {
    byId("large").src = imageURL(item.key);
    byId("large").alt = title;
    byId("caption").textContent = title;
    byId("download").href = imageURL(item.key);
    byId("download").download = item.key + ".png";
    dialog.showModal();
    dialog.scrollTo(0, 0);
  }

  function picture(item, label) {
    const modeName = item.mode === "dark" ? "深色" : item.mode ? "浅色" : "";
    const text = [label, modeName, item.width + " × " + item.height].filter(Boolean).join(" · ");
    const figure = document.createElement("figure");
    const button = document.createElement("button");
    const img = new Image();
    img.src = imageURL(item.key);
    img.alt = text;
    button.title = "查看原图";
    button.setAttribute("aria-label", "查看原图 " + text);
    button.addEventListener("click", () => open(item, text));
    button.append(img);
    const caption = document.createElement("figcaption");
    caption.textContent = [modeName || label, item.width + " × " + item.height, variants[item.variant]].filter(Boolean).join(" · ");
    figure.append(button, caption);
    return figure;
  }

  function render() {
    const group = records(), current = group[index];
    const operation = Boolean(guides) || target === "operations";
    press("targets", "target", target);
    press("list", "index", index);
    press("sizes", "width", width);
    press("modes", "mode", mode);
    byId("title").textContent = current.name;
    byId("description").textContent = current.description || "使用隔离实例完成的操作。选择截图可放大或另存原图。";
    byId("page").textContent = `${index + 1} / ${group.length}`;
    byId("toolbar").hidden = operation;
    const items = operation ? [current] : current.scenes.filter(s => s.width === width && (s.mode === mode || mode === "both"));
    byId("stage").replaceChildren(...items.map(item => picture(item, current.name)));
    const extra = items.flatMap(item => (item.supplemental ?? []).map(({ selector, ratio }) => {
      const li = document.createElement("li");
      const scheme = item.mode ? (item.mode === "dark" ? "深色 · " : "浅色 · ") : "";
      li.textContent = scheme + selector + "　" + ratio.toFixed(2) + "∶1";
      return li;
    }));
    byId("contrast").replaceChildren(...extra);
    const review = extra.length ? " · 补测 " + extra.length + " 处" : "";
    if (guides) {
      byId("metrics").textContent = "使用隔离测试账号拍摄。点击截图放大或保存原图。";
    } else if (operation) {
      byId("metrics").textContent = `自动检查通过 ${current.passes} 项${review}`;
    } else {
      const stats = current.resources;
      const ratio = Math.min(...items.map(i => i.ratio)).toFixed(2);
      byId("metrics").textContent = `接口 ${stats.api} 次，含风格包 ${stats.editions} 次（${stats.packBytes} 字节） · JS 与 CSS ${((stats.js + stats.css) / 1024).toFixed(1)} KiB · 配色最低对比度 ${ratio}∶1${review}`;
    }
    const list = byId("list");
    const choice = list.children[index];
    if (list.scrollWidth > list.clientWidth) list.scrollLeft = choice.offsetLeft - list.offsetLeft - (list.clientWidth - choice.offsetWidth) / 2;
    if (list.scrollHeight > list.clientHeight) list.scrollTop = choice.offsetTop - (list.clientHeight - choice.offsetHeight) / 2;
  }

  function select(next) {
    target = next;
    index = 0;
    const list = byId("list");
    list.replaceChildren(...records().map((record, id) => {
      const button = document.createElement("button");
      const thumb = new Image();
      thumb.src = imageURL(record.scenes?.[0].key ?? record.key);
      thumb.alt = "";
      button.dataset.index = id;
      button.append(thumb, record.name);
      button.addEventListener("click", () => { index = id; render(); });
      return button;
    }));
    render();
  }
  if (guides) {
    byId("theme-method").hidden = true;
    byId("guide-method").hidden = false;
    byId("list").setAttribute("aria-label", "选择操作步骤");
    byId("targets").replaceChildren(...guides.map(({ id, name }) => {
      const button = document.createElement("button");
      button.dataset.target = id;
      button.textContent = name;
      return button;
    }));
  }
  for (const button of document.querySelectorAll("[data-target]")) {
    button.addEventListener("click", () => select(button.dataset.target));
  }
  for (const button of document.querySelectorAll("[data-width]")) {
    button.addEventListener("click", () => { width = Number(button.dataset.width); render(); });
  }
  for (const button of document.querySelectorAll("[data-mode]")) {
    button.addEventListener("click", () => { mode = button.dataset.mode; render(); });
  }
  function move(delta) {
    index = (index + records().length + delta) % records().length;
    render();
  }
  byId("prev").addEventListener("click", () => move(-1));
  byId("next").addEventListener("click", () => move(1));
  document.addEventListener("keydown", e => {
    if (dialog.open || e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return;
    if (e.key === "ArrowLeft" || e.key === "ArrowRight") {
      e.preventDefault();
      move(e.key === "ArrowLeft" ? -1 : 1);
    }
  });
  byId("totals").textContent = guides ? `${guides.length} 组流程 · ${operations.length} 张截图` : `${results.length} 套风格 · ${operations.length} 个操作页 · ${Object.keys(frames).length} 张截图`;
  const platform = guides ? "" : `Linux · Chrome ${browser}。`;
  byId("scope").textContent = platform + "使用左右方向键切换项目，点击截图查看原图，按 Esc 关闭。";
  select(target);
})();
