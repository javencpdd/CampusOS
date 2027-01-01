# 旧文档站与架构说明封存

本次替换公开教程前保留 73 个文件的当时内容，含一份尚未跟踪的风格包说明。原位置、大小及逐文件摘要见 [sources.json](sources.json)，压缩包摘要见 [SHA256SUMS](SHA256SUMS)。本机备份在 `backups/source/legacy/v1.2.334/documentation.zip`，未入库。

```sh
python3 archive/verify.py --index archive/legacy/v1.2.334 backups/source/legacy/v1.2.334
```

可在命令末尾加 `--restore` 和一个全新的目录解出原文。历史链接只用于追溯旧代码和进度。当前开发、部署与用户说明见[文档门户](../../../docs/README.md)。
