import { defineStore } from 'pinia';
import piniaPersistConfig from '@/config/pinia-persist';
import router from '@/routers';
import i18n from '@/lang';
import { hasRouteAccess } from '@/utils/rbac';
import { appendOsWindowQuery } from '@/utils/os-bridge';
import GlobalStore from './global';

export type DesktopLayoutMode = 'left-column' | 'top-row' | 'center-grid' | 'right-column';
export type DesktopIconSize = 'sm' | 'md' | 'lg';
export type DesktopSortMode = 'default' | 'name' | 'category';

export interface OSAppDef {
    id: string;
    titleKey?: string;
    title?: string;
    path: string;
    iconKey: string;
    remoteIcon?: string;
    category: 'system' | 'ops' | 'infra' | 'ai' | 'webapp';
    defaultWidth?: number;
    defaultHeight?: number;
    isExternal?: boolean;
    openInNewTab?: boolean;
    xpackOnly?: boolean;
    subtitleKey?: string;
    port?: string;
    sourceType?: 'core' | 'ecosystem' | 'appstore' | 'custom';
    status?: string;
}

export interface CustomWebAppDef {
    id: string;
    title: string;
    path: string;
    iconKey: string;
    openInNewTab?: boolean;
}

export interface OSWindow {
    id: string;
    appId: string;
    title: string;
    iconKey: string;
    remoteIcon?: string;
    rawPath: string;
    iframeSrc: string;
    isExternal: boolean;
    x: number;
    y: number;
    width: number;
    height: number;
    prevBounds?: { x: number; y: number; width: number; height: number };
    minimized: boolean;
    maximized: boolean;
    fullscreen?: boolean;
    snapState: 'none' | 'left' | 'right';
    zIndex: number;
    reloadNonce: number;
    currentPath: string;
}

export interface WallpaperPreset {
    id: string;
    nameKey: string;
    preview: string;
    background: string;
    accent: string;
}

export const WALLPAPER_PRESETS: WallpaperPreset[] = [
    {
        id: 'aurora-teal',
        nameKey: 'os.wallpaperAuroraTeal',
        accent: '#14b8a6',
        preview: 'radial-gradient(circle at 20% 20%, #0d9488 0%, #0f172a 55%, #050810 100%)',
        background:
            'radial-gradient(1100px 680px at 14% 16%, rgba(20, 184, 166, 0.42) 0%, transparent 60%), radial-gradient(900px 620px at 84% 22%, rgba(56, 189, 248, 0.28) 0%, transparent 58%), radial-gradient(880px 580px at 62% 88%, rgba(16, 185, 129, 0.22) 0%, transparent 60%), linear-gradient(145deg, #060b14 0%, #0b1526 52%, #07101c 100%)',
    },
    {
        id: 'deep-fjord',
        nameKey: 'os.wallpaperDeepFjord',
        accent: '#38bdf8',
        preview: 'radial-gradient(circle at 25% 25%, #0284c7 0%, #0f172a 60%, #020617 100%)',
        background:
            'radial-gradient(960px 640px at 22% 18%, rgba(14, 165, 233, 0.4) 0%, transparent 58%), radial-gradient(840px 600px at 80% 78%, rgba(99, 102, 241, 0.28) 0%, transparent 60%), linear-gradient(155deg, #030712 0%, #0a192f 55%, #060d19 100%)',
    },
    {
        id: 'obsidian-wave',
        nameKey: 'os.wallpaperObsidianWave',
        accent: '#2dd4bf',
        preview: 'radial-gradient(circle at 75% 25%, #115e59 0%, #111827 58%, #030712 100%)',
        background:
            'radial-gradient(1000px 580px at 78% 18%, rgba(45, 212, 191, 0.26) 0%, transparent 55%), radial-gradient(900px 540px at 16% 82%, rgba(30, 64, 175, 0.24) 0%, transparent 58%), linear-gradient(160deg, #05070c 0%, #0e1420 50%, #070a12 100%)',
    },
    {
        id: 'titanium-dusk',
        nameKey: 'os.wallpaperTitaniumDusk',
        accent: '#f59e0b',
        preview: 'radial-gradient(circle at 28% 28%, #0f766e 0%, #1e293b 55%, #0f172a 100%)',
        background:
            'radial-gradient(920px 600px at 18% 22%, rgba(245, 158, 11, 0.24) 0%, transparent 58%), radial-gradient(980px 620px at 82% 76%, rgba(20, 184, 166, 0.34) 0%, transparent 60%), linear-gradient(140deg, #0b1120 0%, #172033 50%, #0c1322 100%)',
    },
    {
        id: 'alpine-mist',
        nameKey: 'os.wallpaperAlpineMist',
        accent: '#0d9488',
        preview: 'radial-gradient(circle at 30% 30%, #99f6e4 0%, #cbd5e1 60%, #94a3b8 100%)',
        background:
            'radial-gradient(960px 620px at 18% 18%, rgba(20, 184, 166, 0.32) 0%, transparent 62%), radial-gradient(880px 600px at 84% 26%, rgba(56, 189, 248, 0.28) 0%, transparent 60%), radial-gradient(760px 500px at 54% 88%, rgba(16, 185, 129, 0.22) 0%, transparent 60%), linear-gradient(150deg, #e2e8f0 0%, #cbd5e1 48%, #dde7f0 100%)',
    },
    {
        id: 'starlight-nas',
        nameKey: 'os.wallpaperStarlightNas',
        accent: '#22d3ee',
        preview: 'radial-gradient(circle at 70% 25%, #0891b2 0%, #090d16 65%, #03050a 100%)',
        background:
            'radial-gradient(860px 560px at 72% 20%, rgba(34, 211, 238, 0.32) 0%, transparent 56%), radial-gradient(780px 520px at 20% 72%, rgba(20, 184, 166, 0.26) 0%, transparent 58%), linear-gradient(170deg, #03050a 0%, #091121 55%, #050914 100%)',
    },
];

export const CORE_DESKTOP_APPS: OSAppDef[] = [
    {
        id: 'ecosystem',
        titleKey: 'menu.ecosystem',
        path: '/ecosystem',
        iconKey: 'ecosystem',
        category: 'infra',
        defaultWidth: 1200,
        defaultHeight: 760,
        sourceType: 'core',
    },
    {
        id: 'files',
        titleKey: 'menu.files',
        path: '/hosts/files',
        iconKey: 'files',
        category: 'system',
        defaultWidth: 1160,
        defaultHeight: 720,
        sourceType: 'core',
    },
    {
        id: 'appstore',
        titleKey: 'menu.app',
        path: '/apps/all',
        iconKey: 'appstore',
        category: 'ops',
        defaultWidth: 1180,
        defaultHeight: 740,
        sourceType: 'core',
    },
    {
        id: 'containers',
        titleKey: 'menu.container',
        path: '/containers/container',
        iconKey: 'containers',
        category: 'infra',
        defaultWidth: 1180,
        defaultHeight: 730,
        sourceType: 'core',
    },
    {
        id: 'websites',
        titleKey: 'menu.website',
        path: '/websites',
        iconKey: 'websites',
        category: 'ops',
        defaultWidth: 1140,
        defaultHeight: 710,
        sourceType: 'core',
    },
    {
        id: 'databases',
        titleKey: 'menu.database',
        path: '/databases/mysql',
        iconKey: 'databases',
        category: 'infra',
        defaultWidth: 1140,
        defaultHeight: 710,
        sourceType: 'core',
    },
    {
        id: 'monitor',
        titleKey: 'menu.monitor',
        path: '/hosts/monitor/monitor',
        iconKey: 'monitor',
        category: 'system',
        defaultWidth: 1120,
        defaultHeight: 700,
        sourceType: 'core',
    },
    {
        id: 'terminal',
        titleKey: 'menu.terminal',
        path: '/terminal',
        iconKey: 'terminal',
        category: 'system',
        defaultWidth: 1060,
        defaultHeight: 660,
        sourceType: 'core',
    },
    {
        id: 'settings',
        titleKey: 'menu.settings',
        path: '/settings/panel',
        iconKey: 'settings',
        category: 'system',
        defaultWidth: 1080,
        defaultHeight: 700,
        sourceType: 'core',
    },
    {
        id: 'ai',
        titleKey: 'aiTools.agents.agent',
        path: '/ai/agents/agent',
        iconKey: 'ai',
        category: 'ai',
        defaultWidth: 1140,
        defaultHeight: 710,
        sourceType: 'core',
    },
    {
        id: 'ai-ollama',
        titleKey: 'aiTools.model.ollamaManagement',
        path: '/ai/ollama',
        iconKey: 'ollama',
        category: 'ai',
        defaultWidth: 1140,
        defaultHeight: 710,
        sourceType: 'core',
    },
    {
        id: 'ai-gpu',
        titleKey: 'aiTools.gpu.gpu',
        path: '/ai/gpu/current',
        iconKey: 'gpu',
        category: 'ai',
        defaultWidth: 1120,
        defaultHeight: 700,
        sourceType: 'core',
    },
    {
        id: 'ai-mcp',
        titleKey: 'menu.mcp',
        path: '/ai/mcp',
        iconKey: 'mcp',
        category: 'ai',
        defaultWidth: 1120,
        defaultHeight: 700,
        sourceType: 'core',
    },
    {
        id: 'process',
        titleKey: 'menu.processManage',
        path: '/hosts/process/process',
        iconKey: 'process',
        category: 'system',
        defaultWidth: 1120,
        defaultHeight: 700,
        sourceType: 'core',
    },
    {
        id: 'network',
        titleKey: 'networkManage.title',
        path: '/hosts/network',
        iconKey: 'network',
        category: 'system',
        defaultWidth: 1100,
        defaultHeight: 690,
        sourceType: 'core',
    },
    {
        id: 'ssh',
        titleKey: 'menu.ssh',
        path: '/hosts/ssh/ssh',
        iconKey: 'ssh',
        category: 'system',
        defaultWidth: 1080,
        defaultHeight: 680,
        sourceType: 'core',
    },
    {
        id: 'firewall',
        titleKey: 'menu.firewall',
        path: '/hosts/firewall/rules',
        iconKey: 'firewall',
        category: 'ops',
        defaultWidth: 1100,
        defaultHeight: 690,
        sourceType: 'core',
    },
    {
        id: 'disk',
        titleKey: 'menu.disk',
        path: '/hosts/disk',
        iconKey: 'disk',
        category: 'system',
        defaultWidth: 1080,
        defaultHeight: 680,
        sourceType: 'core',
    },
    {
        id: 'ssl',
        titleKey: 'menu.ssl',
        path: '/websites/ssl',
        iconKey: 'ssl',
        category: 'ops',
        defaultWidth: 1120,
        defaultHeight: 700,
        sourceType: 'core',
    },
    {
        id: 'java-apps',
        titleKey: 'javaOps.hubTitle',
        path: '/websites/runtimes/java',
        iconKey: 'java',
        category: 'ops',
        defaultWidth: 1180,
        defaultHeight: 730,
        sourceType: 'core',
    },
    {
        id: 'nginx-ops',
        titleKey: 'menu.hostNginx',
        path: '/websites/nginx',
        iconKey: 'nginx',
        category: 'ops',
        defaultWidth: 1180,
        defaultHeight: 730,
        sourceType: 'core',
    },
    {
        id: 'cronjobs',
        titleKey: 'menu.cronjob',
        path: '/cronjobs/cronjob',
        iconKey: 'cronjobs',
        category: 'ops',
        defaultWidth: 1080,
        defaultHeight: 680,
        sourceType: 'core',
    },
    {
        id: 'supervisor',
        titleKey: 'menu.supervisor',
        path: '/toolbox/supervisor',
        iconKey: 'supervisor',
        category: 'ops',
        defaultWidth: 1080,
        defaultHeight: 680,
        sourceType: 'core',
    },
    {
        id: 'fail2ban',
        title: 'Fail2Ban',
        path: '/toolbox/fail2ban',
        iconKey: 'security',
        category: 'ops',
        defaultWidth: 1080,
        defaultHeight: 680,
        sourceType: 'core',
    },
    {
        id: 'toolbox',
        titleKey: 'menu.toolbox',
        path: '/toolbox/device',
        iconKey: 'toolbox',
        category: 'system',
        defaultWidth: 1080,
        defaultHeight: 680,
        sourceType: 'core',
    },
    {
        id: 'logs',
        titleKey: 'menu.logs',
        path: '/logs/operation',
        iconKey: 'logs',
        category: 'system',
        defaultWidth: 1100,
        defaultHeight: 690,
        sourceType: 'core',
    },
    {
        id: 'vm',
        titleKey: 'xpack.vm.vm',
        path: '/vm/overview',
        iconKey: 'vm',
        category: 'infra',
        defaultWidth: 1140,
        defaultHeight: 710,
        xpackOnly: true,
        sourceType: 'core',
    },
    {
        id: 'nodes',
        titleKey: 'menu.node',
        path: '/nodes',
        iconKey: 'nodes',
        category: 'infra',
        defaultWidth: 1140,
        defaultHeight: 710,
        sourceType: 'core',
    },
];

// Built-in Dock defaults: Files, Terminal, Settings (Launchpad + Show Desktop are always fixed on the left)
export const DEFAULT_PINNED_IDS = ['files', 'terminal', 'settings'];

// Default curated desktop workspace icons (Dock built-ins like terminal/settings stay in Dock to avoid clutter)
export const DEFAULT_DESKTOP_IDS = [
    'ecosystem',
    'files',
    'appstore',
    'containers',
    'websites',
    'databases',
    'monitor',
    'ai',
    'nodes',
    'vm',
];

const CURRENT_SCHEMA_VERSION = 2;
const TOPBAR_HEIGHT = 36;
const DOCK_RESERVE = 84;

function clamp(val: number, min: number, max: number) {
    return Math.min(Math.max(val, min), max);
}

export function resolveAppTitle(app: Pick<OSAppDef, 'title' | 'titleKey' | 'id'>): string {
    if (app.title) return app.title;
    if (app.titleKey) return String(i18n.global.t(app.titleKey, 2));
    return app.id;
}

export function canAccessOsApp(app: OSAppDef): boolean {
    if (app.isExternal) return true;
    const globalStore = GlobalStore();
    if (app.xpackOnly && !globalStore.isXpackOrEE) {
        return false;
    }
    const resolved = router.resolve(app.path);
    if (!resolved.matched.length) {
        return false;
    }
    return hasRouteAccess(resolved);
}

const CATEGORY_ORDER: Record<OSAppDef['category'], number> = {
    infra: 1,
    system: 2,
    ops: 3,
    ai: 4,
    webapp: 5,
};

export const DesktopStore = defineStore('DesktopState', {
    state: () => ({
        schemaVersion: CURRENT_SCHEMA_VERSION,
        wallpaperId: 'aurora-teal',
        customWallpaper: '',
        showWidgets: true,
        openOnSingleClick: true,
        desktopLayout: 'left-column' as DesktopLayoutMode,
        desktopIconSize: 'md' as DesktopIconSize,
        desktopSortMode: 'default' as DesktopSortMode,
        pinnedAppIds: [...DEFAULT_PINNED_IDS] as string[],
        desktopAppIds: [...DEFAULT_DESKTOP_IDS] as string[],
        hiddenDynamicDesktopIds: [] as string[],
        customWebApps: [] as CustomWebAppDef[],
        ecosystemWebApps: [] as OSAppDef[],
        installedWebApps: [] as OSAppDef[],
        windows: [] as OSWindow[],
        activeWindowId: '',
        maxZIndex: 200,
        launchpadOpen: false,
        personalizeOpen: false,
        customAppModalOpen: false,
        editingCustomApp: null as CustomWebAppDef | null,
        locked: false,
    }),
    getters: {
        systemApps(): OSAppDef[] {
            return CORE_DESKTOP_APPS.filter((app) => canAccessOsApp(app));
        },
        customOsApps(): OSAppDef[] {
            return this.customWebApps.map((item) => ({
                id: item.id,
                title: item.title,
                path: item.path,
                iconKey: item.iconKey || 'webapp-custom',
                category: 'webapp',
                isExternal: true,
                openInNewTab: Boolean(item.openInNewTab),
                defaultWidth: 1200,
                defaultHeight: 760,
                sourceType: 'custom',
            }));
        },
        allApps(): OSAppDef[] {
            const seen = new Set<string>();
            const list: OSAppDef[] = [];
            for (const app of [
                ...this.systemApps,
                ...this.ecosystemWebApps,
                ...this.installedWebApps,
                ...this.customOsApps,
            ]) {
                if (!seen.has(app.id)) {
                    seen.add(app.id);
                    list.push(app);
                }
            }
            return list;
        },
        desktopApps(): OSAppDef[] {
            const desktopCoreSet = new Set(this.desktopAppIds);
            const hiddenDynSet = new Set(this.hiddenDynamicDesktopIds);
            const list = this.allApps.filter((app) => {
                if (app.sourceType === 'core' || !app.sourceType) {
                    return desktopCoreSet.has(app.id);
                }
                return !hiddenDynSet.has(app.id);
            });
            if (this.desktopSortMode === 'name') {
                return [...list].sort((a, b) => resolveAppTitle(a).localeCompare(resolveAppTitle(b)));
            }
            if (this.desktopSortMode === 'category') {
                return [...list].sort((a, b) => {
                    const ca = CATEGORY_ORDER[a.category] ?? 99;
                    const cb = CATEGORY_ORDER[b.category] ?? 99;
                    if (ca !== cb) return ca - cb;
                    return resolveAppTitle(a).localeCompare(resolveAppTitle(b));
                });
            }
            return list;
        },
        activeWallpaper(): WallpaperPreset {
            return WALLPAPER_PRESETS.find((item) => item.id === this.wallpaperId) || WALLPAPER_PRESETS[0];
        },
        focusedWindow(): OSWindow | undefined {
            return this.windows.find((w) => w.id === this.activeWindowId && !w.minimized);
        },
        dockPinnedApps(): OSAppDef[] {
            const appMap = new Map(this.allApps.map((a) => [a.id, a]));
            return this.pinnedAppIds.map((id) => appMap.get(id)).filter((a): a is OSAppDef => Boolean(a));
        },
        hasMaximizedWindow(): boolean {
            return this.windows.some((w) => !w.minimized && (w.maximized || Boolean(w.fullscreen)));
        },
        hasFullscreenWindow(): boolean {
            return this.windows.some((w) => !w.minimized && Boolean(w.fullscreen));
        },
    },
    actions: {
        ensureSchemaMigrated() {
            if ((this.schemaVersion || 0) < CURRENT_SCHEMA_VERSION) {
                this.pinnedAppIds = [...DEFAULT_PINNED_IDS];
                this.desktopAppIds = [...DEFAULT_DESKTOP_IDS];
                this.hiddenDynamicDesktopIds = [];
                this.desktopLayout = 'left-column';
                this.desktopIconSize = 'md';
                this.desktopSortMode = 'default';
                this.schemaVersion = CURRENT_SCHEMA_VERSION;
            }
            if (!Array.isArray(this.desktopAppIds)) {
                this.desktopAppIds = [...DEFAULT_DESKTOP_IDS];
            }
            if (!Array.isArray(this.pinnedAppIds)) {
                this.pinnedAppIds = [...DEFAULT_PINNED_IDS];
            }
            if (!Array.isArray(this.hiddenDynamicDesktopIds)) {
                this.hiddenDynamicDesktopIds = [];
            }
            if (!Array.isArray(this.customWebApps)) {
                this.customWebApps = [];
            }
        },
        resetDesktopDefaults() {
            this.pinnedAppIds = [...DEFAULT_PINNED_IDS];
            this.desktopAppIds = [...DEFAULT_DESKTOP_IDS];
            this.hiddenDynamicDesktopIds = [];
            this.desktopLayout = 'left-column';
            this.desktopIconSize = 'md';
            this.desktopSortMode = 'default';
            this.schemaVersion = CURRENT_SCHEMA_VERSION;
        },
        setEcosystemWebApps(apps: OSAppDef[]) {
            this.ecosystemWebApps = apps;
        },
        setInstalledWebApps(apps: OSAppDef[]) {
            this.installedWebApps = apps;
        },
        isOnDesktop(appId: string): boolean {
            const app = this.allApps.find((a) => a.id === appId);
            if (!app) return false;
            if (app.sourceType === 'core' || !app.sourceType) {
                return this.desktopAppIds.includes(appId);
            }
            return !this.hiddenDynamicDesktopIds.includes(appId);
        },
        toggleDesktopApp(appId: string) {
            const app = this.allApps.find((a) => a.id === appId);
            if (!app) return;
            if (app.sourceType === 'core' || !app.sourceType) {
                const idx = this.desktopAppIds.indexOf(appId);
                if (idx >= 0) {
                    this.desktopAppIds.splice(idx, 1);
                } else {
                    this.desktopAppIds.push(appId);
                }
                return;
            }
            const idx = this.hiddenDynamicDesktopIds.indexOf(appId);
            if (idx >= 0) {
                this.hiddenDynamicDesktopIds.splice(idx, 1);
            } else {
                this.hiddenDynamicDesktopIds.push(appId);
            }
        },
        openCustomAppModal(editing: CustomWebAppDef | null = null) {
            this.editingCustomApp = editing ? { ...editing } : null;
            this.customAppModalOpen = true;
        },
        saveCustomWebApp(payload: Omit<CustomWebAppDef, 'id'> & { id?: string }) {
            const id = payload.id || `custom:${Date.now()}`;
            const item: CustomWebAppDef = {
                id,
                title: payload.title.trim(),
                path: payload.path.trim(),
                iconKey: payload.iconKey || 'webapp-custom',
                openInNewTab: Boolean(payload.openInNewTab),
            };
            const existingIdx = this.customWebApps.findIndex((c) => c.id === id);
            if (existingIdx >= 0) {
                this.customWebApps.splice(existingIdx, 1, item);
            } else {
                this.customWebApps.push(item);
            }
            // Ensure visible on desktop
            const hidIdx = this.hiddenDynamicDesktopIds.indexOf(id);
            if (hidIdx >= 0) {
                this.hiddenDynamicDesktopIds.splice(hidIdx, 1);
            }
            return item;
        },
        removeCustomWebApp(id: string) {
            this.customWebApps = this.customWebApps.filter((c) => c.id !== id);
            this.pinnedAppIds = this.pinnedAppIds.filter((pid) => pid !== id);
            this.hiddenDynamicDesktopIds = this.hiddenDynamicDesktopIds.filter((hid) => hid !== id);
            this.windows
                .filter((w) => w.appId === id)
                .forEach((w) => {
                    this.closeWindow(w.id);
                });
        },
        openApp(app: OSAppDef, pathOverride?: string, forceWindow = false) {
            this.launchpadOpen = false;
            const targetPath = pathOverride || app.path;
            if (!forceWindow && app.openInNewTab && /^https?:\/\//i.test(targetPath)) {
                window.open(targetPath, '_blank', 'noopener,noreferrer');
                return undefined;
            }
            const existing = this.windows.find((w) => w.appId === app.id);
            if (existing) {
                existing.minimized = false;
                if (pathOverride && existing.rawPath !== pathOverride) {
                    existing.rawPath = pathOverride;
                    existing.currentPath = pathOverride;
                    existing.iframeSrc = app.isExternal ? pathOverride : appendOsWindowQuery(pathOverride);
                }
                this.focusWindow(existing.id);
                return existing;
            }

            const vw = typeof window !== 'undefined' ? window.innerWidth : 1440;
            const vh = typeof window !== 'undefined' ? window.innerHeight : 900;
            const isSmall = vw < 768;

            const desiredW = app.defaultWidth || 1120;
            const desiredH = app.defaultHeight || 700;
            const maxW = Math.max(360, vw - 48);
            const maxH = Math.max(320, vh - TOPBAR_HEIGHT - DOCK_RESERVE - 16);
            const width = isSmall ? vw : clamp(desiredW, 560, maxW);
            const height = isSmall ? vh - TOPBAR_HEIGHT - 68 : clamp(desiredH, 420, maxH);

            const cascadeOffset = (this.windows.length % 6) * 24;
            const baseX = Math.max(16, Math.round((vw - width) / 2) - 40 + cascadeOffset);
            const baseY = Math.max(TOPBAR_HEIGHT + 12, Math.round((vh - DOCK_RESERVE - height) / 2) + cascadeOffset);
            const x = isSmall ? 0 : clamp(baseX, 12, Math.max(12, vw - width - 12));
            const y = isSmall
                ? TOPBAR_HEIGHT
                : clamp(baseY, TOPBAR_HEIGHT + 8, Math.max(TOPBAR_HEIGHT + 8, vh - DOCK_RESERVE - height));

            const id = `win-${app.id}-${Date.now()}`;
            const nextZ = ++this.maxZIndex;
            const win: OSWindow = {
                id,
                appId: app.id,
                title: resolveAppTitle(app),
                iconKey: app.iconKey,
                remoteIcon: app.remoteIcon,
                rawPath: targetPath,
                iframeSrc: app.isExternal ? targetPath : appendOsWindowQuery(targetPath),
                isExternal: Boolean(app.isExternal),
                x,
                y,
                width,
                height,
                minimized: false,
                maximized: isSmall,
                fullscreen: false,
                snapState: 'none',
                zIndex: nextZ,
                reloadNonce: 0,
                currentPath: targetPath,
            };
            this.windows.push(win);
            this.activeWindowId = id;
            return win;
        },
        openPath(rawPath: string) {
            const cleanPath = rawPath.split('?')[0] || '/';
            if (cleanPath === '/' || cleanPath === '') {
                this.minimizeAll();
                return;
            }
            const exact = this.allApps.find((app) => !app.isExternal && app.path === cleanPath);
            if (exact) {
                return this.openApp(exact, rawPath);
            }
            const prefixMatch = this.allApps.find((app) => {
                if (app.isExternal) return false;
                const appBase = app.path.split('/')[1];
                const targetBase = cleanPath.split('/')[1];
                return Boolean(appBase && appBase === targetBase && cleanPath.startsWith('/' + appBase));
            });
            if (prefixMatch) {
                return this.openApp(prefixMatch, rawPath);
            }
            const resolved = router.resolve(rawPath);
            if (!resolved.matched.length || !hasRouteAccess(resolved)) {
                return;
            }
            const titleKey = typeof resolved.meta?.title === 'string' ? resolved.meta.title : '';
            return this.openApp(
                {
                    id: `route:${cleanPath}`,
                    titleKey: titleKey || undefined,
                    title: titleKey ? undefined : cleanPath,
                    path: rawPath,
                    iconKey: 'monitor',
                    category: 'system',
                },
                rawPath,
            );
        },
        focusWindow(id: string) {
            const win = this.windows.find((w) => w.id === id);
            if (!win) return;
            win.minimized = false;
            win.zIndex = ++this.maxZIndex;
            this.activeWindowId = id;
        },
        closeWindow(id: string) {
            const idx = this.windows.findIndex((w) => w.id === id);
            if (idx === -1) return;
            this.windows.splice(idx, 1);
            if (this.activeWindowId === id) {
                const visible = this.windows.filter((w) => !w.minimized).sort((a, b) => b.zIndex - a.zIndex);
                this.activeWindowId = visible[0]?.id || '';
            }
        },
        minimizeWindow(id: string) {
            const win = this.windows.find((w) => w.id === id);
            if (!win) return;
            win.minimized = true;
            if (this.activeWindowId === id) {
                const visible = this.windows
                    .filter((w) => !w.minimized && w.id !== id)
                    .sort((a, b) => b.zIndex - a.zIndex);
                this.activeWindowId = visible[0]?.id || '';
            }
        },
        minimizeAll() {
            this.windows.forEach((w) => {
                w.minimized = true;
            });
            this.activeWindowId = '';
        },
        toggleMaximize(id: string) {
            const win = this.windows.find((w) => w.id === id);
            if (!win) return;
            this.focusWindow(id);
            win.fullscreen = false;
            if (win.maximized) {
                win.maximized = false;
                win.snapState = 'none';
                if (win.prevBounds) {
                    win.x = win.prevBounds.x;
                    win.y = win.prevBounds.y;
                    win.width = win.prevBounds.width;
                    win.height = win.prevBounds.height;
                    win.prevBounds = undefined;
                }
            } else {
                if (win.snapState === 'none') {
                    win.prevBounds = { x: win.x, y: win.y, width: win.width, height: win.height };
                }
                win.maximized = true;
                win.snapState = 'none';
            }
        },
        toggleFullscreen(id: string) {
            const win = this.windows.find((w) => w.id === id);
            if (!win) return;
            this.focusWindow(id);
            if (win.fullscreen) {
                win.fullscreen = false;
                if (!win.maximized && win.prevBounds) {
                    win.x = win.prevBounds.x;
                    win.y = win.prevBounds.y;
                    win.width = win.prevBounds.width;
                    win.height = win.prevBounds.height;
                    win.prevBounds = undefined;
                }
                return;
            }
            if (!win.maximized && win.snapState === 'none') {
                win.prevBounds = { x: win.x, y: win.y, width: win.width, height: win.height };
            }
            win.fullscreen = true;
            win.snapState = 'none';
        },
        snapWindow(id: string, side: 'left' | 'right') {
            const win = this.windows.find((w) => w.id === id);
            if (!win || typeof window === 'undefined') return;
            this.focusWindow(id);
            win.fullscreen = false;
            if (win.snapState === side) {
                win.snapState = 'none';
                win.maximized = false;
                if (win.prevBounds) {
                    win.x = win.prevBounds.x;
                    win.y = win.prevBounds.y;
                    win.width = win.prevBounds.width;
                    win.height = win.prevBounds.height;
                    win.prevBounds = undefined;
                }
                return;
            }
            if (!win.maximized && win.snapState === 'none') {
                win.prevBounds = { x: win.x, y: win.y, width: win.width, height: win.height };
            }
            const vw = window.innerWidth;
            const vh = window.innerHeight;
            const availH = Math.max(360, vh - TOPBAR_HEIGHT - DOCK_RESERVE);
            const halfW = Math.floor((vw - 24) / 2);
            win.maximized = false;
            win.snapState = side;
            win.x = side === 'left' ? 8 : halfW + 16;
            win.y = TOPBAR_HEIGHT + 8;
            win.width = halfW;
            win.height = availH;
        },
        updateWindowBounds(id: string, bounds: Partial<Pick<OSWindow, 'x' | 'y' | 'width' | 'height'>>) {
            const win = this.windows.find((w) => w.id === id);
            if (!win) return;
            if (bounds.x !== undefined) win.x = bounds.x;
            if (bounds.y !== undefined) win.y = bounds.y;
            if (bounds.width !== undefined) win.width = bounds.width;
            if (bounds.height !== undefined) win.height = bounds.height;
        },
        reloadWindow(id: string) {
            const win = this.windows.find((w) => w.id === id);
            if (!win) return;
            win.reloadNonce += 1;
        },
        reloadAllWindows() {
            this.windows.forEach((w) => {
                w.reloadNonce += 1;
            });
        },
        togglePinDock(appId: string) {
            const idx = this.pinnedAppIds.indexOf(appId);
            if (idx >= 0) {
                this.pinnedAppIds.splice(idx, 1);
            } else {
                this.pinnedAppIds.push(appId);
            }
        },
        setWallpaper(id: string, customUrl = '') {
            this.wallpaperId = id;
            this.customWallpaper = customUrl;
        },
        setDesktopLayout(layout: DesktopLayoutMode) {
            this.desktopLayout = layout;
        },
        setDesktopIconSize(size: DesktopIconSize) {
            this.desktopIconSize = size;
        },
        setDesktopSortMode(sort: DesktopSortMode) {
            this.desktopSortMode = sort;
        },
        toggleWidgets() {
            this.showWidgets = !this.showWidgets;
        },
        lockScreen() {
            this.locked = true;
            this.launchpadOpen = false;
        },
        unlockScreen() {
            this.locked = false;
        },
    },
    persist: {
        ...piniaPersistConfig('DesktopStore'),
        pick: [
            'schemaVersion',
            'wallpaperId',
            'customWallpaper',
            'showWidgets',
            'openOnSingleClick',
            'desktopLayout',
            'desktopIconSize',
            'desktopSortMode',
            'pinnedAppIds',
            'desktopAppIds',
            'hiddenDynamicDesktopIds',
            'customWebApps',
            'locked',
        ],
    },
});

export default DesktopStore;
