<template>
    <Teleport to="body">
        <Transition name="zhi-palette-fade">
            <div
                v-if="modelValue"
                class="zhi-palette-backdrop"
                role="dialog"
                aria-modal="true"
                :aria-label="$t('header.commandPalette')"
                @click.self="close"
            >
                <div class="zhi-palette-panel" @keydown="handleKeydown">
                    <div class="zhi-palette-search">
                        <el-icon class="zhi-palette-search-icon">
                            <Search />
                        </el-icon>
                        <input
                            ref="inputRef"
                            v-model="query"
                            type="text"
                            class="zhi-palette-input"
                            :placeholder="$t('header.commandPlaceholder')"
                            autocomplete="off"
                            spellcheck="false"
                        />
                        <kbd class="zhi-palette-esc" @click="close">ESC</kbd>
                    </div>

                    <div ref="listRef" class="zhi-palette-body">
                        <div v-if="flatItems.length === 0" class="zhi-palette-empty">
                            {{ $t('header.noResults') }}
                        </div>

                        <template v-else>
                            <div v-if="filteredNavItems.length > 0" class="zhi-palette-section">
                                <div class="zhi-palette-section-title">{{ $t('header.navigation') }}</div>
                                <button
                                    v-for="item in filteredNavItems"
                                    :key="item.id"
                                    type="button"
                                    class="zhi-palette-item"
                                    :class="{ 'is-active': isItemActive(item.id) }"
                                    :data-palette-id="item.id"
                                    @mouseenter="setActiveById(item.id)"
                                    @click="executeItem(item)"
                                >
                                    <span class="zhi-palette-item-icon">
                                        <SvgIcon v-if="item.iconName" :iconName="item.iconName" class="svg-icon" />
                                        <el-icon v-else><Compass /></el-icon>
                                    </span>
                                    <span class="zhi-palette-item-main">
                                        <span class="zhi-palette-item-title">{{ item.title }}</span>
                                        <span v-if="item.subtitle" class="zhi-palette-item-sub">
                                            {{ item.subtitle }}
                                        </span>
                                    </span>
                                    <span class="zhi-palette-item-path font-mono-num">{{ item.path }}</span>
                                </button>
                            </div>

                            <div v-if="filteredActionItems.length > 0" class="zhi-palette-section">
                                <div class="zhi-palette-section-title">{{ $t('header.quickActions') }}</div>
                                <button
                                    v-for="item in filteredActionItems"
                                    :key="item.id"
                                    type="button"
                                    class="zhi-palette-item"
                                    :class="{ 'is-active': isItemActive(item.id) }"
                                    :data-palette-id="item.id"
                                    @mouseenter="setActiveById(item.id)"
                                    @click="executeItem(item)"
                                >
                                    <span class="zhi-palette-item-icon is-action">
                                        <el-icon><component :is="item.elIcon" /></el-icon>
                                    </span>
                                    <span class="zhi-palette-item-main">
                                        <span class="zhi-palette-item-title">{{ item.title }}</span>
                                        <span v-if="item.subtitle" class="zhi-palette-item-sub">
                                            {{ item.subtitle }}
                                        </span>
                                    </span>
                                    <el-icon class="zhi-palette-item-arrow"><ArrowRight /></el-icon>
                                </button>
                            </div>
                        </template>
                    </div>

                    <div class="zhi-palette-footer">
                        <span class="zhi-palette-hint">
                            <kbd>↑</kbd>
                            <kbd>↓</kbd>
                            <span>{{ $t('header.navigateHint') }}</span>
                        </span>
                        <span class="zhi-palette-hint">
                            <kbd>↵</kbd>
                            <span>{{ $t('header.selectHint') }}</span>
                        </span>
                        <span class="zhi-palette-hint">
                            <kbd>ESC</kbd>
                            <span>{{ $t('header.closeHint') }}</span>
                        </span>
                    </div>
                </div>
            </div>
        </Transition>
    </Teleport>
</template>

<script setup lang="ts">
import { computed, markRaw, nextTick, onBeforeUnmount, onMounted, ref, watch, type Component } from 'vue';
import { RouteRecordRaw, useRouter } from 'vue-router';
import {
    ArrowRight,
    Bell,
    Compass,
    DataBoard,
    Fold,
    Grid,
    Lock,
    Monitor,
    Search,
    Setting,
    Switch,
    SwitchButton,
    User,
} from '@element-plus/icons-vue';
import { DesktopStore, MenuStore, TerminalStore } from '@/store';
import { useGlobalStore } from '@/composables/useGlobalStore';
import { openMenu } from '@/utils/router';
import bus from '@/global/bus';
import i18n from '@/lang';

interface PaletteItem {
    id: string;
    kind: 'nav' | 'action';
    title: string;
    subtitle?: string;
    path?: string;
    iconName?: string;
    elIcon?: Component;
    keywords: string;
    run: () => void;
}

const props = defineProps<{
    modelValue: boolean;
}>();

const emit = defineEmits<{
    (e: 'update:modelValue', value: boolean): void;
    (e: 'openTask'): void;
    (e: 'toggleTheme'): void;
    (e: 'openUserInfo'): void;
    (e: 'openNodeDashboard'): void;
    (e: 'logout'): void;
}>();

const router = useRouter();
const desktopStore = DesktopStore();
const menuStore = MenuStore();
const terminalStore = TerminalStore();
const { globalStore, isAdmin, isXpackOrEE, themeConfig } = useGlobalStore();

const isDesktopMode = computed(() => globalStore.uiMode === 'desktop');

const query = ref('');
const activeIndex = ref(0);
const inputRef = ref<HTMLInputElement>();
const listRef = ref<HTMLElement>();

const close = () => {
    emit('update:modelValue', false);
};

const translateMenuTitle = (key?: unknown): string => {
    if (typeof key !== 'string' || !key) return '';
    return String(i18n.global.t(key, 2));
};

const collectNavItems = (routes: RouteRecordRaw[], parentTitle = '', inheritedIcon = ''): PaletteItem[] => {
    const items: PaletteItem[] = [];
    for (const item of routes) {
        if (!item.name || !router.hasRoute(item.name) || item.meta?.hideInSidebar) {
            continue;
        }
        const title = translateMenuTitle(item.meta?.title) || String(item.name);
        const iconName = (item.meta?.icon as string) || inheritedIcon;
        if (Array.isArray(item.children) && item.children.length > 1) {
            const group = parentTitle ? `${parentTitle} / ${title}` : title;
            items.push(...collectNavItems(item.children, group, iconName));
            continue;
        }
        const targetPath =
            Array.isArray(item.children) && item.children.length === 1 ? item.children[0].path : item.path;
        if (!targetPath) continue;
        items.push({
            id: `nav:${targetPath}`,
            kind: 'nav',
            title,
            subtitle: parentTitle,
            path: targetPath,
            iconName,
            keywords: `${title} ${parentTitle} ${targetPath}`.toLowerCase(),
            run: () => {
                if (isDesktopMode.value) {
                    desktopStore.openPath(targetPath);
                } else {
                    openMenu(targetPath);
                }
            },
        });
    }
    return items;
};

const navItems = computed<PaletteItem[]>(() => {
    return collectNavItems((menuStore.menuList || []) as RouteRecordRaw[]);
});

const actionItems = computed<PaletteItem[]>(() => {
    const t = i18n.global.t;
    const themeLabelMap: Record<string, string> = {
        light: String(t('setting.light')),
        dark: String(t('setting.dark')),
        auto: String(t('setting.auto')),
    };
    const currentThemeLabel = themeLabelMap[themeConfig.value.theme || 'auto'] || themeConfig.value.theme;
    const list: PaletteItem[] = [
        {
            id: 'action:theme',
            kind: 'action',
            title: String(t('header.switchTheme')),
            subtitle: currentThemeLabel,
            elIcon: markRaw(Monitor),
            keywords: `${t('header.switchTheme')} ${currentThemeLabel} theme dark light`.toLowerCase(),
            run: () => emit('toggleTheme'),
        },
    ];

    if (isDesktopMode.value) {
        list.push(
            {
                id: 'action:launchpad',
                kind: 'action',
                title: String(t('os.launchpad')),
                elIcon: markRaw(Grid),
                keywords: `${t('os.launchpad')} apps launcher`.toLowerCase(),
                run: () => {
                    desktopStore.launchpadOpen = true;
                },
            },
            {
                id: 'action:show-desktop',
                kind: 'action',
                title: String(t('os.showDesktop')),
                elIcon: markRaw(DataBoard),
                keywords: `${t('os.showDesktop')} minimize windows`.toLowerCase(),
                run: () => desktopStore.minimizeAll(),
            },
            {
                id: 'action:personalize',
                kind: 'action',
                title: String(t('os.personalize')),
                elIcon: markRaw(Setting),
                keywords: `${t('os.personalize')} wallpaper widgets`.toLowerCase(),
                run: () => {
                    desktopStore.personalizeOpen = true;
                },
            },
            {
                id: 'action:lock-screen',
                kind: 'action',
                title: String(t('os.lockScreen')),
                elIcon: markRaw(Lock),
                keywords: `${t('os.lockScreen')} lock`.toLowerCase(),
                run: () => desktopStore.lockScreen(),
            },
            {
                id: 'action:mode-classic',
                kind: 'action',
                title: String(t('os.switchClassicMode')),
                elIcon: markRaw(Switch),
                keywords: `${t('os.switchClassicMode')} classic mode sidebar`.toLowerCase(),
                run: () => globalStore.setUiMode('classic'),
            },
        );
    } else {
        list.push(
            {
                id: 'action:sidebar',
                kind: 'action',
                title: String(t('header.toggleSidebar')),
                elIcon: markRaw(Fold),
                keywords: `${t('header.toggleSidebar')} sidebar collapse menu`.toLowerCase(),
                run: () => menuStore.setCollapse(),
            },
            {
                id: 'action:mode-desktop',
                kind: 'action',
                title: String(t('os.switchDesktopMode')),
                elIcon: markRaw(Switch),
                keywords: `${t('os.switchDesktopMode')} desktop os fnos`.toLowerCase(),
                run: () => globalStore.setUiMode('desktop'),
            },
        );
    }

    if (isAdmin.value && terminalStore.showTerminalButton) {
        list.push({
            id: 'action:terminal',
            kind: 'action',
            title: String(t('header.terminalDock')),
            elIcon: markRaw(Compass),
            keywords: `${t('header.terminalDock')} ${t('menu.terminal')} ssh shell terminal`.toLowerCase(),
            run: () => bus.emit('openTerminalDock'),
        });
    }

    list.push({
        id: 'action:task',
        kind: 'action',
        title: String(t('menu.msgCenter')),
        elIcon: markRaw(Bell),
        keywords: `${t('menu.msgCenter')} task log`.toLowerCase(),
        run: () => emit('openTask'),
    });

    if (isXpackOrEE.value) {
        list.push({
            id: 'action:nodes',
            kind: 'action',
            title: String(t('xpack.node.multiOverview')),
            elIcon: markRaw(Grid),
            keywords: `${t('xpack.node.multiOverview')} node cluster`.toLowerCase(),
            run: () => emit('openNodeDashboard'),
        });
    }

    list.push(
        {
            id: 'action:user',
            kind: 'action',
            title: String(t('header.userCenter')),
            elIcon: markRaw(User),
            keywords: `${t('header.userCenter')} user profile account`.toLowerCase(),
            run: () => emit('openUserInfo'),
        },
        {
            id: 'action:logout',
            kind: 'action',
            title: String(t('header.exitSystem')),
            elIcon: markRaw(SwitchButton),
            keywords: `${t('header.exitSystem')} ${t('header.logout')} logout signout`.toLowerCase(),
            run: () => emit('logout'),
        },
    );

    return list;
});

const normalizedQuery = computed(() => query.value.trim().toLowerCase());

const filteredNavItems = computed(() => {
    const q = normalizedQuery.value;
    if (!q) return navItems.value;
    return navItems.value.filter((item) => item.keywords.includes(q));
});

const filteredActionItems = computed(() => {
    const q = normalizedQuery.value;
    if (!q) return actionItems.value;
    return actionItems.value.filter((item) => item.keywords.includes(q));
});

const flatItems = computed(() => [...filteredNavItems.value, ...filteredActionItems.value]);

watch(flatItems, (items) => {
    if (activeIndex.value >= items.length) {
        activeIndex.value = Math.max(0, items.length - 1);
    }
});

watch(
    () => props.modelValue,
    async (visible) => {
        if (visible) {
            query.value = '';
            activeIndex.value = 0;
            await nextTick();
            inputRef.value?.focus();
        }
    },
);

const isItemActive = (id: string) => {
    const current = flatItems.value[activeIndex.value];
    return current?.id === id;
};

const setActiveById = (id: string) => {
    const idx = flatItems.value.findIndex((item) => item.id === id);
    if (idx >= 0) {
        activeIndex.value = idx;
    }
};

const scrollActiveIntoView = async () => {
    await nextTick();
    const current = flatItems.value[activeIndex.value];
    if (!current || !listRef.value) return;
    const el = listRef.value.querySelector(`[data-palette-id="${CSS.escape(current.id)}"]`);
    el?.scrollIntoView({ block: 'nearest' });
};

const executeItem = (item: PaletteItem) => {
    close();
    item.run();
};

const handleKeydown = (e: KeyboardEvent) => {
    if (e.key === 'Escape') {
        e.preventDefault();
        close();
        return;
    }
    if (flatItems.value.length === 0) return;

    if (e.key === 'ArrowDown') {
        e.preventDefault();
        activeIndex.value = (activeIndex.value + 1) % flatItems.value.length;
        scrollActiveIntoView();
    } else if (e.key === 'ArrowUp') {
        e.preventDefault();
        activeIndex.value = (activeIndex.value - 1 + flatItems.value.length) % flatItems.value.length;
        scrollActiveIntoView();
    } else if (e.key === 'Enter') {
        e.preventDefault();
        const item = flatItems.value[activeIndex.value];
        if (item) {
            executeItem(item);
        }
    }
};

const handleGlobalKeydown = (e: KeyboardEvent) => {
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
        const target = e.target;
        if (target instanceof Element && target.closest('.xterm')) {
            return;
        }
        e.preventDefault();
        emit('update:modelValue', !props.modelValue);
    } else if (e.key === 'Escape' && props.modelValue) {
        e.preventDefault();
        close();
    }
};

onMounted(() => {
    window.addEventListener('keydown', handleGlobalKeydown);
});

onBeforeUnmount(() => {
    window.removeEventListener('keydown', handleGlobalKeydown);
});
</script>

<style scoped lang="scss">
.zhi-palette-backdrop {
    position: fixed;
    inset: 0;
    z-index: 99998;
    display: flex;
    align-items: flex-start;
    justify-content: center;
    padding: 12vh 16px 24px;
    background: rgba(9, 13, 22, 0.56);
    backdrop-filter: blur(6px);
}

.zhi-palette-panel {
    width: 100%;
    max-width: 600px;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    border-radius: 14px;
    background: var(--zhi-surface-elevated);
    border: 1px solid var(--el-border-color);
    box-shadow:
        0 24px 48px -12px rgba(2, 6, 23, 0.38),
        0 0 0 1px rgba(148, 163, 184, 0.08);
}

.zhi-palette-search {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 14px 16px;
    border-bottom: 1px solid var(--el-border-color-lighter);
}

.zhi-palette-search-icon {
    font-size: 16px;
    color: var(--el-color-primary);
    flex-shrink: 0;
}

.zhi-palette-input {
    flex: 1;
    min-width: 0;
    border: none;
    outline: none;
    background: transparent;
    color: var(--el-text-color-primary);
    font-size: 14px;
    font-family: inherit;
    line-height: 1.5;

    &::placeholder {
        color: var(--el-text-color-placeholder);
    }
}

.zhi-palette-esc {
    flex-shrink: 0;
    padding: 2px 7px;
    border-radius: 5px;
    font-size: 11px;
    font-family: var(--zhi-font-mono);
    color: var(--el-text-color-secondary);
    background: var(--zhi-kbd-bg);
    border: 1px solid var(--zhi-kbd-border);
    cursor: pointer;
}

.zhi-palette-body {
    max-height: 380px;
    overflow-y: auto;
    padding: 8px;
}

.zhi-palette-empty {
    padding: 36px 16px;
    text-align: center;
    color: var(--el-text-color-secondary);
    font-size: 13px;
}

.zhi-palette-section {
    & + .zhi-palette-section {
        margin-top: 8px;
        padding-top: 8px;
        border-top: 1px solid var(--el-border-color-lighter);
    }
}

.zhi-palette-section-title {
    padding: 4px 10px 6px;
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--el-text-color-secondary);
}

.zhi-palette-item {
    width: 100%;
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 9px 10px;
    border: 1px solid transparent;
    border-radius: 8px;
    background: transparent;
    color: var(--el-text-color-primary);
    font-family: inherit;
    text-align: left;
    cursor: pointer;
    transition:
        background-color 0.14s ease,
        border-color 0.14s ease;

    &.is-active {
        background: var(--el-color-primary-light-9);
        border-color: var(--el-color-primary-light-5);

        .zhi-palette-item-icon {
            color: var(--el-color-primary);
        }

        .zhi-palette-item-title {
            color: var(--el-color-primary);
        }
    }
}

.zhi-palette-item-icon {
    width: 28px;
    height: 28px;
    flex-shrink: 0;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border-radius: 7px;
    background: var(--el-fill-color-light);
    color: var(--el-text-color-secondary);
    font-size: 15px;

    .svg-icon {
        width: 1em;
        height: 1em;
        font-size: 15px;
    }
}

.zhi-palette-item-main {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: baseline;
    gap: 8px;
}

.zhi-palette-item-title {
    font-size: 13px;
    font-weight: 500;
    white-space: nowrap;
}

.zhi-palette-item-sub {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.zhi-palette-item-path {
    flex-shrink: 0;
    font-size: 11px;
    color: var(--el-text-color-placeholder);
}

.zhi-palette-item-arrow {
    flex-shrink: 0;
    font-size: 13px;
    color: var(--el-text-color-secondary);
}

.zhi-palette-footer {
    display: flex;
    align-items: center;
    gap: 16px;
    padding: 9px 16px;
    border-top: 1px solid var(--el-border-color-lighter);
    background: var(--zhi-surface-muted);
    font-size: 11px;
    color: var(--el-text-color-secondary);
}

.zhi-palette-hint {
    display: inline-flex;
    align-items: center;
    gap: 4px;

    kbd {
        padding: 1px 5px;
        border-radius: 4px;
        font-family: var(--zhi-font-mono);
        font-size: 10px;
        background: var(--zhi-kbd-bg);
        border: 1px solid var(--zhi-kbd-border);
        color: var(--el-text-color-regular);
    }
}

.zhi-palette-fade-enter-active,
.zhi-palette-fade-leave-active {
    transition: opacity 0.16s ease;
}

.zhi-palette-fade-enter-from,
.zhi-palette-fade-leave-to {
    opacity: 0;
}
</style>
