# BigSmartie Blog

一座以 **潮汐与沙滩（Tide & Sand）** 为灵感的个人博客系统，前后端分离架构，内置知识树管理、黑胶音乐播放器、RSS/Sitemap 订阅与完整的自动化运维流水线。

线上站点：[https://bigsmartie.cn](https://bigsmartie.cn)

---

## 核心特性

- **潮汐与沙滩主题**：三栏响应式布局、分层海岸矢量插画与海图线稿装饰、明暗双主题切换、漂流瓶彩蛋与全局命令面板（`Ctrl / Cmd + K`）。
- **知识树与 Markdown 创作**：支持多级目录树管理、Markdown / Word（`.docx`）导入、代码高亮、KaTeX 数学公式、文章摘要与字数自动提取、置顶与草稿控制。
- **黑胶音乐播放器**：内置 QQ 音乐歌单全量代理与按需动态取链，支持管理员在后台配置 VIP Cookie 与 12 小时定时自动续期、跨页面断点续播以及 Web Audio 海浪白噪音兜底。
- **互动与聚合**：Gitee OAuth 登录、嵌套评论、友链管理，以及动态生成的 `/rss.xml`（RSS 2.0）与 `/sitemap.xml`。
- **自动化运维**：
  - **GitHub Actions CI/CD**：推送 `main` 分支按改动目录自动编译部署前后端，并校验 `/healthz`。
  - **进程守护**：`systemd` 托管后端服务，异常自动重启。
  - **数据库定时备份**：每日压缩导出 MySQL 并通过后端 CLI 上传至腾讯云 COS 归档。
  - **通知与巡检**：新评论异步邮件/Webhook 推送，每日自动巡检站点可用性、SSL 证书剩余有效期与 QQ 音乐 VIP 状态。

---

## 技术栈

| 模块 | 技术选型 |
| --- | --- |
| 后端 | Go · Gin · GORM · MySQL 8 · JWT · 腾讯云 COS SDK |
| 前端 | Vue 3 · Vite 7 · Pinia · Vue Router · `markdown-it` · KaTeX · `highlight.js` |
| 运维 | Nginx · `systemd` · GitHub Actions · Cron |

---

## 目录结构

```text
.
├── .github/workflows/
│   └── deploy.yml                # GitHub Actions 前后端分片自动部署工作流
├── backend/
│   ├── core/                     # 配置加载与 MySQL 自动迁移
│   ├── global/                   # 全局配置与数据库实例
│   ├── internal/
│   │   ├── api/                  # 文章、评论、友链、音乐、RSS/Sitemap、上传等接口
│   │   ├── middleware/           # JWT 鉴权与管理员权限校验
│   │   ├── model/                # GORM 数据模型
│   │   ├── router/               # 路由与 CORS 配置
│   │   └── service/              # 业务逻辑层
│   ├── pkg/utils/                # COS 上传、SMTP/Webhook 通知、摘要提取、JWT 等工具
│   ├── config/
│   │   └── config.example.yaml   # 配置文件模板（实际 config.yaml 已忽略）
│   └── main.go                   # 服务入口与备份/通知 CLI
└── front/blog/
    ├── public/                   # 静态资源
    └── src/
        ├── api/                  # 后端接口封装
        ├── components/           # 布局、海岸 Hero、黑胶播放器、评论、关于页等组件
        ├── composables/          # 文章、播放器、滚动与主题状态组合式函数
        ├── styles/               # 设计 Token、布局与 Markdown 样式
        └── views/                # 首页、归档、分类、文章详情、编辑器等页面
```

---

## 本地开发

### 1. 启动后端

要求：Go 1.21+、MySQL 8.0+

```bash
cd backend
cp config/config.example.yaml config/config.yaml
# 按需填写 config/config.yaml 中的数据库、JWT、Gitee OAuth、COS 与邮件配置

go run .
```

后端默认监听 `:8080`，启动时会自动通过 GORM 建表与迁移字段。

### 2. 启动前端

要求：Node.js 20+

```bash
cd front/blog
npm install
npm run dev
```

前端开发服务器默认运行在 `http://localhost:5173`。

---

## 生产部署与自动化

### 后端内置运维 CLI

编译后的后端二进制除了作为 Web 服务运行外，还支持两个轻量运维命令（直接复用 `config/config.yaml`）：

```bash
# 将本地数据库备份文件上传至腾讯云 COS 的 backups/db/ 目录
./blog-backend -upload-backup /path/to/backup.sql.gz

# 通过已配置的 SMTP / Webhook 发送一条告警或测试通知
./blog-backend -notify-subject "巡检通知" -notify-alert "服务运行正常"
```

### GitHub Actions 自动部署

在仓库 `Settings → Secrets and variables → Actions` 中配置以下 3 个 Secret 后，每次推送至 `main` 分支即可自动构建并部署：

- `SERVER_HOST`：服务器公网 IP 或域名
- `SERVER_USER`：SSH 登录用户名（如 `root`）
- `SERVER_SSH_KEY`：对应的 SSH 私钥内容
- `VITE_CONTACT_EMAIL` / `VITE_CONTACT_PHONE` / `VITE_WECHAT_QR_URL`（可选）：前端个人联系信息与微信二维码地址，未配置时自动隐藏对应入口

### Nginx 路由要点

除了将 `/api/` 反向代理至后端 `http://127.0.0.1:8080` 外，建议同时将 `/rss.xml` 与 `/sitemap.xml` 代理到后端，其余路径回退至前端 `index.html`。

---

## License

MIT
