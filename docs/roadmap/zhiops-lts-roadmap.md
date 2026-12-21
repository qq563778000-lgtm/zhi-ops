# ZhiOps 长期支持版本（LTS）演进路线图与实施规划

> 制定日期：2026-12-21  
> 适用范围：ZhiOps（Zhi运维平台）v2.x LTS 长期支持演进  
> 战略定位：**方向 A（团队/企业级多节点标准化运维平台）为主干 + 方向 B（fnOS 风格 Web Desktop OS 与 AIOps 工作站）为体验与智能翼，双轨穿插融合交付。**

---

## 1. 核心架构契约（已定稿）

1. **发布与升级双通道（`stable` + `edge`）**
   - 推送语义化 Tag（`vX.Y.Z`）：发布正式 `stable` Release（`make_latest: true`，`prerelease: false`），生产环境默认订阅。
   - 推送 `main` 分支：自动刷新固定预发布 Tag `edge`（`prerelease: true`，`make_latest: false`，资产命名 `zhiops-edge-linux-{arch}.tar.gz` + `.sha256`），通过 SHA256 区分每次主干构建。
   - Web 面板与 `zhictl upgrade` 均支持切换 `stable` / `edge` 通道（持久化于 `core.db` 的 `UpgradeChannel` 设置项，默认 `stable`）。
2. **多节点集群控制面与远程升级架构**
   - 延续主控端主动调用受控端（HTTPS 指纹锁定 / CA / mTLS + `ZhiOps-Node-Token`）的零侵入通信基座。
   - 主控内置后台并发巡检调度器（30s~60s）：实时健康与资源摘要写内存缓存并同步更新 `nodes` 表状态，同时写入轻量 SQLite 滚动时序指标表（默认保留 7 天自动清理），支撑集群趋势大盘与连续失败离线告警。
   - 在 `zhiops-agent` 新增受现有 TLS/Token 鉴权保护的 `/api/v2/settings/upgrade/*` 接口，支持双模升级：
     - **直连模式**：受控机直接从 Release 源或内网镜像下载安装包；
     - **主控中转模式（无外网受控机）**：主控端按目标架构统一下载并校验安装包，流式上传（带 SHA256 校验）至受控机 staging 目录，受控机脱离自身 cgroup 执行 `zhictl upgrade --package ... --yes` 并回传状态与支持一键回滚。
3. **团队多用户与 RBAC 权限治理**
   - 在 `core.db` 引入用户、角色与资源授权表，内置 **4 类实用角色**：`super_admin（超管）` / `ops_admin（运维）` / `developer（研发）` / `auditor（只读审计）`。
   - 支持**节点分组级 + 功能模块级**授权，操作审计记录真实操作人身份，认证层预留 OIDC / LDAP / 企微 / 飞书 SSO 扩展接口。
4. **双轨融合交付原则**
   - 每个里程碑主干推进方向 A 的核心运维闭环，同时交付对应方向 B 的桌面化与智能化能力，确保长期支持版本在“稳定性”与“体验差异化”上同步演进。

---

## 2. 分阶段里程碑路线图

### 阶段 P0：工程止血与基座加固（立即执行）

**目标**：消除构建膨胀、发布污染、社区版遗留限制与基础质量门禁缺口。

- [x] **P0.1 路线图落盘**：创建 `docs/roadmap/zhiops-lts-roadmap.md` 固化 LTS 契约与里程碑。
- [x] **P0.2 修复前端构建产物残留**：在 `frontend/vite.config.ts` 中增加仅清理 `../core/cmd/server/web/assets` 的构建插件（保留 `web.go`、`static`、`favicon.png`），防止历史 hash JS 被 `go:embed` 打入 `zhiops-core` 造成体积膨胀。
- [x] **P0.3 落地 `stable` + `edge` 双通道全链路**：
  - `.github/workflows/build-release.yml`：`main` 发 `edge` Pre-release，`v*` 发 `stable` Latest Release，并补充 `go vet` 门禁。
  - `core/utils/upgrade` + `core/app/service/upgrade.go` + `setting.go` + `validator.go`：支持 `UpgradeChannel`（`stable` / `edge`），放行 `edge` tag 与跨通道更新评估，补齐单测。
  - `scripts/deploy/zhictl`：`zhictl upgrade` 支持 `--channel <stable|edge>` 及 `edge` tag 升级/回滚。
  - 前端升级抽屉与版本记录抽屉：支持通道切换、展示通道与 Pre-release 标识。
- [x] **P0.4 清除社区版遗留硬限制与品牌残余**：
  - 放开 `core/utils/xpack/community.go` 与 `agent/utils/xpack/community.go` 中 `VMCountLimit` 的 `1` 台限制（返回 `0` 表示无限制）。
  - 清理 12 个前端语言包中未被引用的旧品牌孤立键。

**P0 验收标准**：
- `cd core && go vet ./... && go test ./...` 全部通过；
- `cd agent && go vet ./... && go test ./...` 全部通过；
- `cd frontend && npm run type-check && npm run build:pro` 通过，且 `core/cmd/server/web/assets` 无历史构建残留。

---

### 阶段 M1：多节点集群运维闭环 + DesktopOS 实时感知

**方向 A（多节点核心闭环）**：
1. [x] **主控后台并发巡检调度器 & SQLite 滚动指标表**（M1-A 已完成）
   - 新增 `node_metrics` 滚动表（CPU、内存、磁盘、负载、网络速率、健康状态、延迟，默认保留 7 天自动裁剪）。
   - 巡检器支持可配置间隔、并发限流、连续 N 次失败判定离线并触发恢复事件。
2. [x] **多节点聚合监控大盘**（M1-A 已完成，集成于 `/nodes` 集群总览标签页）
   - 一屏汇总全部节点在线率、总核数/总内存/总磁盘、实时资源矩阵、历史趋势 ECharts 曲线、异常节点与 Agent 版本一致性提示。
3. [x] **原生告警中心补全**（M1-A 已完成）
   - 落地节点离线/恢复告警与 CPU/内存/磁盘阈值告警，支持滞回恢复与静默冷却。
   - 补齐飞书、企业微信、钉钉（含加签）、自定义 Webhook 原生推送与一键测试发送。
4. [x] **远程 Agent 双模一键升级与批量运维**（M1-B 已完成）
   - `zhiops-agent` 新增 `/api/v2/settings/upgrade/*`（状态查询、直连触发、流式包上传+校验、回滚）与 `/api/v2/settings/node/exec`。
   - 主控端支持多选节点灰度/批量升级（自动按节点架构统一下载并支持主控中转流式推包与直连双模），实时轮询各节点进度与一键回滚。
   - 多节点并发批量命令执行（支持本机与受控节点、超时与输出截断保护、终端风格汇总展示）。

**方向 B（DesktopOS 融合体验，M1-C 已完成）**：
1. [x] **DesktopOS 顶栏实时通知中心**：新增 `OsAlertPopover.vue`，聚合集群在线摘要、活跃告警红点徽标、单条/一键已读并支持 `?tab=alerts` 直达多节点告警中心。
2. [x] **多节点状态桌面小组件**：在 `DesktopWidgets.vue` 新增多节点集群健康卡片（总览在线率、CPU/RAM/DISK 均值、重点节点实时负载与活跃告警提醒条）。

---

### 阶段 M2：团队权限治理 + Java/Nginx 标准化交付流水线

**方向 A（团队治理与交付闭环）**：
1. [x] **多用户与内置 4 角色 RBAC 体系**（M2-A 已完成）
   - `core.db` 新增 `users` 与 `sso_providers` 表，存量单管理员零侵入保持默认 `super_admin`。
   - 正式启用 `CoreRBACMiddlewares()`（`TeamRBACMiddleware`），内置 `super_admin / ops_admin / developer / auditor` 4 角色，支持按节点分组与附加模块授权；操作与登录审计记录真实用户名。
   - 认证抽象层落地 `core/utils/sso/provider.go` 并提供 OIDC / LDAP / 企业微信 / 飞书配置持久化与前端管理页（`/settings/users`）。
2. [x] **Java 应用 + 宿主机 Nginx 轻量级 CI/CD 闭环**（M2-B 已完成）
   - Java 应用升级支持制品库 URL 直接拉取（可选 Authorization 与 SHA256 校验）与持久化 CI/CD 流水线一键触发。
   - 新增 `agent/utils/nginxupstream` 实现宿主机 Nginx Upstream `down` 标记优雅摘流、`nginx -t` 校验热重载与 `defer` 自动切回流量。
3. [ ] **跨节点备份治理**
   - 汇总各节点快照/数据库备份状态、定时巡检备份完整性与异机恢复指引。

**方向 B（DesktopOS & 生态增强）**：
1. [x] **DesktopOS 角色感知**（M2-A 同步完成）：桌面图标、Launchpad、Dock 与顶栏多节点切换器均按 RBAC 角色与授权节点范围动态过滤。
2. [x] **动态 Ecosystem 仓库**（M2-B 同步完成）：新增 `/core/ecosystem/*` 动态源同步与团队自定义 Compose 套件 CRUD，Ecosystem Hub 自动融合内置/远程/自定义套件并同步至 DesktopOS 桌面。

---

### 阶段 M3：AIOps 深度融合 + 受控 MCP 运维底座

**方向 A + B 融合落地（M3 已完成核心交付）**：
1. [x] **场景化运维 Copilot（人机协同）**
   - 新增可复用 `frontend/src/components/ai-ops-copilot/`（内置离线启发式预检 + 流式多轮对话与思考折叠，零外部依赖直接复用已配置大模型账号）。
   - 已无缝接入 Java 应用日志故障诊断、宿主机 Nginx 配置安全审查与错误日志诊断、多节点集群告警事件根因 SOP 诊断。
2. [x] **企业级受控多节点 MCP 运维端点（`/ai/mcp/zhiops`）**
   - 升级 `core/utils/xpack/helper/mcp.go` 与 `auth_helper.go`，解除 `local` 单机限制，支持按节点组 RBAC 发现与调用全部授权受控节点。
   - 在 `core/utils/xpack/providers/mcp.go` 加固 MCP 高危边界（强制拦截用户权限、系统升级、远程批量升级与批量命令执行等高危接口）并补齐边界单测。
3. [ ] **长期工程可持续性（持续演进）**
   - 引入前端 Vitest 单元测试与 Playwright 核心链路 E2E 测试（登录、DesktopOS、多节点切换、升级面板、RBAC 越权拦截）。
   - 持续收敛无用的 `xpack` 空壳代码，保持代码库清晰可维护。
