<template>
    <el-popover
        v-if="isAdmin"
        v-model:visible="visible"
        placement="bottom-end"
        :show-arrow="false"
        :offset="8"
        :width="360"
        trigger="click"
        popper-class="zhi-alert-popover"
        @before-enter="loadAlerts(false)"
    >
        <template #reference>
            <button
                type="button"
                class="os-alert-trigger"
                :class="{ 'has-alert': activeCount > 0 }"
                :title="$t('os.alertCenterTitle')"
            >
                <el-badge :value="activeCount" :hidden="activeCount === 0" :max="99" type="danger" class="os-alert-badge">
                    <el-icon><WarningFilled /></el-icon>
                </el-badge>
            </button>
        </template>

        <div class="os-alert-panel" v-loading="loading">
            <div class="os-alert-head">
                <div class="os-alert-head-left">
                    <span class="os-alert-title">{{ $t('os.alertCenterTitle') }}</span>
                    <span v-if="overview" class="os-alert-pill font-mono-num">
                        {{ overview.healthyNodes }}/{{ overview.totalNodes }}
                    </span>
                </div>
                <div class="os-alert-head-actions">
                    <button
                        v-if="activeCount > 0"
                        type="button"
                        class="os-alert-link"
                        @click="onAckAll"
                    >
                        {{ $t('nodeMgr.ackAll') }}
                    </button>
                    <button
                        type="button"
                        class="os-alert-icon-btn"
                        :title="$t('commons.button.refresh')"
                        @click="loadAlerts(false)"
                    >
                        <el-icon><RefreshRight /></el-icon>
                    </button>
                </div>
            </div>

            <el-scrollbar v-if="events.length > 0" max-height="300px" :noresize="true">
                <div class="os-alert-list">
                    <div
                        v-for="item in events"
                        :key="item.id"
                        class="os-alert-item"
                        :class="{ 'is-unread': !item.acknowledged && item.status === 'firing' }"
                    >
                        <span class="os-alert-dot" :class="dotClass(item)" />
                        <div class="os-alert-body">
                            <div class="os-alert-item-top">
                                <span class="os-alert-item-title" :title="item.title">{{ item.title }}</span>
                                <button
                                    v-if="!item.acknowledged"
                                    type="button"
                                    class="os-alert-ack-btn"
                                    @click.stop="onAckOne(item.id)"
                                >
                                    {{ $t('nodeMgr.ackSelected') }}
                                </button>
                            </div>
                            <div v-if="item.message" class="os-alert-item-msg">{{ item.message }}</div>
                            <div class="os-alert-item-meta font-mono-num">
                                <span>{{ item.nodeName }}</span>
                                <span>·</span>
                                <span>{{ item.firedAt }}</span>
                            </div>
                        </div>
                    </div>
                </div>
            </el-scrollbar>

            <div v-else class="os-alert-empty">
                <el-icon class="os-alert-empty-icon"><CircleCheckFilled /></el-icon>
                <span>{{ $t('os.alertCenterEmpty') }}</span>
            </div>

            <div class="os-alert-foot">
                <button type="button" class="os-alert-foot-btn" @click="openAlertCenter">
                    <span>{{ $t('os.openAlertCenter') }}</span>
                    <span>→</span>
                </button>
            </div>
        </div>
    </el-popover>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue';
import { CircleCheckFilled, RefreshRight, WarningFilled } from '@element-plus/icons-vue';
import { ackNodeAlertEvents, getClusterOverview, searchNodeAlertEvents } from '@/api/modules/node';
import type { NodeMgr } from '@/api/interface/node';
import { DesktopStore } from '@/store/modules/desktop';
import { useGlobalStore } from '@/composables/useGlobalStore';
import { MsgSuccess } from '@/utils/message';
import i18n from '@/lang';

const desktopStore = DesktopStore();
const { isAdmin } = useGlobalStore();

const visible = ref(false);
const loading = ref(false);
const activeCount = ref(0);
const overview = ref<NodeMgr.ClusterOverviewRes | null>(null);
const events = ref<NodeMgr.NodeAlertEventInfo[]>([]);

let pollTimer: ReturnType<typeof setInterval> | null = null;

const dotClass = (ev: NodeMgr.NodeAlertEventInfo) => {
    if (ev.status === 'resolved') return 'is-ok';
    if (ev.severity === 'critical') return 'is-critical';
    return 'is-warning';
};

const loadSummaryOnly = async () => {
    if (!isAdmin.value || document.hidden || desktopStore.locked) return;
    try {
        const res = await getClusterOverview();
        overview.value = res.data;
        activeCount.value = res.data?.activeAlerts || 0;
    } catch {
        // ignore silent background errors
    }
};

const loadAlerts = async (silent = true) => {
    if (!isAdmin.value) return;
    if (!silent) loading.value = true;
    try {
        const [ovRes, evRes] = await Promise.all([
            getClusterOverview().catch(() => null),
            searchNodeAlertEvents({ page: 1, pageSize: 10 }).catch(() => null),
        ]);
        if (ovRes?.data) {
            overview.value = ovRes.data;
            activeCount.value = ovRes.data.activeAlerts || 0;
        }
        if (evRes?.data) {
            events.value = evRes.data.items || [];
        }
    } finally {
        if (!silent) loading.value = false;
    }
};

const onAckOne = async (id: number) => {
    await ackNodeAlertEvents([id]);
    await loadAlerts(true);
};

const onAckAll = async () => {
    await ackNodeAlertEvents([]);
    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
    await loadAlerts(true);
};

const openAlertCenter = () => {
    visible.value = false;
    desktopStore.openPath('/nodes?tab=alerts');
};

onMounted(() => {
    if (!isAdmin.value) return;
    loadSummaryOnly();
    pollTimer = setInterval(loadSummaryOnly, 30000);
});

onBeforeUnmount(() => {
    if (pollTimer) {
        clearInterval(pollTimer);
        pollTimer = null;
    }
});
</script>

<style scoped lang="scss">
.os-alert-trigger {
    width: 26px;
    height: 26px;
    border: none;
    border-radius: 7px;
    background: transparent;
    color: inherit;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: background 0.16s ease, color 0.16s ease;

    &:hover {
        background: rgba(148, 163, 184, 0.2);
    }

    &.has-alert {
        color: #f87171;
    }
}

.os-alert-badge {
    display: inline-flex;
    align-items: center;
}

.os-alert-panel {
    display: flex;
    flex-direction: column;
    gap: 8px;
}

.os-alert-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding-bottom: 8px;
    border-bottom: 1px solid var(--el-border-color-lighter);
}

.os-alert-head-left {
    display: flex;
    align-items: center;
    gap: 8px;
}

.os-alert-title {
    font-size: 13px;
    font-weight: 600;
}

.os-alert-pill {
    font-size: 11px;
    padding: 1px 7px;
    border-radius: 999px;
    background: rgba(20, 184, 166, 0.14);
    color: #0d9488;
}

.os-alert-head-actions {
    display: flex;
    align-items: center;
    gap: 6px;
}

.os-alert-link {
    border: none;
    background: transparent;
    color: var(--el-color-primary);
    font-size: 12px;
    cursor: pointer;
    padding: 2px 4px;
    &:hover {
        text-decoration: underline;
    }
}

.os-alert-icon-btn {
    width: 24px;
    height: 24px;
    border: none;
    border-radius: 6px;
    background: transparent;
    color: var(--el-text-color-secondary);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    &:hover {
        background: var(--el-fill-color-light);
        color: var(--el-text-color-primary);
    }
}

.os-alert-list {
    display: flex;
    flex-direction: column;
    gap: 6px;
}

.os-alert-item {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    padding: 8px;
    border-radius: 8px;
    background: var(--el-fill-color-lighter);
    transition: background 0.15s ease;

    &.is-unread {
        background: rgba(239, 68, 68, 0.08);
    }
}

.os-alert-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    margin-top: 5px;
    flex-shrink: 0;

    &.is-critical {
        background: #ef4444;
        box-shadow: 0 0 6px rgba(239, 68, 68, 0.65);
    }
    &.is-warning {
        background: #f59e0b;
    }
    &.is-ok {
        background: #10b981;
    }
}

.os-alert-body {
    flex: 1;
    min-width: 0;
}

.os-alert-item-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
}

.os-alert-item-title {
    font-size: 12px;
    font-weight: 600;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.os-alert-ack-btn {
    border: none;
    background: transparent;
    color: var(--el-color-primary);
    font-size: 11px;
    cursor: pointer;
    flex-shrink: 0;
    padding: 0 2px;
}

.os-alert-item-msg {
    font-size: 11.5px;
    color: var(--el-text-color-secondary);
    margin-top: 2px;
    line-height: 1.4;
    word-break: break-word;
}

.os-alert-item-meta {
    display: flex;
    align-items: center;
    gap: 5px;
    margin-top: 4px;
    font-size: 11px;
    color: var(--el-text-color-placeholder);
}

.os-alert-empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 6px;
    padding: 24px 8px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
}

.os-alert-empty-icon {
    font-size: 24px;
    color: #10b981;
}

.os-alert-foot {
    padding-top: 6px;
    border-top: 1px solid var(--el-border-color-lighter);
}

.os-alert-foot-btn {
    width: 100%;
    height: 30px;
    border: none;
    border-radius: 7px;
    background: var(--el-fill-color-light);
    color: var(--el-text-color-primary);
    font-size: 12px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 10px;
    cursor: pointer;

    &:hover {
        color: var(--el-color-primary);
        background: var(--el-fill-color);
    }
}
</style>
