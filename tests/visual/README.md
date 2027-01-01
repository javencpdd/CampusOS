# 风格与页面验收

从仓库根目录执行。先按[模块化实例开发](../../docs/help/模块化实例开发.md)安装工作区依赖，准备本机的 Chrome 或 Chromium、Docker 与 PostgreSQL 16 测试镜像。

```bash
export CAMPUSOS_BROWSER=/usr/bin/google-chrome
make visual
```

浏览器在临时数据库中创建测试管理员、成员、版块和帖子，按正常授权调用安装及默认选择接口。无需配置运行中的站点。打开 `build/theme-review.html` 可离线选择目标、宽度、明暗模式和操作页。按左右键切换，点击图片放大或下载 PNG。`build/theme-review-overview.png` 把 12 套风格的桌面实测图并排展示，方便快速比较。页面和相邻的 JSON 报告由 `build/theme-captures/` 中的原始结果生成。

## 管理与设备授权

`make access-visual` 使用五组浏览器流程，在一次性测试站点生成 `build/access-review.html`。打开后可在管理插件、管理模型和设备授权三组操作中翻阅 23 张截图，按方向键切换或点击图片查看原图。相邻的 JSON 记录截图尺寸和摘要。`build/access-review-overview.png` 是桌面预览。

只采集白名单中的步骤。弹窗只截取可见视口，密码和一次性密钥不进入图册。模型请求只发给本机模拟服务。每次在新目录采集并自动清理原始截图。生成后会在离线浏览器中核对全部截图、摘要、原图下载、键盘操作、页面宽度和可自动检查的无障碍规则。该图册不含 Windows 原生界面。

## 检查口径

| 项目 | 实际核对的内容 |
| --- | --- |
| 官方预设 | 六套用户端、三套管理端、三套个人空间。检查已发布标识、区域次序、导航、列表或个人卡片的实际渲染及样式作用域 |
| 布局 | 1920 × 1080、1366 × 910、820 × 1040、390 × 844、320 × 760，每种各含深浅模式。页面无横向溢出。允许横向滚动的管理菜单必须显示当前项并提供全部功能入口 |
| 操作页 | 14 张流程截图，覆盖用户与管理登录、阅读、创作、导航、空间装扮、目录、导入、官方库、编辑与发布检查。其他业务流程和故障场景由 `make check` 覆盖 |
| 流量 | 登录后导航的 Resource Timing 记录。按用户端、管理端、空间分别最多 6、4、5 次 API 请求，其中一次获取所选风格版本，官方版本响应体不超过 2048 字节。变更视口或明暗模式不得重新读取业务接口 |
| 体积 | `js`、`css` 为资源编码后的响应体字节，`jsDecoded`、`cssDecoded` 为解码后的大小。统计可包含缓存资源，未含 HTTP 头。矩阵入口的 JS 与 CSS 合计按 100 KiB 编码体积检验。新配置文件冷启动单独使用 `make performance` |
| 无障碍 | axe-core 检查 WCAG 2.0、2.1 及 2.2 中可自动判断的 A 和 AA 规则。额外验证 13 组实际配色、可见焦点、强制颜色与减弱动效。浏览器解析颜色后按 sRGB 测量，文字配色下限为 4.5∶1 |

`review` 保留自动检查未能判断的选择器。`supplemental` 核对文字与实色背景、已知横幅渐变两端、手记横线及输入提示的计算颜色。生成报告前要求所有待复核项都有补测结果。仍需检查文字被图片遮挡、字形、操作顺序及读屏体验。浏览器尺寸模拟不涵盖实体手机键盘、系统手势或设备字体。

## 用真实候选复核

`make release-check` 会在原生和 Docker 浏览器场景完成后比较两套测量结果，并把所有截图差异记录到 `build/release-checks/<候选修订>/comparison.json`。两端和本地浏览器测试共用 `tests/fixtures/reading.txt` 的帖子标题与正文。

若需单独运行，按[部署手册](../../docs/help/模块化部署.md)校验候选目录和独立摘要后，为两种部署各选择一个新的截图目录。

```bash
export CAMPUSOS_SCREENSHOTS="$PWD/build/check-native"
./scripts/with-test-postgres.sh python3 -B tests/release/appearance.py native "$DIST" --checksum "$CHECKSUM"
export CAMPUSOS_SCREENSHOTS="$PWD/build/check-docker"
python3 -B tests/release/appearance.py docker "$DIST" --checksum "$CHECKSUM"
node tests/browser/visual/compare.mjs build/check-native build/check-docker
python3 tests/visual/report.py build/check-native --out build/native-review.html
node tests/browser/visual/review.mjs build/native-review.html
```

比对命令针对同一浏览器、同一候选。它先比较两组测量与扫描结果，再统计字节完全相同的 PNG。对不同 PNG 逐像素计算差异数量、最大通道差和最小外接矩形。矩形左上角包含在内，右下角不包含在内。动态发布时间、光栅化等差异均保留，由复核者结合原图判断。仅在测试全部通过后使用同一轮新生成的截图。
