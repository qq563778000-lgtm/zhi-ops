<template>
    <div class="alert-center" v-loading="loading">
        <el-card shadow="never" class="mb-4">
            <template #header>
                <div class="flex items-center justify-between">
                    <span class="section-title">{{ $t('nodeMgr.monitorPolicy') }}</span>
                    <el-button type="primary" size="small" :loading="savingPolicy" @click="onSavePolicy">
                        {{ $t('commons.button.save') }}
                    </el-button>
                </div>
            </template>

            <el-form :model="policy" label-position="top" size="small" class="policy-grid">
                <el-form-item :label="$t('nodeMgr.enableMonitor')">
                    <el-switch v-model="policy.enabled" />
                </el-form-item>
                <el-form-item :label="$t('nodeMgr.intervalSec')">
                    <el-input-number v-model="policy.intervalSec" :min="15" :max="300" :step="5" class="w-full" />
                </el-form-item>
                <el-form-item :label="$t('nodeMgr.retentionDays')">
                    <el-input-number v-model="policy.retentionDays" :min="1" :max="90" class="w-full" />
                </el-form-item>
                <el-form-item :label="$t('nodeMgr.offlineFailCount')">
                    <el-input-number v-model="policy.offlineFailCount" :min="1" :max="10" class="w-full" />
                </el-form-item>
                <el-form-item :label="$t('nodeMgr.cpuThreshold')">
                    <el-input-number v-model="policy.cpuThreshold" :min="0" :max="100" class="w-full" />
                </el-form-item>
                <el-form-item :label="$t('nodeMgr.memoryThreshold')">
                    <el-input-number v-model="policy.memoryThreshold" :min="0" :max="100" class="w-full" />
                </el-form-item>
                <el-form-item :label="$t('nodeMgr.diskThreshold')">
                    <el-input-number v-model="policy.diskThreshold" :min="0" :max="100" class="w-full" />
                </el-form-item>
                <el-form-item :label="$t('nodeMgr.cooldownMinutes')">
                    <el-input-number v-model="policy.cooldownMinutes" :min="1" :max="1440" class="w-full" />
                </el-form-item>
            </el-form>
        </el-card>

        <el-card shadow="never" class="mb-4">
            <template #header>
                <div class="flex flex-wrap items-center justify-between gap-2">
                    <span class="section-title">{{ $t('nodeMgr.alertChannels') }}</span>
                    <el-button type="primary" size="small" icon="Plus" @click="openChannelDialog()">
                        {{ $t('nodeMgr.addChannel') }}
                    </el-button>
                </div>
            </template>

            <el-table :data="channels" size="small" border>
                <el-table-column prop="name" :label="$t('nodeMgr.channelName')" min-width="140" />
                <el-table-column prop="type" :label="$t('nodeMgr.channelType')" width="140">
                    <template #default="{ row }">
                        <el-tag size="small" effect="plain">{{ channelTypeLabel(row.type) }}</el-tag>
                    </template>
                </el-table-column>
                <el-table-column prop="endpoint" :label="$t('nodeMgr.channelEndpoint')" min-width="240" show-overflow-tooltip />
                <el-table-column :label="$t('commons.table.status')" width="90" align="center">
                    <template #default="{ row }">
                        <el-switch v-model="row.enabled" size="small" @change="onToggleChannel(row)" />
                    </template>
                </el-table-column>
                <el-table-column prop="description" :label="$t('commons.table.description')" min-width="140" show-overflow-tooltip />
                <el-table-column :label="$t('commons.table.operate')" width="190" align="center" fixed="right">
                    <template #default="{ row }">
                        <el-button link type="success" size="small" @click="onTestChannel(row)">
                            {{ $t('nodeMgr.channelTest') }}
                        </el-button>
                        <el-button link type="primary" size="small" @click="openChannelDialog(row)">
                            {{ $t('commons.button.edit') }}
                        </el-button>
                        <el-button link type="danger" size="small" @click="onDeleteChannel(row)">
                            {{ $t('commons.button.delete') }}
                        </el-button>
                    </template>
                </el-table-column>
            </el-table>
        </el-card>

        <el-card shadow="never">
            <template #header>
                <div class="flex flex-wrap items-center justify-between gap-2">
                    <span class="section-title">{{ $t('nodeMgr.alertEvents') }}</span>
                    <div class="flex flex-wrap items-center gap-2">
                        <el-select v-model="eventFilter.status" clearable size="small" class="w-32" @change="onFilterEvents">
                            <el-option :label="$t('nodeMgr.eventStatusFiring')" value="firing" />
                            <el-option :label="$t('nodeMgr.eventStatusResolved')" value="resolved" />
                        </el-select>
                        <el-select v-model="eventFilter.eventType" clearable size="small" class="w-36" @change="onFilterEvents">
                            <el-option :label="$t('nodeMgr.eventOffline')" value="offline" />
                            <el-option :label="$t('nodeMgr.eventRecovered')" value="recovered" />
                            <el-option :label="$t('nodeMgr.eventCpuHigh')" value="cpu_high" />
                            <el-option :label="$t('nodeMgr.eventMemHigh')" value="memory_high" />
                            <el-option :label="$t('nodeMgr.eventDiskHigh')" value="disk_high" />
                        </el-select>
                        <el-button size="small" @click="onAckAll">{{ $t('nodeMgr.ackAll') }}</el-button>
                        <el-button size="small" type="danger" plain @click="onCleanEvents">
                            {{ $t('nodeMgr.cleanEvents') }}
                        </el-button>
                        <el-button size="small" icon="Refresh" @click="loadEvents" />
                    </div>
                </div>
            </template>

            <el-table :data="events" size="small" border>
                <el-table-column prop="firedAt" :label="$t('commons.table.date')" width="160" />
                <el-table-column prop="nodeName" :label="$t('nodeMgr.nodeName')" width="130" />
                <el-table-column :label="$t('commons.table.type')" width="110">
                    <template #default="{ row }">
                        <el-tag size="small" :type="severityTagType(row.severity)">
                            {{ eventTypeLabel(row.eventType) }}
                        </el-tag>
                    </template>
                </el-table-column>
                <el-table-column prop="title" :label="$t('commons.table.title')" min-width="200" show-overflow-tooltip />
                <el-table-column prop="message" :label="$t('commons.table.description')" min-width="200" show-overflow-tooltip />
                <el-table-column :label="$t('commons.table.status')" width="100" align="center">
                    <template #default="{ row }">
                        <el-tag size="small" :type="row.status === 'firing' ? 'danger' : 'success'" effect="plain">
                            {{ row.status === 'firing' ? $t('nodeMgr.eventStatusFiring') : $t('nodeMgr.eventStatusResolved') }}
                        </el-tag>
                    </template>
                </el-table-column>
                <el-table-column :label="$t('nodeMgr.notified')" width="95" align="center">
                    <template #default="{ row }">
                        <el-tooltip :disabled="!row.notifyError" :content="row.notifyError" placement="top">
                            <el-tag size="small" :type="row.notified ? 'success' : 'info'" effect="plain">
                                {{ row.notified ? $t('nodeMgr.notified') : $t('nodeMgr.notNotified') }}
                            </el-tag>
                        </el-tooltip>
                    </template>
                </el-table-column>
                <el-table-column :label="$t('commons.table.operate')" width="150" align="center" fixed="right">
                    <template #default="{ row }">
                        <el-button link type="success" size="small" @click="onDiagnoseEvent(row)">
                            {{ $t('aiOps.diagnoseShort') }}
                        </el-button>
                        <el-button v-if="!row.acknowledged" link type="primary" size="small" @click="onAckOne(row.id)">
                            {{ $t('nodeMgr.ackSelected') }}
                        </el-button>
                        <span v-else class="text-xs text-gray-400 ml-1">{{ $t('nodeMgr.acked') }}</span>
                    </template>
                </el-table-column>
            </el-table>

            <div class="flex justify-end mt-3">
                <el-pagination
                    v-model:current-page="eventPage.page"
                    v-model:page-size="eventPage.pageSize"
                    :total="eventPage.total"
                    layout="total, prev, pager, next"
                    size="small"
                    @current-change="loadEvents"
                />
            </div>
        </el-card>

        <el-dialog
            v-model="channelDialogVisible"
            :title="editingChannelId ? $t('nodeMgr.editChannel') : $t('nodeMgr.addChannel')"
            width="520px"
            destroy-on-close
        >
            <el-form :model="channelForm" label-position="top">
                <el-form-item :label="$t('nodeMgr.channelName')" required>
                    <el-input v-model="channelForm.name" maxlength="64" />
                </el-form-item>
                <el-form-item :label="$t('nodeMgr.channelType')" required>
                    <el-radio-group v-model="channelForm.type">
                        <el-radio-button value="feishu">{{ $t('nodeMgr.channelTypeFeishu') }}</el-radio-button>
                        <el-radio-button value="wecom">{{ $t('nodeMgr.channelTypeWecom') }}</el-radio-button>
                        <el-radio-button value="dingtalk">{{ $t('nodeMgr.channelTypeDingtalk') }}</el-radio-button>
                        <el-radio-button value="webhook">{{ $t('nodeMgr.channelTypeWebhook') }}</el-radio-button>
                    </el-radio-group>
                </el-form-item>
                <el-form-item :label="$t('nodeMgr.channelEndpoint')" required>
                    <el-input v-model="channelForm.endpoint" placeholder="https://..." />
                </el-form-item>
                <el-form-item :label="$t('nodeMgr.channelSecret')">
                    <el-input
                        v-model="channelForm.secret"
                        type="password"
                        show-password
                        :placeholder="editingChannelId ? $t('nodeMgr.channelSecretKeep') : ''"
                    />
                </el-form-item>
                <el-form-item :label="$t('commons.table.description')">
                    <el-input v-model="channelForm.description" />
                </el-form-item>
                <el-form-item :label="$t('commons.table.status')">
                    <el-switch v-model="channelForm.enabled" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="channelDialogVisible = false">{{ $t('commons.button.cancel') }}</el-button>
                <el-button :loading="testingChannel" @click="onTestChannelDraft">
                    {{ $t('nodeMgr.channelTest') }}
                </el-button>
                <el-button type="primary" :loading="savingChannel" @click="onSaveChannel">
                    {{ $t('commons.button.confirm') }}
                </el-button>
            </template>
        </el-dialog>
        <AiOpsCopilot ref="copilotRef" />
    </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue';
import { ElMessageBox } from 'element-plus';
import AiOpsCopilot from '@/components/ai-ops-copilot/index.vue';
import {
    ackNodeAlertEvents,
    cleanNodeAlertEvents,
    createNodeAlertChannel,
    deleteNodeAlertChannels,
    getNodeMonitorConfig,
    listNodeAlertChannels,
    searchNodeAlertEvents,
    testNodeAlertChannel,
    updateNodeAlertChannel,
    updateNodeMonitorConfig,
} from '@/api/modules/node';
import type { NodeMgr } from '@/api/interface/node';
import { MsgError, MsgSuccess } from '@/utils/message';
import i18n from '@/lang';

const emit = defineEmits<{
    (e: 'events-changed'): void;
}>();

const loading = ref(false);
const copilotRef = ref();
const savingPolicy = ref(false);
const savingChannel = ref(false);
const testingChannel = ref(false);

const policy = reactive<NodeMgr.NodeMonitorConfig>({
    enabled: true,
    intervalSec: 30,
    retentionDays: 7,
    offlineFailCount: 2,
    cpuThreshold: 90,
    memoryThreshold: 90,
    diskThreshold: 90,
    cooldownMinutes: 15,
});

const channels = ref<NodeMgr.NodeAlertChannelInfo[]>([]);
const events = ref<NodeMgr.NodeAlertEventInfo[]>([]);
const eventFilter = reactive({
    status: '',
    eventType: '',
});
const eventPage = reactive({
    page: 1,
    pageSize: 15,
    total: 0,
});

const channelDialogVisible = ref(false);
const editingChannelId = ref<number | null>(null);
const channelForm = reactive<{
    name: string;
    type: NodeMgr.AlertChannelType;
    enabled: boolean;
    endpoint: string;
    secret: string;
    description: string;
}>({
    name: '',
    type: 'feishu',
    enabled: true,
    endpoint: '',
    secret: '',
    description: '',
});

const channelTypeLabel = (type: string) => {
    const map: Record<string, string> = {
        feishu: i18n.global.t('nodeMgr.channelTypeFeishu'),
        wecom: i18n.global.t('nodeMgr.channelTypeWecom'),
        dingtalk: i18n.global.t('nodeMgr.channelTypeDingtalk'),
        webhook: i18n.global.t('nodeMgr.channelTypeWebhook'),
    };
    return map[type] || type;
};

const eventTypeLabel = (eventType: string) => {
    const map: Record<string, string> = {
        offline: i18n.global.t('nodeMgr.eventOffline'),
        recovered: i18n.global.t('nodeMgr.eventRecovered'),
        cpu_high: i18n.global.t('nodeMgr.eventCpuHigh'),
        memory_high: i18n.global.t('nodeMgr.eventMemHigh'),
        disk_high: i18n.global.t('nodeMgr.eventDiskHigh'),
    };
    return map[eventType] || eventType;
};

const severityTagType = (sev: string) => {
    if (sev === 'critical') return 'danger';
    if (sev === 'warning') return 'warning';
    return 'success';
};

const loadPolicy = async () => {
    const res = await getNodeMonitorConfig();
    if (res.data) {
        Object.assign(policy, res.data);
    }
};

const loadChannels = async () => {
    const res = await listNodeAlertChannels();
    channels.value = res.data || [];
};

const loadEvents = async () => {
    const res = await searchNodeAlertEvents({
        page: eventPage.page,
        pageSize: eventPage.pageSize,
        status: eventFilter.status || undefined,
        eventType: eventFilter.eventType || undefined,
    });
    events.value = res.data?.items || [];
    eventPage.total = res.data?.total || 0;
};

const onFilterEvents = async () => {
    eventPage.page = 1;
    await loadEvents();
};

const refresh = async () => {
    loading.value = true;
    try {
        await Promise.all([loadPolicy(), loadChannels(), loadEvents()]);
    } finally {
        loading.value = false;
    }
};

const onSavePolicy = async () => {
    savingPolicy.value = true;
    try {
        await updateNodeMonitorConfig({ ...policy });
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
    } finally {
        savingPolicy.value = false;
    }
};

const openChannelDialog = (row?: NodeMgr.NodeAlertChannelInfo) => {
    if (row) {
        editingChannelId.value = row.id;
        channelForm.name = row.name;
        channelForm.type = row.type;
        channelForm.enabled = row.enabled;
        channelForm.endpoint = row.endpoint;
        channelForm.secret = '';
        channelForm.description = row.description;
    } else {
        editingChannelId.value = null;
        channelForm.name = '';
        channelForm.type = 'feishu';
        channelForm.enabled = true;
        channelForm.endpoint = '';
        channelForm.secret = '';
        channelForm.description = '';
    }
    channelDialogVisible.value = true;
};

const onSaveChannel = async () => {
    if (!channelForm.name.trim() || !channelForm.endpoint.trim()) {
        MsgError(i18n.global.t('commons.rule.requiredInput'));
        return;
    }
    savingChannel.value = true;
    try {
        if (editingChannelId.value) {
            await updateNodeAlertChannel({
                id: editingChannelId.value,
                name: channelForm.name.trim(),
                type: channelForm.type,
                enabled: channelForm.enabled,
                endpoint: channelForm.endpoint.trim(),
                secret: channelForm.secret.trim() || undefined,
                description: channelForm.description.trim(),
            });
        } else {
            await createNodeAlertChannel({
                name: channelForm.name.trim(),
                type: channelForm.type,
                enabled: channelForm.enabled,
                endpoint: channelForm.endpoint.trim(),
                secret: channelForm.secret.trim() || undefined,
                description: channelForm.description.trim(),
            });
        }
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        channelDialogVisible.value = false;
        await loadChannels();
    } finally {
        savingChannel.value = false;
    }
};

const onToggleChannel = async (row: NodeMgr.NodeAlertChannelInfo) => {
    try {
        await updateNodeAlertChannel({
            id: row.id,
            name: row.name,
            type: row.type,
            enabled: row.enabled,
            endpoint: row.endpoint,
            description: row.description,
        });
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
    } catch {
        row.enabled = !row.enabled;
    }
};

const onTestChannel = async (row: NodeMgr.NodeAlertChannelInfo) => {
    await testNodeAlertChannel({ id: row.id });
    MsgSuccess(i18n.global.t('nodeMgr.channelTestSuccess'));
};

const onTestChannelDraft = async () => {
    if (!channelForm.endpoint.trim()) {
        MsgError(i18n.global.t('commons.rule.requiredInput'));
        return;
    }
    testingChannel.value = true;
    try {
        await testNodeAlertChannel({
            id: editingChannelId.value || undefined,
            type: channelForm.type,
            endpoint: channelForm.endpoint.trim(),
            secret: channelForm.secret.trim() || undefined,
        });
        MsgSuccess(i18n.global.t('nodeMgr.channelTestSuccess'));
    } finally {
        testingChannel.value = false;
    }
};

const onDeleteChannel = async (row: NodeMgr.NodeAlertChannelInfo) => {
    try {
        await ElMessageBox.confirm(i18n.global.t('commons.msg.delete'), i18n.global.t('commons.button.delete'), {
            type: 'warning',
        });
    } catch {
        return;
    }
    await deleteNodeAlertChannels([row.id]);
    MsgSuccess(i18n.global.t('commons.msg.deleteSuccess'));
    await loadChannels();
};

const onAckOne = async (id: number) => {
    await ackNodeAlertEvents([id]);
    await loadEvents();
    emit('events-changed');
};

const onDiagnoseEvent = (row: NodeMgr.NodeAlertEventInfo) => {
    const ctx = [
        `节点: ${row.nodeName}`,
        `事件类型: ${row.eventType}`,
        `严重级别: ${row.severity}`,
        `状态: ${row.status}`,
        `触发时间: ${row.firedAt}`,
        `告警标题: ${row.title}`,
        `详情信息: ${row.message}`,
    ].join('\n');
    copilotRef.value?.acceptParams({
        scene: 'cluster_alert',
        title: `${row.nodeName} · ${eventTypeLabel(row.eventType)}`,
        context: ctx,
    });
};

const onAckAll = async () => {
    await ackNodeAlertEvents([]);
    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
    await loadEvents();
    emit('events-changed');
};

const onCleanEvents = async () => {
    try {
        await ElMessageBox.confirm(i18n.global.t('nodeMgr.cleanEventsConfirm'), i18n.global.t('nodeMgr.cleanEvents'), {
            type: 'warning',
        });
    } catch {
        return;
    }
    await cleanNodeAlertEvents();
    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
    eventPage.page = 1;
    await loadEvents();
    emit('events-changed');
};

onMounted(() => {
    refresh();
});

defineExpose({ refresh });
</script>

<style scoped lang="scss">
.section-title {
    font-size: 14px;
    font-weight: 600;
}

.policy-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(190px, 1fr));
    gap: 12px 16px;
}
</style>
