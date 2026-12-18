<template>
    <div
        v-if="desktopStore.hasMaximizedWindow && !desktopStore.hasFullscreenWindow && isDockAutoHidden"
        class="os-dock-hotzone"
        @mouseenter="dockHovered = true"
    />
    <div
        class="os-dock-wrap"
        :class="{ 'is-auto-hidden': isDockAutoHidden }"
        @click="closeMenu"
        @mouseleave="dockHovered = false"
    >
        <nav class="os-dock" aria-label="Application Dock">
            <!-- Launchpad -->
            <el-tooltip :content="$t('os.launchpad')" placement="top" :offset="10">
                <button
                    type="button"
                    class="os-dock-item"
                    @click.stop="desktopStore.launchpadOpen = !desktopStore.launchpadOpen"
                >
                    <OsAppIcon icon-key="launchpad" size="md" />
                    <span class="os-dock-dot is-hidden" />
                </button>
            </el-tooltip>

            <!-- Show Desktop -->
            <el-tooltip :content="$t('os.showDesktop')" placement="top" :offset="10">
                <button type="button" class="os-dock-item" @click.stop="desktopStore.minimizeAll()">
                    <OsAppIcon icon-key="desktop" size="md" />
                    <span class="os-dock-dot is-hidden" />
                </button>
            </el-tooltip>

            <div class="os-dock-divider" />

            <!-- Pinned Apps -->
            <el-tooltip
                v-for="app in desktopStore.dockPinnedApps"
                :key="app.id"
                :content="resolveAppTitle(app)"
                placement="top"
                :offset="10"
            >
                <button
                    type="button"
                    class="os-dock-item"
                    :class="{ 'is-focused': isAppFocused(app.id) }"
                    @click.stop="handleAppClick(app)"
                    @contextmenu.prevent.stop="openContextMenu($event, app)"
                >
                    <OsAppIcon :icon-key="app.iconKey" :remote-icon="app.remoteIcon" size="md" />
                    <span
                        class="os-dock-dot"
                        :class="{
                            'is-active': isAppOpen(app.id),
                            'is-focused': isAppFocused(app.id),
                            'is-hidden': !isAppOpen(app.id),
                        }"
                    />
                </button>
            </el-tooltip>

            <!-- Unpinned Open Windows -->
            <template v-if="unpinnedWindows.length > 0">
                <div class="os-dock-divider" />
                <el-tooltip
                    v-for="win in unpinnedWindows"
                    :key="win.id"
                    :content="win.title"
                    placement="top"
                    :offset="10"
                >
                    <button
                        type="button"
                        class="os-dock-item"
                        :class="{ 'is-focused': desktopStore.activeWindowId === win.id && !win.minimized }"
                        @click.stop="handleWindowClick(win)"
                        @contextmenu.prevent.stop="openWindowContextMenu($event, win)"
                    >
                        <OsAppIcon :icon-key="win.iconKey" :remote-icon="win.remoteIcon" size="md" />
                        <span
                            class="os-dock-dot is-active"
                            :class="{ 'is-focused': desktopStore.activeWindowId === win.id && !win.minimized }"
                        />
                    </button>
                </el-tooltip>
            </template>

            <div class="os-dock-divider" />

            <!-- Add / Manage Dock Apps -->
            <el-popover
                v-model:visible="addPopoverVisible"
                placement="top"
                :width="340"
                :offset="14"
                :show-arrow="false"
                trigger="click"
                popper-class="os-dock-add-popper"
            >
                <template #reference>
                    <button
                        type="button"
                        class="os-dock-item os-dock-add-btn"
                        :title="$t('os.dockAdd')"
                        @click.stop="closeMenu"
                    >
                        <span class="os-dock-add-squircle">
                            <el-icon><Plus /></el-icon>
                        </span>
                        <span class="os-dock-dot is-hidden" />
                    </button>
                </template>

                <div class="os-dock-mgr" @click.stop>
                    <div class="os-dock-mgr-head">
                        <div class="os-dock-mgr-title">{{ $t('os.dockManageTitle') }}</div>
                        <div class="os-dock-mgr-hint">{{ $t('os.dockManageHint') }}</div>
                    </div>

                    <el-input
                        v-model="dockSearch"
                        size="small"
                        clearable
                        :prefix-icon="Search"
                        :placeholder="$t('os.launchpadSearchPlaceholder')"
                    />

                    <el-scrollbar max-height="260px" class="os-dock-mgr-scroll">
                        <div v-if="filteredBuiltInApps.length > 0" class="os-dock-mgr-group">
                            <div class="os-dock-mgr-group-label">{{ $t('os.builtInApps') }}</div>
                            <button
                                v-for="app in filteredBuiltInApps"
                                :key="app.id"
                                type="button"
                                class="os-dock-mgr-row"
                                @click="desktopStore.togglePinDock(app.id)"
                            >
                                <OsAppIcon :icon-key="app.iconKey" :remote-icon="app.remoteIcon" size="sm" />
                                <span class="os-dock-mgr-name">{{ resolveAppTitle(app) }}</span>
                                <span class="os-dock-mgr-chip" :class="{ 'is-pinned': isPinned(app.id) }">
                                    {{ isPinned(app.id) ? $t('os.dockPinned') : $t('os.dockUnpinned') }}
                                </span>
                            </button>
                        </div>

                        <div v-if="filteredEcosystemApps.length > 0" class="os-dock-mgr-group">
                            <div class="os-dock-mgr-group-label">{{ $t('os.ecosystemApps') }}</div>
                            <button
                                v-for="app in filteredEcosystemApps"
                                :key="app.id"
                                type="button"
                                class="os-dock-mgr-row"
                                @click="desktopStore.togglePinDock(app.id)"
                            >
                                <OsAppIcon :icon-key="app.iconKey" :remote-icon="app.remoteIcon" size="sm" />
                                <span class="os-dock-mgr-name">{{ resolveAppTitle(app) }}</span>
                                <span class="os-dock-mgr-chip" :class="{ 'is-pinned': isPinned(app.id) }">
                                    {{ isPinned(app.id) ? $t('os.dockPinned') : $t('os.dockUnpinned') }}
                                </span>
                            </button>
                        </div>

                        <div v-if="filteredCustomApps.length > 0" class="os-dock-mgr-group">
                            <div class="os-dock-mgr-group-label">{{ $t('os.customWebApps') }}</div>
                            <button
                                v-for="app in filteredCustomApps"
                                :key="app.id"
                                type="button"
                                class="os-dock-mgr-row"
                                @click="desktopStore.togglePinDock(app.id)"
                            >
                                <OsAppIcon :icon-key="app.iconKey" :remote-icon="app.remoteIcon" size="sm" />
                                <span class="os-dock-mgr-name">{{ resolveAppTitle(app) }}</span>
                                <span class="os-dock-mgr-chip" :class="{ 'is-pinned': isPinned(app.id) }">
                                    {{ isPinned(app.id) ? $t('os.dockPinned') : $t('os.dockUnpinned') }}
                                </span>
                            </button>
                        </div>

                        <div
                            v-if="
                                filteredBuiltInApps.length === 0 &&
                                filteredEcosystemApps.length === 0 &&
                                filteredCustomApps.length === 0
                            "
                            class="os-dock-mgr-empty"
                        >
                            {{ $t('header.noResults') }}
                        </div>
                    </el-scrollbar>

                    <div class="os-dock-mgr-footer">
                        <el-button size="small" plain @click="openCustomAppFromDock">
                            {{ $t('os.addCustomApp') }}
                        </el-button>
                        <el-button size="small" type="primary" plain @click="openEcosystemFromDock">
                            {{ $t('menu.ecosystem') }}
                        </el-button>
                    </div>
                </div>
            </el-popover>
        </nav>

        <!-- Dock Context Menu -->
        <Teleport to="body">
            <div
                v-if="ctxMenu.visible"
                class="os-context-menu"
                :style="{ left: `${ctxMenu.x}px`, top: `${ctxMenu.y}px` }"
                @click.stop
            >
                <button type="button" class="os-ctx-item" @click="ctxOpen">
                    {{ $t('commons.button.open') }}
                </button>
                <button
                    v-if="ctxMenu.win && !ctxMenu.win.minimized"
                    type="button"
                    class="os-ctx-item"
                    @click="ctxMinimize"
                >
                    {{ $t('os.minimize') }}
                </button>
                <button v-if="ctxMenu.app" type="button" class="os-ctx-item" @click="ctxTogglePin">
                    {{ isPinned(ctxMenu.app.id) ? $t('os.unpinFromDock') : $t('os.pinToDock') }}
                </button>
                <button type="button" class="os-ctx-item" @click="ctxOpenNewTab">
                    {{ $t('os.openNewTab') }}
                </button>
                <template v-if="ctxMenu.win">
                    <div class="os-ctx-divider" />
                    <button type="button" class="os-ctx-item is-danger" @click="ctxClose">
                        {{ $t('commons.button.close') }}
                    </button>
                </template>
            </div>
        </Teleport>
    </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue';
import { Plus, Search } from '@element-plus/icons-vue';
import { DesktopStore, resolveAppTitle, type OSAppDef, type OSWindow } from '@/store/modules/desktop';
import { stripOsWindowQuery } from '@/utils/os-bridge';
import OsAppIcon from './OsAppIcon.vue';

const desktopStore = DesktopStore();
const addPopoverVisible = ref(false);
const dockSearch = ref('');
const dockHovered = ref(false);

const isDockAutoHidden = computed(
    () =>
        (desktopStore.hasMaximizedWindow || desktopStore.hasFullscreenWindow) &&
        !dockHovered.value &&
        !addPopoverVisible.value,
);

const dockPinnedIdSet = computed(() => new Set(desktopStore.dockPinnedApps.map((a) => a.id)));

const unpinnedWindows = computed(() => desktopStore.windows.filter((w) => !dockPinnedIdSet.value.has(w.appId)));

const filterAppsByQuery = (apps: OSAppDef[]) => {
    const q = dockSearch.value.trim().toLowerCase();
    if (!q) return apps;
    return apps.filter((app) => resolveAppTitle(app).toLowerCase().includes(q) || app.id.toLowerCase().includes(q));
};

const filteredBuiltInApps = computed(() =>
    filterAppsByQuery(desktopStore.allApps.filter((a) => a.sourceType === 'core' || !a.sourceType)),
);

const filteredEcosystemApps = computed(() =>
    filterAppsByQuery(desktopStore.allApps.filter((a) => a.sourceType === 'ecosystem' || a.sourceType === 'appstore')),
);

const filteredCustomApps = computed(() =>
    filterAppsByQuery(desktopStore.allApps.filter((a) => a.sourceType === 'custom')),
);

const openCustomAppFromDock = () => {
    addPopoverVisible.value = false;
    desktopStore.openCustomAppModal(null);
};

const openEcosystemFromDock = () => {
    addPopoverVisible.value = false;
    desktopStore.openPath('/ecosystem');
};

const windowByAppIdMap = computed(() => {
    const map = new Map<string, OSWindow>();
    for (const win of desktopStore.windows) {
        if (!map.has(win.appId)) {
            map.set(win.appId, win);
        }
    }
    return map;
});

const pinnedIdSet = computed(() => new Set(desktopStore.pinnedAppIds));

const findWindowByAppId = (appId: string) => windowByAppIdMap.value.get(appId);

const isAppOpen = (appId: string) => windowByAppIdMap.value.has(appId);

const isAppFocused = (appId: string) => {
    const win = findWindowByAppId(appId);
    return Boolean(win && !win.minimized && desktopStore.activeWindowId === win.id);
};

const isPinned = (appId: string) => pinnedIdSet.value.has(appId);

const handleAppClick = (app: OSAppDef) => {
    closeMenu();
    const existing = findWindowByAppId(app.id);
    if (existing) {
        if (!existing.minimized && desktopStore.activeWindowId === existing.id) {
            desktopStore.minimizeWindow(existing.id);
        } else {
            desktopStore.focusWindow(existing.id);
        }
        return;
    }
    desktopStore.openApp(app);
};

const handleWindowClick = (win: OSWindow) => {
    closeMenu();
    if (!win.minimized && desktopStore.activeWindowId === win.id) {
        desktopStore.minimizeWindow(win.id);
    } else {
        desktopStore.focusWindow(win.id);
    }
};

const ctxMenu = reactive<{
    visible: boolean;
    x: number;
    y: number;
    app?: OSAppDef;
    win?: OSWindow;
}>({
    visible: false,
    x: 0,
    y: 0,
});

const positionMenu = (e: MouseEvent) => {
    const menuW = 168;
    const menuH = 170;
    ctxMenu.x = Math.min(e.clientX, window.innerWidth - menuW - 8);
    ctxMenu.y = Math.max(44, e.clientY - menuH);
    ctxMenu.visible = true;
};

const openContextMenu = (e: MouseEvent, app: OSAppDef) => {
    ctxMenu.app = app;
    ctxMenu.win = findWindowByAppId(app.id);
    positionMenu(e);
};

const openWindowContextMenu = (e: MouseEvent, win: OSWindow) => {
    ctxMenu.app = desktopStore.allApps.find((a) => a.id === win.appId);
    ctxMenu.win = win;
    positionMenu(e);
};

const closeMenu = () => {
    ctxMenu.visible = false;
};

const ctxOpen = () => {
    if (ctxMenu.app) {
        desktopStore.openApp(ctxMenu.app);
    } else if (ctxMenu.win) {
        desktopStore.focusWindow(ctxMenu.win.id);
    }
    closeMenu();
};

const ctxMinimize = () => {
    if (ctxMenu.win) {
        desktopStore.minimizeWindow(ctxMenu.win.id);
    }
    closeMenu();
};

const ctxTogglePin = () => {
    if (ctxMenu.app) {
        desktopStore.togglePinDock(ctxMenu.app.id);
    }
    closeMenu();
};

const ctxOpenNewTab = () => {
    const raw = ctxMenu.win?.currentPath || ctxMenu.app?.path || '/';
    const url = ctxMenu.app?.isExternal || ctxMenu.win?.isExternal ? raw : stripOsWindowQuery(raw);
    window.open(url, '_blank', 'noopener,noreferrer');
    closeMenu();
};

const ctxClose = () => {
    if (ctxMenu.win) {
        desktopStore.closeWindow(ctxMenu.win.id);
    }
    closeMenu();
};

onMounted(() => {
    window.addEventListener('click', closeMenu);
});

onBeforeUnmount(() => {
    window.removeEventListener('click', closeMenu);
});
</script>

<style scoped lang="scss">
.os-dock-hotzone {
    position: fixed;
    left: 15%;
    right: 15%;
    bottom: 0;
    height: 6px;
    z-index: 259;
}

.os-dock-wrap {
    position: fixed;
    left: 0;
    right: 0;
    bottom: 10px;
    z-index: 260;
    display: flex;
    justify-content: center;
    pointer-events: none;
    padding: 0 12px;
    transition:
        transform 0.18s ease,
        opacity 0.18s ease;

    &.is-auto-hidden {
        transform: translateY(calc(100% + 22px));
        opacity: 0;

        .os-dock {
            pointer-events: none;
        }
    }
}

.os-dock {
    pointer-events: auto;
    display: flex;
    align-items: center;
    gap: 8px;
    max-width: 100%;
    overflow-x: auto;
    overflow-y: hidden;
    scrollbar-width: none;
    padding: 14px 14px 6px;
    border-radius: 20px;
    background: rgba(15, 23, 42, 0.9);
    border: 1px solid rgba(255, 255, 255, 0.16);
    box-shadow:
        0 12px 28px -8px rgba(2, 6, 23, 0.48),
        inset 0 1px 0 rgba(255, 255, 255, 0.14);
    contain: layout style;

    &::-webkit-scrollbar {
        height: 0;
    }
}

html:not(.dark) .os-dock {
    background: rgba(255, 255, 255, 0.94);
    border-color: rgba(15, 23, 42, 0.12);
    box-shadow:
        0 12px 28px -8px rgba(15, 23, 42, 0.2),
        inset 0 1px 0 rgba(255, 255, 255, 0.8);
}

.os-dock-divider {
    width: 1px;
    height: 30px;
    flex-shrink: 0;
    margin: 0 2px 4px;
    background: rgba(255, 255, 255, 0.2);
}

html:not(.dark) .os-dock-divider {
    background: rgba(15, 23, 42, 0.14);
}

.os-dock-item {
    position: relative;
    flex-shrink: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 4px;
    padding: 0;
    border: none;
    background: transparent;
    cursor: pointer;
    transition: transform 0.18s cubic-bezier(0.22, 1, 0.36, 1);

    &:hover {
        transform: translateY(-6px) scale(1.09);
    }

    &:active {
        transform: translateY(-2px) scale(0.98);
    }
}

.os-dock-dot {
    width: 5px;
    height: 5px;
    border-radius: 999px;
    background: rgba(226, 232, 240, 0.58);
    transition:
        width 0.18s ease,
        background-color 0.18s ease,
        opacity 0.18s ease;

    &.is-focused {
        width: 14px;
        background: #14b8a6;
        box-shadow: 0 0 8px rgba(20, 184, 166, 0.75);
    }

    &.is-hidden {
        opacity: 0;
    }
}

html:not(.dark) .os-dock-dot:not(.is-focused) {
    background: rgba(15, 23, 42, 0.45);
}

.os-dock-add-squircle {
    width: 46px;
    height: 46px;
    border-radius: 24%;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    font-size: 20px;
    color: rgba(241, 245, 249, 0.88);
    background: rgba(255, 255, 255, 0.1);
    border: 1px dashed rgba(255, 255, 255, 0.28);
    transition:
        background-color 0.16s ease,
        border-color 0.16s ease,
        color 0.16s ease;

    .os-dock-add-btn:hover & {
        background: rgba(20, 184, 166, 0.24);
        border-color: rgba(45, 212, 191, 0.72);
        color: #2dd4bf;
    }
}

html:not(.dark) .os-dock-add-squircle {
    color: #334155;
    background: rgba(15, 23, 42, 0.06);
    border-color: rgba(15, 23, 42, 0.22);

    .os-dock-add-btn:hover & {
        background: rgba(13, 148, 136, 0.14);
        border-color: rgba(13, 148, 136, 0.6);
        color: #0f766e;
    }
}
</style>

<style lang="scss">
.os-dock-add-popper.el-popover.el-popper {
    padding: 12px;
    border-radius: 16px;
    border: 1px solid rgba(255, 255, 255, 0.14);
    background: rgba(15, 23, 42, 0.94);
    backdrop-filter: blur(12px);
    box-shadow: 0 22px 48px -12px rgba(2, 6, 23, 0.65);
    color: #f1f5f9;
}

html:not(.dark) .os-dock-add-popper.el-popover.el-popper {
    background: rgba(255, 255, 255, 0.96);
    border-color: rgba(15, 23, 42, 0.12);
    box-shadow: 0 20px 44px -12px rgba(15, 23, 42, 0.22);
    color: #0f172a;
}

.os-dock-mgr {
    display: flex;
    flex-direction: column;
    gap: 10px;
}

.os-dock-mgr-head {
    display: flex;
    flex-direction: column;
    gap: 2px;
}

.os-dock-mgr-title {
    font-size: 13.5px;
    font-weight: 600;
}

.os-dock-mgr-hint {
    font-size: 11.5px;
    opacity: 0.72;
    line-height: 1.35;
}

.os-dock-mgr-scroll {
    padding-right: 4px;
}

.os-dock-mgr-group {
    & + .os-dock-mgr-group {
        margin-top: 10px;
    }
}

.os-dock-mgr-group-label {
    font-size: 11px;
    font-weight: 600;
    opacity: 0.65;
    padding: 2px 4px 4px;
}

.os-dock-mgr-row {
    width: 100%;
    display: flex;
    align-items: center;
    gap: 9px;
    padding: 6px 8px;
    border: none;
    border-radius: 9px;
    background: transparent;
    color: inherit;
    cursor: pointer;
    text-align: left;
    transition: background-color 0.14s ease;

    &:hover {
        background: rgba(148, 163, 184, 0.16);
    }
}

.os-dock-mgr-name {
    flex: 1;
    min-width: 0;
    font-size: 12.5px;
    font-weight: 500;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.os-dock-mgr-chip {
    font-size: 11px;
    padding: 2px 8px;
    border-radius: 999px;
    border: 1px solid rgba(148, 163, 184, 0.28);
    opacity: 0.85;
    flex-shrink: 0;

    &.is-pinned {
        background: rgba(20, 184, 166, 0.2);
        border-color: rgba(45, 212, 191, 0.55);
        color: #2dd4bf;
        opacity: 1;
    }
}

html:not(.dark) .os-dock-mgr-chip.is-pinned {
    color: #0f766e;
}

.os-dock-mgr-empty {
    padding: 22px 0;
    text-align: center;
    font-size: 12px;
    opacity: 0.65;
}

.os-dock-mgr-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding-top: 8px;
    border-top: 1px solid rgba(148, 163, 184, 0.2);
}

.os-context-menu {
    position: fixed;
    z-index: 9999;
    min-width: 164px;
    padding: 6px;
    border-radius: 12px;
    background: rgba(15, 23, 42, 0.9);
    border: 1px solid rgba(255, 255, 255, 0.14);
    box-shadow: 0 18px 40px -8px rgba(2, 6, 23, 0.55);
    backdrop-filter: blur(20px);
    display: flex;
    flex-direction: column;
    gap: 2px;
}

html:not(.dark) .os-context-menu {
    background: rgba(255, 255, 255, 0.94);
    border-color: rgba(15, 23, 42, 0.12);
    box-shadow: 0 18px 40px -8px rgba(15, 23, 42, 0.22);
}

.os-ctx-item {
    width: 100%;
    padding: 7px 10px;
    border: none;
    border-radius: 7px;
    background: transparent;
    color: #f1f5f9;
    font-size: 12.5px;
    text-align: left;
    cursor: pointer;
    transition: background-color 0.12s ease;

    &:hover {
        background: rgba(20, 184, 166, 0.2);
        color: #2dd4bf;
    }

    &.is-danger:hover {
        background: rgba(239, 68, 68, 0.2);
        color: #f87171;
    }
}

html:not(.dark) .os-ctx-item {
    color: #0f172a;

    &:hover {
        background: rgba(13, 148, 136, 0.12);
        color: #0f766e;
    }

    &.is-danger:hover {
        background: rgba(239, 68, 68, 0.12);
        color: #dc2626;
    }
}

.os-ctx-divider {
    height: 1px;
    margin: 4px 6px;
    background: rgba(148, 163, 184, 0.22);
}
</style>
