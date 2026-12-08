<template>
    <div class="os-dock-wrap" @click="closeMenu">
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
import { computed, onBeforeUnmount, onMounted, reactive } from 'vue';
import { DesktopStore, resolveAppTitle, type OSAppDef, type OSWindow } from '@/store/modules/desktop';
import { stripOsWindowQuery } from '@/utils/os-bridge';
import OsAppIcon from './OsAppIcon.vue';

const desktopStore = DesktopStore();

const pinnedIdSet = computed(() => new Set(desktopStore.dockPinnedApps.map((a) => a.id)));

const unpinnedWindows = computed(() => desktopStore.windows.filter((w) => !pinnedIdSet.value.has(w.appId)));

const findWindowByAppId = (appId: string) => desktopStore.windows.find((w) => w.appId === appId);

const isAppOpen = (appId: string) => Boolean(findWindowByAppId(appId));

const isAppFocused = (appId: string) => {
    const win = findWindowByAppId(appId);
    return Boolean(win && !win.minimized && desktopStore.activeWindowId === win.id);
};

const isPinned = (appId: string) => desktopStore.pinnedAppIds.includes(appId);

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
}

.os-dock {
    pointer-events: auto;
    display: flex;
    align-items: center;
    gap: 8px;
    max-width: 100%;
    overflow-x: auto;
    padding: 8px 12px 6px;
    border-radius: 20px;
    background: rgba(15, 23, 42, 0.54);
    border: 1px solid rgba(255, 255, 255, 0.16);
    box-shadow:
        0 18px 40px -10px rgba(2, 6, 23, 0.55),
        inset 0 1px 0 rgba(255, 255, 255, 0.16);
    backdrop-filter: blur(22px) saturate(160%);
    -webkit-backdrop-filter: blur(22px) saturate(160%);

    &::-webkit-scrollbar {
        height: 0;
    }
}

html:not(.dark) .os-dock {
    background: rgba(255, 255, 255, 0.62);
    border-color: rgba(15, 23, 42, 0.12);
    box-shadow:
        0 16px 36px -10px rgba(15, 23, 42, 0.24),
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
</style>

<style lang="scss">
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
