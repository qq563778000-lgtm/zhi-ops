<template>
    <div class="os-desktop-shell" @click="closeDesktopMenu">
        <!-- Wallpaper Layer -->
        <div class="os-wallpaper" :style="wallpaperStyle" />
        <div class="os-wallpaper-vignette" />

        <!-- Top Acrylic Menubar -->
        <OsTopMenubar
            ref="menubarRef"
            :telemetry="telemetry"
            @open-task="emit('openTask')"
            @open-command-palette="emit('openCommandPalette')"
            @node-changed="onNodeChanged"
        />

        <!-- Desktop Workspace (Icons + Widgets) -->
        <main
            v-show="!desktopStore.hasMaximizedWindow && !desktopStore.hasFullscreenWindow"
            class="os-workspace"
            :class="{ 'is-dimmed': desktopStore.launchpadOpen }"
            @contextmenu.prevent="openDesktopContextMenu"
        >
            <section
                class="os-icon-grid"
                :class="[`layout-${desktopStore.desktopLayout}`, `size-${desktopStore.desktopIconSize}`]"
                aria-label="Desktop Applications"
            >
                <button
                    v-for="app in desktopApps"
                    :key="app.id"
                    type="button"
                    class="os-desktop-icon"
                    :class="{ 'is-selected': selectedIconId === app.id }"
                    @click.stop="handleDesktopIconClick(app)"
                    @dblclick.stop="desktopStore.openApp(app)"
                    @contextmenu.prevent.stop="openIconContextMenu($event, app)"
                >
                    <OsAppIcon :icon-key="app.iconKey" :remote-icon="app.remoteIcon" :size="desktopIconRenderSize" />
                    <span class="os-desktop-icon-label">{{ resolveAppTitle(app) }}</span>
                </button>
            </section>

            <DesktopWidgets
                v-if="desktopStore.showWidgets"
                ref="widgetsRef"
                @telemetry="telemetry = $event"
                @open-path="desktopStore.openPath($event)"
            />
        </main>

        <!-- Multi-window Host -->
        <WindowHost />

        <!-- Bottom Floating Dock -->
        <OsDock />

        <!-- Overlays -->
        <LaunchpadModal />
        <PersonalizeModal />
        <CustomAppModal />
        <LockScreenOverlay
            :user-name="menubarRef?.currentUserName || 'Admin'"
            :node-label="menubarRef?.currentNodeLabel || 'Master'"
            @logout="menubarRef?.logout()"
        />

        <!-- Desktop / Icon Context Menu -->
        <Teleport to="body">
            <div
                v-if="ctx.visible"
                class="os-context-menu"
                :style="{ left: `${ctx.x}px`, top: `${ctx.y}px` }"
                @click.stop
            >
                <template v-if="ctx.app">
                    <button type="button" class="os-ctx-item" @click="ctxOpenApp">
                        {{ $t('commons.button.open') }}
                    </button>
                    <button type="button" class="os-ctx-item" @click="ctxTogglePin">
                        {{ isPinned(ctx.app.id) ? $t('os.unpinFromDock') : $t('os.pinToDock') }}
                    </button>
                    <button type="button" class="os-ctx-item" @click="ctxRemoveFromDesktop">
                        {{ $t('os.removeFromDesktop') }}
                    </button>
                    <template v-if="ctx.app.sourceType === 'custom'">
                        <div class="os-ctx-divider" />
                        <button type="button" class="os-ctx-item" @click="ctxEditCustomApp">
                            {{ $t('os.editCustomApp') }}
                        </button>
                        <button type="button" class="os-ctx-item is-danger" @click="ctxDeleteCustomApp">
                            {{ $t('os.deleteCustomApp') }}
                        </button>
                    </template>
                    <div class="os-ctx-divider" />
                    <button type="button" class="os-ctx-item" @click="ctxOpenNewTab">
                        {{ $t('os.openNewTab') }}
                    </button>
                </template>
                <template v-else>
                    <button
                        type="button"
                        class="os-ctx-item"
                        @click="
                            desktopStore.launchpadOpen = true;
                            closeDesktopMenu();
                        "
                    >
                        {{ $t('os.launchpad') }}
                    </button>
                    <button
                        type="button"
                        class="os-ctx-item"
                        @click="
                            desktopStore.openPath('/ecosystem');
                            closeDesktopMenu();
                        "
                    >
                        {{ $t('menu.ecosystem') }}
                    </button>
                    <button
                        type="button"
                        class="os-ctx-item"
                        @click="
                            desktopStore.openCustomAppModal(null);
                            closeDesktopMenu();
                        "
                    >
                        {{ $t('os.addCustomApp') }}
                    </button>

                    <div class="os-ctx-divider" />
                    <div class="os-ctx-section-title">{{ $t('os.desktopLayout') }}</div>
                    <button
                        v-for="opt in layoutMenuOptions"
                        :key="opt.value"
                        type="button"
                        class="os-ctx-item os-ctx-check-item"
                        @click="setDesktopLayout(opt.value)"
                    >
                        <span>{{ opt.label }}</span>
                        <span v-if="desktopStore.desktopLayout === opt.value" class="os-ctx-check">✓</span>
                    </button>

                    <div class="os-ctx-divider" />
                    <button type="button" class="os-ctx-item" @click="refreshDesktopState">
                        {{ $t('commons.button.refresh') }}
                    </button>
                    <button
                        type="button"
                        class="os-ctx-item"
                        @click="
                            desktopStore.toggleWidgets();
                            closeDesktopMenu();
                        "
                    >
                        {{ $t('os.toggleWidgets') }}
                    </button>
                    <button
                        type="button"
                        class="os-ctx-item"
                        @click="
                            desktopStore.personalizeOpen = true;
                            closeDesktopMenu();
                        "
                    >
                        {{ $t('os.personalize') }}
                    </button>
                    <div class="os-ctx-divider" />
                    <button
                        type="button"
                        class="os-ctx-item"
                        @click="
                            desktopStore.minimizeAll();
                            closeDesktopMenu();
                        "
                    >
                        {{ $t('os.showDesktop') }}
                    </button>
                    <button
                        type="button"
                        class="os-ctx-item"
                        @click="
                            desktopStore.lockScreen();
                            closeDesktopMenu();
                        "
                    >
                        {{ $t('os.lockScreen') }}
                    </button>
                    <button
                        type="button"
                        class="os-ctx-item"
                        @click="
                            globalStore.setUiMode('classic');
                            closeDesktopMenu();
                        "
                    >
                        {{ $t('os.switchClassicMode') }}
                    </button>
                </template>
            </div>
        </Teleport>
    </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue';
import { useRoute } from 'vue-router';
import { DesktopStore, resolveAppTitle, type DesktopLayoutMode, type OSAppDef } from '@/store/modules/desktop';
import { loadAppLauncher } from '@/api/modules/dashboard';
import { getAppIconUrl } from '@/api/modules/app';
import { searchCompose } from '@/api/modules/container';
import { isRemoteAppIcon } from '@/utils/app-icon';
import { OS_MSG, stripOsWindowQuery } from '@/utils/os-bridge';
import { useGlobalStore } from '@/composables/useGlobalStore';
import { MsgSuccess } from '@/utils/message';
import { buildEcosystemDesktopApps } from '@/views/ecosystem/catalog';
import i18n from '@/lang';
import bus from '@/global/bus';
import OsTopMenubar from './OsTopMenubar.vue';
import DesktopWidgets from './DesktopWidgets.vue';
import WindowHost from './WindowHost.vue';
import OsDock from './OsDock.vue';
import OsAppIcon from './OsAppIcon.vue';
import LaunchpadModal from './LaunchpadModal.vue';
import PersonalizeModal from './PersonalizeModal.vue';
import CustomAppModal from './CustomAppModal.vue';
import LockScreenOverlay from './LockScreenOverlay.vue';

const emit = defineEmits<{
    (e: 'openTask'): void;
    (e: 'openCommandPalette'): void;
}>();

const route = useRoute();
const desktopStore = DesktopStore();
desktopStore.ensureSchemaMigrated();

const { globalStore, currentNode, entrance } = useGlobalStore();

const menubarRef = ref<InstanceType<typeof OsTopMenubar>>();
const widgetsRef = ref<InstanceType<typeof DesktopWidgets>>();
const telemetry = ref<{ cpu: number; mem: number } | null>(null);
const selectedIconId = ref('');

const desktopApps = computed(() => desktopStore.desktopApps);

const desktopIconRenderSize = computed<'md' | 'lg' | 'xl'>(() => {
    if (desktopStore.desktopIconSize === 'sm') return 'md';
    if (desktopStore.desktopIconSize === 'lg') return 'xl';
    return 'lg';
});

const layoutMenuOptions = computed<Array<{ value: DesktopLayoutMode; label: string }>>(() => [
    { value: 'left-column', label: String(i18n.global.t('os.layoutLeftColumn')) },
    { value: 'top-row', label: String(i18n.global.t('os.layoutTopRow')) },
    { value: 'center-grid', label: String(i18n.global.t('os.layoutCenterGrid')) },
    { value: 'right-column', label: String(i18n.global.t('os.layoutRightColumn')) },
]);

const setDesktopLayout = (mode: DesktopLayoutMode) => {
    desktopStore.desktopLayout = mode;
    closeDesktopMenu();
};

const wallpaperStyle = computed(() => {
    if (desktopStore.customWallpaper) {
        return {
            backgroundImage: `url(${desktopStore.customWallpaper})`,
            backgroundSize: 'cover',
            backgroundPosition: 'center',
        };
    }
    return {
        background: desktopStore.activeWallpaper.background,
    };
});

const resolveInstalledAppIcon = (key: string, icon: string): string => {
    if (isRemoteAppIcon(icon) || icon.startsWith('app_') || icon === '') {
        return getAppIconUrl(key, currentNode.value, icon);
    }
    return `data:image/png;base64,${icon}`;
};

const loadInstalledWebApps = async () => {
    try {
        const res = await loadAppLauncher();
        const items = res.data || [];
        const webApps: OSAppDef[] = [];
        for (const item of items) {
            if (!item.isInstall || !item.detail?.length) continue;
            const detail = item.detail[0];
            const rawWebUI = (detail.webUI || '').trim();
            const isValidWebUI = /^https?:\/\//i.test(rawWebUI);
            webApps.push({
                id: `webapp:${item.key}:${detail.installID || detail.name}`,
                title: detail.name || item.key,
                path: isValidWebUI ? rawWebUI : '/apps/installed',
                iconKey: 'appstore',
                remoteIcon: resolveInstalledAppIcon(item.key, item.icon || ''),
                category: 'webapp',
                isExternal: isValidWebUI,
                defaultWidth: 1180,
                defaultHeight: 740,
                sourceType: 'appstore',
            });
        }
        desktopStore.setInstalledWebApps(webApps);
    } catch {
        desktopStore.setInstalledWebApps([]);
    }
};

const loadEcosystemWebApps = async () => {
    try {
        const res = await searchCompose({ info: '', page: 1, pageSize: 200, excludeAppStore: false });
        const items = res.data?.items || [];
        const hostname = typeof window !== 'undefined' ? window.location.hostname : '127.0.0.1';
        desktopStore.setEcosystemWebApps(buildEcosystemDesktopApps(items, hostname));
    } catch {
        desktopStore.setEcosystemWebApps([]);
    }
};

const handleDesktopIconClick = (app: OSAppDef) => {
    selectedIconId.value = app.id;
    if (desktopStore.openOnSingleClick) {
        desktopStore.openApp(app);
    }
};

const ctx = reactive<{
    visible: boolean;
    x: number;
    y: number;
    app?: OSAppDef;
}>({
    visible: false,
    x: 0,
    y: 0,
});

const closeDesktopMenu = () => {
    ctx.visible = false;
    selectedIconId.value = '';
};

const openIconContextMenu = (e: MouseEvent, app: OSAppDef) => {
    ctx.app = app;
    ctx.x = Math.min(e.clientX, window.innerWidth - 190);
    ctx.y = Math.min(e.clientY, window.innerHeight - 220);
    ctx.visible = true;
};

const openDesktopContextMenu = (e: MouseEvent) => {
    ctx.app = undefined;
    ctx.x = Math.min(e.clientX, window.innerWidth - 200);
    ctx.y = Math.min(e.clientY, window.innerHeight - 400);
    ctx.visible = true;
};

const isPinned = (appId: string) => desktopStore.pinnedAppIds.includes(appId);

const ctxOpenApp = () => {
    if (ctx.app) desktopStore.openApp(ctx.app);
    closeDesktopMenu();
};

const ctxTogglePin = () => {
    if (ctx.app) desktopStore.togglePinDock(ctx.app.id);
    closeDesktopMenu();
};

const ctxRemoveFromDesktop = () => {
    if (ctx.app) {
        desktopStore.toggleDesktopApp(ctx.app.id);
        MsgSuccess(String(i18n.global.t('os.desktopRemoved')));
    }
    closeDesktopMenu();
};

const ctxEditCustomApp = () => {
    if (ctx.app?.sourceType === 'custom') {
        const matched = desktopStore.customWebApps.find((item) => item.id === ctx.app?.id);
        if (matched) {
            desktopStore.openCustomAppModal(matched);
        }
    }
    closeDesktopMenu();
};

const ctxDeleteCustomApp = () => {
    if (ctx.app?.sourceType === 'custom') {
        desktopStore.removeCustomWebApp(ctx.app.id);
        MsgSuccess(String(i18n.global.t('commons.msg.deleteSuccess')));
    }
    closeDesktopMenu();
};

const ctxOpenNewTab = () => {
    if (ctx.app) {
        const url = ctx.app.isExternal ? ctx.app.path : stripOsWindowQuery(ctx.app.path);
        window.open(url, '_blank', 'noopener,noreferrer');
    }
    closeDesktopMenu();
};

const refreshDesktopState = () => {
    closeDesktopMenu();
    loadInstalledWebApps();
    loadEcosystemWebApps();
    widgetsRef.value?.refresh();
};

const onNodeChanged = () => {
    loadInstalledWebApps();
    loadEcosystemWebApps();
    widgetsRef.value?.refresh();
};

const onBridgeMessage = (event: MessageEvent) => {
    if (event.origin !== window.location.origin || !event.data || typeof event.data !== 'object') {
        return;
    }
    const data = event.data as Record<string, any>;
    if (data.type === OS_MSG.OPEN_SPOTLIGHT) {
        emit('openCommandPalette');
        return;
    }
    if (data.type === OS_MSG.OPEN_TASK) {
        emit('openTask');
        return;
    }
    if (data.type === OS_MSG.SYNC_ECOSYSTEM) {
        loadEcosystemWebApps();
        return;
    }
    if (data.type === 'zhiops:refresh-nodes') {
        bus.emit('refreshNodes');
        return;
    }
    if (data.type === 'zhiops:switch-node' && typeof data.node === 'string') {
        globalStore.currentNode = data.node;
        globalStore.currentNodeAddr = typeof data.addr === 'string' ? data.addr : '';
        desktopStore.reloadAllWindows();
        onNodeChanged();
        bus.emit('refreshNodes');
        return;
    }
    if (data.type === OS_MSG.OPEN_CUSTOM_APP) {
        desktopStore.openCustomAppModal(null);
        return;
    }
    if (data.type === OS_MSG.AUTH_EXPIRED) {
        globalStore.setLogStatus(false);
        globalStore.clearAuthInfo();
        const target = entrance.value ? `/${entrance.value}` : '/login';
        window.location.replace(target);
        return;
    }
    if (data.type === OS_MSG.ROUTE_CHANGE && event.source) {
        const frames = document.querySelectorAll('iframe.os-win-iframe');
        for (const node of Array.from(frames)) {
            const frame = node as HTMLIFrameElement;
            if (frame.contentWindow === event.source) {
                const winId = frame.dataset.winId;
                const win = desktopStore.windows.find((w) => w.id === winId);
                if (win) {
                    if (typeof data.path === 'string' && data.path) {
                        win.currentPath = data.path;
                    }
                    if (typeof data.titleKey === 'string' && data.titleKey) {
                        win.title = String(i18n.global.t(data.titleKey, 2));
                    }
                }
                break;
            }
        }
    }
};

defineExpose({
    openUserInfo: () => menubarRef.value?.openUserInfo(),
    logout: () => menubarRef.value?.logout(),
    openNodeDashboard: () => menubarRef.value?.openNodeDashboard(),
    cycleTheme: () => menubarRef.value?.cycleTheme(),
});

onMounted(() => {
    desktopStore.ensureSchemaMigrated();
    loadInstalledWebApps();
    loadEcosystemWebApps();
    window.addEventListener('message', onBridgeMessage);

    // If user landed directly on a non-root route (deep link), open it inside an OS window.
    if (route.path && route.path !== '/') {
        desktopStore.openPath(route.fullPath);
    }
});

onBeforeUnmount(() => {
    window.removeEventListener('message', onBridgeMessage);
});
</script>

<style scoped lang="scss">
.os-desktop-shell {
    position: fixed;
    inset: 0;
    overflow: hidden;
    user-select: none;
}

.os-wallpaper {
    position: absolute;
    inset: 0;
    z-index: 0;
    contain: strict;
    transition: background 0.35s ease;
}

.os-wallpaper-vignette {
    position: absolute;
    inset: 0;
    z-index: 1;
    pointer-events: none;
    contain: strict;
    background: radial-gradient(circle at 50% 42%, transparent 55%, rgba(2, 6, 23, 0.36) 100%);
}

html:not(.dark) .os-wallpaper-vignette {
    background: radial-gradient(circle at 50% 42%, transparent 60%, rgba(15, 23, 42, 0.14) 100%);
}

.os-workspace {
    position: relative;
    z-index: 10;
    height: 100%;
    padding: 52px 22px 100px;
    display: flex;
    align-items: stretch;
    justify-content: space-between;
    gap: 24px;
    overflow: hidden;
    transition: opacity 0.15s ease;

    &.is-dimmed {
        opacity: 0.1;
        pointer-events: none;
    }
}

.os-icon-grid {
    flex: 1;
    min-width: 0;
    height: 100%;
    max-height: 100%;
    overflow: auto;
    display: grid;
    gap: 14px 10px;
    padding: 6px 6px 10px;

    &::-webkit-scrollbar {
        width: 4px;
        height: 4px;
    }

    &.layout-left-column {
        grid-auto-flow: column;
        grid-template-rows: repeat(auto-fill, minmax(120px, 126px));
        grid-auto-columns: 96px;
        justify-content: start;
        align-content: start;
    }

    &.layout-top-row {
        grid-template-columns: repeat(auto-fill, minmax(94px, 108px));
        grid-auto-rows: minmax(120px, auto);
        justify-content: start;
        align-content: start;
    }

    &.layout-center-grid {
        grid-template-columns: repeat(auto-fill, minmax(96px, 110px));
        grid-auto-rows: minmax(120px, auto);
        justify-content: center;
        align-content: start;
        align-content: safe center;
    }

    &.layout-right-column {
        grid-auto-flow: column;
        grid-template-rows: repeat(auto-fill, minmax(120px, 126px));
        grid-auto-columns: 96px;
        justify-content: end;
        align-content: start;
        direction: rtl;

        .os-desktop-icon {
            direction: ltr;
        }
    }

    &.size-sm {
        gap: 10px 8px;

        &.layout-left-column,
        &.layout-right-column {
            grid-template-rows: repeat(auto-fill, minmax(100px, 106px));
            grid-auto-columns: 84px;
        }

        &.layout-top-row,
        &.layout-center-grid {
            grid-template-columns: repeat(auto-fill, minmax(84px, 94px));
            grid-auto-rows: minmax(100px, auto);
        }

        .os-desktop-icon {
            padding: 7px 4px;
            gap: 5px;
        }

        .os-desktop-icon-label {
            font-size: 11.5px;
        }
    }

    &.size-lg {
        gap: 16px 14px;

        &.layout-left-column,
        &.layout-right-column {
            grid-template-rows: repeat(auto-fill, minmax(136px, 144px));
            grid-auto-columns: 110px;
        }

        &.layout-top-row,
        &.layout-center-grid {
            grid-template-columns: repeat(auto-fill, minmax(108px, 122px));
            grid-auto-rows: minmax(136px, auto);
        }

        .os-desktop-icon {
            padding: 12px 6px;
            gap: 8px;
        }

        .os-desktop-icon-label {
            font-size: 12.5px;
        }
    }
}

.os-desktop-icon {
    width: 100%;
    height: 100%;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: flex-start;
    gap: 7px;
    padding: 10px 6px;
    border-radius: 14px;
    border: 1px solid transparent;
    background: transparent;
    color: #f8fafc;
    cursor: pointer;
    transition:
        background-color 0.16s ease,
        border-color 0.16s ease,
        transform 0.16s ease;

    &:hover {
        background: rgba(255, 255, 255, 0.1);
        border-color: rgba(255, 255, 255, 0.14);
        transform: translateY(-2px);
    }

    &.is-selected {
        background: rgba(20, 184, 166, 0.22);
        border-color: rgba(45, 212, 191, 0.48);
    }
}

html:not(.dark) .os-desktop-icon {
    color: #0f172a;

    &:hover {
        background: rgba(255, 255, 255, 0.48);
        border-color: rgba(15, 23, 42, 0.1);
    }

    &.is-selected {
        background: rgba(20, 184, 166, 0.2);
        border-color: rgba(13, 148, 136, 0.45);
    }
}

.os-desktop-icon-label {
    width: 100%;
    font-size: 12px;
    font-weight: 500;
    line-height: 1.3;
    text-align: center;
    text-shadow: 0 1px 6px rgba(2, 6, 23, 0.65);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
    word-break: break-word;
}

html:not(.dark) .os-desktop-icon-label {
    text-shadow: 0 1px 3px rgba(255, 255, 255, 0.85);
}

.os-ctx-section-title {
    padding: 4px 10px 2px;
    font-size: 11px;
    font-weight: 600;
    color: rgba(148, 163, 184, 0.88);
}

.os-ctx-check-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
}

.os-ctx-check {
    color: #2dd4bf;
    font-weight: 700;
}

@media (max-width: 767px) {
    .os-workspace {
        padding: 46px 12px 98px;
    }

    .os-icon-grid,
    .os-icon-grid.layout-left-column,
    .os-icon-grid.layout-right-column,
    .os-icon-grid.layout-top-row,
    .os-icon-grid.layout-center-grid {
        grid-auto-flow: row;
        grid-template-rows: none;
        grid-auto-rows: auto;
        grid-template-columns: repeat(auto-fill, minmax(82px, 1fr));
        gap: 10px 6px;
        direction: ltr;
        justify-content: start;
        align-content: start;
    }
}
</style>
