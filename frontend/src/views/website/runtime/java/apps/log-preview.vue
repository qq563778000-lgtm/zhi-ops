<template>
    <DrawerPro v-model="open" :header="headerText" size="large">
        <template v-if="mode === 'log'">
            <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
                <div class="flex flex-wrap items-center gap-2">
                    <el-radio-group v-model="logSource" size="small" @change="fetchLogs">
                        <el-radio-button value="file">{{ $t('javaOps.fileLog') }}</el-radio-button>
                        <el-radio-button v-if="app?.deployMode === 'service'" value="journal">
                            systemd journalctl
                        </el-radio-button>
                    </el-radio-group>
                    <el-select v-model="logLines" size="small" class="w-28" @change="fetchLogs">
                        <el-option :value="100" label="100 lines" />
                        <el-option :value="300" label="300 lines" />
                        <el-option :value="500" label="500 lines" />
                        <el-option :value="1000" label="1000 lines" />
                    </el-select>
                    <el-input
                        v-model="logFilter"
                        size="small"
                        clearable
                        class="w-44"
                        :placeholder="$t('hostNginx.logFilterPlaceholder')"
                        @keyup.enter="fetchLogs"
                        @clear="fetchLogs"
                    />
                </div>
                <div class="flex flex-wrap items-center gap-2">
                    <el-switch v-model="autoTail" size="small" :active-text="$t('javaOps.autoTail')" />
                    <el-button
                        size="small"
                        type="primary"
                        plain
                        :disabled="!logContent"
                        @click="openAiDiagnose"
                    >
                        {{ $t('aiOps.diagnoseBtn') }}
                    </el-button>
                    <el-button size="small" @click="copyLog">{{ $t('commons.button.copy') }}</el-button>
                    <el-button size="small" @click="downloadLog">{{ $t('commons.button.download') }}</el-button>
                    <el-button size="small" :loading="loading" @click="fetchLogs">
                        {{ $t('commons.button.refresh') }}
                    </el-button>
                </div>
            </div>
            <div v-if="logPath" class="mb-2 text-xs text-gray-400">{{ logPath }}</div>
            <pre
                v-loading="loading"
                class="h-[70vh] overflow-auto rounded bg-slate-950 p-3 font-mono text-xs leading-relaxed text-slate-200 whitespace-pre-wrap break-all"
                >{{ logContent || $t('commons.msg.noneData') }}</pre
            >
        </template>

        <template v-else>
            <div class="mb-2 flex justify-end">
                <el-button size="small" @click="copyActiveScript">{{ $t('commons.button.copy') }}</el-button>
            </div>
            <el-tabs v-model="previewTab" v-loading="loading">
                <el-tab-pane v-if="previewData?.serviceUnit" :label="previewData.serviceName" name="unit">
                    <div class="mb-2 text-xs text-gray-400">{{ previewData.servicePath }}</div>
                    <CodemirrorPro :model-value="previewData.serviceUnit" mode="shell" :readonly="true" />
                </el-tab-pane>
                <el-tab-pane label="env.sh" name="env">
                    <CodemirrorPro :model-value="previewData?.envScript || ''" mode="shell" :readonly="true" />
                </el-tab-pane>
                <el-tab-pane v-if="previewData?.runScript" label="run.sh" name="run">
                    <CodemirrorPro :model-value="previewData.runScript" mode="shell" :readonly="true" />
                </el-tab-pane>
                <el-tab-pane label="start.sh" name="start">
                    <CodemirrorPro :model-value="previewData?.startScript || ''" mode="shell" :readonly="true" />
                </el-tab-pane>
                <el-tab-pane label="stop.sh" name="stop">
                    <CodemirrorPro :model-value="previewData?.stopScript || ''" mode="shell" :readonly="true" />
                </el-tab-pane>
                <el-tab-pane v-if="previewData?.statusInfo" label="Status" name="status">
                    <pre
                        class="max-h-[70vh] overflow-auto rounded bg-slate-950 p-3 font-mono text-xs text-slate-200 whitespace-pre-wrap"
                        >{{ previewData.statusInfo }}</pre
                    >
                </el-tab-pane>
            </el-tabs>
        </template>
        <AiOpsCopilot ref="copilotRef" />
    </DrawerPro>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { JavaOps } from '@/api/interface/java-ops';
import { getJavaAppLogs, previewJavaAppScripts } from '@/api/modules/java-ops';
import CodemirrorPro from '@/components/codemirror-pro/index.vue';
import AiOpsCopilot from '@/components/ai-ops-copilot/index.vue';
import { copyText } from '@/utils/clipboard';
import i18n from '@/lang';

const copilotRef = ref();
const open = ref(false);
const mode = ref<'log' | 'preview'>('log');
const loading = ref(false);
const app = ref<JavaOps.JavaAppInfo | null>(null);

const logSource = ref<'file' | 'journal'>('file');
const logLines = ref(300);
const logFilter = ref('');
const autoTail = ref(false);
const logPath = ref('');
const logContent = ref('');

let tailTimer: ReturnType<typeof setInterval> | null = null;

const previewTab = ref('env');
const previewData = ref<JavaOps.JavaAppScriptPreview | null>(null);

const headerText = computed(() =>
    mode.value === 'log'
        ? `${i18n.global.t('commons.button.log')} - ${app.value?.name || ''}`
        : `${i18n.global.t('javaOps.previewScripts')} - ${app.value?.name || ''}`,
);

const stopTailTimer = () => {
    if (tailTimer) {
        clearInterval(tailTimer);
        tailTimer = null;
    }
};

const openAiDiagnose = () => {
    copilotRef.value?.acceptParams({
        scene: 'java_log',
        title: `Java · ${app.value?.name || ''}`,
        context: logContent.value,
    });
};

watch([open, autoTail, mode], ([isOpen, tailOn, m]) => {
    stopTailTimer();
    if (isOpen && tailOn && m === 'log') {
        tailTimer = setInterval(() => {
            if (!loading.value) {
                void fetchLogs(true);
            }
        }, 3000);
    }
});

onBeforeUnmount(() => {
    stopTailTimer();
});

const openLogs = async (row: JavaOps.JavaAppInfo) => {
    app.value = row;
    mode.value = 'log';
    logSource.value = 'file';
    logFilter.value = '';
    autoTail.value = false;
    open.value = true;
    await fetchLogs();
};

const fetchLogs = async (silent = false) => {
    if (!app.value) return;
    if (!silent) loading.value = true;
    try {
        const res = await getJavaAppLogs(app.value.id, logSource.value, logLines.value, logFilter.value.trim());
        logPath.value = res.data?.path || '';
        logContent.value = res.data?.content || '';
    } finally {
        if (!silent) loading.value = false;
    }
};

const copyLog = () => {
    if (!logContent.value) return;
    copyText(logContent.value);
};

const downloadLog = () => {
    const content = logContent.value || '';
    const blob = new Blob([content], { type: 'text/plain;charset=utf-8' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `${app.value?.name || 'java-app'}-${logSource.value}.log`;
    a.click();
    URL.revokeObjectURL(url);
};

const openPreview = async (row: JavaOps.JavaAppInfo) => {
    app.value = row;
    mode.value = 'preview';
    autoTail.value = false;
    open.value = true;
    loading.value = true;
    try {
        const res = await previewJavaAppScripts(row.id);
        previewData.value = res.data;
        previewTab.value = res.data?.serviceUnit ? 'unit' : 'env';
    } finally {
        loading.value = false;
    }
};

const copyActiveScript = () => {
    if (!previewData.value) return;
    const map: Record<string, string> = {
        unit: previewData.value.serviceUnit,
        env: previewData.value.envScript,
        run: previewData.value.runScript,
        start: previewData.value.startScript,
        stop: previewData.value.stopScript,
        status: previewData.value.statusInfo,
    };
    const text = map[previewTab.value] || '';
    if (text) copyText(text);
};

defineExpose({ openLogs, openPreview });
</script>
