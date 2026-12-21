<template>
    <aside class="os-widgets" aria-label="System Widgets">
        <!-- 1. Host Overview Widget -->
        <section class="os-widget-card">
            <div class="os-widget-head">
                <div class="os-widget-title-wrap">
                    <span class="os-live-dot" />
                    <span class="os-widget-title">{{ baseInfo?.hostname || $t('home.systemInfo') }}</span>
                </div>
                <button
                    type="button"
                    class="os-widget-icon-btn"
                    :title="$t('home.tooltipSensitiveInfo')"
                    @click="hideSensitive = !hideSensitive"
                >
                    <el-icon>
                        <Hide v-if="hideSensitive" />
                        <View v-else />
                    </el-icon>
                </button>
            </div>
            <div class="os-host-meta">
                <div class="os-meta-row">
                    <span>{{ $t('home.platformVersion') }}</span>
                    <strong>{{ baseInfo?.prettyDistro || baseInfo?.platform || '-' }}</strong>
                </div>
                <div class="os-meta-row">
                    <span>{{ $t('home.ip') }}</span>
                    <strong class="font-mono-num">
                        {{ hideSensitive ? '•••.•••.•••.•••' : baseInfo?.ipV4Addr || '-' }}
                    </strong>
                </div>
                <div class="os-meta-row">
                    <span>{{ $t('home.runningTime') }}</span>
                    <strong class="font-mono-num">{{ uptimeText }}</strong>
                </div>
            </div>
        </section>

        <!-- 2. Compute & Memory Gauges -->
        <section class="os-widget-card is-clickable" @click="emit('openPath', '/hosts/monitor/monitor')">
            <div class="os-widget-head">
                <span class="os-widget-title">{{ $t('commons.table.status') }}</span>
                <span class="os-widget-badge font-mono-num">
                    {{ $t('home.load') }} {{ formatNum(currentInfo?.load1) }}
                </span>
            </div>

            <div class="os-gauges">
                <div class="os-gauge">
                    <svg viewBox="0 0 80 80" class="os-gauge-svg">
                        <circle cx="40" cy="40" r="32" class="os-gauge-track" />
                        <circle
                            cx="40"
                            cy="40"
                            r="32"
                            class="os-gauge-fill is-cpu"
                            :stroke-dasharray="CIRCUMFERENCE"
                            :stroke-dashoffset="dashOffset(cpuPercent)"
                        />
                    </svg>
                    <div class="os-gauge-center">
                        <strong class="font-mono-num">{{ Math.round(cpuPercent) }}%</strong>
                        <span>CPU</span>
                    </div>
                    <div class="os-gauge-sub font-mono-num">
                        {{ baseInfo?.cpuLogicalCores || currentInfo?.cpuTotal || 0 }} {{ $t('commons.units.core', 2) }}
                    </div>
                </div>

                <div class="os-gauge">
                    <svg viewBox="0 0 80 80" class="os-gauge-svg">
                        <circle cx="40" cy="40" r="32" class="os-gauge-track" />
                        <circle
                            cx="40"
                            cy="40"
                            r="32"
                            class="os-gauge-fill is-mem"
                            :stroke-dasharray="CIRCUMFERENCE"
                            :stroke-dashoffset="dashOffset(memPercent)"
                        />
                    </svg>
                    <div class="os-gauge-center">
                        <strong class="font-mono-num">{{ Math.round(memPercent) }}%</strong>
                        <span>RAM</span>
                    </div>
                    <div class="os-gauge-sub font-mono-num">
                        {{ computeSize(currentInfo?.memoryUsed || 0) }} /
                        {{ computeSize(currentInfo?.memoryTotal || 0) }}
                    </div>
                </div>
            </div>

            <div v-if="(currentInfo?.swapMemoryTotal || 0) > 0" class="os-swap-bar">
                <div class="os-bar-label">
                    <span>Swap</span>
                    <span class="font-mono-num">
                        {{ computeSize(currentInfo?.swapMemoryUsed || 0) }} /
                        {{ computeSize(currentInfo?.swapMemoryTotal || 0) }}
                    </span>
                </div>
                <div class="os-progress-track">
                    <div
                        class="os-progress-fill is-amber"
                        :style="{ width: `${clampPct(currentInfo?.swapMemoryUsedPercent)}%` }"
                    />
                </div>
            </div>
        </section>

        <!-- 3. Storage Pools Widget (fnOS style) -->
        <section v-if="disks.length > 0" class="os-widget-card is-clickable" @click="emit('openPath', '/hosts/disk')">
            <div class="os-widget-head">
                <span class="os-widget-title">{{ $t('menu.disk') }}</span>
                <span class="os-widget-badge font-mono-num">{{ disks.length }}</span>
            </div>
            <div class="os-disk-list">
                <div v-for="disk in disks" :key="disk.path" class="os-disk-item">
                    <div class="os-bar-label">
                        <span class="os-disk-path font-mono-num" :title="disk.path">{{ disk.path }}</span>
                        <span class="font-mono-num">{{ Math.round(disk.usedPercent) }}%</span>
                    </div>
                    <div class="os-progress-track">
                        <div
                            class="os-progress-fill"
                            :class="disk.usedPercent > 85 ? 'is-danger' : 'is-teal'"
                            :style="{ width: `${clampPct(disk.usedPercent)}%` }"
                        />
                    </div>
                    <div class="os-disk-sub font-mono-num">
                        {{ computeSize(disk.used) }} / {{ computeSize(disk.total) }}
                    </div>
                </div>
            </div>
        </section>

        <!-- 4. Network & Quick Services -->
        <section class="os-widget-card">
            <div class="os-widget-head">
                <span class="os-widget-title">{{ $t('home.network') }}</span>
                <span class="os-widget-badge font-mono-num">{{ currentInfo?.procs || 0 }} PIDs</span>
            </div>
            <div class="os-net-grid font-mono-num">
                <div class="os-net-box">
                    <span class="os-net-dir is-up">↑ {{ $t('monitor.up') }}</span>
                    <strong>{{ computeSizeFromKBs(netUpKB) }}</strong>
                    <small>{{ computeSize(currentInfo?.netBytesSent || 0) }}</small>
                </div>
                <div class="os-net-box">
                    <span class="os-net-dir is-down">↓ {{ $t('monitor.down') }}</span>
                    <strong>{{ computeSizeFromKBs(netDownKB) }}</strong>
                    <small>{{ computeSize(currentInfo?.netBytesRecv || 0) }}</small>
                </div>
            </div>

            <div class="os-quick-grid">
                <button type="button" class="os-quick-chip" @click="emit('openPath', '/ecosystem')">
                    <span class="os-quick-label">{{ $t('os.widgetEcosystemBtn') }}</span>
                    <span class="os-quick-arrow">→</span>
                </button>
                <button type="button" class="os-quick-chip" @click="emit('openPath', '/containers/container')">
                    <span class="os-quick-label">{{ $t('os.widgetContainersBtn') }}</span>
                    <span class="os-quick-arrow">→</span>
                </button>
            </div>
        </section>

        <!-- 5. Multi-Node Cluster Health Widget -->
        <section
            v-if="isAdmin && clusterOverview"
            class="os-widget-card is-clickable"
            @click="emit('openPath', '/nodes')"
        >
            <div class="os-widget-head">
                <div class="os-widget-title-wrap">
                    <span
                        class="os-live-dot"
                        :class="{
                            'is-danger': clusterOverview.unhealthyNodes > 0 || clusterOverview.activeAlerts > 0,
                        }"
                    />
                    <span class="os-widget-title">{{ $t('os.widgetClusterTitle') }}</span>
                </div>
                <span
                    class="os-widget-badge font-mono-num"
                    :class="{ 'is-warn': clusterOverview.unhealthyNodes > 0 }"
                >
                    {{ clusterOverview.healthyNodes }}/{{ clusterOverview.totalNodes }}
                </span>
            </div>

            <div class="os-cluster-summary font-mono-num">
                <div class="os-cluster-stat">
                    <span>CPU</span>
                    <strong>{{ Math.round(clusterOverview.avgCPUPercent || 0) }}%</strong>
                </div>
                <div class="os-cluster-stat">
                    <span>RAM</span>
                    <strong>{{ Math.round(clusterOverview.memoryUsedPercent || 0) }}%</strong>
                </div>
                <div class="os-cluster-stat">
                    <span>DISK</span>
                    <strong>{{ Math.round(clusterOverview.diskUsedPercent || 0) }}%</strong>
                </div>
            </div>

            <div class="os-cluster-nodes">
                <div v-for="n in topClusterNodes" :key="n.nodeName" class="os-cluster-node-row">
                    <div class="os-cluster-node-left">
                        <span class="os-node-status-dot" :class="n.status === 'Healthy' ? 'is-ok' : 'is-err'" />
                        <span class="os-cluster-node-name" :title="n.nodeName">
                            {{ n.isLocal ? masterLabel : n.nodeName }}
                        </span>
                    </div>
                    <span class="os-cluster-node-metrics font-mono-num">
                        C {{ Math.round(n.cpuUsedPercent || 0) }}% · M {{ Math.round(n.memoryUsedPercent || 0) }}%
                    </span>
                </div>
            </div>

            <div v-if="clusterOverview.activeAlerts > 0" class="os-cluster-alert-bar" @click.stop="emit('openPath', '/nodes?tab=alerts')">
                <span>{{ $t('os.widgetClusterAlerts', [clusterOverview.activeAlerts]) }}</span>
                <span>→</span>
            </div>
        </section>
    </aside>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { Hide, View } from '@element-plus/icons-vue';
import { loadBaseInfo, loadCurrentInfo } from '@/api/modules/dashboard';
import { getClusterOverview } from '@/api/modules/node';
import type { Dashboard } from '@/api/interface/dashboard';
import type { NodeMgr } from '@/api/interface/node';
import { DesktopStore } from '@/store/modules/desktop';
import { computeSize, computeSizeFromKBs } from '@/utils/size';
import { formatUptime } from '@/utils/date';
import { useGlobalStore } from '@/composables/useGlobalStore';
import i18n from '@/lang';

const CIRCUMFERENCE = 2 * Math.PI * 32;

const emit = defineEmits<{
    (e: 'telemetry', payload: { cpu: number; mem: number }): void;
    (e: 'openPath', path: string): void;
}>();

const desktopStore = DesktopStore();
const { currentNode, globalStore, isAdmin } = useGlobalStore();

const baseInfo = ref<Dashboard.BaseInfo | null>(null);
const currentInfo = ref<Dashboard.CurrentInfo | null>(null);
const clusterOverview = ref<NodeMgr.ClusterOverviewRes | null>(null);
const hideSensitive = ref(false);
const netUpKB = ref(0);
const netDownKB = ref(0);

let lastNetSent = 0;
let lastNetRecv = 0;
let lastNetTs = 0;
let lastClusterFetchTs = 0;
let pollTimer: ReturnType<typeof setTimeout> | undefined;
let unmounted = false;

const masterLabel = computed(() => globalStore.masterAlias || i18n.global.t('xpack.node.master'));
const topClusterNodes = computed(() => {
    const list = [...(clusterOverview.value?.nodes || [])];
    return list
        .sort((a, b) => {
            if (a.status !== b.status) return a.status === 'Healthy' ? 1 : -1;
            return (b.cpuUsedPercent || 0) - (a.cpuUsedPercent || 0);
        })
        .slice(0, 4);
});

const cpuPercent = computed(() => clampPct(currentInfo.value?.cpuUsedPercent));
const memPercent = computed(() => clampPct(currentInfo.value?.memoryUsedPercent));
const uptimeText = computed(() => formatUptime(currentInfo.value?.runningTime) || '-');
const disks = computed(() => (currentInfo.value?.diskData || []).slice(0, 4));

function clampPct(val?: number): number {
    if (!val || Number.isNaN(val)) return 0;
    return Math.min(100, Math.max(0, val));
}

function formatNum(val?: number): string {
    return typeof val === 'number' ? val.toFixed(2) : '0.00';
}

function dashOffset(pct: number): number {
    return CIRCUMFERENCE * (1 - clampPct(pct) / 100);
}

const applyCurrentMetrics = (data: Dashboard.CurrentInfo) => {
    const nowTs = Date.now();
    if (lastNetTs > 0 && nowTs > lastNetTs) {
        const dtSec = (nowTs - lastNetTs) / 1000;
        const dSent = Math.max(0, (data.netBytesSent || 0) - lastNetSent);
        const dRecv = Math.max(0, (data.netBytesRecv || 0) - lastNetRecv);
        netUpKB.value = Number((dSent / dtSec / 1024).toFixed(2));
        netDownKB.value = Number((dRecv / dtSec / 1024).toFixed(2));
    }
    lastNetSent = data.netBytesSent || 0;
    lastNetRecv = data.netBytesRecv || 0;
    lastNetTs = nowTs;
    currentInfo.value = data;
    emit('telemetry', {
        cpu: clampPct(data.cpuUsedPercent),
        mem: clampPct(data.memoryUsedPercent),
    });
};

const fetchClusterOverview = async (force = false) => {
    if (!isAdmin.value) return;
    const nowTs = Date.now();
    if (!force && nowTs - lastClusterFetchTs < 25000) return;
    lastClusterFetchTs = nowTs;
    try {
        const res = await getClusterOverview();
        clusterOverview.value = res.data;
    } catch {}
};

const fetchBase = async () => {
    try {
        lastNetTs = 0;
        const res = await loadBaseInfo('all', 'all', currentNode.value);
        baseInfo.value = res.data;
        if (res.data?.currentInfo) {
            applyCurrentMetrics(res.data.currentInfo);
        }
    } catch {}
    fetchClusterOverview(true);
};

const fetchCurrent = async () => {
    if (document.hidden || desktopStore.locked) return;
    try {
        const res = await loadCurrentInfo('all', 'all', currentNode.value);
        if (res.data) {
            applyCurrentMetrics(res.data);
        }
    } catch {}
    fetchClusterOverview(false);
};

const isPollingPaused = () =>
    document.hidden || desktopStore.locked || desktopStore.hasMaximizedWindow || desktopStore.hasFullscreenWindow;

const getPollDelay = () => (desktopStore.launchpadOpen ? 15000 : 5000);

const clearPollTimer = () => {
    if (pollTimer !== undefined) {
        clearTimeout(pollTimer);
        pollTimer = undefined;
    }
};

const scheduleNextPoll = () => {
    clearPollTimer();
    if (unmounted || isPollingPaused()) return;
    pollTimer = setTimeout(async () => {
        await fetchCurrent();
        scheduleNextPoll();
    }, getPollDelay());
};

const onVisibilityChange = () => {
    if (isPollingPaused()) {
        clearPollTimer();
        return;
    }
    fetchCurrent().finally(scheduleNextPoll);
};

const refreshAll = async () => {
    await fetchBase();
    scheduleNextPoll();
};

watch(currentNode, () => {
    refreshAll();
});

watch(
    () => [desktopStore.locked, desktopStore.hasMaximizedWindow, desktopStore.launchpadOpen] as const,
    ([locked, maximized, launchpadOpen], [prevLocked, prevMaximized, prevLaunchpad]) => {
        if (locked || maximized) {
            clearPollTimer();
            return;
        }
        if (prevLocked || (prevMaximized && !maximized) || (prevLaunchpad && !launchpadOpen)) {
            fetchCurrent().finally(scheduleNextPoll);
            return;
        }
        scheduleNextPoll();
    },
);

defineExpose({
    refresh: refreshAll,
});

onMounted(() => {
    document.addEventListener('visibilitychange', onVisibilityChange);
    fetchBase().finally(scheduleNextPoll);
});

onBeforeUnmount(() => {
    unmounted = true;
    clearPollTimer();
    document.removeEventListener('visibilitychange', onVisibilityChange);
});
</script>

<style scoped lang="scss">
.os-widgets {
    width: 316px;
    flex-shrink: 0;
    display: flex;
    flex-direction: column;
    gap: 12px;
    max-height: 100%;
    overflow-y: auto;
    padding-right: 2px;

    &::-webkit-scrollbar {
        width: 4px;
    }
}

.os-widget-card {
    border-radius: 16px;
    padding: 14px 15px;
    background: rgba(10, 16, 29, 0.84);
    border: 1px solid rgba(255, 255, 255, 0.14);
    box-shadow:
        0 10px 24px -10px rgba(2, 6, 23, 0.42),
        inset 0 1px 0 rgba(255, 255, 255, 0.12);
    contain: layout style paint;
    color: #f1f5f9;
    transition:
        border-color 0.16s ease,
        transform 0.16s ease;

    &.is-clickable {
        cursor: pointer;

        &:hover {
            border-color: rgba(45, 212, 191, 0.44);
            transform: translateY(-1px);
        }
    }
}

html:not(.dark) .os-widget-card {
    background: rgba(255, 255, 255, 0.84);
    border-color: rgba(15, 23, 42, 0.1);
    box-shadow:
        0 10px 24px -10px rgba(15, 23, 42, 0.15),
        inset 0 1px 0 rgba(255, 255, 255, 0.85);
    color: #0f172a;
}

.os-widget-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    margin-bottom: 10px;
}

.os-widget-title-wrap {
    display: flex;
    align-items: center;
    gap: 7px;
    min-width: 0;
}

.os-live-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: #10b981;
    box-shadow: 0 0 8px rgba(16, 185, 129, 0.75);
    flex-shrink: 0;

    &.is-danger {
        background: #ef4444;
        box-shadow: 0 0 8px rgba(239, 68, 68, 0.8);
    }
}

.os-widget-title {
    font-size: 13px;
    font-weight: 600;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.os-widget-badge {
    font-size: 11px;
    padding: 2px 7px;
    border-radius: 999px;
    background: rgba(20, 184, 166, 0.16);
    color: #2dd4bf;

    &.is-warn {
        background: rgba(239, 68, 68, 0.16);
        color: #f87171;
    }
}

.os-cluster-summary {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 6px;
    margin-bottom: 10px;
}

.os-cluster-stat {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 6px 4px;
    border-radius: 8px;
    background: rgba(148, 163, 184, 0.12);

    span {
        font-size: 10px;
        opacity: 0.7;
    }

    strong {
        font-size: 13px;
        font-weight: 700;
        margin-top: 2px;
    }
}

.os-cluster-nodes {
    display: flex;
    flex-direction: column;
    gap: 5px;
}

.os-cluster-node-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    font-size: 11.5px;
}

.os-cluster-node-left {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
}

.os-node-status-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    flex-shrink: 0;

    &.is-ok {
        background: #10b981;
    }
    &.is-err {
        background: #ef4444;
    }
}

.os-cluster-node-name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-weight: 500;
}

.os-cluster-node-metrics {
    font-size: 11px;
    opacity: 0.78;
    flex-shrink: 0;
}

.os-cluster-alert-bar {
    margin-top: 9px;
    padding: 6px 9px;
    border-radius: 8px;
    background: rgba(239, 68, 68, 0.16);
    color: #fca5a5;
    font-size: 11.5px;
    font-weight: 500;
    display: flex;
    align-items: center;
    justify-content: space-between;
}

html:not(.dark) .os-cluster-alert-bar {
    color: #dc2626;
}

html:not(.dark) .os-widget-badge {
    color: #0f766e;
}

.os-widget-icon-btn {
    width: 24px;
    height: 24px;
    border: none;
    border-radius: 6px;
    background: transparent;
    color: inherit;
    opacity: 0.72;
    cursor: pointer;

    &:hover {
        opacity: 1;
        background: rgba(148, 163, 184, 0.18);
    }
}

.os-host-meta {
    display: flex;
    flex-direction: column;
    gap: 6px;
}

.os-meta-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    font-size: 12px;

    span {
        opacity: 0.7;
        flex-shrink: 0;
    }

    strong {
        font-weight: 500;
        text-align: right;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
    }
}

.os-gauges {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
}

.os-gauge {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
}

.os-gauge-svg {
    width: 78px;
    height: 78px;
    transform: rotate(-90deg);
}

.os-gauge-track {
    fill: none;
    stroke: rgba(148, 163, 184, 0.2);
    stroke-width: 6.5;
}

.os-gauge-fill {
    fill: none;
    stroke-width: 6.5;
    stroke-linecap: round;
    transition: stroke-dashoffset 0.5s ease;

    &.is-cpu {
        stroke: #14b8a6;
    }
    &.is-mem {
        stroke: #38bdf8;
    }
}

.os-gauge-center {
    position: absolute;
    top: 19px;
    display: flex;
    flex-direction: column;
    align-items: center;
    line-height: 1.1;

    strong {
        font-size: 15px;
    }

    span {
        font-size: 10px;
        opacity: 0.68;
    }
}

.os-gauge-sub {
    margin-top: 4px;
    font-size: 11px;
    opacity: 0.78;
    text-align: center;
}

.os-swap-bar {
    margin-top: 12px;
}

.os-bar-label {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 11.5px;
    margin-bottom: 4px;
}

.os-progress-track {
    height: 6px;
    border-radius: 999px;
    background: rgba(148, 163, 184, 0.22);
    overflow: hidden;
}

.os-progress-fill {
    height: 100%;
    border-radius: 999px;
    transition: width 0.45s ease;

    &.is-teal {
        background: linear-gradient(90deg, #14b8a6, #38bdf8);
    }
    &.is-amber {
        background: linear-gradient(90deg, #f59e0b, #fbbf24);
    }
    &.is-danger {
        background: linear-gradient(90deg, #ef4444, #f97316);
    }
}

.os-disk-list {
    display: flex;
    flex-direction: column;
    gap: 10px;
}

.os-disk-path {
    max-width: 190px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.os-disk-sub {
    margin-top: 3px;
    font-size: 10.5px;
    opacity: 0.66;
}

.os-net-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
}

.os-net-box {
    padding: 8px 10px;
    border-radius: 10px;
    background: rgba(148, 163, 184, 0.12);
    display: flex;
    flex-direction: column;
    gap: 2px;

    strong {
        font-size: 13px;
    }

    small {
        font-size: 10.5px;
        opacity: 0.68;
    }
}

.os-net-dir {
    font-size: 11px;
    font-weight: 600;

    &.is-up {
        color: #2dd4bf;
    }
    &.is-down {
        color: #38bdf8;
    }
}

html:not(.dark) .os-net-dir {
    &.is-up {
        color: #0d9488;
    }
    &.is-down {
        color: #0284c7;
    }
}

.os-quick-grid {
    margin-top: 10px;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 7px;
}

.os-quick-chip {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 7px 9px;
    border-radius: 9px;
    border: 1px solid rgba(148, 163, 184, 0.2);
    background: rgba(148, 163, 184, 0.08);
    color: inherit;
    font-size: 11.5px;
    cursor: pointer;
    transition:
        border-color 0.14s ease,
        background-color 0.14s ease;

    &:hover {
        border-color: rgba(45, 212, 191, 0.55);
        background: rgba(20, 184, 166, 0.16);
    }
}

.os-quick-label {
    opacity: 0.82;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

@media (max-width: 1024px) {
    .os-widgets {
        display: none;
    }
}
</style>
