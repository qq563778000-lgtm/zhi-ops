<template>
    <div class="zhi-tabs-bar">
        <el-tabs
            v-bind="$attrs"
            v-model="tabsStore.activeTabPath"
            class="common-tabs"
            type="card"
            :closable="tabsStore.openedTabs.length > 1"
            @tab-change="tabChange"
            @tab-remove="closeTab"
        >
            <tabs-view-item
                v-for="item in tabsStore.openedTabs"
                ref="tabItems"
                :key="item.path"
                :tab-item="item"
                @close-tab="closeTab"
                @close-other-tabs="closeOtherTabs"
                @close-tabs="closeTabs"
                @dropdown-visible-change="dropdownVisibleChange"
            />
        </el-tabs>
    </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { TabsStore } from '@/store';
import { useRoute, useRouter } from 'vue-router';
import TabsViewItem from './components/TabItem.vue';

const router = useRouter();
const route = useRoute();
const tabsStore = TabsStore();
const tabItems = ref();

onMounted(() => {
    if (!tabsStore.openedTabs.length) {
        tabsStore.addTab(route);
    }
    tabsStore.activeTabPath = route.path;
});

const tabChange = (tabPath: string | number) => {
    const tab = tabsStore.findTab(String(tabPath));
    if (tab) {
        router.push({ path: tab.path, query: { uncached: 'true' } });
        tabsStore.activeTabPath = tab.path;
    }
};

const closeTab = (tabPath: string | number) => {
    const path = String(tabPath);
    const lastTabPath = tabsStore.removeTab(path);
    if (path !== tabsStore.activeTabPath) {
        return;
    }
    if (lastTabPath) {
        tabChange(lastTabPath);
    }
};

const closeOtherTabs = (tabPath: string) => {
    tabsStore.removeOtherTabs(tabPath);
    tabChange(tabPath);
};

const closeTabs = (tabPath: string, type: 'left' | 'right') => {
    tabsStore.removeTabs(tabPath, type);
    tabChange(tabPath);
};

const dropdownVisibleChange = (visible: boolean, tabPath: string) => {
    if (visible && Array.isArray(tabItems.value)) {
        tabItems.value.forEach(({ dropdownRef }: any) => {
            if (dropdownRef && dropdownRef.id !== tabPath) {
                dropdownRef.handleClose();
            }
        });
    }
};
</script>

<style scoped lang="scss">
.zhi-tabs-bar {
    flex-shrink: 0;
    padding: 0 20px;
    background: var(--el-bg-color);
    border-bottom: 1px solid var(--el-border-color-lighter);
}

.common-tabs {
    margin: 0;

    :deep(.el-tabs__header) {
        margin: 0;
        height: 36px;
        border-bottom: none;
    }

    :deep(.el-tabs__nav) {
        border: none !important;
        gap: 4px;
    }

    :deep(.el-tabs__item) {
        height: 36px;
        line-height: 36px;
        padding: 0 12px !important;
        border: none !important;
        border-bottom: 2px solid transparent !important;
        border-radius: 0;
        font-size: 12.5px;
        font-weight: 500;
        color: var(--el-text-color-secondary);
        background: transparent;
        transition: color 0.15s ease, background-color 0.15s ease, border-color 0.15s ease;

        &:hover {
            color: var(--el-text-color-primary);
            background: var(--el-fill-color-light);
        }

        &.is-active {
            color: var(--el-color-primary);
            background: transparent;
            border-bottom-color: var(--el-color-primary) !important;
        }
    }

    :deep(.el-tabs__nav-prev),
    :deep(.el-tabs__nav-next) {
        line-height: 36px;
    }
}

@media (max-width: 767px) {
    .zhi-tabs-bar {
        padding: 0 12px;
    }
}
</style>
