<template>
    <div>
        <div class="zhi-segmented-bar">
            <div class="zhi-segmented-row">
                <div class="zhi-segmented-group" role="tablist">
                    <button
                        v-for="(button, index) in buttonArray"
                        :key="index"
                        type="button"
                        role="tab"
                        class="zhi-segmented-item"
                        :class="{
                            'is-active': activeName === button.label,
                            'is-disabled': button.disabled,
                        }"
                        :aria-selected="activeName === button.label"
                        :disabled="button.disabled"
                        @click="onSelectButton(button)"
                    >
                        <el-badge v-if="button.count" :value="button.count" is-dot>
                            <span>{{ button.label }}</span>
                        </el-badge>
                        <span v-else>{{ button.label }}</span>
                    </button>
                </div>
                <div v-if="$slots['route-button']" class="zhi-segmented-actions">
                    <slot name="route-button"></slot>
                </div>
            </div>
        </div>
        <div v-if="currentNodeVersionMismatch" class="mt-3">
            <el-alert type="warning" :closable="false" show-icon :title="$t('setting.currentNodeVersionNotSame')" />
        </div>
    </div>
</template>

<script lang="ts" setup>
import { openPage } from '@/utils/router';
import { computed, onMounted, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import { hasPermissionMetaAccess, hasRouteAccess } from '@/utils/rbac';
import { useGlobalStore } from '@/composables/useGlobalStore';
import { getSettingBaseInfo } from '@/api/modules/setting';
import { listNodes } from '@/utils/node';

defineOptions({ name: 'RouterButton' });

const props = defineProps({
    buttons: {
        type: Array<RouterButton>,
        required: true,
    },
    showExpiresAt: {
        type: Boolean,
        default: false,
    },
    activePath: {
        type: String,
        default: '',
    },
});

const router = useRouter();
const { currentNode, isXpackOrEE } = useGlobalStore();
const buttonArray = computed(() => {
    return props.buttons.filter((button) => {
        if (!hasPermissionMetaAccess(button.permission)) {
            return false;
        }
        if (button.path || button.name) {
            const route = router.resolve(button.path ? { path: button.path } : { name: button.name });
            return route.matched.length === 0 || hasRouteAccess(route);
        }
        return true;
    });
});

const activeName = ref('');
const currentNodeVersionMismatch = ref(false);

const onSelectButton = async (btn: RouterButton) => {
    if (btn.disabled) {
        syncActiveName();
        return;
    }
    if (!props.activePath) {
        activeName.value = btn.label;
    }
    try {
        if (btn.path) await openPage({ path: btn.path });
        else if (btn.name) await openPage({ name: btn.name });
    } finally {
        syncActiveName();
    }
};

onMounted(() => {
    syncActiveName();
});

watch(
    () => [
        props.activePath || router.currentRoute.value.path,
        buttonArray.value.map((button) => button.label).join('|'),
    ],
    () => {
        syncActiveName();
    },
);

watch([currentNode, isXpackOrEE], checkCurrentNodeVersion, { immediate: true });

async function checkCurrentNodeVersion() {
    const checkedNode = currentNode.value;
    if (checkedNode === 'local' || !isXpackOrEE.value) {
        currentNodeVersionMismatch.value = false;
        return;
    }

    try {
        const [settingRes, nodes] = await Promise.all([getSettingBaseInfo(), listNodes('all')]);
        if (currentNode.value !== checkedNode) {
            return;
        }
        const currentNodeInfo = nodes.find((item) => item.name === checkedNode);
        currentNodeVersionMismatch.value = Boolean(
            currentNodeInfo?.version &&
            settingRes.data.systemVersion &&
            currentNodeInfo.version !== settingRes.data.systemVersion,
        );
    } catch {
        if (currentNode.value === checkedNode) {
            currentNodeVersionMismatch.value = false;
        }
    }
}

function syncActiveName() {
    if (!buttonArray.value.length) {
        activeName.value = '';
        return;
    }
    const route = props.activePath ? router.resolve(props.activePath) : router.currentRoute.value;
    const button = buttonArray.value.find((item) =>
        item.path ? route.path.startsWith(item.path) : item.name && route.name === item.name,
    );
    activeName.value = button?.label ?? buttonArray.value[0].label;
}
</script>

<style lang="scss" scoped>
.zhi-segmented-bar {
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 10px;
    padding: 6px 10px;
}

.zhi-segmented-row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 8px 12px;
}

.zhi-segmented-group {
    display: inline-flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 2px;
    padding: 3px;
    border-radius: 8px;
    background: var(--el-fill-color-light);
}

.zhi-segmented-item {
    min-width: 88px;
    height: 30px;
    padding: 0 14px;
    border: 1px solid transparent;
    border-radius: 6px;
    background: transparent;
    color: var(--el-text-color-secondary);
    font-family: inherit;
    font-size: 13px;
    font-weight: 500;
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    transition: background-color 0.15s ease, color 0.15s ease, border-color 0.15s ease, box-shadow 0.15s ease;

    &:hover:not(.is-disabled):not(.is-active) {
        color: var(--el-text-color-primary);
    }

    &.is-active {
        background: var(--el-bg-color);
        color: var(--el-color-primary);
        border-color: var(--el-border-color-lighter);
        box-shadow: var(--el-box-shadow-lighter);
    }

    &.is-disabled {
        opacity: 0.45;
        cursor: not-allowed;
    }
}

.zhi-segmented-actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
}
</style>
