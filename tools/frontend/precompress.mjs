// Invoked in each application after Vite has emptied and rebuilt dist.
// Only static, content-addressed JS/CSS is eligible, never HTML or API data.
import { gzipSync, gunzipSync } from "node:zlib";
import { readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const assets = join("dist", "assets");
let count = 0, original = 0, compressed = 0;
for (const file of readdirSync(assets, { withFileTypes: true })) {
  if (!file.isFile() || !/\.(?:css|js)$/.test(file.name)) continue;
  const path = join(assets, file.name);
  const bytes = readFileSync(path);
  if (bytes.length < 1024) continue;
  const gzip = gzipSync(bytes, { level: 9 });
  if (gzip.length >= bytes.length) continue;
  if (!gunzipSync(gzip).equals(bytes)) throw new Error("Invalid gzip output for " + file.name);
  writeFileSync(path + ".gz", gzip, { flag: "wx" });
  count++;
  original += bytes.length;
  compressed += gzip.length;
}
console.log("Static gzip", { count, original, compressed });
