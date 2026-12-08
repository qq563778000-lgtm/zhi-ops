<template>
    <Teleport to="body">
        <Transition name="os-launchpad-fade">
            <div
                v-if="desktopStore.launchpadOpen"
                class="os-launchpad"
                role="dialog"
                aria-modal="true"
                :aria-label="$t('os.launchpad')"
                @click.self="desktopStore.launchpadOpen = false"
            >
                <div class="os-launchpad-inner">
                    <div class="os-launchpad-head">
                        <div class="os-launchpad-search-row">
                            <div class="os-launchpad-search">
                                <el-icon><Search /></el-icon>
                                <input
                                    ref="searchInputRef"
                                    v-model="query"
                                    type="text"
                                    :placeholder="$t('os.launchpadSearchPlaceholder')"
                                    autocomplete="off"
                                />
                                <button v-if="query" type="button" class="os-lp-clear" @click="query = ''">×</button>
                            </div>

                            <button type="button" class="os-lp-add-btn" @click="openCustomCreator">
                                <el-icon><Plus /></el-icon>
                                <span>{{ $t('os.addCustomApp') }}</span>
                            </button>
                        </div>

                        <div class="os-launchpad-tabs">
                            <button
                                v-for="tab in categoryTabs"
                                :key="tab.value"
                                type="button"
                                class="os-lp-tab"
                                :class="{ 'is-active': activeCategory === tab.value }"
                                @click="activeCategory = tab.value"
                            >
                                {{ tab.label }}
                            </button>
                        </div>
                    </div>

                    <div v-if="filteredApps.length === 0" class="os-lp-empty">
                        {{ $t('header.noResults') }}
                    </div>

                    <div v-else class="os-launchpad-grid">
                        <div v-for="app in filteredApps" :key="app.id" class="os-lp-card" @click="launch(app)">
                            <div
                                class="os-lp-badges"
                                :class="{ 'has-active-badge': isPinned(app.id) || isOnDesktop(app.id) }"
                                @click.stop
                            >
                                <el-tooltip
                                    :content="isOnDesktop(app.id) ? $t('os.removeFromDesktop') : $t('os.showOnDesktop')"
                                    placement="top"
                                >
                                    <button
                                        type="button"
                                        class="os-lp-badge-btn"
                                        :class="{ 'is-on-desktop': isOnDesktop(app.id) }"
                                        @click="toggleDesktop(app.id)"
                                    >
                                        <el-icon><Monitor /></el-icon>
                                    </button>
                                </el-tooltip>

                                <el-tooltip
                                    :content="isPinned(app.id) ? $t('os.unpinFromDock') : $t('os.pinToDock')"
                                    placement="top"
                                >
                                    <button
                                        type="button"
                                        class="os-lp-badge-btn"
                                        :class="{ 'is-pinned': isPinned(app.id) }"
                                        @click="desktopStore.togglePinDock(app.id)"
                                    >
                                        ★
                                    </button>
                                </el-tooltip>
                            </div>

                            <OsAppIcon :icon-key="app.iconKey" :remote-icon="app.remoteIcon" size="xl" />
                            <span class="os-lp-name">{{ resolveAppTitle(app) }}</span>
                        </div>
                    </div>

                    <div class="os-lp-footer">
                        <button type="button" class="os-lp-esc-pill" @click="desktopStore.launchpadOpen = false">
                            ESC · {{ $t('header.closeHint') }}
                        </button>
                    </div>
                </div>
            </div>
        </Transition>
    </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { Monitor, Plus, Search } from '@element-plus/icons-vue';
import { DesktopStore, resolveAppTitle, type OSAppDef } from '@/store/modules/desktop';
import { MsgSuccess } from '@/utils/message';
import i18n from '@/lang';
import OsAppIcon from './OsAppIcon.vue';

const desktopStore = DesktopStore();
const query = ref('');
const activeCategory = ref<'all' | OSAppDef['category']>('all');
const searchInputRef = ref<HTMLInputElement>();

const categoryTabs = computed(() => [
    { value: 'all' as const, label: i18n.global.t('commons.table.all') },
    { value: 'system' as const, label: i18n.global.t('os.catSystem') },
    { value: 'ops' as const, label: i18n.global.t('os.catOps') },
    { value: 'infra' as const, label: i18n.global.t('os.catInfra') },
    { value: 'ai' as const, label: i18n.global.t('os.catAi') },
    { value: 'webapp' as const, label: i18n.global.t('os.catWebapp') },
]);

const filteredApps = computed(() => {
    const q = query.value.trim().toLowerCase();
    return desktopStore.allApps.filter((app) => {
        if (activeCategory.value !== 'all' && app.category !== activeCategory.value) {
            return false;
        }
        if (!q) return true;
        const title = resolveAppTitle(app).toLowerCase();
        return title.includes(q) || app.id.toLowerCase().includes(q);
    });
});

const pinnedIdSet = computed(() => new Set(desktopStore.pinnedAppIds));
const desktopIdSet = computed(() => new Set(desktopStore.desktopApps.map((item) => item.id)));
const isPinned = (appId: string) => pinnedIdSet.value.has(appId);
const isOnDesktop = (appId: string) => desktopIdSet.value.has(appId);

const toggleDesktop = (appId: string) => {
    const currently = isOnDesktop(appId);
    desktopStore.toggleDesktopApp(appId);
    MsgSuccess(String(i18n.global.t(currently ? 'os.desktopRemoved' : 'os.desktopAdded')));
};

const openCustomCreator = () => {
    desktopStore.launchpadOpen = false;
    desktopStore.openCustomAppModal(null);
};

const launch = (app: OSAppDef) => {
    desktopStore.openApp(app);
};

watch(
    () => desktopStore.launchpadOpen,
    async (open) => {
        if (open) {
            query.value = '';
            activeCategory.value = 'all';
            await nextTick();
            searchInputRef.value?.focus();
        }
    },
);

const onKeydown = (e: KeyboardEvent) => {
    if (e.key === 'Escape' && desktopStore.launchpadOpen) {
        desktopStore.launchpadOpen = false;
    }
};

onMounted(() => window.addEventListener('keydown', onKeydown));
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown));
</script>

<style scoped lang="scss">
.os-launchpad {
    position: fixed;
    inset: 0;
    z-index: 450;
    display: flex;
    justify-content: center;
    padding: 58px 24px 104px;
    background: rgba(5, 9, 18, 0.91);
    backdrop-filter: blur(10px);
    -webkit-backdrop-filter: blur(10px);
    overflow-y: auto;
}

.os-launchpad-inner {
    width: 100%;
    max-width: 1060px;
    min-height: 100%;
    display: flex;
    flex-direction: column;
    gap: 24px;
}

.os-launchpad-head {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 14px;
}

.os-launchpad-search-row {
    width: 100%;
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: center;
    gap: 10px;
}

.os-launchpad-search {
    flex: 1 1 320px;
    max-width: 440px;
    height: 42px;
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 0 15px;
    border-radius: 999px;
    background: rgba(255, 255, 255, 0.12);
    border: 1px solid rgba(255, 255, 255, 0.2);
    color: #f8fafc;
    box-shadow: 0 8px 20px -8px rgba(0, 0, 0, 0.42);

    input {
        flex: 1;
        min-width: 0;
        border: none;
        outline: none;
        background: transparent;
        color: #f8fafc;
        font-size: 14px;

        &::placeholder {
            color: rgba(226, 232, 240, 0.62);
        }
    }
}

.os-lp-add-btn {
    height: 40px;
    padding: 0 14px;
    border-radius: 999px;
    border: 1px solid rgba(45, 212, 191, 0.45);
    background: rgba(20, 184, 166, 0.2);
    color: #ccfbf1;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 12.5px;
    font-weight: 500;
    cursor: pointer;
    transition:
        background-color 0.15s ease,
        border-color 0.15s ease,
        color 0.15s ease;

    &:hover {
        background: rgba(20, 184, 166, 0.34);
        border-color: rgba(45, 212, 191, 0.72);
        color: #ffffff;
    }
}

.os-lp-clear {
    border: none;
    background: transparent;
    color: rgba(226, 232, 240, 0.7);
    font-size: 18px;
    cursor: pointer;
    line-height: 1;
}

.os-launchpad-tabs {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: 8px;
}

.os-lp-tab {
    padding: 6px 15px;
    border-radius: 999px;
    border: 1px solid rgba(255, 255, 255, 0.14);
    background: rgba(255, 255, 255, 0.06);
    color: rgba(226, 232, 240, 0.82);
    font-size: 12.5px;
    cursor: pointer;
    transition:
        background-color 0.15s ease,
        border-color 0.15s ease,
        color 0.15s ease;

    &:hover {
        background: rgba(255, 255, 255, 0.14);
    }

    &.is-active {
        background: rgba(20, 184, 166, 0.28);
        border-color: rgba(45, 212, 191, 0.6);
        color: #ffffff;
        font-weight: 600;
    }
}

.os-launchpad-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(126px, 1fr));
    gap: 20px 14px;
}

.os-lp-card {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
    padding: 8px 8px 14px;
    border-radius: 16px;
    border: 1px solid transparent;
    cursor: pointer;
    contain: layout style;
    transition:
        background-color 0.14s ease,
        border-color 0.14s ease,
        transform 0.14s ease;

    &:hover {
        background: rgba(255, 255, 255, 0.1);
        border-color: rgba(255, 255, 255, 0.14);
        transform: translateY(-2px);

        .os-lp-badges {
            opacity: 1;
        }
    }
}

.os-lp-badges {
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 4px;
    min-height: 22px;
    opacity: 0;
    transition: opacity 0.14s ease;

    &.has-active-badge {
        opacity: 1;
    }
}

.os-lp-badge-btn {
    width: 22px;
    height: 22px;
    border: none;
    border-radius: 6px;
    background: rgba(15, 23, 42, 0.55);
    color: rgba(226, 232, 240, 0.52);
    font-size: 12px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition:
        color 0.14s ease,
        background-color 0.14s ease;

    &:hover {
        color: #ffffff;
        background: rgba(15, 23, 42, 0.85);
    }

    &.is-pinned {
        color: #fbbf24;
    }

    &.is-on-desktop {
        color: #2dd4bf;
    }
}

.os-lp-name {
    margin-top: 4px;
    font-size: 13px;
    font-weight: 500;
    color: #f8fafc;
    text-align: center;
    line-height: 1.35;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
    word-break: break-word;
}

.os-lp-empty {
    padding: 56px 0;
    text-align: center;
    color: rgba(226, 232, 240, 0.72);
    font-size: 14px;
}

.os-lp-footer {
    margin-top: auto;
    padding-top: 8px;
    display: flex;
    justify-content: center;
}

.os-lp-esc-pill {
    padding: 5px 16px;
    border-radius: 999px;
    border: 1px solid rgba(255, 255, 255, 0.14);
    background: rgba(255, 255, 255, 0.08);
    color: rgba(226, 232, 240, 0.82);
    font-size: 12px;
    cursor: pointer;
    transition:
        background-color 0.15s ease,
        color 0.15s ease;

    &:hover {
        background: rgba(255, 255, 255, 0.16);
        color: #ffffff;
    }
}

.os-launchpad-fade-enter-active,
.os-launchpad-fade-leave-active {
    transition: opacity 0.14s ease;
}

.os-launchpad-fade-enter-from,
.os-launchpad-fade-leave-to {
    opacity: 0;
}
</style>
