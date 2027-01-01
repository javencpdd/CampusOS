---
updatedAt: '2027-01-01'
---

# 风格包与个人主页

<!--@include: ../../docs/help/模块化风格包.md#guide-->

## 离线创作

在仓库根目录运行 `make theme`。生成的工具压缩包内含对应平台的程序、Go SDK、示例、使用说明和可离线打开的交互预览组件。以下命令在 Linux 解压目录内运行。

```bash
./campusos-theme init -target web -id my-club -out club
./campusos-theme validate -in club
./campusos-theme build -in club -out club.json
./campusos-theme preview -in club.json -out preview.html
```

用浏览器打开 `preview.html` 核对效果。只把 `club.json` 交给管理员。完整的字段表、目标差异、图片规格和解包说明随工具提供，也可以在仓库的 `sdk/theme/README.md` 查看。
