<template>
    <header class="zhi-topbar">
        <div class="zhi-topbar-left">
            <button
                type="button"
                class="zhi-icon-btn zhi-collapse-btn"
                :aria-label="menuStore.isCollapse ? $t('commons.button.expand') : $t('commons.button.collapse')"
                @click="menuStore.setCollapse()"
            >
                <el-icon v-if="isMobile"><Menu /></el-icon>
                <el-icon v-else-if="menuStore.isCollapse"><Expand /></el-icon>
                <el-icon v-else><Fold /></el-icon>
            </button>

            <nav class="zhi-breadcrumb" aria-label="Breadcrumb">
                <button type="button" class="zhi-crumb-home" @click="goHome">
                    <el-icon><HomeFilled /></el-icon>
                </button>
                <template v-for="(crumb, index) in breadcrumbs" :key="index">
                    <span class="zhi-crumb-sep">/</span>
                    <span class="zhi-crumb-text" :class="{ 'is-current': index === breadcrumbs.length - 1 }">
                        {{ crumb }}
                    </span>
                </template>
            </nav>
        </div>

        <div class="zhi-topbar-center">
            <button
                type="button"
                class="zhi-search-trigger"
                :aria-label="$t('header.commandPalette')"
                @click="emit('openCommandPalette')"
            >
                <el-icon class="zhi-search-icon"><Search /></el-icon>
                <span class="zhi-search-placeholder">{{ $t('header.commandPlaceholder') }}</span>
                <kbd class="zhi-search-kbd">{{ isMac ? '⌘K' : 'Ctrl K' }}</kbd>
            </button>
        </div>

        <div class="zhi-topbar-right">
            <el-popover
                v-if="isXpackOrEE"
                v-model:visible="popoverVisible"
                placement="bottom-end"
                :show-arrow="false"
                :offset="8"
                :width="240"
                trigger="click"
                popper-class="zhi-node-popover"
                @before-enter="showPopover"
            >
                <template #reference>
                    <button type="button" class="zhi-node-chip is-interactive">
                        <span class="zhi-node-dot" :class="{ 'is-switching': switchingNode }" />
                        <span class="zhi-node-label">{{ loadCurrentName() }}</span>
                        <el-icon class="zhi-node-arrow"><ArrowDown /></el-icon>
                    </button>
                </template>
                <div class="zhi-node-menu" v-loading="loading || switchingNode">
                    <div class="zhi-node-menu-item" @click="openNodeDashboard">
                        <SvgIcon class="icon" iconName="p-gailan1" />
                        <span>{{ $t('xpack.node.multiOverview') }}</span>
                    </div>
                    <template v-if="showNodes()">
                        <div class="zhi-node-divider" />
                        <el-scrollbar max-height="260px" :noresize="true">
                            <div
                                v-for="item in visibleNodeOptions"
                                :key="item.name"
                                class="zhi-node-menu-item"
                                :class="{ 'is-selected': currentNode === item.name }"
                                @click="changeNode(item.name)"
                            >
                                <SvgIcon class="icon" iconName="p-zhuji" />
                                <span class="zhi-node-menu-name">{{ displayNodeName(item) }}</span>
                                <el-tooltip
                                    v-if="item.status !== 'Healthy' || !item.isBound"
                                    :content="
                                        item.isBound ? $t('xpack.node.nodeUnhealthy') : $t('xpack.node.nodeUnbind')
                                    "
                                    placement="left"
                                >
                                    <el-icon class="zhi-node-warn"><Warning /></el-icon>
                                </el-tooltip>
                                <el-icon v-else-if="currentNode === item.name" class="zhi-node-check">
                                    <Check />
                                </el-icon>
                            </div>
                        </el-scrollbar>
                        <div v-if="showMoreNodes" class="zhi-node-menu-item is-more" @click.stop="openNodeDrawer">
                            <span class="zhi-node-menu-name">{{ $t('tabs.more') }}</span>
                            <span class="zhi-node-more-count">+{{ nodeOptions.length - defaultNodeLimit }}</span>
                            <el-icon class="zhi-node-more-arrow"><ArrowRight /></el-icon>
                        </div>
                    </template>
                </div>
            </el-popover>

            <div v-else class="zhi-node-chip" :title="loadCurrentName()">
                <span class="zhi-node-dot" />
                <span class="zhi-node-label">{{ loadCurrentName() }}</span>
            </div>

            <el-tooltip
                v-if="isAdmin && terminalStore.showTerminalButton"
                :content="$t('header.terminalDock')"
                placement="bottom"
            >
                <button type="button" class="zhi-icon-btn" @click="openTerminalDock">
                    <el-badge
                        :value="terminalDockStore.entries.length"
                        :hidden="terminalDockStore.entries.length === 0"
                        type="primary"
                        class="zhi-btn-badge"
                    >
                        <SvgIcon iconName="p-terminal2" class="zhi-svg-icon" />
                    </el-badge>
                </button>
            </el-tooltip>

            <el-tooltip :content="$t('menu.msgCenter')" placement="bottom">
                <button type="button" class="zhi-icon-btn" @click="openTask">
                    <el-badge :value="taskCount" :hidden="taskCount === 0" type="primary" class="zhi-btn-badge">
                        <el-icon><Bell /></el-icon>
                    </el-badge>
                </button>
            </el-tooltip>

            <el-dropdown trigger="click" @command="applyThemeMode">
                <button type="button" class="zhi-icon-btn" :aria-label="$t('header.switchTheme')">
                    <el-icon>
                        <Sunny v-if="themeConfig.theme === 'light'" />
                        <Moon v-else-if="themeConfig.theme === 'dark'" />
                        <Monitor v-else />
                    </el-icon>
                </button>
                <template #dropdown>
                    <el-dropdown-menu>
                        <el-dropdown-item command="light">
                            <el-icon><Sunny /></el-icon>
                            <span>{{ $t('setting.light') }}</span>
                            <el-icon v-if="themeConfig.theme === 'light'" class="ml-auto pl-3"><Check /></el-icon>
                        </el-dropdown-item>
                        <el-dropdown-item command="dark">
                            <el-icon><Moon /></el-icon>
                            <span>{{ $t('setting.dark') }}</span>
                            <el-icon v-if="themeConfig.theme === 'dark'" class="ml-auto pl-3"><Check /></el-icon>
                        </el-dropdown-item>
                        <el-dropdown-item command="auto">
                            <el-icon><Monitor /></el-icon>
                            <span>{{ $t('setting.auto') }}</span>
                            <el-icon v-if="themeConfig.theme === 'auto'" class="ml-auto pl-3"><Check /></el-icon>
                        </el-dropdown-item>
                    </el-dropdown-menu>
                </template>
            </el-dropdown>

            <el-tooltip :content="$t('os.switchDesktopMode')" placement="bottom">
                <button type="button" class="zhi-icon-btn" @click="globalStore.setUiMode('desktop')">
                    <el-icon><Grid /></el-icon>
                </button>
            </el-tooltip>

            <el-dropdown trigger="click" @command="handleUserCommand">
                <button type="button" class="zhi-user-pill">
                    <span class="zhi-user-avatar">{{ userInitial }}</span>
                    <span v-if="currentUser?.name" class="zhi-user-name">{{ currentUser.name }}</span>
                    <el-icon class="zhi-user-caret"><ArrowDown /></el-icon>
                </button>
                <template #dropdown>
                    <el-dropdown-menu>
                        <el-dropdown-item command="profile">
                            <el-icon><User /></el-icon>
                            <span>{{ $t('header.userCenter') }}</span>
                        </el-dropdown-item>
                        <el-dropdown-item divided command="logout">
                            <el-icon><SwitchButton /></el-icon>
                            <span>{{ $t('header.exitSystem') }}</span>
                        </el-dropdown-item>
                    </el-dropdown-menu>
                </template>
            </el-dropdown>
        </div>

        <NodeDrawer
            v-model="nodeDrawerVisible"
            :nodes="nodeOptions"
            :master-alias="globalStore.getMasterAlias()"
            @change="changeNode"
            @favorite-change="handleFavoriteChange"
        />
        <UserInfo ref="userInfoRef" :currentUser="currentUser" @search="loadCurrentUser()" />
    </header>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useRoute } from 'vue-router';
import {
    ArrowDown,
    ArrowRight,
    Bell,
    Check,
    Expand,
    Fold,
    Grid,
    HomeFilled,
    Menu,
    Monitor,
    Moon,
    Search,
    Sunny,
    SwitchButton,
    User,
    Warning,
} from '@element-plus/icons-vue';
import { MenuStore, TerminalDockSessionStore, TerminalStore } from '@/store';
import { countExecutingTask } from '@/api/modules/log';
import { getAgentSettingInfo, updateSetting } from '@/api/modules/setting';
import { logOutApi } from '@/api/modules/auth';
import { submitSAML2Navigation } from '@/utils/saml2';
import { MsgError, MsgSuccess } from '@/utils/message';
import { loadProductProFromDB, updateXpackSettingByKey } from '@/utils/xpack';
import { routerToNameWithQuery } from '@/utils/router';
import { changeToLocal, listNodes, setDefaultNodeInfo } from '@/utils/node';
import { syncAuthInfo } from '@/utils/rbac';
import { useTheme } from '@/global/use-theme';
import { setPrimaryColor } from '@/utils/theme';
import { codeEditorThemeStorageKey } from '@/utils/code-editor-theme';
import { useGlobalStore } from '@/composables/useGlobalStore';
import bus from '@/global/bus';
import i18n from '@/lang';
import router from '@/routers';
import type { Login } from '@/api/interface/auth';
import UserInfo from '../Sidebar/components/user-info/index.vue';
import NodeDrawer from '../Sidebar/components/node-drawer/index.vue';

const emit = defineEmits<{
    (e: 'openTask'): void;
    (e: 'openCommandPalette'): void;
    (e: 'nodeSwitching', switching: boolean): void;
}>();

const route = useRoute();
const menuStore = MenuStore();
const terminalStore = TerminalStore();
const terminalDockStore = TerminalDockSessionStore();
const { switchTheme } = useTheme();
const {
    globalStore,
    currentNode,
    currentNodeAddr,
    defaultNetwork,
    entrance,
    isAdmin,
    isEnterprise,
    isMobile,
    isXpackOrEE,
    themeConfig,
} = useGlobalStore();

const isMac = typeof navigator !== 'undefined' && /mac|iphone|ipad/i.test(navigator.platform || navigator.userAgent);

const currentUser = ref<Login.AuthInfo>();
const nodes = ref<any[]>([]);
const nodeOptions = ref<any[]>([]);
const loading = ref(false);
const switchingNode = ref(false);
const popoverVisible = ref(false);
const nodeDrawerVisible = ref(false);
const userInfoRef = ref();
const taskCount = ref(0);
const defaultNodeLimit = 8;

const userInitial = computed(() => {
    const name = currentUser.value?.name?.trim();
    return name ? name.charAt(0).toUpperCase() : 'A';
});

const breadcrumbs = computed(() => {
    const items: string[] = [];
    const parentKey = route.meta?.parent;
    const titleKey = route.meta?.title;
    const detailKey = route.meta?.detail;

    if (typeof parentKey === 'string' && parentKey) {
        items.push(String(i18n.global.t(parentKey, 2)));
    }
    if (typeof titleKey === 'string' && titleKey) {
        const titleText = String(i18n.global.t(titleKey, 2));
        if (items[items.length - 1] !== titleText) {
            items.push(titleText);
        }
    }
    if (typeof detailKey === 'string' && detailKey) {
        items.push(String(i18n.global.t(detailKey)));
    }
    return items;
});

const goHome = () => {
    routerToNameWithQuery('home', { t: Date.now() });
};

const loadCurrentName = () => {
    if (currentNode.value) {
        if (currentNode.value === 'local') {
            return globalStore.getMasterAlias();
        }
        return currentNode.value;
    }
    return globalStore.getMasterAlias();
};

const visibleNodeOptions = computed(() => nodeOptions.value.slice(0, defaultNodeLimit));
const showMoreNodes = computed(() => nodeOptions.value.length > defaultNodeLimit);

const showPopover = async () => {
    await loadNodes();
};

const displayNodeName = (item: any) => {
    return item.name === 'local' ? globalStore.getMasterAlias() : item.name;
};

const openNodeDrawer = () => {
    nodeDrawerVisible.value = true;
    popoverVisible.value = false;
};

const handleFavoriteChange = async () => {
    await loadNodes();
};

const loadNodes = async () => {
    loading.value = true;
    nodes.value = [];
    if (!isXpackOrEE.value) {
        changeToLocal();
        loading.value = false;
        return;
    }
    try {
        const res = await listNodes('all');
        nodes.value = res || [];
        if (nodes.value.length === 0) {
            setDefaultNodeInfo();
        }
        nodeOptions.value = nodes.value || [];
    } catch {
        setDefaultNodeInfo();
    } finally {
        loading.value = false;
    }
};

const loadGlobalSetting = async (node?: string) => {
    const res = await getAgentSettingInfo(node);
    defaultNetwork.value = res.data.defaultNetwork;
};

const changeNode = async (command: string) => {
    if (currentNode.value === command || switchingNode.value) {
        return;
    }
    switchingNode.value = true;
    emit('nodeSwitching', true);
    bus.emit('nodeSwitching', true);
    try {
        for (const item of nodes.value) {
            if (item.name == command) {
                if (command == 'local') {
                    if (isEnterprise.value) {
                        await loadCurrentUser('local');
                    }
                    await loadGlobalSetting('local');
                    if (!isEnterprise.value && !item.isXpack) {
                        globalStore.isProductPro = false;
                        globalStore.productProExpires = 0;
                    }
                    currentNode.value = 'local';
                    currentNodeAddr.value = item.addr;
                    localStorage.removeItem('dashboardCache');
                    localStorage.removeItem('upgradeChecked');
                    loadProductProFromDB();
                    popoverVisible.value = false;
                    routerToNameWithQuery('home', { t: Date.now() });
                    return;
                }
                if (!item.isBound) {
                    MsgError(i18n.global.t('xpack.node.nodeUnbindHelper'));
                    return;
                }
                if (item.status !== 'Healthy') {
                    MsgError(i18n.global.t('xpack.node.nodeUnhealthyHelper'));
                    return;
                }
                if (menuStore.systemVersion != item.version) {
                    MsgError(i18n.global.t('setting.versionNotSame'));
                    return;
                }
                await loadGlobalSetting(command);
                localStorage.removeItem('dashboardCache');
                localStorage.removeItem('upgradeChecked');
                if (!isEnterprise.value && !item.isXpack) {
                    globalStore.isProductPro = false;
                    globalStore.productProExpires = 0;
                }
                currentNode.value = command;
                currentNodeAddr.value = item.addr;
                if (isEnterprise.value) {
                    await loadCurrentUser(command);
                }
                loadProductProFromDB();
                popoverVisible.value = false;
                routerToNameWithQuery('home', { t: Date.now() });
                return;
            }
        }
    } finally {
        switchingNode.value = false;
        emit('nodeSwitching', false);
        bus.emit('nodeSwitching', false);
    }
};

const showNodes = () => nodes.value.length > 0 && isXpackOrEE.value;

const checkTask = async () => {
    try {
        const res = await countExecutingTask();
        taskCount.value = res.data;
    } catch {}
};

bus.on('refreshTask', () => {
    checkTask();
});

const openTask = () => {
    emit('openTask');
};

const openTerminalDock = () => {
    bus.emit('openTerminalDock');
};

const openNodeDashboard = () => {
    popoverVisible.value = false;
    routerToNameWithQuery('NodeDashboard', { uncached: 'true' });
};

const applyThemeMode = async (mode: 'light' | 'dark' | 'auto') => {
    localStorage.removeItem(codeEditorThemeStorageKey);
    themeConfig.value.theme = mode;
    switchTheme();

    if (isAdmin.value) {
        try {
            await updateSetting({ key: 'Theme', value: mode });
            if (isXpackOrEE.value) {
                await updateXpackSettingByKey('Theme', mode);
                if (themeConfig.value.themeColor) {
                    const themeColor = JSON.parse(themeConfig.value.themeColor);
                    let color: string;
                    if (mode === 'auto') {
                        const prefersDark = window.matchMedia('(prefers-color-scheme: dark)');
                        color = prefersDark.matches ? themeColor.dark : themeColor.light;
                    } else {
                        color = mode === 'dark' ? themeColor.dark : themeColor.light;
                    }
                    if (color) {
                        themeConfig.value.primary = color;
                        setPrimaryColor(color);
                    }
                }
            }
        } catch {}
    }
};

const cycleTheme = () => {
    const order: Array<'light' | 'dark' | 'auto'> = ['light', 'dark', 'auto'];
    const current = (themeConfig.value.theme as 'light' | 'dark' | 'auto') || 'auto';
    const next = order[(order.indexOf(current) + 1) % order.length];
    applyThemeMode(next);
};

const loadCurrentUser = async (node?: string) => {
    const authInfo = await syncAuthInfo(node);
    if (authInfo) {
        currentUser.value = authInfo;
    }
};

const changeUserInfo = () => {
    popoverVisible.value = false;
    loadCurrentUser();
    userInfoRef.value?.openDrawer();
};

const logout = () => {
    popoverVisible.value = false;
    ElMessageBox.confirm(i18n.global.t('commons.msg.sureLogOut'), i18n.global.t('commons.msg.infoTitle'), {
        confirmButtonText: i18n.global.t('commons.button.confirm'),
        cancelButtonText: i18n.global.t('commons.button.cancel'),
        type: 'warning',
    })
        .then(async () => {
            const res = await logOutApi();
            globalStore.setLogStatus(false);
            globalStore.clearAuthInfo();
            if (res.data?.saml2Navigation) {
                try {
                    submitSAML2Navigation(res.data.saml2Navigation);
                    return;
                } catch {}
            }
            router.push({ name: 'entrance', params: { code: entrance.value } });
            MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        })
        .catch(() => {});
};

const handleUserCommand = (command: string) => {
    if (command === 'profile') {
        changeUserInfo();
    } else if (command === 'logout') {
        logout();
    }
};

defineExpose({
    openUserInfo: changeUserInfo,
    logout,
    openNodeDashboard,
    cycleTheme,
});

onMounted(() => {
    loadNodes();
    checkTask();
    loadCurrentUser();
});
</script>

<style scoped lang="scss">
.zhi-topbar {
    position: sticky;
    top: 0;
    z-index: 90;
    height: var(--zhi-topbar-height, 54px);
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 0 20px;
    background: var(--zhi-topbar-bg);
    backdrop-filter: blur(12px);
    -webkit-backdrop-filter: blur(12px);
    border-bottom: 1px solid var(--zhi-topbar-border);
}

.zhi-topbar-left {
    display: flex;
    align-items: center;
    gap: 12px;
    min-width: 0;
}

.zhi-breadcrumb {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
    font-size: 13px;
    color: var(--el-text-color-secondary);
}

.zhi-crumb-home {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
    border: none;
    border-radius: 6px;
    background: transparent;
    color: var(--el-text-color-secondary);
    cursor: pointer;
    transition:
        background-color 0.15s ease,
        color 0.15s ease;

    &:hover {
        background: var(--el-fill-color);
        color: var(--el-color-primary);
    }
}

.zhi-crumb-sep {
    color: var(--el-border-color-darker);
    user-select: none;
}

.zhi-crumb-text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;

    &.is-current {
        color: var(--el-text-color-primary);
        font-weight: 500;
    }
}

.zhi-topbar-center {
    flex: 1;
    max-width: 380px;
    display: flex;
    justify-content: center;
}

.zhi-search-trigger {
    width: 100%;
    height: 34px;
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 0 10px 0 12px;
    border-radius: 9px;
    border: 1px solid var(--el-border-color);
    background: var(--zhi-surface-muted);
    color: var(--el-text-color-secondary);
    font-family: inherit;
    font-size: 12.5px;
    cursor: pointer;
    transition:
        border-color 0.15s ease,
        background-color 0.15s ease,
        box-shadow 0.15s ease;

    &:hover {
        border-color: var(--el-color-primary);
        background: var(--el-bg-color);
        box-shadow: 0 0 0 3px var(--el-color-primary-light-9);
    }
}

.zhi-search-icon {
    font-size: 14px;
    color: var(--el-text-color-secondary);
    flex-shrink: 0;
}

.zhi-search-placeholder {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    text-align: left;
}

.zhi-search-kbd {
    flex-shrink: 0;
    padding: 1px 6px;
    border-radius: 5px;
    font-size: 11px;
    font-family: var(--zhi-font-mono);
    background: var(--zhi-kbd-bg);
    border: 1px solid var(--zhi-kbd-border);
    color: var(--el-text-color-secondary);
}

.zhi-topbar-right {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-shrink: 0;
}

.zhi-icon-btn {
    width: 34px;
    height: 34px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border-radius: 8px;
    border: 1px solid transparent;
    background: transparent;
    color: var(--el-text-color-regular);
    font-size: 16px;
    cursor: pointer;
    transition:
        background-color 0.15s ease,
        border-color 0.15s ease,
        color 0.15s ease;

    &:hover {
        background: var(--el-fill-color);
        border-color: var(--el-border-color-lighter);
        color: var(--el-color-primary);
    }
}

.zhi-svg-icon {
    width: 1em;
    height: 1em;
    font-size: 16px;
}

.zhi-btn-badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;

    :deep(.el-badge__content.is-fixed) {
        top: 1px;
        right: 3px;
        transform: translateY(-45%) translateX(65%) scale(0.85);
    }
}

.zhi-node-chip {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    height: 32px;
    max-width: 170px;
    padding: 0 10px;
    border-radius: 8px;
    border: 1px solid var(--el-border-color);
    background: var(--zhi-surface-muted);
    color: var(--el-text-color-primary);
    font-family: inherit;
    font-size: 12.5px;
    font-weight: 500;

    &.is-interactive {
        cursor: pointer;
        transition:
            border-color 0.15s ease,
            background-color 0.15s ease;

        &:hover {
            border-color: var(--el-color-primary);
            background: var(--el-bg-color);
        }
    }
}

.zhi-node-dot {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    flex-shrink: 0;
    background: var(--el-color-success);
    box-shadow: 0 0 0 3px var(--el-color-success-light-9);

    &.is-switching {
        background: var(--el-color-warning);
        box-shadow: 0 0 0 3px var(--el-color-warning-light-9);
    }
}

.zhi-node-label {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.zhi-node-arrow {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    flex-shrink: 0;
}

.zhi-user-pill {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    height: 34px;
    padding: 0 8px 0 5px;
    border-radius: 9px;
    border: 1px solid transparent;
    background: transparent;
    color: var(--el-text-color-primary);
    font-family: inherit;
    font-size: 13px;
    cursor: pointer;
    transition:
        background-color 0.15s ease,
        border-color 0.15s ease;

    &:hover {
        background: var(--el-fill-color);
        border-color: var(--el-border-color-lighter);
    }
}

.zhi-user-avatar {
    width: 24px;
    height: 24px;
    border-radius: 7px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    background: var(--el-color-primary);
    color: #ffffff;
    font-size: 12px;
    font-weight: 600;
    flex-shrink: 0;
}

.zhi-user-name {
    max-width: 110px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-weight: 500;
}

.zhi-user-caret {
    font-size: 11px;
    color: var(--el-text-color-secondary);
}

.zhi-node-menu {
    padding: 4px;
}

.zhi-node-divider {
    height: 1px;
    margin: 4px 6px;
    background: var(--el-border-color-lighter);
}

.zhi-node-menu-item {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 7px 10px;
    border-radius: 7px;
    font-size: 13px;
    color: var(--el-text-color-regular);
    cursor: pointer;
    transition:
        background-color 0.14s ease,
        color 0.14s ease;

    .icon {
        font-size: 13px;
        flex-shrink: 0;
    }

    &:hover {
        background: var(--el-color-primary-light-9);
        color: var(--el-color-primary);
    }

    &.is-selected {
        background: var(--el-color-primary-light-9);
        color: var(--el-color-primary);
        font-weight: 500;
    }

    &.is-more {
        margin-top: 2px;
        color: var(--el-color-primary);
        font-size: 12px;
    }
}

.zhi-node-menu-name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.zhi-node-warn {
    color: var(--el-color-danger);
    font-size: 14px;
}

.zhi-node-check {
    color: var(--el-color-primary);
    font-size: 14px;
}

.zhi-node-more-count {
    font-size: 11px;
    font-family: var(--zhi-font-mono);
}

.zhi-node-more-arrow {
    font-size: 12px;
}

@media (max-width: 900px) {
    .zhi-breadcrumb {
        display: none;
    }
}

@media (max-width: 640px) {
    .zhi-topbar {
        padding: 0 12px;
        gap: 8px;
    }

    .zhi-topbar-center {
        flex: 0 0 auto;
        max-width: none;
    }

    .zhi-search-trigger {
        width: 34px;
        padding: 0;
        justify-content: center;
    }

    .zhi-search-placeholder,
    .zhi-search-kbd,
    .zhi-user-name,
    .zhi-node-label {
        display: none;
    }

    .zhi-node-chip {
        padding: 0 8px;
    }
}
</style>
