import { isTarget, maxBytes, problems, type Pack } from "@campusos/theme-schema";

export async function readSource(file: File) {
  if (file.size > maxBytes) throw new Error("文件不能超过 256 KiB。");
  try {
    return new TextDecoder("utf-8", { fatal: true }).decode(await file.arrayBuffer());
  } catch {
    throw new Error("请使用 UTF-8 编码的 JSON 文件。");
  }
}

export function checkSource(value: string) {
  if (new TextEncoder().encode(value).length > maxBytes) return "文件不能超过 256 KiB。";
  try {
    return problems(JSON.parse(value)).join(" ");
  } catch {
    return "JSON 格式有误，请检查引号和括号。";
  }
}

export function download(pack: Pack) {
  if (!isTarget(pack.target) || problems(pack).length) return;
  const url = URL.createObjectURL(new Blob([JSON.stringify(pack)], { type: "application/json" }));
  const a = document.createElement("a");
  a.href = url;
  a.download = pack.id + "-" + pack.version + ".json";
  a.click();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
