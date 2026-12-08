<template>
    <div
        class="sidebar-container"
        element-loading-text="Loading..."
        :element-loading-spinner="loadingSvg"
        element-loading-svg-view-box="-10, -10, 50, 50"
        element-loading-background="rgba(11, 17, 32, 0.25)"
    >
        <Logo :isCollapse="isCollapse" />
        <el-scrollbar class="sidebar-scroll">
            <el-skeleton v-if="!menuStore.isMenuLoaded" :rows="8" animated class="p-4" />
            <el-menu
                v-else
                :default-active="activeMenu"
                :router="false"
                :collapse="isCollapse"
                :collapse-transition="false"
                :unique-opened="!menuAccordion"
                @select="handleMenuClick"
                class="custom-menu"
            >
                <SubItem :menuList="routerMenus" :level="0" />
            </el-menu>
        </el-scrollbar>
        <div class="sidebar-rail-footer" :class="{ 'is-collapsed': isCollapse }">
            <span class="rail-status-dot" />
            <span v-if="!isCollapse" class="rail-version font-mono-num">
                {{ menuStore.systemVersion || 'ZhiOps' }}
            </span>
        </div>
    </div>
</template>

<script setup lang="ts">
import { ref, computed, onBeforeUnmount, onMounted, watch } from 'vue';
import { RouteRecordRaw, useRoute, useRouter } from 'vue-router';
import { loadingSvg } from '@/utils/svg';
import Logo from './components/Logo.vue';
import SubItem from './components/SubItem.vue';
import { MenuStore } from '@/store';
import { loadMenuList } from '@/utils/menu';
import { useGlobalStore } from '@/composables/useGlobalStore';
import bus from '@/global/bus';

const route = useRoute();
const router = useRouter();
const menuStore = MenuStore();
const { currentNode, isAdmin, isNodeAdmin, menuAccordion, permissions, masterOnlyPermissions } = useGlobalStore();

const activeMenu = computed(() => {
    const { meta, path } = route;
    return typeof meta.activeMenu === 'string' ? meta.activeMenu : path;
});
const isCollapse = computed((): boolean => menuStore.isCollapse);

const routerMenus = computed((): RouteRecordRaw[] => {
    return buildRegisteredMenuList(menuStore.menuList as RouteRecordRaw[]).filter(
        (route) => route.meta && !route.meta.hideInSidebar,
    );
});

function buildRegisteredMenuList(source: RouteRecordRaw[]): RouteRecordRaw[] {
    return source.reduce<RouteRecordRaw[]>((result, item) => {
        if (!item.name || !router.hasRoute(item.name)) {
            return result;
        }

        const menuItem = { ...item };
        if (Array.isArray(item.children)) {
            menuItem.children = buildRegisteredMenuList(item.children);
            if (item.children.length > 0 && menuItem.children.length === 0) {
                return result;
            }
        }
        result.push(menuItem);
        return result;
    }, []);
}

const screenWidth = ref(0);
const handleWindowResize = () => {
    screenWidth.value = document.body.clientWidth;
    if (!isCollapse.value && screenWidth.value < 1200) menuStore.setCollapse();
    if (isCollapse.value && screenWidth.value > 1200) menuStore.setCollapse();
};
window.addEventListener('resize', handleWindowResize);

const emit = defineEmits(['menuClick']);
const handleMenuClick = (path: string) => {
    emit('menuClick', path);
};

const menuWatcher = watch(
    [
        () => currentNode.value,
        () => isAdmin.value,
        () => isNodeAdmin.value,
        () => [...permissions.value].sort().join('|'),
        () => [...masterOnlyPermissions.value].sort().join('|'),
    ],
    (values, previousValues) => {
        if (values[0] !== previousValues[0]) {
            menuStore.resetMenuList();
        }
        loadMenuList();
    },
);

const handleNodeSwitching = (switching: boolean) => {
    if (switching) {
        menuWatcher.pause();
    } else {
        menuWatcher.resume();
    }
};

onMounted(() => {
    bus.on('nodeSwitching', handleNodeSwitching);
    screenWidth.value = document.body.clientWidth;
    if (!isCollapse.value && screenWidth.value < 1200) {
        menuStore.setCollapse();
    }
    if (!menuStore.isMenuLoaded) {
        loadMenuList();
    }
});

onBeforeUnmount(() => {
    bus.off('nodeSwitching');
    window.removeEventListener('resize', handleWindowResize);
});
</script>

<style lang="scss" scoped>
@use 'index';

.custom-menu :deep(.el-menu-item) {
    white-space: normal !important;
    word-break: break-word;
    overflow-wrap: break-word;
    line-height: 1.35;
}

.sidebar-container {
    position: relative;
    display: flex;
    flex-direction: column;
    height: 100%;
    background: var(--zhi-sidebar-bg);
    border-right: 1px solid var(--zhi-sidebar-border);

    .sidebar-scroll {
        flex: 1;
        min-height: 0;

        :deep(.el-menu) {
            border-right: none;
        }
    }
}

.sidebar-rail-footer {
    height: 36px;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 0 18px;
    border-top: 1px solid var(--zhi-sidebar-border);
    color: var(--zhi-sidebar-text);
    font-size: 11.5px;

    &.is-collapsed {
        justify-content: center;
        padding: 0;
    }
}

.rail-status-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    flex-shrink: 0;
    background: var(--zhi-sidebar-text-active, #2dd4bf);
    box-shadow: 0 0 8px rgba(45, 212, 191, 0.5);
}

.rail-version {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    letter-spacing: 0.02em;
    opacity: 0.85;
}
</style>
