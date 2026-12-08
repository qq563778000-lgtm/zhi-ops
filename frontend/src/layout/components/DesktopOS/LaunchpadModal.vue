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
                            <button
                                type="button"
                                class="os-lp-pin"
                                :class="{ 'is-pinned': isPinned(app.id) }"
                                :title="isPinned(app.id) ? $t('os.unpinFromDock') : $t('os.pinToDock')"
                                @click.stop="desktopStore.togglePinDock(app.id)"
                            >
                                ★
                            </button>
                            <OsAppIcon :icon-key="app.iconKey" :remote-icon="app.remoteIcon" size="xl" />
                            <span class="os-lp-name">{{ resolveAppTitle(app) }}</span>
                            <span class="os-lp-sub font-mono-num">
                                {{ app.isExternal ? $t('os.webApp') : app.path }}
                            </span>
                        </div>
                    </div>

                    <div class="os-lp-footer">
                        <span>ESC · {{ $t('header.closeHint') }}</span>
                    </div>
                </div>
            </div>
        </Transition>
    </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { Search } from '@element-plus/icons-vue';
import { DesktopStore, resolveAppTitle, type OSAppDef } from '@/store/modules/desktop';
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
        return title.includes(q) || app.path.toLowerCase().includes(q) || app.id.toLowerCase().includes(q);
    });
});

const isPinned = (appId: string) => desktopStore.pinnedAppIds.includes(appId);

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
    padding: 56px 24px 32px;
    background: rgba(6, 11, 20, 0.72);
    backdrop-filter: blur(28px) saturate(140%);
    -webkit-backdrop-filter: blur(28px) saturate(140%);
    overflow-y: auto;
}

.os-launchpad-inner {
    width: 100%;
    max-width: 1040px;
    display: flex;
    flex-direction: column;
    gap: 28px;
}

.os-launchpad-head {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 14px;
}

.os-launchpad-search {
    width: 100%;
    max-width: 420px;
    height: 42px;
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 0 14px;
    border-radius: 999px;
    background: rgba(255, 255, 255, 0.11);
    border: 1px solid rgba(255, 255, 255, 0.18);
    color: #f8fafc;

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
    padding: 5px 14px;
    border-radius: 999px;
    border: 1px solid rgba(255, 255, 255, 0.14);
    background: rgba(255, 255, 255, 0.06);
    color: rgba(226, 232, 240, 0.8);
    font-size: 12.5px;
    cursor: pointer;
    transition: all 0.16s ease;

    &:hover {
        background: rgba(255, 255, 255, 0.14);
    }

    &.is-active {
        background: rgba(20, 184, 166, 0.28);
        border-color: rgba(45, 212, 191, 0.55);
        color: #ffffff;
    }
}

.os-launchpad-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(128px, 1fr));
    gap: 22px 16px;
}

.os-lp-card {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 9px;
    padding: 14px 8px;
    border-radius: 16px;
    cursor: pointer;
    transition:
        background-color 0.16s ease,
        transform 0.16s ease;

    &:hover {
        background: rgba(255, 255, 255, 0.09);
        transform: translateY(-2px);

        .os-lp-pin {
            opacity: 1;
        }
    }
}

.os-lp-pin {
    position: absolute;
    top: 8px;
    right: 10px;
    border: none;
    background: transparent;
    color: rgba(226, 232, 240, 0.45);
    font-size: 13px;
    cursor: pointer;
    opacity: 0;
    transition:
        opacity 0.14s ease,
        color 0.14s ease;

    &.is-pinned {
        opacity: 1;
        color: #fbbf24;
    }
}

.os-lp-name {
    font-size: 13px;
    font-weight: 500;
    color: #f8fafc;
    text-align: center;
    line-height: 1.3;
}

.os-lp-sub {
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: 10.5px;
    color: rgba(203, 213, 225, 0.6);
}

.os-lp-empty {
    padding: 48px 0;
    text-align: center;
    color: rgba(226, 232, 240, 0.72);
    font-size: 14px;
}

.os-lp-footer {
    margin-top: auto;
    text-align: center;
    font-size: 12px;
    color: rgba(203, 213, 225, 0.6);
}

.os-launchpad-fade-enter-active,
.os-launchpad-fade-leave-active {
    transition:
        opacity 0.18s ease,
        transform 0.18s ease;
}

.os-launchpad-fade-enter-from,
.os-launchpad-fade-leave-to {
    opacity: 0;
    transform: scale(1.02);
}
</style>
