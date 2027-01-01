import { describe, expect, it } from "vitest";
import { TextSelection } from "prosemirror-state";
import { validURL } from "@campusos/article-ui";
import { initialState, serialize, link, inlineCode } from "../src/features/publishing/model/editor";
import { articleDrafts } from "../src/features/publishing/model/drafts";
import { blank, measure, problem, content, retained, selected } from "../src/features/publishing/model/manuscript";

describe("富文本结构与提交", () => {
  it("保留有格式的段落和纯文本中的尖括号", () => {
    const blocks = [
      { kind: "heading", spans: [{ text: "校园", bold: true }] },
      { kind: "paragraph", spans: [{ text: "中", link: "https://example.org/", italic: true }, { text: "<tag>", code: true }] },
      { kind: "quote", spans: [{ text: "引用" }] },
      { kind: "bullet", spans: [{ text: "第一项" }] },
      { kind: "code", spans: [{ text: "a\nb" }] },
      { kind: "paragraph", spans: [] },
    ];
    expect(serialize(initialState(blocks).doc)).toEqual(blocks);
    expect(serialize(initialState([{ kind: "heading", spans: [] }]).doc)).toEqual(blank().blocks);
  });

  it("URL、代码片段和段落之间的限制", () => {
    for (const url of ["ftp://example.org", "/x", "//foo", "https://@example.org", "https://a:b@example.org",
      "https://x:0", "https://x:65536", "https:///x", "https://a\\b", "https://a\u202eb", "https://a/" + "文".repeat(681)]) {
      expect(validURL(url)).toBe(false);
    }
    let state = initialState([{ kind: "paragraph", spans: [{ text: "内容" }] }]);
    const to = "https://example.org/手册";
    expect(link(to)(state)).toBe(false);
    state = state.apply(state.tr.setSelection(TextSelection.create(state.doc, 1, 3)));
    link(to)(state, tr => { state = state.apply(tr); });
    expect(serialize(state.doc)[0].spans).toEqual([{ text: "内容", link: to }]);
    inlineCode(state, tr => { state = state.apply(tr); });
    expect(serialize(state.doc)[0].spans).toEqual([{ text: "内容", code: true }]);
    expect(link(to)(state)).toBe(false);
  });

  it("按码点和链接目标计数，提交时剥离界面元数据", () => {
    const data = blank();
    const spans = [{ text: "🌳", link: "https://x" }];
    data.blocks = [{ kind: "paragraph", spans }];
    data.boardId = "a";
    data.title = "题";
    expect(measure(data.blocks)).toEqual({ length: 13, spans: 1, empty: false });
    expect(problem(data, measure(data.blocks))).toBe("");
    data.files = [
      selected({ id: "picture", name: "image.png", size: 1, mediaType: "image/png", revision: 2, references: 0, createdAt: "" }),
      retained({ id: "old", name: "old.txt", size: 9, mediaType: "text/plain", caption: " 说明 ", inline: false }),
    ];
    expect(content(data).files).toEqual([
      { objectId: "picture", objectRevision: 2, caption: "", inline: true },
      { keepId: "old", caption: "说明", inline: false },
    ]);
    expect(problem(data, { ...measure(data.blocks), length: 20001 })).toContain("20000");
    expect(problem(data, { ...measure(data.blocks), spans: 2001 })).toContain("2000");
  });

  it("新建和改稿分开，版本或账号变化时丢弃旧稿", () => {
    const drafts = articleDrafts();
    drafts.select("writer");
    drafts.open("").data.title = "新建";
    const edit = drafts.open("post", { ...blank(), revision: 2 });
    edit.data.title = "修订";
    const key = edit.command(content(edit.data)).commandId;
    drafts.select("writer");
    expect(drafts.open("").data.title).toBe("新建");
    expect(drafts.open("post", { ...blank(), revision: 2 }).command(content(edit.data)).commandId).toBe(key);
    expect(drafts.open("post", { ...blank(), revision: 3 }).data.title).toBe("");
    drafts.select("other");
    expect(drafts.open("").data.title).toBe("");
  });
});
