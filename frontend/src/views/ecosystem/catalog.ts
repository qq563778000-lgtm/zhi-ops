import type { Container } from '@/api/interface/container';
import type { OSAppDef } from '@/store/modules/desktop';

export type EcosystemCategory = 'all' | 'media' | 'storage' | 'dev' | 'ops' | 'home' | 'ai' | 'security';

export interface EcosystemSuiteDef {
    key: string;
    name: string;
    category: Exclude<EcosystemCategory, 'all'>;
    iconKey: string;
    defaultPort: number;
    openInNewTab?: boolean;
    tags: string[];
    summary: string;
    repoUrl: string;
    origin?: 'builtin' | 'custom' | 'remote';
    sourceName?: string;
    rawComposeYaml?: string;
    rawEnvTemplate?: string;
    buildCompose: (opts: { port: number; dataDir: string; tz: string }) => { compose: string; env: string };
}

export const ECOSYSTEM_CATALOG: EcosystemSuiteDef[] = [
    {
        key: 'openlist',
        name: 'OpenList',
        category: 'storage',
        iconKey: 'openlist',
        defaultPort: 5244,
        tags: ['网盘聚合', 'WebDAV', 'Go'],
        summary: '社区驱动的开源多存储网盘文件列表程序（AList 分支继任者），支持本地与各类对象存储挂载',
        repoUrl: 'https://github.com/OpenListTeam/OpenList',
        buildCompose: ({ port, dataDir, tz }) => ({
            env: `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}`,
            compose: `services:
  openlist:
    image: openlistteam/openlist:latest
    container_name: eco-openlist
    restart: unless-stopped
    ports:
      - "\${PORT}:5244"
    volumes:
      - "\${DATA_DIR}/data:/opt/openlist/data"
    environment:
      - TZ=\${TZ}
      - PUID=0
      - PGID=0
      - UMASK=022
`,
        }),
    },
    {
        key: 'jellyfin',
        name: 'Jellyfin',
        category: 'media',
        iconKey: 'jellyfin',
        defaultPort: 8096,
        tags: ['家庭影院', '硬件转码', '媒体库'],
        summary: '完全开源免费的跨平台家庭媒体中心，支持海报墙、字幕刮削、硬件解码与多端客户端',
        repoUrl: 'https://github.com/jellyfin/jellyfin',
        buildCompose: ({ port, dataDir, tz }) => ({
            env: `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}`,
            compose: `services:
  jellyfin:
    image: linuxserver/jellyfin:latest
    container_name: eco-jellyfin
    restart: unless-stopped
    ports:
      - "\${PORT}:8096"
    volumes:
      - "\${DATA_DIR}/config:/config"
      - "\${DATA_DIR}/media:/data/media"
    environment:
      - TZ=\${TZ}
      - PUID=0
      - PGID=0
`,
        }),
    },
    {
        key: 'navidrome',
        name: 'Navidrome',
        category: 'media',
        iconKey: 'navidrome',
        defaultPort: 4533,
        tags: ['无损音乐', 'Subsonic', '流媒体'],
        summary: '轻量级开源私人音乐流媒体服务器，完美兼容 Subsonic/OpenSubsonic 生态客户端',
        repoUrl: 'https://github.com/navidrome/navidrome',
        buildCompose: ({ port, dataDir, tz }) => ({
            env: `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}`,
            compose: `services:
  navidrome:
    image: deluan/navidrome:latest
    container_name: eco-navidrome
    restart: unless-stopped
    ports:
      - "\${PORT}:4533"
    volumes:
      - "\${DATA_DIR}/data:/data"
      - "\${DATA_DIR}/music:/music:ro"
    environment:
      - TZ=\${TZ}
      - ND_SCANSCHEDULE=1h
      - ND_LOGLEVEL=info
`,
        }),
    },
    {
        key: 'qbittorrent',
        name: 'qBittorrent',
        category: 'media',
        iconKey: 'qbittorrent',
        defaultPort: 8085,
        tags: ['BT 下载', 'PT 做种', 'RSS'],
        summary: '高性能开源 BT/PT 下载引擎与 Web 控制台，低内存占用且支持 RSS 自动订阅与分类规则',
        repoUrl: 'https://github.com/qbittorrent/qBittorrent',
        buildCompose: ({ port, dataDir, tz }) => ({
            env: `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}`,
            compose: `services:
  qbittorrent:
    image: linuxserver/qbittorrent:latest
    container_name: eco-qbittorrent
    restart: unless-stopped
    ports:
      - "\${PORT}:8085"
      - "6881:6881"
      - "6881:6881/udp"
    volumes:
      - "\${DATA_DIR}/config:/config"
      - "\${DATA_DIR}/downloads:/downloads"
    environment:
      - TZ=\${TZ}
      - PUID=0
      - PGID=0
      - WEBUI_PORT=8085
`,
        }),
    },
    {
        key: 'immich',
        name: 'Immich',
        category: 'storage',
        iconKey: 'immich',
        defaultPort: 2283,
        tags: ['AI 相册', '手机备份', '人脸识别'],
        summary: '高性能自托管照片与视频备份管理中心，具备 AI 语义搜索、人脸聚类与移动端自动同步',
        repoUrl: 'https://github.com/immich-app/immich',
        buildCompose: ({ port, dataDir, tz }) => ({
            env: `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}\nDB_PASSWORD=immich_zhiops_pg`,
            compose: `services:
  immich-server:
    image: ghcr.io/immich-app/immich-server:release
    container_name: eco-immich-server
    restart: unless-stopped
    ports:
      - "\${PORT}:2283"
    volumes:
      - "\${DATA_DIR}/upload:/usr/src/app/upload"
      - "/etc/localtime:/etc/localtime:ro"
    environment:
      - TZ=\${TZ}
      - DB_HOSTNAME=immich-postgres
      - DB_USERNAME=postgres
      - DB_PASSWORD=\${DB_PASSWORD}
      - DB_DATABASE_NAME=immich
      - REDIS_HOSTNAME=immich-redis
    depends_on:
      - immich-redis
      - immich-postgres

  immich-redis:
    image: docker.io/valkey/valkey:8-alpine
    container_name: eco-immich-redis
    restart: unless-stopped

  immich-postgres:
    image: ghcr.io/immich-app/postgres:14-vectorchord0.3.0-pgvectors0.2.0
    container_name: eco-immich-postgres
    restart: unless-stopped
    environment:
      - POSTGRES_PASSWORD=\${DB_PASSWORD}
      - POSTGRES_USER=postgres
      - POSTGRES_DB=immich
    volumes:
      - "\${DATA_DIR}/pgdata:/var/lib/postgresql/data"
`,
        }),
    },
    {
        key: 'nextcloud',
        name: 'Nextcloud',
        category: 'storage',
        iconKey: 'nextcloud',
        defaultPort: 8088,
        tags: ['私有云盘', '协同办公', 'CalDAV'],
        summary: '全功能企业级开源私有云协作平台，集网盘同步、在线文档、日历联系人与插件生态于一体',
        repoUrl: 'https://github.com/nextcloud/server',
        buildCompose: ({ port, dataDir, tz }) => ({
            env: `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}`,
            compose: `services:
  nextcloud:
    image: nextcloud:stable
    container_name: eco-nextcloud
    restart: unless-stopped
    ports:
      - "\${PORT}:80"
    volumes:
      - "\${DATA_DIR}/html:/var/www/html"
    environment:
      - TZ=\${TZ}
`,
        }),
    },
    {
        key: 'syncthing',
        name: 'Syncthing',
        category: 'storage',
        iconKey: 'syncthing',
        defaultPort: 8384,
        tags: ['P2P 同步', '端到端加密', '跨平台'],
        summary: '去中心化开源点对点文件实时同步工具，无需第三方服务器即可在多台主机与终端间安全同步',
        repoUrl: 'https://github.com/syncthing/syncthing',
        buildCompose: ({ port, dataDir, tz }) => ({
            env: `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}`,
            compose: `services:
  syncthing:
    image: syncthing/syncthing:latest
    container_name: eco-syncthing
    restart: unless-stopped
    ports:
      - "\${PORT}:8384"
      - "22000:22000/tcp"
      - "22000:22000/udp"
      - "21027:21027/udp"
    volumes:
      - "\${DATA_DIR}/data:/var/syncthing"
    environment:
      - TZ=\${TZ}
      - PUID=0
      - PGID=0
`,
        }),
    },
    {
        key: 'filebrowser',
        name: 'FileBrowser',
        category: 'storage',
        iconKey: 'filebrowser',
        defaultPort: 8082,
        tags: ['轻量网盘', '在线预览', '分享外链'],
        summary: '极简高效的 Web 文件管理器，支持多用户权限隔离、在线预览音视频文档与外链分享',
        repoUrl: 'https://github.com/filebrowser/filebrowser',
        buildCompose: ({ port, dataDir, tz }) => ({
            env: `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}`,
            compose: `services:
  filebrowser:
    image: filebrowser/filebrowser:latest
    container_name: eco-filebrowser
    restart: unless-stopped
    ports:
      - "\${PORT}:80"
    volumes:
      - "\${DATA_DIR}/srv:/srv"
      - "\${DATA_DIR}/database:/database"
      - "\${DATA_DIR}/config:/config"
    environment:
      - TZ=\${TZ}
`,
        }),
    },
    {
        key: 'gitea',
        name: 'Gitea',
        category: 'dev',
        iconKey: 'gitea',
        defaultPort: 3000,
        tags: ['Git 托管', 'CI/CD', 'Packages'],
        summary: '轻量快速的开源自托管 Git 代码协作平台，内置 Actions CI/CD、Issue 跟踪与制品仓库',
        repoUrl: 'https://github.com/go-gitea/gitea',
        buildCompose: ({ port, dataDir, tz }) => ({
            env: `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}`,
            compose: `services:
  gitea:
    image: gitea/gitea:latest
    container_name: eco-gitea
    restart: unless-stopped
    ports:
      - "\${PORT}:3000"
      - "2222:22"
    volumes:
      - "\${DATA_DIR}/data:/data"
      - "/etc/localtime:/etc/localtime:ro"
    environment:
      - TZ=\${TZ}
      - USER_UID=1000
      - USER_GID=1000
`,
        }),
    },
    {
        key: 'code-server',
        name: 'Code Server',
        category: 'dev',
        iconKey: 'code-server',
        defaultPort: 8443,
        openInNewTab: true,
        tags: ['云端 IDE', 'VS Code', '远程开发'],
        summary: '在浏览器中运行完整 VS Code 开发环境，随时随地通过网页连接服务器代码库与终端调试',
        repoUrl: 'https://github.com/coder/code-server',
        buildCompose: ({ port, dataDir, tz }) => ({
            env: `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}\nPASSWORD=zhiops_dev`,
            compose: `services:
  code-server:
    image: codercom/code-server:latest
    container_name: eco-code-server
    restart: unless-stopped
    ports:
      - "\${PORT}:8080"
    volumes:
      - "\${DATA_DIR}/config:/home/coder/.config"
      - "\${DATA_DIR}/workspace:/home/coder/project"
    environment:
      - TZ=\${TZ}
      - PASSWORD=\${PASSWORD}
`,
        }),
    },
    {
        key: 'memos',
        name: 'Memos',
        category: 'dev',
        iconKey: 'memos',
        defaultPort: 5230,
        tags: ['知识笔记', 'Markdown', '轻微博'],
        summary: '注重隐私的开源轻量级笔记与灵感卡片服务，支持 Markdown、标签检索与 API 开放集成',
        repoUrl: 'https://github.com/usememos/memos',
        buildCompose: ({ port, dataDir, tz }) => ({
            env: `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}`,
            compose: `services:
  memos:
    image: neosmemo/memos:stable
    container_name: eco-memos
    restart: unless-stopped
    ports:
      - "\${PORT}:5230"
    volumes:
      - "\${DATA_DIR}/data:/var/opt/memos"
    environment:
      - TZ=\${TZ}
`,
        }),
    },
    {
        key: 'uptime-kuma',
        name: 'Uptime Kuma',
        category: 'ops',
        iconKey: 'uptime-kuma',
        defaultPort: 3001,
        tags: ['服务探活', '状态页', '告警通知'],
        summary: '高颜值开源站点与服务可用性监控面板，支持 HTTP/TCP/Docker/DNS 探测与多渠道告警',
        repoUrl: 'https://github.com/louislam/uptime-kuma',
        buildCompose: ({ port, dataDir, tz }) => ({
            env: `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}`,
            compose: `services:
  uptime-kuma:
    image: louislam/uptime-kuma:1
    container_name: eco-uptime-kuma
    restart: unless-stopped
    ports:
      - "\${PORT}:3001"
    volumes:
      - "\${DATA_DIR}/data:/app/data"
      - "/var/run/docker.sock:/var/run/docker.sock:ro"
    environment:
      - TZ=\${TZ}
`,
        }),
    },
    {
        key: 'dozzle',
        name: 'Dozzle',
        category: 'ops',
        iconKey: 'dozzle',
        defaultPort: 8888,
        tags: ['容器日志', '实时流', '轻量'],
        summary: '零配置开源 Docker 容器实时日志聚合面板，毫秒级过滤多容器日志与资源指标',
        repoUrl: 'https://github.com/amir20/dozzle',
        buildCompose: ({ port, tz }) => ({
            env: `PORT=${port}\nTZ=${tz}`,
            compose: `services:
  dozzle:
    image: amir20/dozzle:latest
    container_name: eco-dozzle
    restart: unless-stopped
    ports:
      - "\${PORT}:8080"
    volumes:
      - "/var/run/docker.sock:/var/run/docker.sock:ro"
    environment:
      - TZ=\${TZ}
`,
        }),
    },
    {
        key: 'lucky',
        name: 'Lucky',
        category: 'security',
        iconKey: 'lucky',
        defaultPort: 16601,
        tags: ['DDNS', '反向代理', '端口转发'],
        summary: '专为 NAS 与家庭服务器打造的开源网络神器，集动态域名 DDNS、SSL 自动续期与反代转发于一体',
        repoUrl: 'https://github.com/gdy666/lucky',
        buildCompose: ({ port, dataDir, tz }) => ({
            env: `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}`,
            compose: `services:
  lucky:
    image: gdy666/lucky:latest
    container_name: eco-lucky
    restart: unless-stopped
    ports:
      - "\${PORT}:16601"
    volumes:
      - "\${DATA_DIR}/conf:/goodluck"
    environment:
      - TZ=\${TZ}
`,
        }),
    },
    {
        key: 'home-assistant',
        name: 'Home Assistant',
        category: 'home',
        iconKey: 'home-assistant',
        defaultPort: 8123,
        openInNewTab: true,
        tags: ['智能家居', 'IoT 自动化', '米家/HomeKit'],
        summary: '全球最活跃的开源智能家居中枢，支持跨品牌设备统一联动、自动化场景与能源看板',
        repoUrl: 'https://github.com/home-assistant/core',
        buildCompose: ({ port, dataDir, tz }) => ({
            env: `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}`,
            compose: `services:
  homeassistant:
    image: ghcr.io/home-assistant/home-assistant:stable
    container_name: eco-home-assistant
    restart: unless-stopped
    ports:
      - "\${PORT}:8123"
    volumes:
      - "\${DATA_DIR}/config:/config"
      - "/etc/localtime:/etc/localtime:ro"
    environment:
      - TZ=\${TZ}
`,
        }),
    },
    {
        key: 'open-webui',
        name: 'Open WebUI',
        category: 'ai',
        iconKey: 'open-webui',
        defaultPort: 3080,
        tags: ['AI 聊天', 'Ollama 前端', 'RAG 知识库'],
        summary: '高可扩展开源大模型交互工作台，无缝对接本机 Ollama 与 OpenAI 兼容接口并支持文档问答',
        repoUrl: 'https://github.com/open-webui/open-webui',
        buildCompose: ({ port, dataDir, tz }) => ({
            env: `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}`,
            compose: `services:
  open-webui:
    image: ghcr.io/open-webui/open-webui:main
    container_name: eco-open-webui
    restart: unless-stopped
    ports:
      - "\${PORT}:8080"
    extra_hosts:
      - "host.docker.internal:host-gateway"
    volumes:
      - "\${DATA_DIR}/data:/app/backend/data"
    environment:
      - TZ=\${TZ}
      - OLLAMA_BASE_URL=http://host.docker.internal:11434
`,
        }),
    },
    {
        key: 'vaultwarden',
        name: 'Vaultwarden',
        category: 'security',
        iconKey: 'vaultwarden',
        defaultPort: 8812,
        tags: ['密码库', 'Bitwarden 兼容', '2FA'],
        summary: 'Rust 编写的轻量级 Bitwarden 开源服务端，支持全平台浏览器插件与移动端加密密码同步',
        repoUrl: 'https://github.com/dani-garcia/vaultwarden',
        buildCompose: ({ port, dataDir, tz }) => ({
            env: `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}`,
            compose: `services:
  vaultwarden:
    image: vaultwarden/server:latest
    container_name: eco-vaultwarden
    restart: unless-stopped
    ports:
      - "\${PORT}:80"
    volumes:
      - "\${DATA_DIR}/data:/data"
    environment:
      - TZ=\${TZ}
`,
        }),
    },
    {
        key: 'adguardhome',
        name: 'AdGuard Home',
        category: 'security',
        iconKey: 'adguardhome',
        defaultPort: 3030,
        tags: ['DNS 去广告', 'DoH/DoT', '家长控制'],
        summary: '全网级开源 DNS 广告过滤与隐私保护服务，可自定义屏蔽规则、加密 DNS 与设备策略',
        repoUrl: 'https://github.com/AdGuardTeam/AdGuardHome',
        buildCompose: ({ port, dataDir, tz }) => ({
            env: `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}`,
            compose: `services:
  adguardhome:
    image: adguard/adguardhome:latest
    container_name: eco-adguardhome
    restart: unless-stopped
    ports:
      - "\${PORT}:3000"
      - "8053:80"
      - "5353:53/tcp"
      - "5353:53/udp"
    volumes:
      - "\${DATA_DIR}/work:/opt/adguardhome/work"
      - "\${DATA_DIR}/conf:/opt/adguardhome/conf"
    environment:
      - TZ=\${TZ}
`,
        }),
    },
];

export function parseEnvPort(envText?: string): string {
    if (!envText) return '';
    const match = envText.match(/^PORT\s*=\s*["']?(\d+)["']?/m);
    return match ? match[1] : '';
}

export function extractPortFromContainers(containers?: Container.ComposeContainer[]): string {
    if (!containers?.length) return '';
    for (const c of containers) {
        if (!c.ports?.length) continue;
        for (const p of c.ports) {
            // Formats: "0.0.0.0:8096->8096/tcp" or ":::8096->8096/tcp" or "8096->8096/tcp"
            const m = p.match(/(?:^|:)(\d+)->\d+/);
            if (m && m[1]) return m[1];
        }
    }
    return '';
}

export function resolveComposeStatus(info?: Container.ComposeInfo): 'running' | 'stopped' | 'partial' | 'none' {
    if (!info) return 'none';
    if (info.containerCount === 0 || info.runningCount === 0) return 'stopped';
    if (info.runningCount === info.containerCount) return 'running';
    return 'partial';
}

export function buildSuiteDefFromDTO(dto: {
    key: string;
    name: string;
    category: Exclude<EcosystemCategory, 'all'>;
    iconKey: string;
    defaultPort: number;
    openInNewTab?: boolean;
    tags: string[];
    summary: string;
    repoUrl: string;
    composeYaml: string;
    envTemplate: string;
    origin?: 'custom' | 'remote';
    sourceName?: string;
}): EcosystemSuiteDef {
    return {
        key: dto.key,
        name: dto.name,
        category: dto.category || 'ops',
        iconKey: dto.iconKey || 'containers',
        defaultPort: dto.defaultPort || 8080,
        openInNewTab: Boolean(dto.openInNewTab),
        tags: dto.tags || [],
        summary: dto.summary || '',
        repoUrl: dto.repoUrl || '',
        origin: dto.origin || 'custom',
        sourceName: dto.sourceName,
        rawComposeYaml: dto.composeYaml,
        rawEnvTemplate: dto.envTemplate,
        buildCompose: ({ port, dataDir, tz }) => {
            const baseEnv = `PORT=${port}\nDATA_DIR=${dataDir}\nTZ=${tz}`;
            const extraEnv = (dto.envTemplate || '').trim();
            return {
                env: extraEnv ? `${baseEnv}\n${extraEnv}` : baseEnv,
                compose: dto.composeYaml,
            };
        },
    };
}

export function buildEcosystemDesktopApps(
    composeItems: Container.ComposeInfo[],
    hostname: string,
    extraCatalog: EcosystemSuiteDef[] = [],
): OSAppDef[] {
    const apps: OSAppDef[] = [];
    const byName = new Map<string, Container.ComposeInfo>();
    for (const item of composeItems || []) {
        byName.set(item.name.toLowerCase(), item);
    }

    const mergedMap = new Map<string, EcosystemSuiteDef>();
    for (const suite of ECOSYSTEM_CATALOG) mergedMap.set(suite.key, suite);
    for (const suite of extraCatalog) mergedMap.set(suite.key, suite);

    for (const suite of mergedMap.values()) {
        const expectedStack = `eco-${suite.key}`;
        const matched = byName.get(expectedStack) || byName.get(suite.key);
        if (!matched) continue;
        const port =
            extractPortFromContainers(matched.containers) || parseEnvPort(matched.env) || String(suite.defaultPort);
        const url = `http://${hostname}:${port}`;
        const status = resolveComposeStatus(matched);
        apps.push({
            id: `eco:${suite.key}`,
            title: suite.name,
            path: url,
            iconKey: suite.iconKey,
            category: 'webapp',
            isExternal: true,
            openInNewTab: Boolean(suite.openInNewTab),
            defaultWidth: 1220,
            defaultHeight: 780,
            port,
            sourceType: 'ecosystem',
            status,
        });
    }
    return apps;
}
