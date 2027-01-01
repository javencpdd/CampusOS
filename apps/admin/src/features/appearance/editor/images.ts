export const limits = {
  logo: { title: "品牌标志", width: 384, height: 384, kib: 32 },
  artwork: { title: "自定义插画", width: 1600, height: 960, kib: 144 },
};
export type Asset = keyof typeof limits;

export async function artwork(file: File, kind: Asset) {
  const limit = limits[kind];
  if (file.size > limit.kib * 1024) throw new Error("原图超过 " + limit.kib + " KiB。");
  const header = new DataView(await file.slice(0,24).arrayBuffer());
  if (header.byteLength !== 24 || header.getUint32(0) !== 0x89504e47 || header.getUint32(4) !== 0x0d0a1a0a ||
      header.getUint32(12) !== 0x49484452) throw new Error("请选择有效的 PNG 图片。");
  if (header.getUint32(16) > limit.width || header.getUint32(20) > limit.height) throw new Error("图片尺寸超出限制。");
  // Use only the decoded pixels. No file name, original URL, metadata or
  // animation enters the draft or the exported package.
  const bitmap = await createImageBitmap(new Blob([file], { type: "image/png" }));
  try {
    const canvas = document.createElement("canvas");
    canvas.width = bitmap.width;
    canvas.height = bitmap.height;
    const ctx = canvas.getContext("2d");
    if (!ctx) throw new Error("当前浏览器无法处理图片。");
    ctx.drawImage(bitmap, 0, 0);
    const data = canvas.toDataURL("image/png").split(",")[1];
    if (!data || atob(data).length > limit.kib * 1024) throw new Error("去除元数据后的图片仍过大，请减小尺寸。");
    return data;
  } finally { bitmap.close(); }
}
