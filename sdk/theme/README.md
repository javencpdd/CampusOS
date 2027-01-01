# CampusOS 风格包 v3 开发工具

> 更新于 2027-01-01

风格包描述用户端、管理端或成员主页的外观。交付物是一个 UTF-8 JSON 文件。包里没有程序、模板、依赖安装、外部地址或任意 CSS。站点保留路由、组件、权限、提示和事件处理。请只放可以随风格公开分发的内容。

## 试做第一份风格

解压工具包后在目录内运行下列命令。预编译程序与压缩包标记的平台一致，执行和打开预览均无需连接服务。Linux 解压后若丢失执行权限，可先执行 `chmod +x ./campusos-theme`。

```bash
./campusos-theme init -target web -id club-night -out club
./campusos-theme validate -in club
./campusos-theme build -in club -out club.json
./campusos-theme preview -in club.json -out club.html
./campusos-theme unpack -in club.json -out copy
./campusos-theme build -in copy -out rebuilt.json
cmp club.json rebuilt.json
```

用浏览器直接打开 `club.html`。独立工具包的 HTML 内含编译好的预览组件，可切换页面、设备和明暗模式。它不会访问实例、账号或文件库。示例正文和导航用于检查外观，正式安装前请再次在目标站点核对。

在宿主项目根目录可以用 `go run ./tools/theme` 代替预编译程序。无前端资源的源码构建输出静态配色预览。运行 `make theme` 制作包含交互预览的工具包，运行 `make theme-test` 检查解压、脱离仓库构建与浏览器离线预览。独立包内的源码使用 Go 1.25 和标准库，可在其根目录用以下命令验证和编译。

```bash
GOWORK=off GOPROXY=off go test ./...
GOWORK=off GOPROXY=off go build -trimpath -o local-theme ./tools/theme
./local-theme validate -in examples/themes/river
```

## 编辑目录

编辑 `club` 下的固定文件。输出路径必须是现有父目录中的新路径，放在源目录外。不要加入其他文件或符号链接。可查看 `examples/themes/river` 中的四份源文件，`examples/themes/river.json` 是同一个示例的便携版本。

| 文件 | 内容 |
| --- | --- |
| `manifest.json` | `schema` 固定为 `campusos.style-pack/v3`，`engine` 固定为字符串 `3`。另有 `id`、`target`、`version`、`name`、`author`、`license` 和可选的 `description` |
| `tokens.json` | 浅色主色 `accent`、深色主色 `night`、装饰色 `highlight`，以及字体、密度和控件选择 |
| `layout.json` | `desktop`、`tablet`、`mobile`、`width`、`regions`，用户端另有 `navigation` |
| `surfaces.json` | 背景与各端支持的页面样式 |
| `images/logo.png` | 可选，仅用户端，最大 384 × 384 像素、32 KiB |
| `images/artwork.png` | 可选，用户端或个人空间，最大 1600 × 960 像素、144 KiB |

四份 JSON 各至多 64 KiB。PNG 仅限单帧，禁止文本元数据、额外帧和尾随内容。图片打包为原始 Base64 字符串，最终 JSON 总大小不超过 256 KiB。构建只选固定文件，拒绝重复键、大小写混淆、未知字段、缺失字段和不兼容版本。源文件顺序与缩进不影响构建输出。解包保留字段语义与原始图片字节，不承诺恢复原有空白或字段顺序。

标识以小写字母开头，后续限小写字母、数字或短横线，共 2 至 40 位。名称至多 24 字，作者和许可各 48 字，说明 160 字。文字使用单行纯文本，内部空格限普通空格。不要使用不可见控制符、替换字符或尖括号。不适用的字段必须省略，空字符串和空数组不能充当图片或布局设置。版本为三个 0 至 999 的数字段，无前导零。站点以目标和标识认定同一包，发布更新必须高于历史最高版本，回滚不释放已使用的版本号。

## 设计参数

颜色写成小写 `#rrggbb`。浅色主色与白色的对比度至少为 6 比 1，深色主色与 `#192630` 至少为 7 比 1。装饰色只用于图形。

| 字段 | 可选值 |
| --- | --- |
| mode | system、light、dark |
| font | sans、serif、editorial |
| size | normal、large |
| density | compact、regular、airy |
| corners | soft、compact、square |
| buttons | rounded、pill |
| shadow | none、soft、raised |
| icons | fine、regular、bold |
| motion | none、subtle、lively。管理端禁用 lively |

内容宽度可选 narrow、normal、wide，管理端禁用 narrow。背景 `texture` 可选 plain、grid、dots、glow，管理端固定 plain。设备宽度不超过 700 像素时用 mobile，701 至 1020 用 tablet，更宽时用 desktop。用户的显示模式和系统减少动效设置优先。

| 目标 | 桌面、平板和手机 | 必须完整排列的键 | 附加页面设置 |
| --- | --- | --- | --- |
| web | campus / portal / reader / gallery / forum / stream，split / stack，dock / drawer | regions 为 boards、feed、shortcuts。navigation 为 community、knowledge、documents、inbox | hero、list、reading |
| admin | sidebar / top，rail / stack，drawer | regions 为 community、resources、system | records 为 lines / zebra / cards |
| personal-space | center / split，stack，stack | regions 为 bio、note、interests | hero、profile |

`hero` 支持 campus、books、orbit、minimal、poster。`list` 支持 rows、cards、compact、masonry、feature。`reading` 支持 normal、focus、roomy。`profile` 支持 portrait、postcard、journal。不要给其他目标附加这些字段。管理包不能指定品牌图片和自定义插画。

## Go SDK

导入路径为 `github.com/campusos/CampusOS/sdk/theme`。包内只有标准库依赖。在独立工具包的模块中直接使用，或复制整个 `sdk/theme` 目录和许可到自己的 Go 模块并换成自己的导入路径。

```go
p := theme.New(theme.Web, "club-night")
p.Name = "校园读书会"
p.Surfaces.Hero = "books"
data, err := theme.Encode(p)
if err != nil {
    return err
}
_, err = theme.Parse(data)
return err
```

`Parse` 检查外部原文件，`Validate` 检查内存对象，`Encode` 生成规范 JSON。`Sources` 和 `Assemble` 在对象与源文件映射之间往返，调用方可以使用内存文件系统。读取磁盘前请按 `SourceLimit` 和 `MaxBytes` 限制输入，命令行实现已包含这些检查。

## 导入站点

实例所有者登录模块化管理端，打开「站点外观」，选择「导入风格包」。核对目标、来源、许可和版本，在多种宽度和深浅色下预览，再安装。安装会启用风格，初次安装保持站点默认不变。更新已有包时，选用它的页面会使用新版本。卸载前先解除默认选择。发布记录支持版本导出和回滚。
