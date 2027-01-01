import { defineConfig } from "vitepress";

export default defineConfig({
  lang: "zh-CN",
  title: "CampusOS",
  description: "CampusOS 开源校园论坛、管理后台、个人 API 与 Windows 客户端",
  cleanUrls: true,
  srcExclude: ["README.md"],
  // Page dates also travel with a source export or a read-only Docker mount.
  lastUpdated: false,
  transformPageData(page) {
    const value = page.frontmatter.updatedAt;
    if (typeof value === "string" && /^\d{4}-\d{2}-\d{2}$/.test(value)) {
      const day = Date.parse(value + "T00:00:00Z");
      if (Number.isFinite(day) && new Date(day).toISOString().slice(0, 10) === value) {
        return { lastUpdated: day };
      }
    }
    throw new Error(page.relativePath + " requires updatedAt: 'YYYY-MM-DD'");
  },
  vite: {
    server: {
      watch: {
        ignored: [
          "**/dist/**",
          "**/.vitepress/dist/**",
          "**/.cache/**",
          "**/.campusos/**",
        ],
      },
    },
    plugins: [
      {
        name: "campusos-initial-favicon",
        apply: "serve",
        // Dev HTML must name the local icon before client hydration, too.
        transformIndexHtml() {
          return [
            {
              tag: "link",
              attrs: {
                rel: "icon",
                type: "image/png",
                href: "/campusos-logo.png",
              },
              injectTo: "head-prepend",
            },
          ];
        },
      },
    ],
  },
  head: [
    ["link", { rel: "icon", type: "image/png", href: "/campusos-logo.png" }],
    ["meta", { name: "theme-color", content: "#166534" }],
    ["meta", { name: "color-scheme", content: "light dark" }],
  ],
  markdown: {
    lineNumbers: true,
  },
  themeConfig: {
    siteTitle: false,
    logo: { src: "/campusos-logo.png", alt: "CampusOS 首页" },
    nav: [
      { text: "产品", link: "/#experience" },
      { text: "文档", link: "/guide/introduction" },
      { text: "个人工具", link: "/api/personal" },
      { text: "部署", link: "/deployment/docker-development" },
      { text: "插件开发", link: "/plugins/overview" },
      { text: "项目进展", link: "/project/current-roadmap" },
    ],
    sidebar: [
      {
        text: "开始使用",
        items: [
          { text: "项目介绍", link: "/guide/introduction" },
          { text: "第一次发帖", link: "/guide/getting-started" },
          { text: "图文与讨论", link: "/guide/structured-image-text" },
          { text: "文件、文档与空间", link: "/guide/web-ui-storage-notifications" },
          { text: "校园检索", link: "/guide/public-knowledge-search" },
          { text: "风格包与主页", link: "/guide/modular-appearance" },
        ],
      },
      {
        text: "个人工具",
        items: [
          { text: "设备密钥与撤销", link: "/guide/permission-configuration" },
          { text: "个人 API v1", link: "/api/personal" },
          { text: "Windows 客户端", link: "/guide/windows" },
          { text: "自编个人插件", link: "/plugins/create-first-plugin" },
        ],
      },
      {
        text: "站点治理",
        items: [
          { text: "插件的使用范围", link: "/plugins/overview" },
          { text: "审批与举报提示", link: "/plugins/package-import" },
          { text: "管理包开发", link: "/plugins/manifest" },
          { text: "管理模型与个人模型", link: "/guide/managed-ai" },
          { text: "外部连接", link: "/operations/integrations" },
          { text: "QQ 文档助手", link: "/plugins/qqbot-napcat-tutorial" },
        ],
      },
      {
        text: "部署与维护",
        items: [
          { text: "Docker 开发", link: "/deployment/docker-development" },
          { text: "本机源码开发", link: "/deployment/development" },
          { text: "环境配置", link: "/deployment/configuration" },
          { text: "Linux 部署", link: "/deployment/release" },
          { text: "Docker 部署", link: "/deployment/docker" },
          { text: "数据目录", link: "/operations/data-layout" },
          { text: "备份与恢复", link: "/operations/recovery" },
        ],
      },
      {
        text: "开发者",
        items: [
          { text: "从哪里读代码", link: "/guide/developer-learning-path" },
          { text: "项目架构", link: "/guide/architecture" },
          { text: "模块、插件与风格", link: "/guide/module-plugin-resource-boundaries" },
          { text: "接口受众", link: "/api/overview" },
          { text: "帖子接口", link: "/api/community" },
          { text: "生成合同", link: "/api/contracts" },
          { text: "开发与验证", link: "/contributing/workflow" },
        ],
      },
      {
        text: "进度与文档",
        items: [
          { text: "当前能力与验收", link: "/project/current-roadmap" },
          { text: "文档版本说明", link: "/project/document-lifecycle" },
        ],
      },
    ],
    search: {
      provider: "local",
      options: {
        translations: {
          button: { buttonText: "搜索文档", buttonAriaLabel: "搜索文档" },
          modal: {
            noResultsText: "没有找到相关内容",
            resetButtonTitle: "清除搜索",
            footer: {
              selectText: "选择",
              navigateText: "切换",
              closeText: "关闭",
            },
          },
        },
      },
    },
    outline: { level: [2, 3], label: "本页目录" },
    docFooter: { prev: "上一篇", next: "下一篇" },
    lastUpdated: {
      text: "最后更新",
      formatOptions: { dateStyle: "long", timeZone: "Asia/Shanghai", forceLocale: true },
    },
    darkModeSwitchLabel: "外观",
    sidebarMenuLabel: "目录",
    returnToTopLabel: "返回顶部",
    externalLinkIcon: true,
    socialLinks: [
      { icon: "github", link: "https://github.com/javencpdd/CampusOS" },
    ],
    footer: {
      message: "CampusOS · 连接校园里的每一种可能",
      copyright: "开源于 MIT 协议 · 项目官网与官方文档",
    },
  },
});
