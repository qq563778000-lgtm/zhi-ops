<template>
    <div>
        <LayoutContent v-loading="loading" :title="$t('nodeMgr.title')">
            <template #prompt>
                <el-alert type="info" :closable="false" class="mb-3">
                    <template #title>{{ $t('nodeMgr.subtitle') }}</template>
                </el-alert>
                <el-tabs v-model="activeTab" class="node-tabs" @tab-change="onTabChange">
                    <el-tab-pane :label="$t('nodeMgr.tabOverview')" name="overview" />
                    <el-tab-pane :label="$t('nodeMgr.tabNodes')" name="nodes" />
                    <el-tab-pane name="alerts">
                        <template #label>
                            <span class="flex items-center gap-1.5">
                                <span>{{ $t('nodeMgr.tabAlerts') }}</span>
                                <el-badge v-if="activeAlertsCount > 0" :value="activeAlertsCount" :max="99" />
                            </span>
                        </template>
                    </el-tab-pane>
                </el-tabs>
            </template>

            <template v-if="activeTab === 'nodes'" #leftToolBar>
                <el-button type="primary" icon="Plus" @click="onOpenOperate()">
                    {{ $t('nodeMgr.addNode') }}
                </el-button>
                <el-button icon="Document" @click="installDrawerRef?.acceptParams()">
                    {{ $t('nodeMgr.installGuide') }}
                </el-button>
                <el-button icon="CollectionTag" @click="onOpenGroupDialog()">
                    {{ $t('commons.table.group') }}
                </el-button>
                <el-button-group>
                    <el-button :loading="checkingAll" icon="Connection" @click="onCheckHealth()">
                        {{ $t('nodeMgr.checkAll') }}
                    </el-button>
                    <el-button icon="Upload" @click="onOpenRemoteUpgrade()">
                        {{ $t('nodeMgr.remoteUpgrade') }}
                    </el-button>
                    <el-button icon="Monitor" @click="onOpenBatchExec()">
                        {{ $t('nodeMgr.batchExec') }}
                    </el-button>
                    <el-button :disabled="selects.length === 0" icon="Delete" @click="onDelete(null)">
                        {{ $t('commons.button.delete') }}
                    </el-button>
                </el-button-group>
            </template>

            <template v-if="activeTab === 'nodes'" #rightToolBar>
                <el-select v-model="searchGroupID" clearable class="p-w-200" @change="search()">
                    <template #prefix>{{ $t('commons.table.group') }}</template>
                    <el-option v-for="g in groupOptions" :key="g.id" :label="g.name" :value="g.id" />
                </el-select>
                <el-select v-model="searchStatus" clearable class="p-w-200" @change="search()">
                    <template #prefix>{{ $t('commons.table.status') }}</template>
                    <el-option label="Healthy" value="Healthy" />
                    <el-option label="Unhealthy" value="Unhealthy" />
                </el-select>
                <TableSearch v-model:searchName="searchName" @search="search()" />
                <TableRefresh @search="search()" />
            </template>

            <template #main>
                <ClusterOverview
                    v-if="activeTab === 'overview'"
                    ref="overviewRef"
                    @switch-node="onSwitchFromSnapshot"
                    @go-alerts="activeTab = 'alerts'"
                    @alerts-updated="(n) => (activeAlertsCount = n)"
                />

                <AlertCenter
                    v-else-if="activeTab === 'alerts'"
                    ref="alertCenterRef"
                    @events-changed="onRefreshAlertBadge"
                />

                <template v-else>
                <div class="node-kpi-grid mb-4">
                    <el-card shadow="never" class="kpi-card">
                        <div class="kpi-label">{{ $t('nodeMgr.totalNodes') }}</div>
                        <div class="kpi-value">{{ paginationConfig.total }}</div>
                    </el-card>
                    <el-card shadow="never" class="kpi-card">
                        <div class="kpi-label">{{ $t('nodeMgr.healthyNodes') }}</div>
                        <div class="kpi-value text-success">{{ healthyCount }}</div>
                    </el-card>
                    <el-card shadow="never" class="kpi-card">
                        <div class="kpi-label">{{ $t('nodeMgr.unhealthyNodes') }}</div>
                        <div class="kpi-value text-danger">{{ unhealthyCount }}</div>
                    </el-card>
                    <el-card shadow="never" class="kpi-card">
                        <div class="kpi-label">{{ $t('nodeMgr.currentNode') }}</div>
                        <div class="kpi-value kpi-node">{{ currentDisplayName }}</div>
                    </el-card>
                </div>

                <ComplexTable
                    row-key="id"
                    :pagination-config="paginationConfig"
                    v-model:selects="selects"
                    @search="search"
                    :data="data"
                    :heightDiff="320"
                >
                    <el-table-column type="selection" :selectable="selectable" width="46" />
                    <el-table-column :label="$t('nodeMgr.nodeName')" min-width="180" prop="name" show-overflow-tooltip>
                        <template #default="{ row }">
                            <div class="flex items-center gap-1.5">
                                <el-button
                                    link
                                    size="small"
                                    @click="onToggleFavorite(row)"
                                    :icon="row.isFavorite ? 'StarFilled' : 'Star'"
                                    :class="row.isFavorite ? 'text-warning' : 'text-gray-400'"
                                />
                                <el-text type="primary" class="cursor-pointer font-medium" @click="onSwitchNode(row)">
                                    {{ row.isLocal ? masterLabel : row.name }}
                                </el-text>
                                <el-tag v-if="row.isLocal" size="small" effect="plain" type="info">
                                    {{ $t('nodeMgr.localNode') }}
                                </el-tag>
                                <el-tag v-if="isActiveNode(row)" size="small" type="success" effect="dark">
                                    {{ $t('nodeMgr.currentNode') }}
                                </el-tag>
                            </div>
                        </template>
                    </el-table-column>

                    <el-table-column :label="$t('commons.table.group')" min-width="110" prop="groupBelong">
                        <template #default="{ row }">
                            <span>{{ row.groupBelong || '-' }}</span>
                        </template>
                    </el-table-column>

                    <el-table-column :label="$t('nodeMgr.nodeAddr')" min-width="190" show-overflow-tooltip>
                        <template #default="{ row }">
                            <span v-if="row.isLocal">local</span>
                            <span v-else class="font-mono">{{ row.addr }}:{{ row.port }}</span>
                        </template>
                    </el-table-column>

                    <el-table-column :label="$t('nodeMgr.tlsBadge')" min-width="130">
                        <template #default="{ row }">
                            <span v-if="row.isLocal">-</span>
                            <el-tag v-else size="small" :type="tlsTagType(row.tlsVerifyMode)">
                                {{ row.tlsVerifyMode || 'fingerprint' }}
                            </el-tag>
                        </template>
                    </el-table-column>

                    <el-table-column :label="$t('commons.table.status')" min-width="120" prop="status">
                        <template #default="{ row }">
                            <el-tooltip :disabled="!row.message" :content="row.message" placement="top">
                                <Status :status="row.status === 'Healthy' ? 'enable' : 'error'" :msg="row.message" />
                            </el-tooltip>
                        </template>
                    </el-table-column>

                    <el-table-column :label="$t('nodeMgr.version')" min-width="120" prop="version" show-overflow-tooltip>
                        <template #default="{ row }">
                            <span>{{ row.version || '-' }}</span>
                        </template>
                    </el-table-column>

                    <el-table-column :label="$t('nodeMgr.hostOs')" min-width="160" show-overflow-tooltip>
                        <template #default="{ row }">
                            <span v-if="row.hostname || row.os">
                                {{ row.hostname || '-' }}
                                <span v-if="row.os" class="text-xs text-gray-400">
                                    ({{ row.os }}/{{ row.arch }})
                                </span>
                            </span>
                            <span v-else>-</span>
                        </template>
                    </el-table-column>

                    <el-table-column :label="$t('nodeMgr.realtimeResource')" min-width="195">
                        <template #default="{ row }">
                            <div v-if="row.cpuTotal || row.memoryTotal" class="text-xs font-mono leading-5">
                                <div>
                                    C {{ (row.cpuUsedPercent || 0).toFixed(1) }}% · M
                                    {{ (row.memoryUsedPercent || 0).toFixed(1) }}% · D
                                    {{ (row.diskUsedPercent || 0).toFixed(1) }}%
                                </div>
                                <div v-if="row.latencyMs" class="text-gray-400">{{ row.latencyMs }}ms</div>
                            </div>
                            <span v-else class="text-xs text-gray-400">-</span>
                        </template>
                    </el-table-column>

                    <el-table-column
                        :label="$t('commons.table.description')"
                        min-width="150"
                        prop="description"
                        show-overflow-tooltip
                    />

                    <fu-table-operations :buttons="buttons" :label="$t('commons.table.operate')" fixed="right" width="230" />
                </ComplexTable>
                </template>
            </template>
        </LayoutContent>

        <OperateDrawer ref="operateDrawerRef" @search="onNodesChanged" />
        <InstallDrawer ref="installDrawerRef" />
        <RemoteUpgradeDrawer ref="remoteUpgradeDrawerRef" @upgraded="onNodesChanged" />
        <BatchExecDrawer ref="batchExecDrawerRef" />
        <GroupDialog ref="groupDialogRef" @search="loadGroups" />
    </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { ElMessageBox } from 'element-plus';
import GroupDialog from '@/components/group/index.vue';
import OperateDrawer from './components/operate-drawer.vue';
import InstallDrawer from './components/install-drawer.vue';
import ClusterOverview from './components/cluster-overview.vue';
import AlertCenter from './components/alert-center.vue';
import RemoteUpgradeDrawer from './components/remote-upgrade-drawer.vue';
import BatchExecDrawer from './components/batch-exec-drawer.vue';
import {
    checkNodesHealth,
    deleteNodes,
    getClusterOverview,
    searchNodes,
    testNodeConnection,
    toggleNodeFavorite,
} from '@/api/modules/node';
import { getGroupList } from '@/api/modules/group';
import { NodeMgr } from '@/api/interface/node';
import { Group } from '@/api/interface/group';
import { GlobalStore } from '@/store';
import { DesktopStore } from '@/store/modules/desktop';
import { MsgError, MsgSuccess } from '@/utils/message';
import { useRoute, useRouter } from 'vue-router';
import bus from '@/global/bus';
import i18n from '@/lang';

const globalStore = GlobalStore();
const desktopStore = DesktopStore();
const router = useRouter();
const route = useRoute();

const activeTab = ref<'overview' | 'nodes' | 'alerts'>('overview');
const activeAlertsCount = ref(0);
const overviewRef = ref();
const alertCenterRef = ref();
const loading = ref(false);
const checkingAll = ref(false);
const data = ref<NodeMgr.NodeInfo[]>([]);
const selects = ref<NodeMgr.NodeInfo[]>([]);
const groupOptions = ref<Group.GroupInfo[]>([]);
const searchGroupID = ref<number | undefined>();
const searchStatus = ref<string>('');
const searchName = ref('');

const operateDrawerRef = ref();
const installDrawerRef = ref();
const remoteUpgradeDrawerRef = ref();
const batchExecDrawerRef = ref();
const groupDialogRef = ref();

const paginationConfig = reactive({
    cacheSizeKey: 'node-page-size',
    currentPage: 1,
    pageSize: Number(localStorage.getItem('node-page-size')) || 20,
    total: 0,
});

const masterLabel = computed(() => globalStore.masterAlias || i18n.global.t('xpack.node.master'));
const healthyCount = computed(() => data.value.filter((n) => n.status === 'Healthy').length);
const unhealthyCount = computed(() => data.value.filter((n) => n.status !== 'Healthy').length);
const currentDisplayName = computed(() => {
    if (!globalStore.currentNode || globalStore.currentNode === 'local') {
        return masterLabel.value;
    }
    return globalStore.currentNode;
});

const isActiveNode = (row: NodeMgr.NodeInfo) => {
    const cur = globalStore.currentNode || 'local';
    return row.isLocal ? cur === 'local' : cur === row.name;
};

const selectable = (row: NodeMgr.NodeInfo) => !row.isLocal;

const tlsTagType = (mode: string) => {
    if (mode === 'ca') return 'success';
    if (mode === 'skip') return 'warning';
    return 'primary';
};

const notifyNodeListChanged = () => {
    bus.emit('refreshNodes');
    if (window.top && window.top !== window) {
        window.top.postMessage({ type: 'zhiops:refresh-nodes' }, window.location.origin);
    }
};

const loadGroups = async () => {
    const res = await getGroupList('node');
    groupOptions.value = res.data || [];
};

const search = async () => {
    loading.value = true;
    try {
        const res = await searchNodes({
            page: paginationConfig.currentPage,
            pageSize: paginationConfig.pageSize,
            info: searchName.value || undefined,
            groupID: searchGroupID.value || 0,
            status: searchStatus.value || undefined,
        });
        data.value = res.data.items || [];
        paginationConfig.total = res.data.total || 0;
    } finally {
        loading.value = false;
    }
};

const onTabChange = (tab: string | number) => {
    if (tab === 'nodes') {
        search();
    } else if (tab === 'overview') {
        overviewRef.value?.refresh();
    } else if (tab === 'alerts') {
        alertCenterRef.value?.refresh();
    }
};

const onRefreshAlertBadge = async () => {
    try {
        const res = await getClusterOverview();
        activeAlertsCount.value = res.data?.activeAlerts || 0;
    } catch {
        // ignore
    }
};

const onSwitchFromSnapshot = async (snap: NodeMgr.NodeRealtimeSnapshot) => {
    await onSwitchNode({
        id: snap.nodeID,
        name: snap.nodeName,
        groupID: 0,
        groupBelong: snap.groupBelong,
        addr: snap.addr,
        port: snap.port,
        protocol: 'https',
        tlsVerifyMode: 'fingerprint',
        certFingerprint: '',
        hasCACert: false,
        hasClientCert: false,
        hasToken: true,
        status: snap.status,
        message: snap.message,
        version: snap.version,
        hostname: snap.hostname,
        os: snap.os,
        arch: snap.arch,
        isFavorite: false,
        isLocal: snap.isLocal,
        description: '',
        createdAt: '',
    });
};

const onNodesChanged = async () => {
    await search();
    notifyNodeListChanged();
};

const onOpenOperate = (node?: NodeMgr.NodeInfo) => {
    operateDrawerRef.value?.acceptParams({ node, groups: groupOptions.value });
};

const onOpenGroupDialog = () => {
    groupDialogRef.value?.acceptParams({ type: 'node', hideDefaultButton: true });
};

const onOpenRemoteUpgrade = () => {
    const ids = selects.value.filter((s) => !s.isLocal).map((s) => s.id);
    remoteUpgradeDrawerRef.value?.acceptParams(ids);
};

const onOpenBatchExec = () => {
    const names = selects.value.map((s) => (s.isLocal ? 'local' : s.name));
    batchExecDrawerRef.value?.acceptParams(data.value, names);
};

const onToggleFavorite = async (row: NodeMgr.NodeInfo) => {
    const next = !row.isFavorite;
    await toggleNodeFavorite(row.id, next);
    row.isFavorite = next;
    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
    notifyNodeListChanged();
};

const onSwitchNode = async (row: NodeMgr.NodeInfo) => {
    if (!row.isLocal && row.status !== 'Healthy') {
        try {
            await ElMessageBox.confirm(i18n.global.t('nodeMgr.offlineWarn'), i18n.global.t('nodeMgr.switchTo'), {
                type: 'warning',
            });
        } catch {
            return;
        }
    }
    const targetName = row.isLocal ? 'local' : row.name;
    globalStore.currentNode = targetName;
    globalStore.currentNodeAddr = row.isLocal ? '' : row.addr;
    MsgSuccess(i18n.global.t('nodeMgr.switchSuccess', [row.isLocal ? masterLabel.value : row.name]));
    notifyNodeListChanged();
    if (window.top && window.top !== window) {
        window.top.postMessage(
            {
                type: 'zhiops:switch-node',
                node: targetName,
                addr: globalStore.currentNodeAddr,
            },
            window.location.origin,
        );
    } else {
        desktopStore.reloadAllWindows();
        if (router.currentRoute.value.path !== '/') {
            globalStore.isOnSettingRouter = false;
        }
    }
};

const onTestSingle = async (row: NodeMgr.NodeInfo) => {
    loading.value = true;
    try {
        const res = await testNodeConnection({
            id: row.id,
            addr: row.addr,
            port: row.port,
            tlsVerifyMode: row.tlsVerifyMode,
            certFingerprint: row.certFingerprint,
        });
        if (res.data.reachable) {
            MsgSuccess(i18n.global.t('nodeMgr.probeSuccess', [res.data.hostname || row.addr, res.data.latencyMs]));
        } else {
            MsgError(res.data.message || i18n.global.t('nodeMgr.probeFailed'));
        }
        await onNodesChanged();
    } finally {
        loading.value = false;
    }
};

const onCheckHealth = async (ids?: number[]) => {
    checkingAll.value = true;
    try {
        const targetIds = ids || data.value.filter((d) => !d.isLocal).map((d) => d.id);
        await checkNodesHealth(targetIds);
        MsgSuccess(i18n.global.t('nodeMgr.checkDone'));
        await onNodesChanged();
    } finally {
        checkingAll.value = false;
    }
};

const onDelete = async (row: NodeMgr.NodeInfo | null) => {
    const targets = row ? [row] : selects.value;
    const ids = targets.map((s) => s.id);
    if (ids.length === 0) return;
    try {
        await ElMessageBox.confirm(
            i18n.global.t('nodeMgr.deleteConfirm', [ids.length]),
            i18n.global.t('commons.button.delete'),
            {
                type: 'warning',
            },
        );
    } catch {
        return;
    }
    await deleteNodes(ids);
    if (targets.some((item) => item.name === globalStore.currentNode)) {
        globalStore.currentNode = 'local';
        globalStore.currentNodeAddr = '';
    }
    MsgSuccess(i18n.global.t('commons.msg.deleteSuccess'));
    await onNodesChanged();
};

const buttons = [
    {
        label: i18n.global.t('nodeMgr.switchTo'),
        click: (row: NodeMgr.NodeInfo) => onSwitchNode(row),
    },
    {
        label: i18n.global.t('nodeMgr.checkNow'),
        disabled: (row: NodeMgr.NodeInfo) => row.isLocal,
        click: (row: NodeMgr.NodeInfo) => onTestSingle(row),
    },
    {
        label: i18n.global.t('commons.button.edit'),
        disabled: (row: NodeMgr.NodeInfo) => row.isLocal,
        click: (row: NodeMgr.NodeInfo) => onOpenOperate(row),
    },
    {
        label: i18n.global.t('commons.button.delete'),
        disabled: (row: NodeMgr.NodeInfo) => row.isLocal,
        click: (row: NodeMgr.NodeInfo) => onDelete(row),
    },
];

watch(
    () => route.query.tab,
    (rawTab) => {
        const queryTab = String(rawTab || '').trim();
        if ((queryTab === 'alerts' || queryTab === 'nodes' || queryTab === 'overview') && queryTab !== activeTab.value) {
            activeTab.value = queryTab;
            onTabChange(queryTab);
        }
    },
);

onMounted(async () => {
    const queryTab = String(route.query.tab || '').trim();
    if (queryTab === 'alerts' || queryTab === 'nodes' || queryTab === 'overview') {
        activeTab.value = queryTab;
    }
    await loadGroups();
    await search();
});
</script>

<style scoped lang="scss">
.node-kpi-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
    gap: 12px;
}

.kpi-card {
    border-radius: 8px;
}

.kpi-label {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    margin-bottom: 6px;
}

.kpi-value {
    font-size: 22px;
    font-weight: 700;
    color: var(--el-text-color-primary);
}

.kpi-node {
    font-size: 16px;
    line-height: 28px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.text-success {
    color: var(--el-color-success);
}

.text-danger {
    color: var(--el-color-danger);
}

.text-warning {
    color: var(--el-color-warning);
}

.font-mono {
    font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}
</style>
