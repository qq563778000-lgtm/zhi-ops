<p align="center">
  <img src="frontend/src/assets/images/zhi-logo.svg" alt="Zhi运维平台" width="240" />
</p>

<h1 align="center">Zhi运维平台 (ZhiOps)</h1>

<p align="center">
  团队标准化私有化部署与 Linux 服务器运维管理平台
</p>

<p align="center">
  <a href="https://www.gnu.org/licenses/gpl-3.0.html"><img src="https://img.shields.io/badge/License-GPL%20v3-1890FF.svg" alt="License: GPL v3"></a>
  <a href="https://github.com/qq563778000-lgtm/zhi-ops"><img src="https://img.shields.io/badge/Repo-zhi--ops-1890FF.svg" alt="Repository"></a>
</p>

---

## 项目简介

**Zhi运维平台（ZhiOps）** 是一款面向团队标准化交付与私有化部署场景的现代化 Linux 服务器运维管理面板。通过直观的 Web 控制台提供主机、网站、SSL、运行环境、容器、数据库、安全防火墙及 AI 工具等一站式运维管理能力，并移除了商业版授权体系与原厂外链依赖，适合企业内网与私有化环境使用。

## 核心功能

- **网站与运行环境管理**：支持 OpenResty / Nginx 站点配置、反向代理、HTTPS/SSL 证书签发与自动续签，以及 PHP、Node.js、Java、Go、Python、.NET 等多语言运行环境托管。
- **主机与可视化运维**：提供 CPU/内存/磁盘/网络实时监控、在线终端、文件管理、进程与系统服务管理、计划任务与系统快照备份恢复。
- **容器与编排管理**：完整支持 Docker 容器、镜像、网络、存储卷及 Docker Compose 编排管理，默认采用 `zhiops-network` 网络与 `ZhiOps-` 容器命名规范。
- **数据库管理**：支持 MySQL / MariaDB、PostgreSQL、Redis、MongoDB 等常见数据库实例运维、账号权限及备份恢复。
- **安全与防火墙**：内置 UFW / iptables / nftables / firewalld 防火墙规则编排（`ZHIOPS_*` / `NFT_ZHIOPS_*` 链管理）、端口转发、Fail2ban 与 ClamAV 安全巡检。
- **AI 与 MCP 能力**：支持本地大模型/智能体接入与标准化 MCP（Model Context Protocol）服务端点（`/ai/mcp/zhiops`）。

## 技术栈

- **前端**：Vue 3 + TypeScript + Vite + Element Plus + Pinia + Tailwind CSS / SCSS
- **后端**：Go 1.27 + Gin + GORM + SQLite + Cobra + Viper（采用 `zhiops-core` 与 `zhiops-agent` 双进程架构）
- **控制工具**：`zhictl` 命令行管理入口

## 架构目录

```text
zhi-ops/
├── core/       # 平台核心服务（鉴权、路由代理、Web 静态资源托管、CLI）
├── agent/      # 节点运维代理（主机、网站、SSL、容器、数据库、防火墙等执行模块）
├── frontend/   # Web 管理前端
├── scripts/    # 运维、诊断与打包部署脚本（含 scripts/deploy）
└── Makefile    # 统一构建与打包脚本
```

## 本地构建与打包部署

### 环境要求

- Go >= 1.27
- Node.js >= 20 & npm
- Linux 目标运行环境（跨平台编译支持通过 `GOOS=linux` 构建）

### 构建与打包步骤

1. **构建前端静态资源**：

```bash
cd frontend
npm ci
npm run build:pro
```

2. **编译并打包安装压缩包**（在项目根目录执行）：

```bash
# Linux 本机构建并生成 build/zhiops-<version>-linux-<arch>.tar.gz
make package_on_linux

# 或仅编译二进制（支持交叉编译 Linux amd64/arm64）
cd core && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags '-s -w' -o ../build/zhiops-core ./cmd/server/main.go
cd ../agent && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags '-s -w' -o ../build/zhiops-agent ./cmd/server/main.go
```

3. **部署安装与服务管理**（解压发布包后在目标 Linux 主机执行）：

```bash
tar -xzf zhiops-<version>-linux-<arch>.tar.gz
cd zhiops-<version>-linux-<arch>
sudo bash install.sh

# 常用管理命令
zhictl status
zhictl user-info
zhictl restart all
```

4. **私有化配套 GitHub 资源仓库（默认源）**：

- 应用商店：`https://github.com/qq563778000-lgtm/zhi-ops-appstore`（`dist` 分支）
- 公共资源：`https://github.com/qq563778000-lgtm/zhi-ops-resources`（脚本、GeoIP、语言包、vLLM/精选模型清单）
- MCP 服务：`https://github.com/qq563778000-lgtm/zhiops-mcp`（容器镜像：`ghcr.io/qq563778000-lgtm/zhiops-mcp-server:v2.0.0`）
- ACME 证书库：`https://github.com/qq563778000-lgtm/lego`
- KVM 辅助组件：`https://github.com/qq563778000-lgtm/zhi-ops/releases/tag/assets-v1`

5. **环境变量覆盖**（可选内网镜像源配置）：

- `ZHIOPS_REPO_URL`：自定义安装包与发布元数据仓库地址
- `ZHIOPS_RESOURCE_URL`：自定义公共资源下载仓库地址
- `ZHIOPS_APP_REPO_URL`：自定义应用商店索引与包镜像仓库地址
- `ZHIOPS_KVM_HELPER_BASE_URL`：自定义 KVM 辅助组件下载基址

## 相关文档

- 贡献指南：[CONTRIBUTING.md](CONTRIBUTING.md)
- 安全策略：[SECURITY.md](SECURITY.md)
- 行为准则：[CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)
- 开源协议：[LICENSE](LICENSE)

## 版权与许可

- 版权归属：**中国人民群众**
- 开源协议：[GNU General Public License v3.0](LICENSE)
