<template>
    <DrawerPro
        v-model="open"
        :header="$t('nodeMgr.remoteUpgradeTitle')"
        size="large"
        @close="handleClose"
        :back="handleClose"
    >
        <div class="remote-upgrade" v-loading="loading">
            <el-alert type="info" :closable="false" show-icon class="mb-4">
                <template #title>{{ $t('nodeMgr.remoteUpgradeTip') }}</template>
            </el-alert>

            <el-form :model="form" label-position="top" size="small" class="config-grid mb-4">
                <el-form-item :label="$t('nodeMgr.upgradeMode')">
                    <el-radio-group v-model="form.mode">
                        <el-radio-button value="relay">{{ $t('nodeMgr.upgradeModeRelay') }}</el-radio-button>
                        <el-radio-button value="direct">{{ $t('nodeMgr.upgradeModeDirect') }}</el-radio-button>
                    </el-radio-group>
                </el-form-item>

                <el-form-item :label="$t('setting.upgradeChannel')">
                    <el-radio-group v-model="form.channel">
                        <el-radio-button value="stable">{{ $t('setting.upgradeChannelStable') }}</el-radio-button>
                        <el-radio-button value="edge">{{ $t('setting.upgradeChannelEdge') }}</el-radio-button>
                    </el-radio-group>
                </el-form-item>

                <el-form-item :label="$t('nodeMgr.upgradeTargetTag')">
                    <el-input v-model="form.version" placeholder="v2.1.0 / edge" clearable />
                </el-form-item>

                <el-form-item :label="$t('nodeMgr.upgradeConcurrency')">
                    <el-input-number v-model="form.concurrency" :min="1" :max="6" class="w-full" />
                </el-form-item>
            </el-form>

            <div class="flex flex-wrap items-center justify-between gap-2 mb-3">
                <div class="flex items-center gap-2">
                    <el-button
                        type="primary"
                        :disabled="selectedIds.length === 0"
                        :loading="submitting"
                        @click="onStartUpgrade"
                    >
                        {{ $t('nodeMgr.startBatchUpgrade') }} ({{ selectedIds.length }})
                    </el-button>
                    <el-button icon="Refresh" :loading="refreshing" @click="loadStatuses(false)">
                        {{ $t('commons.button.refresh') }}
                    </el-button>
                </div>
                <el-tag v-if="polling" type="warning" effect="plain" size="small">
                    {{ $t('setting.upgrading') }}...
                </el-tag>
            </div>

            <el-table
                v-if="rows.length > 0"
                ref="tableRef"
                :data="rows"
                row-key="nodeID"
                size="small"
                border
                @selection-change="onSelectionChange"
            >
                <el-table-column type="selection" width="44" />
                <el-table-column :label="$t('nodeMgr.nodeName')" min-width="140" show-overflow-tooltip>
                    <template #default="{ row }">
                        <div class="font-medium">{{ row.nodeName }}</div>
                        <div class="text-xs text-gray-400 font-mono">{{ row.addr }}:{{ row.port }}</div>
                    </template>
                </el-table-column>

                <el-table-column :label="$t('nodeMgr.hostOs')" width="110">
                    <template #default="{ row }">
                        <div class="text-xs font-mono">{{ row.arch || '-' }}</div>
                        <div v-if="row.deployMode" class="text-xs text-gray-400">{{ row.deployMode }}</div>
                    </template>
                </el-table-column>

                <el-table-column :label="$t('nodeMgr.version')" width="120">
                    <template #default="{ row }">
                        <div>{{ row.version || '-' }}</div>
                        <div v-if="row.targetVersion && row.targetVersion !== row.version" class="text-xs text-primary">
                            → {{ row.targetVersion }}
                        </div>
                    </template>
                </el-table-column>

                <el-table-column :label="$t('commons.table.status')" min-width="210">
                    <template #default="{ row }">
                        <div class="flex items-center gap-1.5">
                            <el-tag size="small" :type="stateTagType(row.state)">{{ row.state || 'idle' }}</el-tag>
                            <span class="text-xs truncate">{{ row.message || '-' }}</span>
                        </div>
                        <div v-if="row.error" class="text-xs text-danger mt-1 break-all">{{ row.error }}</div>
                    </template>
                </el-table-column>

                <el-table-column :label="$t('commons.table.operate')" width="110" align="center" fixed="right">
                    <template #default="{ row }">
                        <el-button
                            v-if="row.backups && row.backups.length > 0"
                            link
                            type="warning"
                            size="small"
                            @click="onRollback(row)"
                        >
                            {{ $t('nodeMgr.remoteRollback') }}
                        </el-button>
                        <span v-else class="text-xs text-gray-400">-</span>
                    </template>
                </el-table-column>
            </el-table>

            <el-empty v-else :description="$t('nodeMgr.noRemoteNodes')" />
        </div>

        <template #footer>
            <el-button @click="handleClose">{{ $t('commons.button.cancel') }}</el-button>
        </template>
    </DrawerPro>
</template>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, reactive, ref } from 'vue';
import { ElMessageBox } from 'element-plus';
import type { TableInstance } from 'element-plus';
import { batchUpgradeNodes, getNodesUpgradeStatus, rollbackRemoteNode } from '@/api/modules/node';
import type { NodeMgr } from '@/api/interface/node';
import { MsgSuccess } from '@/utils/message';
import i18n from '@/lang';

const emit = defineEmits<{
    (e: 'upgraded'): void;
}>();

const open = ref(false);
const loading = ref(false);
const refreshing = ref(false);
const submitting = ref(false);
const polling = ref(false);

const rows = ref<NodeMgr.RemoteNodeUpgradeStatus[]>([]);
const selectedIds = ref<number[]>([]);
const presetIds = ref<number[]>([]);
const tableRef = ref<TableInstance>();

const form = reactive<{
    mode: 'relay' | 'direct';
    channel: 'stable' | 'edge';
    version: string;
    concurrency: number;
}>({
    mode: 'relay',
    channel: 'stable',
    version: '',
    concurrency: 2,
});

let pollTimer: ReturnType<typeof setInterval> | null = null;
let pollTicks = 0;
let pollInFlight = false;

const ACTIVE_STATES = new Set([
    'downloading_master',
    'uploading',
    'dispatched',
    'downloading',
    'staging',
    'backing_up',
    'stopping',
    'replacing',
    'restarting',
    'verifying',
    'rollback',
]);

const stateTagType = (state?: string) => {
    switch (state) {
        case 'succeeded':
            return 'success';
        case 'failed':
        case 'unreachable':
            return 'danger';
        case 'rolled_back':
            return 'warning';
        case 'idle':
            return 'info';
        default:
            return 'primary';
    }
};

const stopPolling = () => {
    if (pollTimer) {
        clearInterval(pollTimer);
        pollTimer = null;
    }
    polling.value = false;
};

const startPolling = () => {
    stopPolling();
    pollTicks = 0;
    polling.value = true;
    pollTimer = setInterval(async () => {
        if (!open.value) {
            stopPolling();
            return;
        }
        if (pollInFlight) return;
        pollInFlight = true;
        pollTicks++;
        try {
            await loadStatuses(true);
            const anyActive = rows.value.some((r) => ACTIVE_STATES.has(r.state));
            if (!anyActive || pollTicks >= 90) {
                stopPolling();
                emit('upgraded');
            }
        } finally {
            pollInFlight = false;
        }
    }, 3000);
};

const onSelectionChange = (selection: NodeMgr.RemoteNodeUpgradeStatus[]) => {
    selectedIds.value = selection.map((s) => s.nodeID);
};

const restoreTableSelection = async (idsToSelect: number[]) => {
    await nextTick();
    if (!tableRef.value) return;
    const idSet = new Set(idsToSelect);
    for (const row of rows.value) {
        tableRef.value.toggleRowSelection(row, idSet.has(row.nodeID));
    }
};

const loadStatuses = async (silent = false) => {
    if (!silent) refreshing.value = true;
    try {
        const keepIds = presetIds.value.length > 0 ? [...presetIds.value] : [...selectedIds.value];
        const res = await getNodesUpgradeStatus([]);
        rows.value = res.data || [];
        presetIds.value = [];
        if (keepIds.length > 0) {
            await restoreTableSelection(keepIds);
        }
        if (rows.value.some((r) => ACTIVE_STATES.has(r.state)) && !polling.value) {
            startPolling();
        }
    } finally {
        if (!silent) refreshing.value = false;
    }
};

const acceptParams = async (ids: number[] = []) => {
    presetIds.value = ids;
    selectedIds.value = [...ids];
    open.value = true;
    loading.value = true;
    try {
        await loadStatuses(true);
    } finally {
        loading.value = false;
    }
};

const onStartUpgrade = async () => {
    if (selectedIds.value.length === 0) return;
    try {
        await ElMessageBox.confirm(
            i18n.global.t('nodeMgr.batchUpgradeConfirm', [selectedIds.value.length]),
            i18n.global.t('nodeMgr.remoteUpgrade'),
            { type: 'warning' },
        );
    } catch {
        return;
    }
    submitting.value = true;
    try {
        const res = await batchUpgradeNodes({
            ids: selectedIds.value,
            mode: form.mode,
            channel: form.channel,
            version: form.version.trim() || undefined,
            concurrency: form.concurrency,
        });
        MsgSuccess(
            i18n.global.t('nodeMgr.batchUpgradeStarted', [
                selectedIds.value.length,
                res.data?.targetVersion || form.channel,
            ]),
        );
        await loadStatuses(true);
        startPolling();
    } finally {
        submitting.value = false;
    }
};

const onRollback = async (row: NodeMgr.RemoteNodeUpgradeStatus) => {
    const latest = row.backups?.[0];
    if (!latest) return;
    try {
        await ElMessageBox.confirm(
            i18n.global.t('nodeMgr.remoteRollbackConfirm', [row.nodeName, latest.name]),
            i18n.global.t('nodeMgr.remoteRollback'),
            { type: 'warning' },
        );
    } catch {
        return;
    }
    await rollbackRemoteNode({
        nodeID: row.nodeID,
        backupDir: latest.path,
    });
    MsgSuccess(i18n.global.t('nodeMgr.remoteRollbackStarted', [row.nodeName]));
    await loadStatuses(true);
    startPolling();
};

const handleClose = () => {
    stopPolling();
    open.value = false;
};

onBeforeUnmount(() => {
    stopPolling();
});

defineExpose({ acceptParams });
</script>

<style scoped lang="scss">
.config-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
    gap: 8px 16px;
}

.text-primary {
    color: var(--el-color-primary);
}

.text-danger {
    color: var(--el-color-danger);
}
</style>
