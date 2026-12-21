<template>
    <DrawerPro
        v-model="drawerVisible"
        :header="$t('commons.button.upgrade')"
        :close-on-click-modal="!upgrading"
        :show-close="!upgrading"
        @close="handleClose"
        size="large"
    >
        <div v-if="upgradeInfo" class="upgrade-container">
            <el-descriptions :column="2" border size="small" class="mb-4">
                <el-descriptions-item :label="$t('setting.versionItem')">
                    <span>{{ upgradeInfo.currentVersion || '-' }}</span>
                    <el-tag v-if="upgradeInfo.currentSha256" size="small" type="info" class="ml-2 font-mono">
                        {{ shortSha(upgradeInfo.currentSha256) }}
                    </el-tag>
                </el-descriptions-item>
                <el-descriptions-item :label="$t('setting.upgradeTargetVersion')">
                    <span>{{ upgradeVersion || upgradeInfo.targetVersion || '-' }}</span>
                    <el-tag v-if="upgradeInfo.updateType === 'build'" size="small" type="warning" class="ml-2">
                        {{ $t('setting.upgradeNewBuild') }}
                    </el-tag>
                    <el-tag v-else-if="upgradeInfo.updateType === 'version'" size="small" type="danger" class="ml-2">
                        {{ $t('setting.upgradeNewVersion') }}
                    </el-tag>
                </el-descriptions-item>
                <el-descriptions-item :label="$t('setting.upgradeDeployMode')">
                    <span>{{ upgradeInfo.deployMode || '-' }}</span>
                    <el-tag
                        v-if="upgradeInfo.channel"
                        size="small"
                        :type="upgradeInfo.channel === 'edge' ? 'warning' : 'success'"
                        class="ml-2"
                    >
                        {{
                            upgradeInfo.channel === 'edge'
                                ? $t('setting.upgradeChannelEdge')
                                : $t('setting.upgradeChannelStable')
                        }}
                    </el-tag>
                </el-descriptions-item>
                <el-descriptions-item :label="$t('setting.upgradeTargetSha')">
                    <span class="font-mono text-xs">{{ shortSha(upgradeInfo.targetSha256) || '-' }}</span>
                </el-descriptions-item>
                <el-descriptions-item v-if="upgradeInfo.assetName" :label="$t('setting.upgradeAsset')" :span="2">
                    <span class="font-mono text-xs">{{ upgradeInfo.assetName }}</span>
                </el-descriptions-item>
                <el-descriptions-item v-if="upgradeInfo.releaseUpdatedAt" :label="$t('setting.upgradeUpdatedAt')" :span="2">
                    {{ upgradeInfo.releaseUpdatedAt }}
                </el-descriptions-item>
            </el-descriptions>

            <el-alert
                v-if="statusData"
                :type="alertType"
                :closable="false"
                show-icon
                class="mb-4"
                :title="statusData.message || statusData.state"
            >
                <template v-if="statusData.error">
                    <div class="text-xs mt-1 break-all">{{ statusData.error }}</div>
                </template>
                <template v-else-if="upgrading">
                    <div class="text-xs mt-1">{{ $t('setting.upgradeProgressTip') }}</div>
                </template>
            </el-alert>

            <div class="panel-MdEditor" v-loading="loading">
                <div class="default-theme">
                    <h2 class="inline-block">{{ $t('setting.upgradeNotes') }}</h2>
                </div>
                <MarkDownEditor :content="upgradeInfo.releaseNote || ''" />
            </div>
        </div>

        <template #footer>
            <span class="dialog-footer">
                <el-button :disabled="upgrading" @click="drawerVisible = false">
                    {{ $t('commons.button.cancel') }}
                </el-button>
                <el-button
                    v-if="!upgrading && upgradeInfo?.hasUpdate"
                    type="primary"
                    @click="onUpgrade"
                >
                    {{ $t('setting.upgradeNow') }}
                </el-button>
                <el-button v-else-if="upgrading" type="primary" loading>
                    {{ $t('setting.upgrading') }}
                </el-button>
            </span>
        </template>
    </DrawerPro>
</template>

<script setup lang="ts">
import MarkDownEditor from '@/components/mkdown-editor/index.vue';
import { getUpgradeStatus, loadReleaseNotes, upgrade } from '@/api/modules/setting';
import type { Setting } from '@/api/interface/setting';
import i18n from '@/lang';
import { MsgError, MsgSuccess, MsgWarning } from '@/utils/message';
import { computed, onBeforeUnmount, ref } from 'vue';
import { useGlobalStore } from '@/composables/useGlobalStore';
import { ElMessageBox } from 'element-plus';

const { isLoading, isOnRestart, hasNewVersion } = useGlobalStore();

const drawerVisible = ref(false);
const upgradeInfo = ref<Setting.UpgradeInfo | null>(null);
const loading = ref(false);
const upgradeVersion = ref('');
const upgrading = ref(false);
const statusData = ref<Setting.UpgradeStatusResp | null>(null);
let pollTimer: ReturnType<typeof setInterval> | null = null;
let transientFailures = 0;

const emit = defineEmits(['search']);

const shortSha = (sha?: string) => (sha ? sha.slice(0, 12) : '');

const alertType = computed(() => {
    switch (statusData.value?.state) {
        case 'succeeded':
            return 'success';
        case 'failed':
            return 'error';
        case 'rolled_back':
            return 'warning';
        default:
            return 'info';
    }
});

const stopPolling = () => {
    if (pollTimer) {
        clearInterval(pollTimer);
        pollTimer = null;
    }
};

const isActiveState = (state?: string) =>
    [
        'downloading',
        'staging',
        'backing_up',
        'stopping',
        'replacing',
        'restarting',
        'verifying',
    ].includes(state || '');

const pollStatus = async () => {
    try {
        const res = await getUpgradeStatus();
        transientFailures = 0;
        statusData.value = res.data;
        if (!isActiveState(res.data?.state)) {
            stopPolling();
            upgrading.value = false;
            isLoading.value = false;
            isOnRestart.value = false;
            if (res.data?.state === 'succeeded') {
                hasNewVersion.value = false;
                MsgSuccess(i18n.global.t('setting.upgradeSuccess'));
                emit('search');
                setTimeout(() => {
                    window.location.reload();
                }, 1200);
            } else if (res.data?.state === 'rolled_back') {
                MsgWarning(i18n.global.t('setting.upgradeRolledBack'));
            } else if (res.data?.state === 'failed') {
                MsgError(res.data.error || i18n.global.t('setting.upgradeFailed'));
            }
        }
    } catch {
        // Expected while zhiops-core is restarting during replacement.
        transientFailures++;
        if (transientFailures > 60) {
            stopPolling();
            upgrading.value = false;
            isLoading.value = false;
            isOnRestart.value = false;
            MsgError(i18n.global.t('setting.upgradeTimeout'));
        }
    }
};

const startPolling = () => {
    stopPolling();
    transientFailures = 0;
    pollTimer = setInterval(pollStatus, 2000);
};

interface DialogProps {
    upgradeInfo: Setting.UpgradeInfo;
    upgradeVersion: string;
}

const acceptParams = async (params: DialogProps): Promise<void> => {
    upgradeInfo.value = params.upgradeInfo;
    upgradeVersion.value = params.upgradeVersion;
    statusData.value = null;
    drawerVisible.value = true;
    if (!upgradeInfo.value.releaseNote && upgradeVersion.value) {
        loading.value = true;
        try {
            const res = await loadReleaseNotes(upgradeVersion.value);
            if (upgradeInfo.value) {
                upgradeInfo.value.releaseNote = res.data;
            }
        } finally {
            loading.value = false;
        }
    }
    try {
        const st = await getUpgradeStatus();
        if (isActiveState(st.data?.state)) {
            statusData.value = st.data;
            upgrading.value = true;
            startPolling();
        }
    } catch {
        // ignore
    }
};

const handleClose = () => {
    if (!upgrading.value) {
        stopPolling();
        drawerVisible.value = false;
    }
};

const onUpgrade = async () => {
    if (!upgradeInfo.value) return;
    ElMessageBox.confirm(i18n.global.t('setting.upgradeHelper'), i18n.global.t('commons.button.upgrade'), {
        confirmButtonText: i18n.global.t('commons.button.confirm'),
        cancelButtonText: i18n.global.t('commons.button.cancel'),
        type: 'warning',
    }).then(async () => {
        upgrading.value = true;
        isOnRestart.value = true;
        statusData.value = {
            state: 'downloading',
            step: 'downloading',
            message: i18n.global.t('setting.upgradeStarting'),
            logs: [],
        };
        try {
            await upgrade(upgradeVersion.value, upgradeInfo.value?.targetSha256);
            startPolling();
        } catch (err: any) {
            upgrading.value = false;
            isOnRestart.value = false;
            statusData.value = {
                state: 'failed',
                step: 'start',
                message: i18n.global.t('setting.upgradeFailed'),
                error: err?.message || String(err),
                logs: [],
            };
        }
    });
};

onBeforeUnmount(() => {
    stopPolling();
});

defineExpose({
    acceptParams,
});
</script>

<style lang="scss" scoped>
.upgrade-container {
    display: flex;
    flex-direction: column;
    height: 100%;
}
.panel-MdEditor {
    flex: 1;
    min-height: 240px;
    overflow: auto;
    :deep(.md-editor-preview) {
        font-size: 14px;
    }
    :deep(.default-theme h2) {
        color: var(--el-color-primary);
        margin: 8px 0;
        padding: 0;
        font-size: 15px;
    }
}
:deep(.md-editor-dark) {
    background-color: var(--panel-main-bg-color-9);
}
</style>
