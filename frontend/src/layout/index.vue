<template>
    <!-- Mode 1: Embedded OS Window iframe (chromeless view) -->
    <div
        v-if="isEmbeddedWindow"
        class="app-wrapper os-embedded-wrapper relative"
        v-loading="loading"
        :element-loading-text="loadingText"
        fullscreen
    >
        <el-watermark
            v-if="isXpackOrEE && watermarkShow && watermark"
            :content="loadContent()"
            :font="{
                fontSize: watermark.fontSize,
                color: isDarkTheme ? watermark.darkColor : watermark.lightColor,
                textBaseline: 'top',
            }"
            :rotate="watermark.rotate"
            :gap="[watermark.gap, watermark.gap]"
        >
            <div class="os-embedded-main-wrap">
                <app-main class="app-main os-window-main" />
            </div>
        </el-watermark>
        <div v-else class="os-embedded-main-wrap">
            <app-main class="app-main os-window-main" />
        </div>
    </div>

    <!-- Mode 2: fnOS Web Desktop OS -->
    <div
        v-else-if="isDesktopMode"
        class="app-wrapper relative"
        v-loading="loading"
        :element-loading-text="loadingText"
        fullscreen
    >
        <DesktopShell ref="desktopShellRef" @open-task="openTask" @open-command-palette="commandPaletteOpen = true" />
        <CommandPalette
            v-model="commandPaletteOpen"
            @open-task="openTask"
            @toggle-theme="handleToggleTheme"
            @open-user-info="handleOpenUserInfo"
            @open-node-dashboard="handleOpenNodeDashboard"
            @logout="handleLogout"
        />
        <TaskList ref="taskListRef" />
        <TerminalHost />
        <TerminalDock />
    </div>

    <!-- Mode 3: Classic Ops Rail + Topbar Layout -->
    <div
        v-else
        :class="classObj"
        class="app-wrapper relative"
        v-loading="loading"
        :element-loading-text="loadingText"
        fullscreen
    >
        <div v-if="classObj.mobile && classObj.openSidebar" class="drawer-bg" @click="handleClickOutside" />
        <div class="app-sidebar" v-if="!isFullScreen">
            <Sidebar @menu-click="handleMenuClick" :menu-router="!classObj.openMenuTabs" />
        </div>

        <el-watermark
            v-if="isXpackOrEE && watermarkShow && watermark"
            :content="loadContent()"
            :font="{
                fontSize: watermark.fontSize,
                color: isDarkTheme ? watermark.darkColor : watermark.lightColor,
                textBaseline: 'top',
            }"
            :rotate="watermark.rotate"
            :gap="[watermark.gap, watermark.gap]"
        >
            <div class="main-container">
                <Topbar
                    v-if="!isFullScreen"
                    ref="topbarRef"
                    @open-task="openTask"
                    @open-command-palette="commandPaletteOpen = true"
                />
                <Tabs v-if="classObj.openMenuTabs" />
                <app-main :keep-alive="classObj.openMenuTabs ? tabsStore.keepAliveTabs : null" class="app-main" />
                <Footer class="app-footer" v-if="!isFullScreen" />
            </div>
        </el-watermark>
        <div class="main-container" v-else>
            <Topbar
                v-if="!isFullScreen"
                ref="topbarRef"
                @open-task="openTask"
                @open-command-palette="commandPaletteOpen = true"
            />
            <Tabs v-if="classObj.openMenuTabs" />
            <app-main :keep-alive="classObj.openMenuTabs ? tabsStore.keepAliveTabs : null" class="app-main" />
            <Footer class="app-footer" v-if="!isFullScreen" />
        </div>

        <CommandPalette
            v-model="commandPaletteOpen"
            @open-task="openTask"
            @toggle-theme="handleToggleTheme"
            @open-user-info="handleOpenUserInfo"
            @open-node-dashboard="handleOpenNodeDashboard"
            @logout="handleLogout"
        />
        <TaskList ref="taskListRef" />
        <TerminalHost />
        <TerminalDock />
    </div>
</template>

<script setup lang="ts">
import { prunePanelCache } from '@/utils/panel-cache';
import { onMounted, computed, ref, watch, onBeforeUnmount, provide } from 'vue';
import { useRoute } from 'vue-router';
import { Sidebar, Footer, AppMain, Topbar, CommandPalette, Tabs, DesktopShell } from './components';
import TerminalHost from '@/components/terminal/host.vue';
import TerminalDock from '@/components/terminal/dock/index.vue';
import useResize from './hooks/useResize';
import { MenuStore, TabsStore } from '@/store';
import { getSystemAvailable } from '@/api/modules/setting';
import { openMenu } from '@/utils/router';
import { loadMasterProductProFromDB, loadProductProFromDB, masterLicenseCheckKey } from '@/utils/xpack';
import { useTheme } from '@/global/use-theme';
import { isOsEmbeddedWindow, OS_MSG } from '@/utils/os-bridge';
import TaskList from '@/components/task-list/index.vue';
import i18n from '@/lang';
import { useGlobalStore } from '@/composables/useGlobalStore';

const route = useRoute();
const {
    globalStore,
    currentNode,
    currentNodeAddr,
    entrance,
    isDarkTheme,
    isFullScreen,
    isLoading,
    isMobile,
    isXpackOrEE,
    loadingText: globalLoadingText,
    openMenuTabs,
    themeConfig,
    watermark,
    watermarkShow,
} = useGlobalStore();
const { switchTheme } = useTheme();

provide(
    masterLicenseCheckKey,
    loadMasterProductProFromDB().then(
        () => true,
        () => false,
    ),
);

useResize();

const taskListRef = ref();
const topbarRef = ref<InstanceType<typeof Topbar>>();
const desktopShellRef = ref<InstanceType<typeof DesktopShell>>();
const commandPaletteOpen = ref(false);
const menuStore = MenuStore();
const tabsStore = TabsStore();

const isEmbeddedWindow = computed(() => isOsEmbeddedWindow(route));
const isDesktopMode = computed(() => !isEmbeddedWindow.value && globalStore.uiMode === 'desktop');

const handleToggleTheme = () => {
    if (isDesktopMode.value) {
        desktopShellRef.value?.cycleTheme();
    } else {
        topbarRef.value?.cycleTheme();
    }
};

const handleOpenUserInfo = () => {
    if (isDesktopMode.value) {
        desktopShellRef.value?.openUserInfo();
    } else {
        topbarRef.value?.openUserInfo();
    }
};

const handleOpenNodeDashboard = () => {
    if (isDesktopMode.value) {
        desktopShellRef.value?.openNodeDashboard();
    } else {
        topbarRef.value?.openNodeDashboard();
    }
};

const handleLogout = () => {
    if (isDesktopMode.value) {
        desktopShellRef.value?.logout();
    } else {
        topbarRef.value?.logout();
    }
};

const openTask = () => {
    taskListRef.value?.acceptParams();
    if (isMobile.value && !menuStore.isCollapse) {
        menuStore.closeSidebar(false);
    }
};

const loading = ref(false);
const loadingText = computed(() =>
    globalLoadingText.value ? i18n.global.t(`commons.loadingText.${globalLoadingText.value}`) : '',
);

let timer: NodeJS.Timer | null = null;
let cacheCleanupTimer: ReturnType<typeof setInterval> | undefined;

const classObj = computed(() => {
    return {
        fullScreen: isFullScreen.value,
        hideSidebar: menuStore.isCollapse,
        openSidebar: !menuStore.isCollapse,
        mobile: isMobile.value,
        openMenuTabs: openMenuTabs.value,
        withoutAnimation: menuStore.withoutAnimation,
    };
});

const handleClickOutside = () => {
    menuStore.closeSidebar(false);
};

const loadContent = () => {
    if (!watermark.value) {
        return '';
    }

    let itemName = watermark.value.content.replaceAll(
        '${nodeName}',
        currentNode.value === 'local' ? globalStore.getMasterAlias() : currentNode.value,
    );
    itemName = itemName.replaceAll('${nodeAddr}', currentNodeAddr.value || '127.0.0.1');
    return itemName;
};

watch(
    () => isLoading.value,
    () => {
        if (isLoading.value) {
            loadStatus();
        } else {
            loading.value = isLoading.value;
        }
    },
);

const handleMenuClick = async (path: string) => {
    await openMenu(path);
    if (isMobile.value && !menuStore.isCollapse) {
        menuStore.closeSidebar(false);
    }
};

const toLogin = () => {
    if (isEmbeddedWindow.value) {
        window.parent.postMessage({ type: OS_MSG.AUTH_EXPIRED, reason: 'entrance' }, window.location.origin);
        return;
    }
    let baseUrl = window.location.origin;
    let newUrl = '';
    if (entrance.value) {
        newUrl = baseUrl + '/' + entrance.value;
    } else {
        newUrl = baseUrl + '/login';
    }
    window.open(newUrl, '_self');
};

const loadStatus = async () => {
    loading.value = isLoading.value;
    if (loading.value) {
        timer = setInterval(async () => {
            await getSystemAvailable()
                .then((res) => {
                    if (res) {
                        toLogin();
                        clearInterval(Number(timer));
                        timer = null;
                    }
                })
                .catch(() => {
                    toLogin();
                    clearInterval(Number(timer));
                    timer = null;
                });
        }, 1000 * 10);
    }
};

const onEmbeddedMessage = (event: MessageEvent) => {
    if (event.origin !== window.location.origin || !event.data || typeof event.data !== 'object') {
        return;
    }
    if (event.data.type === OS_MSG.SYNC_THEME && event.data.theme) {
        themeConfig.value.theme = event.data.theme;
        switchTheme();
    }
};

const onEmbeddedKeydown = (e: KeyboardEvent) => {
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        const target = e.target;
        if (target instanceof Element && target.closest('.xterm')) {
            return;
        }
        e.preventDefault();
        window.parent.postMessage({ type: OS_MSG.OPEN_SPOTLIGHT }, window.location.origin);
    }
};

let mqList: MediaQueryList | null = null;
const onColorSchemeChange = () => {
    switchTheme();
};

onBeforeUnmount(() => {
    if (cacheCleanupTimer !== undefined) {
        clearInterval(cacheCleanupTimer);
        cacheCleanupTimer = undefined;
    }
    clearInterval(Number(timer));
    timer = null;
    if (isEmbeddedWindow.value) {
        window.removeEventListener('message', onEmbeddedMessage);
        window.removeEventListener('keydown', onEmbeddedKeydown);
    }
    if (mqList) {
        if (mqList.removeEventListener) {
            mqList.removeEventListener('change', onColorSchemeChange);
        } else if (mqList.removeListener) {
            mqList.removeListener(onColorSchemeChange);
        }
        mqList = null;
    }
});

onMounted(() => {
    if (!isEmbeddedWindow.value) {
        cacheCleanupTimer = setInterval(() => prunePanelCache(), 300000);
    }
    if (!isEmbeddedWindow.value && !isDesktopMode.value && openMenuTabs.value && !tabsStore.activeTabPath) {
        handleMenuClick('/');
    }

    loadStatus();
    loadProductProFromDB();
    isFullScreen.value = false;

    if (isEmbeddedWindow.value) {
        window.addEventListener('message', onEmbeddedMessage);
        window.addEventListener('keydown', onEmbeddedKeydown);
    }

    mqList = window.matchMedia('(prefers-color-scheme: dark)');
    if (mqList.addEventListener) {
        mqList.addEventListener('change', onColorSchemeChange);
    } else if (mqList.addListener) {
        mqList.addListener(onColorSchemeChange);
    }
});
</script>

<style scoped lang="scss">
.app-wrapper {
    position: relative;
    width: 100%;
}

.os-embedded-wrapper {
    height: 100vh;
    height: 100dvh;
    background-color: var(--panel-main-bg-color-9);
    overflow: hidden;
}

.os-embedded-main-wrap {
    display: flex;
    flex-direction: column;
    height: 100vh;
    height: 100dvh;
    min-width: 0;
    background-color: var(--panel-main-bg-color-9);
}

.os-window-main {
    padding: 14px 18px;
}

.drawer-bg {
    background-color: rgba(9, 13, 22, 0.55);
    backdrop-filter: blur(2px);
    width: 100%;
    top: 0;
    height: 100%;
    position: fixed;
    z-index: 999;
}

.main-container {
    display: flex;
    flex-direction: column;
    position: relative;
    height: 100vh;
    height: 100dvh;
    min-width: 0;
    transition: margin-left 0.25s cubic-bezier(0.4, 0, 0.2, 1);
    margin-left: var(--panel-menu-width);
    background-color: var(--panel-main-bg-color-9);
    overflow-x: hidden;
}

.app-main {
    padding: 14px 20px;
    flex: 1;
    min-width: 0;
    min-height: 0;
    overflow: auto;
}

.app-sidebar {
    z-index: 100;
    transition: width 0.25s cubic-bezier(0.4, 0, 0.2, 1);
    width: var(--panel-menu-width) !important;
    position: fixed;
    font-size: 0px;
    top: 0;
    bottom: 0;
    left: 0;
    overflow: hidden;
}

.hideSidebar {
    .main-container {
        margin-left: var(--panel-menu-hide-width);
    }
    .app-sidebar {
        width: var(--panel-menu-hide-width) !important;
    }
    .fixed-header {
        width: calc(100% - var(--panel-menu-hide-width));
    }
}

.fullScreen {
    .main-container {
        margin-left: 0px;
    }
}

.mobile {
    .main-container {
        margin-left: 0px;
    }
    .app-sidebar {
        transition: transform 0.25s cubic-bezier(0.4, 0, 0.2, 1);
        width: var(--panel-menu-width) !important;
        background: var(--zhi-sidebar-bg);
        z-index: 9999;
    }
    .app-footer {
        display: block;
        text-align: center;
    }
    &.openSidebar {
        position: fixed;
        top: 0;
    }
    &.hideSidebar {
        .app-sidebar {
            pointer-events: none;
            transition-duration: 0.25s;
            transform: translate3d(calc(0px - var(--panel-menu-width)), 0, 0);
        }
    }
}

.withoutAnimation {
    .main-container,
    .app-sidebar {
        transition: none;
    }
}

@media (max-width: 767px) {
    .app-main {
        padding: 12px;
    }
}
</style>
