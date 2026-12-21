<template>
    <DrawerPro
        v-model="open"
        :header="$t('nodeMgr.batchExecTitle')"
        size="large"
        @close="handleClose"
        :back="handleClose"
    >
        <div class="batch-exec">
            <el-alert type="info" :closable="false" show-icon class="mb-4">
                <template #title>{{ $t('nodeMgr.batchExecTip') }}</template>
            </el-alert>

            <el-form :model="form" label-position="top" size="small">
                <el-form-item :label="$t('nodeMgr.targetNodes')" required>
                    <div class="w-full flex flex-col gap-2">
                        <div class="flex items-center justify-between">
                            <el-checkbox
                                v-model="allSelected"
                                :indeterminate="isIndeterminate"
                                @change="onToggleSelectAll"
                            >
                                {{ $t('nodeMgr.selectAllNodes') }} ({{ form.nodeNames.length }}/{{ nodeOptions.length }})
                            </el-checkbox>
                        </div>
                        <el-select v-model="form.nodeNames" multiple filterable collapse-tags collapse-tags-tooltip class="w-full">
                            <el-option
                                v-for="item in nodeOptions"
                                :key="item.name"
                                :label="item.label"
                                :value="item.name"
                            />
                        </el-select>
                    </div>
                </el-form-item>

                <el-form-item :label="$t('nodeMgr.quickCommands')">
                    <div class="flex flex-wrap gap-1.5">
                        <el-button
                            v-for="preset in presets"
                            :key="preset.label"
                            size="small"
                            plain
                            @click="form.command = preset.cmd"
                        >
                            {{ preset.label }}
                        </el-button>
                    </div>
                </el-form-item>

                <el-form-item :label="$t('nodeMgr.shellCommand')" required>
                    <el-input
                        v-model="form.command"
                        type="textarea"
                        :rows="4"
                        class="font-mono"
                        :placeholder="$t('nodeMgr.shellCommandPlaceholder')"
                    />
                </el-form-item>

                <div class="exec-opts-grid">
                    <el-form-item :label="$t('nodeMgr.timeoutSec')">
                        <el-input-number v-model="form.timeoutSec" :min="5" :max="300" class="w-full" />
                    </el-form-item>
                    <el-form-item :label="$t('nodeMgr.upgradeConcurrency')">
                        <el-input-number v-model="form.concurrency" :min="1" :max="10" class="w-full" />
                    </el-form-item>
                    <el-form-item :label="$t('nodeMgr.workDir')">
                        <el-input v-model="form.workDir" placeholder="/opt" clearable />
                    </el-form-item>
                </div>
            </el-form>

            <div class="mb-4">
                <el-button
                    type="primary"
                    icon="VideoPlay"
                    :loading="running"
                    :disabled="form.nodeNames.length === 0 || !form.command.trim()"
                    @click="onExecute"
                >
                    {{ $t('nodeMgr.runBatchExec') }}
                </el-button>
            </div>

            <div v-if="execRes" class="exec-results">
                <div class="flex items-center justify-between mb-2">
                    <span class="font-medium text-sm">
                        {{ $t('nodeMgr.execSummary', [execRes.total, execRes.succeeded, execRes.failed]) }}
                    </span>
                </div>

                <el-collapse v-model="expandedNames">
                    <el-collapse-item v-for="item in execRes.results" :key="item.nodeName" :name="item.nodeName">
                        <template #title>
                            <div class="flex items-center gap-2 w-full pr-3">
                                <el-tag size="small" :type="item.success ? 'success' : 'danger'">
                                    {{ item.success ? 'OK' : `ERR (${item.exitCode})` }}
                                </el-tag>
                                <span class="font-medium">{{ displayNodeName(item.nodeName) }}</span>
                                <span class="text-xs text-gray-400 font-mono">{{ item.durationMs }}ms</span>
                                <el-tag v-if="item.timedOut" size="small" type="warning" effect="plain">
                                    {{ $t('nodeMgr.execTimedOut') }}
                                </el-tag>
                                <el-tag v-if="item.truncated" size="small" type="info" effect="plain">
                                    {{ $t('nodeMgr.execTruncated') }}
                                </el-tag>
                            </div>
                        </template>

                        <div class="terminal-box">
                            <div v-if="item.error" class="terminal-err mb-2">{{ item.error }}</div>
                            <pre v-if="item.stdout" class="terminal-out">{{ item.stdout }}</pre>
                            <pre v-if="item.stderr" class="terminal-err">{{ item.stderr }}</pre>
                            <div v-if="!item.error && !item.stdout && !item.stderr" class="text-xs text-gray-400">
                                (empty output)
                            </div>
                        </div>
                    </el-collapse-item>
                </el-collapse>
            </div>
        </div>

        <template #footer>
            <el-button @click="handleClose">{{ $t('commons.button.cancel') }}</el-button>
        </template>
    </DrawerPro>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue';
import { batchExecNodes } from '@/api/modules/node';
import type { NodeMgr } from '@/api/interface/node';
import { GlobalStore } from '@/store';
import i18n from '@/lang';

interface NodeChoice {
    name: string;
    label: string;
}

const globalStore = GlobalStore();
const open = ref(false);
const running = ref(false);
const nodeOptions = ref<NodeChoice[]>([]);
const execRes = ref<NodeMgr.BatchExecNodesRes | null>(null);
const expandedNames = ref<string[]>([]);

const form = reactive({
    nodeNames: [] as string[],
    command: '',
    timeoutSec: 60,
    concurrency: 5,
    workDir: '',
});

const presets = [
    { label: '磁盘 df -h', cmd: 'df -h' },
    { label: '内存 free -h', cmd: 'free -h' },
    { label: '负载 uptime', cmd: 'uptime' },
    { label: 'Agent 状态', cmd: 'systemctl is-active zhiops-agent && zhiops-agent version 2>/dev/null || true' },
    { label: 'Docker 容器', cmd: 'docker ps --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"' },
];

const masterLabel = computed(() => globalStore.masterAlias || i18n.global.t('xpack.node.master'));

const allSelected = computed({
    get: () => nodeOptions.value.length > 0 && form.nodeNames.length === nodeOptions.value.length,
    set: () => {},
});

const isIndeterminate = computed(
    () => form.nodeNames.length > 0 && form.nodeNames.length < nodeOptions.value.length,
);

const displayNodeName = (name: string) => (name === 'local' ? masterLabel.value : name);

const onToggleSelectAll = (val: string | number | boolean) => {
    form.nodeNames = val ? nodeOptions.value.map((n) => n.name) : [];
};

const acceptParams = (nodes: NodeMgr.NodeInfo[], preselectedNames: string[] = []) => {
    const opts: NodeChoice[] = [{ name: 'local', label: `${masterLabel.value} (local)` }];
    for (const n of nodes) {
        if (n.isLocal || n.name === 'local') continue;
        opts.push({ name: n.name, label: `${n.name} (${n.addr}:${n.port})` });
    }
    nodeOptions.value = opts;
    form.nodeNames = preselectedNames.length > 0 ? [...preselectedNames] : opts.map((o) => o.name);
    execRes.value = null;
    expandedNames.value = [];
    open.value = true;
};

const onExecute = async () => {
    if (form.nodeNames.length === 0 || !form.command.trim()) return;
    running.value = true;
    try {
        const res = await batchExecNodes({
            nodeNames: form.nodeNames,
            command: form.command.trim(),
            timeoutSec: form.timeoutSec,
            workDir: form.workDir.trim() || undefined,
            concurrency: form.concurrency,
        });
        execRes.value = res.data;
        expandedNames.value = (res.data?.results || []).map((r) => r.nodeName);
    } finally {
        running.value = false;
    }
};

const handleClose = () => {
    open.value = false;
};

defineExpose({ acceptParams });
</script>

<style scoped lang="scss">
.exec-opts-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
    gap: 8px 16px;
}

.terminal-box {
    background: #0f172a;
    color: #e2e8f0;
    border-radius: 6px;
    padding: 10px 12px;
    font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
    font-size: 12px;
    line-height: 1.5;
    max-height: 320px;
    overflow: auto;
}

.terminal-out {
    margin: 0;
    white-space: pre-wrap;
    word-break: break-all;
}

.terminal-err {
    margin: 0;
    color: #f87171;
    white-space: pre-wrap;
    word-break: break-all;
}
</style>
