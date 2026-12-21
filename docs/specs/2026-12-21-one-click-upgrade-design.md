# ZhiOps 一键升级功能设计规格

## 1. 目标与边界

为 ZhiOps 增加本机原地一键升级能力，同时覆盖 **Web 面板**与 **CLI（`zhictl upgrade`）** 两个入口，并共用一套安全的校验、备份、切换、健康检查与自动回滚链路。

- **支持入口**：面板 Web UI 一键升级 + `zhictl upgrade` 命令。
- **更新检测**：同时支持**跨版本升级**（Release tag > 本地版本）与**同版本构建更新**（适配 `main` 推送覆盖 `v2.0.0` Release 资产的发布流程，通过对比远程资产 SHA256 与本机记录识别）。
- **部署模式**：聚焦本机原地升级，自动识别 **all-in-one（core + agent）** 与 **agent-only** 节点；不包含主控批量推送升级远程节点。
- **网络与代理**：默认访问 GitHub Releases，支持 `ZHIOPS_REPO_URL`、`ZHIOPS_GITHUB_API_URL` 环境变量覆盖，并复用面板已配置的 HTTP/HTTPS/SOCKS5 代理。

## 2. 架构设计

采用 **Go 控制面 + Bash 原子执行器（`zhictl upgrade`）** 分层架构：

1. **元数据层（all-in-one 与 agent-only 通用）**
   - `<BASE_DIR>/zhiops/upgrade/current.json`：记录当前安装构建的 `version`、`sha256`、`assetName`、`releaseUpdatedAt`、`installedAt`。
   - `<BASE_DIR>/zhiops/upgrade/status.json`：记录最近一次升级任务状态（`idle` / `downloading` / `staging` / `backing_up` / `stopping` / `replacing` / `restarting` / `verifying` / `succeeded` / `failed` / `rolled_back`）、进度步骤、目标版本、SHA256、错误信息、时间戳与备份目录。
   - all-in-one 节点同时保持 `core.db` 的 `SystemVersion` 与 `upgrade_logs` 表同步；所有节点更新 `/usr/local/bin/zhictl` 中的 `ORIGINAL_VERSION`。

2. **Go 控制面（`core/utils/upgrade/`、`core/app/service/upgrade.go`、`core/app/api/v2/upgrade.go`）**
   - `GET /core/settings/upgrade`：检测最新 Release 与本机版本/SHA256 差异，返回 `dto.UpgradeInfo`（含 `updateType`、`hasUpdate`、`currentVersion`、`currentSha256`、`targetVersion`、`targetSha256`、`assetName`、`releaseUpdatedAt`、`deployMode`、`releaseNote`、`latestVersion` 等）。
   - `GET /core/settings/upgrade/releases`：返回 Releases 列表及更新说明。
   - `POST /core/settings/upgrade/notes`：按指定版本获取 Release notes。
   - `POST /core/settings/upgrade`：校验并发锁与管理员权限，下载目标架构（`amd64`/`arm64`）压缩包与 `.sha256` 文件至 `<BASE_DIR>/zhiops/tmp/upgrade/staging/`，校验 SHA256 与压缩包安全性（拒绝路径穿越与缺少核心二进制），然后以脱离 `zhiops-core` cgroup 的方式启动 `zhictl upgrade --package ... --version ... --sha256 ... --yes`（优先 `systemd-run`，非 systemd 使用 `setsid nohup`）。
   - `GET /core/settings/upgrade/status`：返回 `status.json` 状态与最近 `upgrade_logs` 列表（含可回滚备份目录是否存在）。
   - `POST /core/settings/upgrade/rollback`：校验管理员权限与备份目录合法性，脱离进程组启动 `zhictl upgrade --rollback <backup_dir> --yes`。

3. **Bash 原子执行器（`scripts/deploy/zhictl upgrade`）**
   - 支持参数：
     - `zhictl upgrade` / `zhictl upgrade --check`
     - `zhictl upgrade --version <tag>`
     - `zhictl upgrade --package <tar.gz> [--version <tag>] [--sha256 <hex>]`
     - `zhictl upgrade --rollback [backup_dir]`
     - `--yes`（非交互确认）、`--repo-url <url>`、`--api-url <url>`
   - 执行步骤：
     1. 获取文件锁 `/var/lock/zhiops-upgrade.lock`（通过 `flock` 或 `mkdir` 原子锁兜底），防止并发升级。
     2. 自动检测部署模式（存在 `/usr/local/bin/zhiops-core` 或 `zhiops-core.service` / `/etc/init.d/zhiops-core` 为 `all-in-one`，否则 `agent-only`）。
     3. 若未传入 `--package`，从 GitHub API / `ZHIOPS_REPO_URL` 下载对应架构包与 `.sha256` 并校验。
     4. 在临时目录校验压缩包内容与架构（ELF 架构、无路径穿越、`zhiops-agent` 与 all-in-one 下的 `zhiops-core`、`zhictl`、`initscript/`、`lang/`）。
     5. 创建备份目录 `<BASE_DIR>/zhiops/tmp/upgrade/<version>-<YYYYMMDDHHMMSS>/original/`，备份 `zhiops/db`（清理孤立 `-wal`/`-shm`）、`zhiops-core`、`zhiops-agent`、`zhictl`、服务脚本、`lang/`、`GeoIP.mmdb`、`current.json`。
     6. 停止服务（all-in-one 先停 `zhiops-core` 再停 `zhiops-agent`）。
     7. 原子替换文件（`.tmp` + `mv`）；刷新 `zhictl` 时保留原有 `BASE_DIR`、`ORIGINAL_PORT`、`ORIGINAL_USERNAME`、`ORIGINAL_PASSWORD`、`ORIGINAL_ENTRANCE`、`LANGUAGE`、`PANEL_EDITION`、`CHANGE_USER_INFO`，仅更新 `ORIGINAL_VERSION`。
     8. 重载服务管理器并启动服务（agent 先、core 后）。
     9. 健康检查循环（默认最多 60 秒）：检查服务运行状态；all-in-one 额外探测本地端口响应。
     10. **失败自动回滚**：任一步骤或健康检查失败，立即用备份目录恢复二进制、DB、`zhictl`、服务脚本、`lang/`、`GeoIP.mmdb` 与 `current.json`，重新启动服务并写入 `status.json`（`state: "rolled_back"`）。
     11. **成功收尾**：更新 `current.json`、同步 `core.db` 的 `SystemVersion`（all-in-one）、写入 `upgrade_logs`（通过 `zhiops` 或 SQLite CLI）、按 `UpgradeBackupCopies` 保留最近份数、清理临时文件。

4. **前端 UI**
   - 启用 `GlobalStore.checkForUpgrade()` 调用 `loadUpgradeInfo()`，根据 `hasUpdate` 设置 `hasNewVersion`。
   - 更新 `frontend/src/components/system-upgrade/index.vue`：在版本号旁展示检查/升级入口按钮与状态徽标（发现新版本或同版本新构建）。
   - 完善 `frontend/src/components/system-upgrade/upgrade/index.vue`：展示当前 vs 目标版本、更新类型标签、发布时间、SHA256 前缀、Release Notes；触发升级后进入实时进度视图并轮询 `/core/settings/upgrade/status`，容忍服务重启期间的网络中断直至服务恢复后提示结果并刷新页面。
   - 完善 `frontend/src/components/system-upgrade/releases/index.vue`：展示 Releases 记录、备份份数设置以及本地升级历史与一键回滚入口。

## 3. 安全与容错

- 升级与回滚写操作校验登录会话与管理员权限（非企业版默认单管理员，若存在非空 `Role` 字段则要求为管理员角色或 `SuperAdminSessionUserID`）。
- 外部 HTTP 请求继续强制 TLS 校验与禁止 HTTPS→HTTP 降级重定向，支持代理配置。
- 下载产物强制 SHA256 校验，拒绝空哈希、哈希不匹配、路径穿越（`..` 或绝对路径）与架构不符的二进制。
- `zhictl upgrade` 执行前将自身拷贝到临时目录运行，避免覆盖 `/usr/local/bin/zhictl` 时影响运行中脚本。
- 回滚路径校验必须位于 `<BASE_DIR>/zhiops/tmp/upgrade/` 之内，防止任意目录读取或覆盖。

## 4. 测试计划

- **Core Go 单测**：版本与构建 SHA256 差异判定、`.sha256` 文件解析与验证、tar.gz 安全性校验（路径穿越与必备文件）、GitHub API/镜像 URL 拼接与响应解析、状态文件读写与回滚路径校验。
- **`zhictl upgrade` 隔离测试**（Linux/Bash 环境或 Git Bash 下 mock 服务管理器）：all-in-one 与 agent-only 正常升级、保留 `zhictl` 既有配置变量、健康检查失败自动回滚、手动回滚、备份份数清理。
- **Frontend**：`npm run type-check` 与 `npm run build:pro`。
