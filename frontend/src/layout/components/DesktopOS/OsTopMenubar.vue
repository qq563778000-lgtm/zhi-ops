<template>
    <header class="os-menubar">
        <!-- Left: ZhiOS System Menu + Focused Window Pill -->
        <div class="os-menubar-left">
            <el-dropdown trigger="click" @command="handleSystemCommand">
                <button type="button" class="os-brand-btn">
                    <span class="os-brand-orb" />
                    <span class="os-brand-text">ZhiOS</span>
                    <el-icon class="os-brand-caret"><ArrowDown /></el-icon>
                </button>
                <template #dropdown>
                    <el-dropdown-menu>
                        <el-dropdown-item command="about">
                            <el-icon><Monitor /></el-icon>
                            <span>{{ $t('os.aboutSystem') }} ({{ menuStore.systemVersion || 'ZhiOS' }})</span>
                        </el-dropdown-item>
                        <el-dropdown-item divided command="launchpad">
                            <el-icon><Grid /></el-icon>
                            <span>{{ $t('os.launchpad') }}</span>
                        </el-dropdown-item>
                        <el-dropdown-item command="showDesktop">
                            <el-icon><DataBoard /></el-icon>
                            <span>{{ $t('os.showDesktop') }}</span>
                        </el-dropdown-item>
                        <el-dropdown-item command="personalize">
                            <el-icon><Setting /></el-icon>
                            <span>{{ $t('os.personalize') }}</span>
                        </el-dropdown-item>
                        <el-dropdown-item divided command="classicMode">
                            <el-icon><Switch /></el-icon>
                            <span>{{ $t('os.switchClassicMode') }}</span>
                        </el-dropdown-item>
                        <el-dropdown-item command="lock">
                            <el-icon><Lock /></el-icon>
                            <span>{{ $t('os.lockScreen') }}</span>
                        </el-dropdown-item>
                        <el-dropdown-item divided command="logout">
                            <el-icon><SwitchButton /></el-icon>
                            <span>{{ $t('header.exitSystem') }}</span>
                        </el-dropdown-item>
                    </el-dropdown-menu>
                </template>
            </el-dropdown>

            <div v-if="focusedWindow" class="os-active-app">
                <OsAppIcon :icon-key="focusedWindow.iconKey" :remote-icon="focusedWindow.remoteIcon" size="xs" />
                <span class="os-active-app-name">{{ focusedWindow.title }}</span>
                <button
                    type="button"
                    class="os-mini-btn"
                    :title="$t('commons.button.refresh')"
                    @click="desktopStore.reloadWindow(focusedWindow.id)"
                >
                    <el-icon><RefreshRight /></el-icon>
                </button>
                <button type="button" class="os-mini-btn" :title="$t('os.openNewTab')" @click="openFocusedInNewTab">
                    <el-icon><TopRight /></el-icon>
                </button>
            </div>
            <div v-else class="os-active-app is-idle">
                <span class="os-active-app-name">{{ $t('os.desktopWorkspace') }}</span>
            </div>
        </div>

        <!-- Center: Spotlight + Clock -->
        <div class="os-menubar-center">
            <button type="button" class="os-spotlight-pill" @click="emit('openCommandPalette')">
                <el-icon><Search /></el-icon>
                <span class="os-spotlight-text">{{ $t('header.commandPlaceholder') }}</span>
                <kbd class="os-spotlight-kbd">{{ isMac ? '⌘K' : 'Ctrl K' }}</kbd>
            </button>
            <span class="os-clock font-mono-num" :title="fullDateText">{{ clockText }}</span>
        </div>

        <!-- Right: Telemetry, Node Switcher, Widgets, Terminal, Tasks, Theme, Classic Switch, User -->
        <div class="os-menubar-right">
            <button
                v-if="telemetry"
                type="button"
                class="os-telemetry-pill font-mono-num"
                :title="$t('menu.monitor')"
                @click="desktopStore.openPath('/hosts/monitor/monitor')"
            >
                <span class="os-telemetry-dot" />
                <span>CPU {{ telemetry.cpu.toFixed(0) }}%</span>
                <span class="os-telemetry-sep">·</span>
                <span>MEM {{ telemetry.mem.toFixed(0) }}%</span>
            </button>

            <!-- Multi-node Switcher -->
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
                    <button type="button" class="os-node-pill is-interactive">
                        <span class="os-node-dot" :class="{ 'is-switching': switchingNode }" />
                        <span class="os-node-label">{{ loadCurrentName() }}</span>
                        <el-icon class="os-node-arrow"><ArrowDown /></el-icon>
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

            <div v-else class="os-node-pill" :title="loadCurrentName()">
                <span class="os-node-dot" />
                <span class="os-node-label">{{ loadCurrentName() }}</span>
            </div>

            <el-tooltip :content="$t('os.toggleWidgets')" placement="bottom">
                <button
                    type="button"
                    class="os-bar-btn"
                    :class="{ 'is-on': desktopStore.showWidgets }"
                    @click="desktopStore.toggleWidgets()"
                >
                    <el-icon><DataBoard /></el-icon>
                </button>
            </el-tooltip>

            <el-tooltip
                v-if="isAdmin && terminalStore.showTerminalButton"
                :content="$t('header.terminalDock')"
                placement="bottom"
            >
                <button type="button" class="os-bar-btn" @click="openTerminalDock">
                    <el-badge
                        :value="terminalDockStore.entries.length"
                        :hidden="terminalDockStore.entries.length === 0"
                        type="primary"
                        class="os-badge"
                    >
                        <SvgIcon iconName="p-terminal2" class="os-svg-icon" />
                    </el-badge>
                </button>
            </el-tooltip>

            <el-tooltip :content="$t('menu.msgCenter')" placement="bottom">
                <button type="button" class="os-bar-btn" @click="emit('openTask')">
                    <el-badge :value="taskCount" :hidden="taskCount === 0" type="primary" class="os-badge">
                        <el-icon><Bell /></el-icon>
                    </el-badge>
                </button>
            </el-tooltip>

            <el-dropdown trigger="click" @command="applyThemeMode">
                <button type="button" class="os-bar-btn" :title="$t('header.switchTheme')">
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

            <el-tooltip :content="$t('os.switchClassicMode')" placement="bottom">
                <button type="button" class="os-bar-btn" @click="globalStore.setUiMode('classic')">
                    <el-icon><Switch /></el-icon>
                </button>
            </el-tooltip>

            <el-dropdown trigger="click" @command="handleUserCommand">
                <button type="button" class="os-user-btn">
                    <span class="os-user-avatar">{{ userInitial }}</span>
                    <span v-if="currentUser?.name" class="os-user-name">{{ currentUser.name }}</span>
                </button>
                <template #dropdown>
                    <el-dropdown-menu>
                        <el-dropdown-item command="profile">
                            <el-icon><User /></el-icon>
                            <span>{{ $t('header.userCenter') }}</span>
                        </el-dropdown-item>
                        <el-dropdown-item command="personalize">
                            <el-icon><Setting /></el-icon>
                            <span>{{ $t('os.personalize') }}</span>
                        </el-dropdown-item>
                        <el-dropdown-item command="lock">
                            <el-icon><Lock /></el-icon>
                            <span>{{ $t('os.lockScreen') }}</span>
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
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
import {
    ArrowDown,
    ArrowRight,
    Bell,
    Check,
    DataBoard,
    Grid,
    Lock,
    Monitor,
    Moon,
    RefreshRight,
    Search,
    Setting,
    Sunny,
    Switch,
    SwitchButton,
    TopRight,
    User,
    Warning,
} from '@element-plus/icons-vue';
import { DesktopStore } from '@/store/modules/desktop';
import { MenuStore, TerminalDockSessionStore, TerminalStore } from '@/store';
import { countExecutingTask } from '@/api/modules/log';
import { getAgentSettingInfo, updateSetting } from '@/api/modules/setting';
import { logOutApi } from '@/api/modules/auth';
import { submitSAML2Navigation } from '@/utils/saml2';
import { MsgError, MsgSuccess } from '@/utils/message';
import { loadProductProFromDB, updateXpackSettingByKey } from '@/utils/xpack';
import { changeToLocal, listNodes, setDefaultNodeInfo } from '@/utils/node';
import { syncAuthInfo } from '@/utils/rbac';
import { useTheme } from '@/global/use-theme';
import { setPrimaryColor } from '@/utils/theme';
import { codeEditorThemeStorageKey } from '@/utils/code-editor-theme';
import { useGlobalStore } from '@/composables/useGlobalStore';
import { OS_MSG, stripOsWindowQuery } from '@/utils/os-bridge';
import bus from '@/global/bus';
import i18n from '@/lang';
import router from '@/routers';
import type { Login } from '@/api/interface/auth';
import UserInfo from '../Sidebar/components/user-info/index.vue';
import NodeDrawer from '../Sidebar/components/node-drawer/index.vue';
import OsAppIcon from './OsAppIcon.vue';

defineProps<{
    telemetry?: { cpu: number; mem: number } | null;
}>();

const emit = defineEmits<{
    (e: 'openTask'): void;
    (e: 'openCommandPalette'): void;
    (e: 'nodeChanged'): void;
}>();

const desktopStore = DesktopStore();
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

const now = ref(new Date());
let clockTimer: ReturnType<typeof setInterval> | undefined;

const clockText = computed(() => {
    const h = String(now.value.getHours()).padStart(2, '0');
    const m = String(now.value.getMinutes()).padStart(2, '0');
    return `${h}:${m}`;
});

const fullDateText = computed(() => now.value.toLocaleString());

const focusedWindow = computed(() => desktopStore.focusedWindow);

const userInitial = computed(() => {
    const name = currentUser.value?.name?.trim();
    return name ? name.charAt(0).toUpperCase() : 'A';
});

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
                    desktopStore.reloadAllWindows();
                    emit('nodeChanged');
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
                desktopStore.reloadAllWindows();
                emit('nodeChanged');
                return;
            }
        }
    } finally {
        switchingNode.value = false;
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

const openTerminalDock = () => {
    bus.emit('openTerminalDock');
};

const openNodeDashboard = () => {
    popoverVisible.value = false;
    desktopStore.openPath('/xpack/node/dashboard');
};

const openFocusedInNewTab = () => {
    if (!focusedWindow.value) return;
    const raw = focusedWindow.value.currentPath || focusedWindow.value.rawPath;
    const target = focusedWindow.value.isExternal ? raw : stripOsWindowQuery(raw);
    window.open(target, '_blank', 'noopener,noreferrer');
};

const broadcastThemeToWindows = () => {
    document.querySelectorAll('iframe.os-win-iframe').forEach((node) => {
        const frame = node as HTMLIFrameElement;
        try {
            frame.contentWindow?.postMessage(
                { type: OS_MSG.SYNC_THEME, theme: themeConfig.value.theme },
                window.location.origin,
            );
        } catch {}
    });
};

const applyThemeMode = async (mode: 'light' | 'dark' | 'auto') => {
    localStorage.removeItem(codeEditorThemeStorageKey);
    themeConfig.value.theme = mode;
    switchTheme();
    broadcastThemeToWindows();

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
            desktopStore.unlockScreen();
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

const handleSystemCommand = (command: string) => {
    if (command === 'about') {
        desktopStore.openPath('/settings/panel');
    } else if (command === 'launchpad') {
        desktopStore.launchpadOpen = true;
    } else if (command === 'showDesktop') {
        desktopStore.minimizeAll();
    } else if (command === 'personalize') {
        desktopStore.personalizeOpen = true;
    } else if (command === 'classicMode') {
        globalStore.setUiMode('classic');
    } else if (command === 'lock') {
        desktopStore.lockScreen();
    } else if (command === 'logout') {
        logout();
    }
};

const handleUserCommand = (command: string) => {
    if (command === 'profile') {
        changeUserInfo();
    } else if (command === 'personalize') {
        desktopStore.personalizeOpen = true;
    } else if (command === 'lock') {
        desktopStore.lockScreen();
    } else if (command === 'logout') {
        logout();
    }
};

defineExpose({
    openUserInfo: changeUserInfo,
    logout,
    openNodeDashboard,
    cycleTheme,
    currentUserName: computed(() => currentUser.value?.name || 'Admin'),
    currentNodeLabel: computed(() => loadCurrentName()),
});

onMounted(() => {
    loadNodes();
    checkTask();
    loadCurrentUser();
    clockTimer = setInterval(() => {
        now.value = new Date();
    }, 10000);
});

onBeforeUnmount(() => {
    clearInterval(clockTimer);
});
</script>

<style scoped lang="scss">
.os-menubar {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    height: 36px;
    z-index: 300;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 0 12px;
    background: rgba(9, 14, 26, 0.56);
    border-bottom: 1px solid rgba(255, 255, 255, 0.11);
    backdrop-filter: blur(20px) saturate(160%);
    -webkit-backdrop-filter: blur(20px) saturate(160%);
    color: #f1f5f9;
    user-select: none;
}

html:not(.dark) .os-menubar {
    background: rgba(248, 250, 252, 0.72);
    border-bottom-color: rgba(15, 23, 42, 0.08);
    color: #0f172a;
}

.os-menubar-left,
.os-menubar-center,
.os-menubar-right {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
}

.os-menubar-left {
    flex: 1;
}

.os-menubar-center {
    flex: 0 1 360px;
    justify-content: center;
}

.os-menubar-right {
    flex: 1;
    justify-content: flex-end;
}

.os-brand-btn {
    height: 26px;
    padding: 0 9px;
    border-radius: 7px;
    border: 1px solid transparent;
    background: rgba(255, 255, 255, 0.08);
    color: inherit;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 12.5px;
    font-weight: 700;
    cursor: pointer;
    transition: background-color 0.14s ease;

    &:hover {
        background: rgba(20, 184, 166, 0.22);
    }
}

html:not(.dark) .os-brand-btn {
    background: rgba(15, 23, 42, 0.06);
}

.os-brand-orb {
    width: 9px;
    height: 9px;
    border-radius: 50%;
    background: linear-gradient(135deg, #2dd4bf, #38bdf8);
    box-shadow: 0 0 10px rgba(45, 212, 191, 0.8);
}

.os-brand-caret {
    font-size: 11px;
    opacity: 0.7;
}

.os-active-app {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
    max-width: 260px;
    padding: 2px 8px;
    border-radius: 7px;
    background: rgba(255, 255, 255, 0.06);
    font-size: 12px;
    font-weight: 600;

    &.is-idle {
        background: transparent;
        opacity: 0.78;
        font-weight: 500;
    }
}

html:not(.dark) .os-active-app:not(.is-idle) {
    background: rgba(15, 23, 42, 0.05);
}

.os-active-app-name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.os-mini-btn {
    width: 20px;
    height: 20px;
    border: none;
    border-radius: 5px;
    background: transparent;
    color: inherit;
    opacity: 0.72;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;

    &:hover {
        opacity: 1;
        background: rgba(20, 184, 166, 0.2);
    }
}

.os-spotlight-pill {
    flex: 1;
    min-width: 140px;
    max-width: 250px;
    height: 25px;
    padding: 0 8px;
    border-radius: 7px;
    border: 1px solid rgba(255, 255, 255, 0.14);
    background: rgba(255, 255, 255, 0.08);
    color: rgba(241, 245, 249, 0.82);
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    cursor: pointer;
    transition:
        border-color 0.14s ease,
        background-color 0.14s ease;

    &:hover {
        border-color: rgba(45, 212, 191, 0.55);
        background: rgba(255, 255, 255, 0.14);
    }
}

html:not(.dark) .os-spotlight-pill {
    border-color: rgba(15, 23, 42, 0.12);
    background: rgba(255, 255, 255, 0.65);
    color: #475569;
}

.os-spotlight-text {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    text-align: left;
}

.os-spotlight-kbd {
    font-size: 10px;
    padding: 0 4px;
    border-radius: 4px;
    background: rgba(15, 23, 42, 0.28);
    border: 1px solid rgba(255, 255, 255, 0.14);
}

html:not(.dark) .os-spotlight-kbd {
    background: rgba(15, 23, 42, 0.06);
    border-color: rgba(15, 23, 42, 0.12);
}

.os-clock {
    font-size: 12.5px;
    font-weight: 600;
    padding: 0 4px;
}

.os-telemetry-pill {
    height: 25px;
    padding: 0 9px;
    border-radius: 999px;
    border: 1px solid rgba(20, 184, 166, 0.28);
    background: rgba(20, 184, 166, 0.12);
    color: inherit;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 11px;
    cursor: pointer;

    &:hover {
        background: rgba(20, 184, 166, 0.22);
    }
}

.os-telemetry-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: #10b981;
}

.os-telemetry-sep {
    opacity: 0.45;
}

.os-node-pill {
    height: 25px;
    max-width: 150px;
    padding: 0 8px;
    border-radius: 7px;
    border: 1px solid rgba(255, 255, 255, 0.14);
    background: rgba(255, 255, 255, 0.08);
    color: inherit;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    font-weight: 500;

    &.is-interactive {
        cursor: pointer;

        &:hover {
            border-color: rgba(45, 212, 191, 0.55);
        }
    }
}

html:not(.dark) .os-node-pill {
    border-color: rgba(15, 23, 42, 0.12);
    background: rgba(255, 255, 255, 0.65);
}

.os-node-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    flex-shrink: 0;
    background: #10b981;

    &.is-switching {
        background: #f59e0b;
    }
}

.os-node-label {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.os-node-arrow {
    font-size: 11px;
    opacity: 0.7;
}

.os-bar-btn {
    width: 26px;
    height: 26px;
    border-radius: 7px;
    border: none;
    background: transparent;
    color: inherit;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    font-size: 14px;
    cursor: pointer;
    transition:
        background-color 0.14s ease,
        color 0.14s ease;

    &:hover,
    &.is-on {
        background: rgba(20, 184, 166, 0.22);
        color: #2dd4bf;
    }
}

html:not(.dark) .os-bar-btn {
    &:hover,
    &.is-on {
        color: #0d9488;
    }
}

.os-svg-icon {
    width: 1em;
    height: 1em;
    font-size: 14px;
}

.os-badge {
    display: inline-flex;
    align-items: center;
    justify-content: center;

    :deep(.el-badge__content.is-fixed) {
        top: 1px;
        right: 2px;
        transform: translateY(-45%) translateX(65%) scale(0.78);
    }
}

.os-user-btn {
    height: 26px;
    padding: 0 7px 0 3px;
    border-radius: 999px;
    border: 1px solid rgba(255, 255, 255, 0.14);
    background: rgba(255, 255, 255, 0.08);
    color: inherit;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    cursor: pointer;

    &:hover {
        background: rgba(255, 255, 255, 0.16);
    }
}

html:not(.dark) .os-user-btn {
    border-color: rgba(15, 23, 42, 0.12);
    background: rgba(255, 255, 255, 0.7);
}

.os-user-avatar {
    width: 20px;
    height: 20px;
    border-radius: 50%;
    background: linear-gradient(135deg, #14b8a6, #0284c7);
    color: #ffffff;
    font-size: 11px;
    font-weight: 700;
    display: inline-flex;
    align-items: center;
    justify-content: center;
}

.os-user-name {
    max-width: 84px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

@media (max-width: 1024px) {
    .os-telemetry-pill,
    .os-spotlight-text,
    .os-user-name {
        display: none;
    }

    .os-spotlight-pill {
        min-width: auto;
    }
}

@media (max-width: 640px) {
    .os-active-app {
        display: none;
    }
}
</style>
