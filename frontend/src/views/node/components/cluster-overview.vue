<template>
    <div class="cluster-overview" v-loading="loading">
        <div class="overview-toolbar mb-3">
            <div class="flex flex-wrap items-center gap-3">
                <el-button type="primary" icon="Refresh" :loading="collecting" @click="onCollectNow">
                    {{ $t('nodeMgr.collectNow') }}
                </el-button>
                <span v-if="overview?.lastSampledAt" class="text-xs text-gray-400">
                    {{ $t('nodeMgr.lastSampledAt') }}: {{ overview.lastSampledAt }}
                </span>
            </div>
            <el-alert
                v-if="overview && !overview.versionConsistent"
                type="warning"
                :closable="false"
                show-icon
                class="version-alert"
                :title="$t('nodeMgr.versionDriftTip', [overview.masterVersion || '-'])"
            />
        </div>

        <div class="kpi-grid mb-4">
            <el-card shadow="never" class="kpi-card">
                <div class="kpi-head">
                    <span class="kpi-label">{{ $t('nodeMgr.clusterOnlineRate') }}</span>
                    <el-tag
                        size="small"
                        :type="(overview?.unhealthyNodes || 0) > 0 ? 'danger' : 'success'"
                        effect="plain"
                    >
                        {{ overview?.healthyNodes || 0 }} / {{ overview?.totalNodes || 0 }}
                    </el-tag>
                </div>
                <div class="kpi-value">{{ onlineRate }}%</div>
                <el-progress
                    :percentage="onlineRate"
                    :show-text="false"
                    :stroke-width="6"
                    :status="(overview?.unhealthyNodes || 0) > 0 ? 'exception' : 'success'"
                />
            </el-card>

            <el-card shadow="never" class="kpi-card">
                <div class="kpi-head">
                    <span class="kpi-label">{{ $t('nodeMgr.clusterCpu') }}</span>
                    <span class="kpi-sub">{{ overview?.totalCPUCores || 0 }} Cores</span>
                </div>
                <div class="kpi-value">{{ formatPct(overview?.avgCPUPercent) }}%</div>
                <el-progress
                    :percentage="clampPct(overview?.avgCPUPercent)"
                    :show-text="false"
                    :stroke-width="6"
                    :color="usageColor(overview?.avgCPUPercent)"
                />
            </el-card>

            <el-card shadow="never" class="kpi-card">
                <div class="kpi-head">
                    <span class="kpi-label">{{ $t('nodeMgr.clusterMemory') }}</span>
                    <span class="kpi-sub">
                        {{ formatBytes(overview?.usedMemoryBytes) }} / {{ formatBytes(overview?.totalMemoryBytes) }}
                    </span>
                </div>
                <div class="kpi-value">{{ formatPct(overview?.memoryUsedPercent) }}%</div>
                <el-progress
                    :percentage="clampPct(overview?.memoryUsedPercent)"
                    :show-text="false"
                    :stroke-width="6"
                    :color="usageColor(overview?.memoryUsedPercent)"
                />
            </el-card>

            <el-card shadow="never" class="kpi-card">
                <div class="kpi-head">
                    <span class="kpi-label">{{ $t('nodeMgr.clusterDisk') }}</span>
                    <span class="kpi-sub">
                        {{ formatBytes(overview?.usedDiskBytes) }} / {{ formatBytes(overview?.totalDiskBytes) }}
                    </span>
                </div>
                <div class="kpi-value">{{ formatPct(overview?.diskUsedPercent) }}%</div>
                <el-progress
                    :percentage="clampPct(overview?.diskUsedPercent)"
                    :show-text="false"
                    :stroke-width="6"
                    :color="usageColor(overview?.diskUsedPercent)"
                />
            </el-card>

            <el-card shadow="never" class="kpi-card kpi-clickable" @click="emit('go-alerts')">
                <div class="kpi-head">
                    <span class="kpi-label">{{ $t('nodeMgr.activeAlerts') }}</span>
                    <el-tag size="small" :type="(overview?.activeAlerts || 0) > 0 ? 'danger' : 'info'" effect="plain">
                        {{ (overview?.activeAlerts || 0) > 0 ? $t('nodeMgr.eventStatusFiring') : 'OK' }}
                    </el-tag>
                </div>
                <div class="kpi-value" :class="(overview?.activeAlerts || 0) > 0 ? 'text-danger' : 'text-success'">
                    {{ overview?.activeAlerts || 0 }}
                </div>
                <div class="text-xs text-gray-400 mt-1">{{ $t('nodeMgr.tabAlerts') }} →</div>
            </el-card>
        </div>

        <el-card shadow="never" class="mb-4">
            <template #header>
                <div class="flex flex-wrap items-center justify-between gap-2">
                    <span class="section-title">{{ $t('nodeMgr.trendTitle') }}</span>
                    <div class="flex flex-wrap items-center gap-2">
                        <el-select v-model="selectedNode" size="small" class="w-44" @change="loadHistory">
                            <el-option :label="$t('nodeMgr.clusterAverage')" value="__cluster__" />
                            <el-option
                                v-for="n in overview?.nodes || []"
                                :key="n.nodeName"
                                :label="n.isLocal ? masterLabel : n.nodeName"
                                :value="n.nodeName"
                            />
                        </el-select>
                        <el-radio-group v-model="selectedHours" size="small" @change="loadHistory">
                            <el-radio-button :value="1">{{ $t('nodeMgr.range1h') }}</el-radio-button>
                            <el-radio-button :value="6">{{ $t('nodeMgr.range6h') }}</el-radio-button>
                            <el-radio-button :value="24">{{ $t('nodeMgr.range24h') }}</el-radio-button>
                            <el-radio-button :value="168">{{ $t('nodeMgr.range7d') }}</el-radio-button>
                        </el-radio-group>
                    </div>
                </div>
            </template>
            <div v-loading="historyLoading" class="chart-wrapper">
                <div v-show="historyPoints.length > 0" ref="chartRef" class="trend-chart" />
                <el-empty v-if="!historyLoading && historyPoints.length === 0" :description="$t('nodeMgr.noHistoryData')" />
            </div>
        </el-card>

        <el-card shadow="never">
            <template #header>
                <div class="flex items-center justify-between">
                    <span class="section-title">{{ $t('nodeMgr.realtimeMatrix') }}</span>
                    <span class="text-xs text-gray-400">{{ (overview?.nodes || []).length }} {{ $t('nodeMgr.totalNodes') }}</span>
                </div>
            </template>

            <el-table :data="sortedNodes" size="small" border>
                <el-table-column :label="$t('nodeMgr.nodeName')" min-width="170" show-overflow-tooltip>
                    <template #default="{ row }">
                        <div class="flex items-center gap-1.5">
                            <el-text type="primary" class="cursor-pointer font-medium" @click="emit('switch-node', row)">
                                {{ row.isLocal ? masterLabel : row.nodeName }}
                            </el-text>
                            <el-tag v-if="row.isLocal" size="small" type="info" effect="plain">
                                {{ $t('nodeMgr.localNode') }}
                            </el-tag>
                        </div>
                    </template>
                </el-table-column>

                <el-table-column :label="$t('commons.table.status')" width="110">
                    <template #default="{ row }">
                        <el-tooltip :disabled="!row.message" :content="row.message" placement="top">
                            <el-tag size="small" :type="row.status === 'Healthy' ? 'success' : 'danger'">
                                {{ row.status }}
                            </el-tag>
                        </el-tooltip>
                    </template>
                </el-table-column>

                <el-table-column label="CPU" min-width="145">
                    <template #default="{ row }">
                        <div class="metric-cell">
                            <el-progress
                                :percentage="clampPct(row.cpuUsedPercent)"
                                :stroke-width="6"
                                :show-text="false"
                                :color="usageColor(row.cpuUsedPercent)"
                                class="metric-bar"
                            />
                            <span class="metric-text">{{ formatPct(row.cpuUsedPercent) }}% ({{ row.cpuTotal || 0 }}C)</span>
                        </div>
                    </template>
                </el-table-column>

                <el-table-column :label="$t('monitor.memory')" min-width="155">
                    <template #default="{ row }">
                        <div class="metric-cell">
                            <el-progress
                                :percentage="clampPct(row.memoryUsedPercent)"
                                :stroke-width="6"
                                :show-text="false"
                                :color="usageColor(row.memoryUsedPercent)"
                                class="metric-bar"
                            />
                            <span class="metric-text">
                                {{ formatPct(row.memoryUsedPercent) }}% ({{ formatBytes(row.memoryTotal) }})
                            </span>
                        </div>
                    </template>
                </el-table-column>

                <el-table-column :label="$t('monitor.disk')" min-width="155">
                    <template #default="{ row }">
                        <div class="metric-cell">
                            <el-progress
                                :percentage="clampPct(row.diskUsedPercent)"
                                :stroke-width="6"
                                :show-text="false"
                                :color="usageColor(row.diskUsedPercent)"
                                class="metric-bar"
                            />
                            <span class="metric-text">
                                {{ formatPct(row.diskUsedPercent) }}% ({{ formatBytes(row.diskTotal) }})
                            </span>
                        </div>
                    </template>
                </el-table-column>

                <el-table-column :label="$t('nodeMgr.loadAvg')" width="115">
                    <template #default="{ row }">
                        <span class="font-mono text-xs">{{ row.load1?.toFixed(2) }} / {{ row.load5?.toFixed(2) }}</span>
                    </template>
                </el-table-column>

                <el-table-column :label="$t('nodeMgr.latency')" width="90">
                    <template #default="{ row }">
                        <span class="font-mono text-xs">{{ row.latencyMs }}ms</span>
                    </template>
                </el-table-column>

                <el-table-column :label="$t('nodeMgr.version')" width="110" show-overflow-tooltip>
                    <template #default="{ row }">
                        <el-tag
                            v-if="row.version"
                            size="small"
                            :type="
                                overview?.masterVersion && row.version !== overview.masterVersion ? 'warning' : 'info'
                            "
                            effect="plain"
                        >
                            {{ row.version }}
                        </el-tag>
                        <span v-else>-</span>
                    </template>
                </el-table-column>

                <el-table-column :label="$t('commons.table.operate')" width="110" fixed="right" align="center">
                    <template #default="{ row }">
                        <el-button link type="primary" size="small" @click="emit('switch-node', row)">
                            {{ $t('nodeMgr.switchTo') }}
                        </el-button>
                    </template>
                </el-table-column>
            </el-table>
        </el-card>
    </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import * as echarts from 'echarts';
import { getClusterOverview, getNodeMetricHistory, triggerNodeMonitorCollect } from '@/api/modules/node';
import type { NodeMgr } from '@/api/interface/node';
import { useGlobalStore } from '@/composables/useGlobalStore';
import i18n from '@/lang';
import { MsgSuccess } from '@/utils/message';

const emit = defineEmits<{
    (e: 'switch-node', node: NodeMgr.NodeRealtimeSnapshot): void;
    (e: 'go-alerts'): void;
    (e: 'alerts-updated', count: number): void;
}>();

const { globalStore, isDarkTheme } = useGlobalStore();
const loading = ref(false);
const collecting = ref(false);
const historyLoading = ref(false);
const overview = ref<NodeMgr.ClusterOverviewRes | null>(null);
const selectedNode = ref('__cluster__');
const selectedHours = ref(6);
const historyPoints = ref<NodeMgr.NodeMetricPoint[]>([]);

const chartRef = ref<HTMLElement | null>(null);
let chartInstance: echarts.ECharts | null = null;
let chartResizeObserver: ResizeObserver | null = null;
let autoRefreshTimer: ReturnType<typeof setInterval> | null = null;

const masterLabel = computed(() => globalStore.masterAlias || i18n.global.t('xpack.node.master'));

const onlineRate = computed(() => {
    const total = overview.value?.totalNodes || 0;
    if (total === 0) return 0;
    return Math.round(((overview.value?.healthyNodes || 0) * 100) / total);
});

const sortedNodes = computed(() => {
    const list = [...(overview.value?.nodes || [])];
    return list.sort((a, b) => {
        if (a.status !== b.status) return a.status === 'Healthy' ? 1 : -1;
        return (b.cpuUsedPercent || 0) - (a.cpuUsedPercent || 0);
    });
});

const clampPct = (val?: number) => {
    if (!val || Number.isNaN(val)) return 0;
    return Math.min(100, Math.max(0, Math.round(val)));
};

const formatPct = (val?: number) => {
    if (val === undefined || val === null || Number.isNaN(val)) return '0.0';
    return val.toFixed(1);
};

const usageColor = (val?: number) => {
    const n = val || 0;
    if (n >= 90) return '#ef4444';
    if (n >= 75) return '#f59e0b';
    return '#14b8a6';
};

const formatBytes = (bytes?: number) => {
    if (!bytes || bytes <= 0) return '0 B';
    const units = ['B', 'KB', 'MB', 'GB', 'TB'];
    let idx = 0;
    let v = bytes;
    while (v >= 1024 && idx < units.length - 1) {
        v /= 1024;
        idx++;
    }
    return `${v.toFixed(v >= 100 ? 0 : 1)} ${units[idx]}`;
};

const renderChart = async () => {
    await nextTick();
    if (!chartRef.value || historyPoints.value.length === 0) return;
    if (!chartInstance) {
        chartInstance = echarts.init(chartRef.value);
    }
    if (!chartResizeObserver && typeof ResizeObserver !== 'undefined') {
        chartResizeObserver = new ResizeObserver(() => {
            chartInstance?.resize();
        });
        chartResizeObserver.observe(chartRef.value);
    }
    const dark = Boolean(isDarkTheme.value);
    const axisTextColor = dark ? '#94a3b8' : '#64748b';
    const splitLineColor = dark ? 'rgba(148, 163, 184, 0.16)' : 'rgba(15, 23, 42, 0.08)';
    const axisLineColor = dark ? 'rgba(148, 163, 184, 0.25)' : 'rgba(15, 23, 42, 0.16)';
    const labels = historyPoints.value.map((p) => p.sampledAt);
    const cpuData = historyPoints.value.map((p) => p.cpuUsedPercent);
    const memData = historyPoints.value.map((p) => p.memoryUsedPercent);
    const diskData = historyPoints.value.map((p) => p.diskUsedPercent);

    chartInstance.setOption({
        tooltip: {
            trigger: 'axis',
            backgroundColor: dark ? 'rgba(15, 23, 42, 0.94)' : 'rgba(255, 255, 255, 0.96)',
            borderColor: dark ? 'rgba(148, 163, 184, 0.25)' : 'rgba(15, 23, 42, 0.12)',
            textStyle: { color: dark ? '#f1f5f9' : '#0f172a', fontSize: 12 },
            valueFormatter: (value: any) => `${value}%`,
        },
        legend: {
            top: 0,
            textStyle: { color: axisTextColor },
            data: ['CPU %', 'Memory %', 'Disk %'],
        },
        grid: {
            top: 34,
            left: 44,
            right: 20,
            bottom: 28,
        },
        xAxis: {
            type: 'category',
            boundaryGap: false,
            axisLine: { lineStyle: { color: axisLineColor } },
            axisLabel: { color: axisTextColor },
            data: labels,
        },
        yAxis: {
            type: 'value',
            min: 0,
            max: 100,
            axisLabel: {
                color: axisTextColor,
                formatter: '{value}%',
            },
            splitLine: { lineStyle: { color: splitLineColor } },
        },
        series: [
            {
                name: 'CPU %',
                type: 'line',
                smooth: true,
                showSymbol: false,
                itemStyle: { color: '#14b8a6' },
                areaStyle: { color: 'rgba(20, 184, 166, 0.12)' },
                data: cpuData,
            },
            {
                name: 'Memory %',
                type: 'line',
                smooth: true,
                showSymbol: false,
                itemStyle: { color: '#3b82f6' },
                areaStyle: { color: 'rgba(59, 130, 246, 0.10)' },
                data: memData,
            },
            {
                name: 'Disk %',
                type: 'line',
                smooth: true,
                showSymbol: false,
                itemStyle: { color: '#f59e0b' },
                data: diskData,
            },
        ],
    });
    chartInstance.resize();
};

watch(isDarkTheme, () => {
    if (historyPoints.value.length > 0) {
        renderChart();
    }
});

const loadOverview = async (silent = false) => {
    if (!silent) loading.value = true;
    try {
        const res = await getClusterOverview();
        overview.value = res.data;
        emit('alerts-updated', res.data?.activeAlerts || 0);
    } finally {
        if (!silent) loading.value = false;
    }
};

const loadHistory = async () => {
    historyLoading.value = true;
    try {
        const res = await getNodeMetricHistory({
            nodeName: selectedNode.value,
            hours: selectedHours.value,
        });
        historyPoints.value = res.data?.points || [];
        await renderChart();
    } finally {
        historyLoading.value = false;
    }
};

const onCollectNow = async () => {
    collecting.value = true;
    try {
        const res = await triggerNodeMonitorCollect();
        overview.value = res.data;
        emit('alerts-updated', res.data?.activeAlerts || 0);
        await loadHistory();
        MsgSuccess(i18n.global.t('nodeMgr.checkDone'));
    } finally {
        collecting.value = false;
    }
};

const handleResize = () => {
    chartInstance?.resize();
};

const refresh = async () => {
    await Promise.all([loadOverview(), loadHistory()]);
};

onMounted(async () => {
    await refresh();
    window.addEventListener('resize', handleResize);
    autoRefreshTimer = setInterval(() => {
        loadOverview(true);
    }, 30000);
});

onBeforeUnmount(() => {
    window.removeEventListener('resize', handleResize);
    if (chartResizeObserver) {
        chartResizeObserver.disconnect();
        chartResizeObserver = null;
    }
    if (autoRefreshTimer) {
        clearInterval(autoRefreshTimer);
        autoRefreshTimer = null;
    }
    if (chartInstance) {
        chartInstance.dispose();
        chartInstance = null;
    }
});

defineExpose({ refresh });
</script>

<style scoped lang="scss">
.overview-toolbar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
}

.version-alert {
    max-width: 560px;
}

.kpi-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(195px, 1fr));
    gap: 12px;
}

.kpi-card {
    border-radius: 8px;
}

.kpi-clickable {
    cursor: pointer;
    transition: border-color 0.2s ease;
    &:hover {
        border-color: var(--el-color-primary);
    }
}

.kpi-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    margin-bottom: 6px;
}

.kpi-label {
    font-size: 12px;
    color: var(--el-text-color-secondary);
}

.kpi-sub {
    font-size: 11px;
    color: var(--el-text-color-secondary);
}

.kpi-value {
    font-size: 22px;
    font-weight: 700;
    margin-bottom: 8px;
    color: var(--el-text-color-primary);
}

.section-title {
    font-size: 14px;
    font-weight: 600;
}

.chart-wrapper {
    min-height: 260px;
}

.trend-chart {
    width: 100%;
    height: 260px;
}

.metric-cell {
    display: flex;
    flex-direction: column;
    gap: 4px;
}

.metric-bar {
    width: 100%;
}

.metric-text {
    font-size: 11px;
    color: var(--el-text-color-secondary);
}

.text-success {
    color: var(--el-color-success);
}

.text-danger {
    color: var(--el-color-danger);
}
</style>
