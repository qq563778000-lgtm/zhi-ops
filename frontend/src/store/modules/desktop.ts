import { defineStore } from 'pinia';
import piniaPersistConfig from '@/config/pinia-persist';
import router from '@/routers';
import i18n from '@/lang';
import { hasRouteAccess } from '@/utils/rbac';
import { appendOsWindowQuery } from '@/utils/os-bridge';
import GlobalStore from './global';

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
    xpackOnly?: boolean;
    subtitleKey?: string;
    port?: string;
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
        id: 'monitor',
        titleKey: 'menu.monitor',
        path: '/hosts/monitor/monitor',
        iconKey: 'monitor',
        category: 'system',
        defaultWidth: 1120,
        defaultHeight: 700,
    },
    {
        id: 'files',
        titleKey: 'menu.files',
        path: '/hosts/files',
        iconKey: 'files',
        category: 'system',
        defaultWidth: 1160,
        defaultHeight: 720,
    },
    {
        id: 'appstore',
        titleKey: 'menu.app',
        path: '/apps/all',
        iconKey: 'appstore',
        category: 'ops',
        defaultWidth: 1180,
        defaultHeight: 740,
    },
    {
        id: 'containers',
        titleKey: 'menu.container',
        path: '/containers/container',
        iconKey: 'containers',
        category: 'infra',
        defaultWidth: 1180,
        defaultHeight: 730,
    },
    {
        id: 'websites',
        titleKey: 'menu.website',
        path: '/websites',
        iconKey: 'websites',
        category: 'ops',
        defaultWidth: 1140,
        defaultHeight: 710,
    },
    {
        id: 'databases',
        titleKey: 'menu.database',
        path: '/databases/mysql',
        iconKey: 'databases',
        category: 'infra',
        defaultWidth: 1140,
        defaultHeight: 710,
    },
    {
        id: 'terminal',
        titleKey: 'menu.terminal',
        path: '/terminal',
        iconKey: 'terminal',
        category: 'system',
        defaultWidth: 1060,
        defaultHeight: 660,
    },
    {
        id: 'cronjobs',
        titleKey: 'menu.cronjob',
        path: '/cronjobs/cronjob',
        iconKey: 'cronjobs',
        category: 'ops',
        defaultWidth: 1080,
        defaultHeight: 680,
    },
    {
        id: 'firewall',
        titleKey: 'menu.firewall',
        path: '/hosts/firewall/rules',
        iconKey: 'firewall',
        category: 'system',
        defaultWidth: 1100,
        defaultHeight: 690,
    },
    {
        id: 'disk',
        titleKey: 'menu.disk',
        path: '/hosts/disk',
        iconKey: 'disk',
        category: 'system',
        defaultWidth: 1080,
        defaultHeight: 680,
    },
    {
        id: 'ai',
        titleKey: 'menu.ai',
        path: '/ai/agents/agent',
        iconKey: 'ai',
        category: 'ai',
        defaultWidth: 1140,
        defaultHeight: 710,
    },
    {
        id: 'toolbox',
        titleKey: 'menu.toolbox',
        path: '/toolbox/device',
        iconKey: 'toolbox',
        category: 'system',
        defaultWidth: 1080,
        defaultHeight: 680,
    },
    {
        id: 'logs',
        titleKey: 'menu.logs',
        path: '/logs/operation',
        iconKey: 'logs',
        category: 'system',
        defaultWidth: 1100,
        defaultHeight: 690,
    },
    {
        id: 'settings',
        titleKey: 'menu.settings',
        path: '/settings/panel',
        iconKey: 'settings',
        category: 'system',
        defaultWidth: 1080,
        defaultHeight: 700,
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
    },
    {
        id: 'nodes',
        titleKey: 'xpack.node.node',
        path: '/xpack/node',
        iconKey: 'nodes',
        category: 'infra',
        defaultWidth: 1140,
        defaultHeight: 710,
        xpackOnly: true,
    },
];

const DEFAULT_PINNED_IDS = [
    'files',
    'appstore',
    'containers',
    'websites',
    'databases',
    'monitor',
    'terminal',
    'settings',
];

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

export const DesktopStore = defineStore('DesktopState', {
    state: () => ({
        wallpaperId: 'aurora-teal',
        customWallpaper: '',
        showWidgets: true,
        openOnSingleClick: true,
        pinnedAppIds: [...DEFAULT_PINNED_IDS] as string[],
        installedWebApps: [] as OSAppDef[],
        windows: [] as OSWindow[],
        activeWindowId: '',
        maxZIndex: 200,
        launchpadOpen: false,
        personalizeOpen: false,
        locked: false,
    }),
    getters: {
        systemApps(): OSAppDef[] {
            return CORE_DESKTOP_APPS.filter((app) => canAccessOsApp(app));
        },
        allApps(): OSAppDef[] {
            return [...this.systemApps, ...this.installedWebApps];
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
    },
    actions: {
        setInstalledWebApps(apps: OSAppDef[]) {
            this.installedWebApps = apps;
        },
        openApp(app: OSAppDef, pathOverride?: string) {
            this.launchpadOpen = false;
            const targetPath = pathOverride || app.path;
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
            const matched = this.allApps.find((app) => {
                const appBase = app.path.split('/')[1];
                const targetBase = cleanPath.split('/')[1];
                return (
                    app.path === cleanPath || (appBase && appBase === targetBase && cleanPath.startsWith('/' + appBase))
                );
            });
            if (matched) {
                return this.openApp(matched, rawPath);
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
        snapWindow(id: string, side: 'left' | 'right') {
            const win = this.windows.find((w) => w.id === id);
            if (!win || typeof window === 'undefined') return;
            this.focusWindow(id);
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
        pick: ['wallpaperId', 'customWallpaper', 'showWidgets', 'openOnSingleClick', 'pinnedAppIds', 'locked'],
    },
});

export default DesktopStore;
