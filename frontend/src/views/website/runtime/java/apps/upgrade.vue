<template>
    <DrawerPro v-model="open" :header="`${$t('javaOps.upgradeAndRollback')} - ${app?.name || ''}`" size="large">
        <el-tabs v-model="activeTab">
            <el-tab-pane :label="$t('javaOps.publishUpgrade')" name="upgrade">
                <el-alert :title="$t('javaOps.upgradeBackupTip')" type="info" show-icon :closable="false" class="mb-3" />
                <el-alert
                    v-if="app?.appType === 'custom' && !app?.packagePath"
                    :title="$t('javaOps.customUpgradeWarning')"
                    type="warning"
                    show-icon
                    :closable="false"
                    class="mb-4"
                />

                <el-form
                    :model="upgradeForm"
                    :label-width="isMobile ? undefined : '150px'"
                    :label-position="isMobile ? 'top' : 'left'"
                >
                    <el-form-item :label="$t('javaOps.currentVersion')">
                        <el-tag>{{ app?.version || '-' }}</el-tag>
                        <span class="ml-2 text-xs text-gray-400">{{ app?.packagePath || '-' }}</span>
                    </el-form-item>

                    <el-form-item :label="$t('javaOps.sourceType')">
                        <el-radio-group v-model="sourceType" size="small">
                            <el-radio-button value="local">{{ $t('javaOps.sourceLocal') }}</el-radio-button>
                            <el-radio-button value="artifact">{{ $t('javaOps.sourceArtifactUrl') }}</el-radio-button>
                        </el-radio-group>
                    </el-form-item>

                    <el-form-item v-if="sourceType === 'local'" :label="$t('javaOps.newPackagePath')" required>
                        <el-input v-model="upgradeForm.packagePath" placeholder="/tmp/new-release.jar">
                            <template #append>
                                <el-button @click="pickNewPkg">
                                    <el-icon><FolderOpened /></el-icon>
                                </el-button>
                            </template>
                        </el-input>
                        <div class="mt-2 flex items-center gap-2">
                            <el-upload
                                :show-file-list="false"
                                :auto-upload="false"
                                accept=".jar,.war"
                                :on-change="handleUploadNewPkg"
                            >
                                <el-button size="small" :loading="uploading">
                                    {{ $t('javaOps.uploadNewPackage') }}
                                </el-button>
                            </el-upload>
                        </div>
                    </el-form-item>

                    <template v-else>
                        <el-form-item :label="$t('javaOps.artifactURL')" required>
                            <el-input
                                v-model="upgradeForm.artifactURL"
                                placeholder="https://nexus.example.com/repository/releases/app-1.0.1.jar"
                            />
                        </el-form-item>
                        <el-form-item :label="$t('javaOps.artifactAuthHeader')">
                            <el-input
                                v-model="upgradeForm.authHeader"
                                type="password"
                                show-password
                                placeholder="Bearer xxx / Basic xxx"
                            />
                        </el-form-item>
                        <el-form-item :label="$t('javaOps.artifactSha256')">
                            <el-input v-model="upgradeForm.expectedSha256" placeholder="64-char sha256 hex" />
                        </el-form-item>
                    </template>

                    <el-form-item :label="$t('javaOps.nginxDrainEnable')">
                        <el-switch v-model="enableNginxDrain" />
                    </el-form-item>

                    <template v-if="enableNginxDrain">
                        <el-form-item :label="$t('javaOps.nginxSitePath')">
                            <el-select
                                v-model="upgradeForm.nginxSitePath"
                                filterable
                                allow-create
                                clearable
                                class="w-full"
                                placeholder="/etc/nginx/conf.d/app.conf"
                            >
                                <el-option
                                    v-for="site in nginxSites"
                                    :key="site.filePath"
                                    :label="`${site.fileName} (${site.filePath})`"
                                    :value="site.filePath"
                                />
                            </el-select>
                        </el-form-item>
                        <el-form-item :label="$t('javaOps.nginxBackend')">
                            <div class="flex flex-wrap items-center gap-3 w-full">
                                <el-input
                                    v-model="upgradeForm.nginxBackend"
                                    class="flex-1 min-w-[160px]"
                                    placeholder="127.0.0.1:8080"
                                />
                                <span class="text-xs java-sub-text whitespace-nowrap">{{ $t('javaOps.drainSeconds') }}</span>
                                <el-input-number v-model="upgradeForm.drainSeconds" :min="0" :max="60" size="small" />
                            </div>
                        </el-form-item>
                    </template>

                    <el-form-item :label="$t('javaOps.newVersion')">
                        <el-input v-model="upgradeForm.version" placeholder="e.g. 1.0.1" />
                    </el-form-item>

                    <el-form-item :label="$t('javaOps.releaseNote')">
                        <el-input v-model="upgradeForm.note" placeholder="e.g. 修复订单并发问题" />
                    </el-form-item>

                    <el-form-item :label="$t('javaOps.healthCheck')">
                        <div class="flex flex-wrap items-center gap-4">
                            <el-switch v-model="upgradeForm.healthCheck" />
                            <div v-if="upgradeForm.healthCheck" class="flex flex-wrap items-center gap-2">
                                <span class="text-xs text-gray-500">{{ $t('javaOps.waitSeconds') }}</span>
                                <el-input-number v-model="upgradeForm.waitSeconds" :min="5" :max="300" size="small" />
                                <el-checkbox v-model="upgradeForm.autoRollback">
                                    {{ $t('javaOps.autoRollback') }}
                                </el-checkbox>
                                <el-tag size="small" type="info">{{ healthTargetLabel }}</el-tag>
                            </div>
                        </div>
                    </el-form-item>

                    <el-form-item :label="$t('javaOps.overrideConfig')">
                        <el-switch v-model="overrideConfig" />
                    </el-form-item>

                    <template v-if="overrideConfig">
                        <el-form-item :label="$t('javaOps.jvmOpts')">
                            <el-input v-model="upgradeForm.jvmOpts" />
                        </el-form-item>
                        <el-form-item :label="$t('javaOps.programArgs')">
                            <el-input v-model="upgradeForm.programArgs" />
                        </el-form-item>
                    </template>

                    <el-form-item>
                        <el-button type="primary" :loading="upgrading" @click="submitUpgrade">
                            {{ $t('javaOps.executeUpgrade') }}
                        </el-button>
                    </el-form-item>
                </el-form>
            </el-tab-pane>

            <el-tab-pane :label="`${$t('javaOps.backupHistory')} (${backups.length})`" name="backups">
                <div class="mb-3 flex items-center justify-between">
                    <el-checkbox v-model="restoreConfigOnRollback">
                        {{ $t('javaOps.restoreConfigOnRollback') }}
                    </el-checkbox>
                    <el-button size="small" @click="loadBackups">{{ $t('commons.button.refresh') }}</el-button>
                </div>

                <el-table v-loading="loadingBackups" :data="backups" border stripe>
                    <template #empty>
                        <el-empty :description="$t('commons.msg.noneData')" />
                    </template>
                    <el-table-column :label="$t('javaOps.backupId')" prop="backupID" width="175" />
                    <el-table-column :label="$t('app.version')" prop="version" width="100" />
                    <el-table-column :label="$t('javaOps.packageName')" prop="packageName" min-width="150" show-overflow-tooltip />
                    <el-table-column :label="$t('file.size')" width="95">
                        <template #default="{ row }">{{ formatSize(row.size) }}</template>
                    </el-table-column>
                    <el-table-column label="SHA256" min-width="140">
                        <template #default="{ row }">
                            <div v-if="row.sha256" class="flex items-center">
                                <el-tooltip :content="row.sha256" placement="top">
                                    <span class="font-mono text-xs">{{ row.sha256.slice(0, 12) }}</span>
                                </el-tooltip>
                                <CopyButton :content="row.sha256" />
                            </div>
                            <span v-else>-</span>
                        </template>
                    </el-table-column>
                    <el-table-column :label="$t('javaOps.releaseNote')" prop="note" min-width="130" show-overflow-tooltip />
                    <el-table-column :label="$t('commons.table.operate')" fixed="right" width="145">
                        <template #default="{ row }">
                            <el-button link type="primary" size="small" @click="handleRollback(row)">
                                {{ $t('javaOps.rollbackTo') }}
                            </el-button>
                            <el-button link type="danger" size="small" @click="handleDeleteBackup(row)">
                                {{ $t('commons.button.delete') }}
                            </el-button>
                        </template>
                    </el-table-column>
                </el-table>
            </el-tab-pane>

            <el-tab-pane :label="$t('javaOps.pipelineTab')" name="pipeline">
                <el-alert :title="$t('javaOps.pipelineTip')" type="info" show-icon :closable="false" class="mb-4" />

                <el-form
                    :model="pipelineForm"
                    :label-width="isMobile ? undefined : '160px'"
                    :label-position="isMobile ? 'top' : 'left'"
                    v-loading="loadingPipeline"
                >
                    <el-form-item :label="$t('javaOps.artifactURL')">
                        <el-input
                            v-model="pipelineForm.defaultArtifactURL"
                            placeholder="https://nexus.example.com/repository/releases/app-latest.jar"
                        />
                    </el-form-item>
                    <el-form-item :label="$t('javaOps.artifactAuthHeader')">
                        <el-input
                            v-model="pipelineForm.authHeader"
                            type="password"
                            show-password
                            :placeholder="pipelineHasAuth ? '****** (留空保持不变)' : 'Bearer xxx / Basic xxx'"
                        />
                    </el-form-item>
                    <el-form-item :label="$t('javaOps.nginxSitePath')">
                        <el-select
                            v-model="pipelineForm.nginxSitePath"
                            filterable
                            allow-create
                            clearable
                            class="w-full"
                            placeholder="/etc/nginx/conf.d/app.conf"
                        >
                            <el-option
                                v-for="site in nginxSites"
                                :key="site.filePath"
                                :label="`${site.fileName} (${site.filePath})`"
                                :value="site.filePath"
                            />
                        </el-select>
                    </el-form-item>
                    <el-form-item :label="$t('javaOps.nginxBackend')">
                        <div class="flex flex-wrap items-center gap-3 w-full">
                            <el-input
                                v-model="pipelineForm.nginxBackend"
                                class="flex-1 min-w-[160px]"
                                placeholder="127.0.0.1:8080"
                            />
                            <span class="text-xs java-sub-text whitespace-nowrap">{{ $t('javaOps.drainSeconds') }}</span>
                            <el-input-number v-model="pipelineForm.drainSeconds" :min="0" :max="60" size="small" />
                        </div>
                    </el-form-item>
                    <el-form-item :label="$t('javaOps.healthCheck')">
                        <div class="flex flex-wrap items-center gap-3">
                            <el-switch v-model="pipelineForm.healthCheck" />
                            <el-input-number v-model="pipelineForm.waitSeconds" :min="5" :max="300" size="small" />
                            <el-checkbox v-model="pipelineForm.autoRollback">{{ $t('javaOps.autoRollback') }}</el-checkbox>
                        </div>
                    </el-form-item>
                    <el-form-item v-if="pipelineMeta?.lastTriggeredAt" :label="$t('javaOps.pipelineLastRun')">
                        <el-tag :type="pipelineMeta.lastStatus === 'Success' ? 'success' : 'danger'" size="small">
                            {{ pipelineMeta.lastStatus }}
                        </el-tag>
                        <span class="ml-2 text-xs text-gray-400">{{ pipelineMeta.lastTriggeredAt }}</span>
                        <div v-if="pipelineMeta.lastMessage" class="text-xs text-gray-500 mt-1 break-all">
                            {{ pipelineMeta.lastMessage }}
                        </div>
                    </el-form-item>
                    <el-form-item>
                        <el-button type="primary" :loading="savingPipeline" @click="onSavePipeline">
                            {{ $t('javaOps.pipelineSave') }}
                        </el-button>
                        <el-button type="success" :loading="triggeringPipeline" @click="onTriggerPipeline">
                            {{ $t('javaOps.pipelineTriggerNow') }}
                        </el-button>
                    </el-form-item>
                </el-form>
            </el-tab-pane>
        </el-tabs>

        <FileList ref="fileListRef" @choose="(p: string) => (upgradeForm.packagePath = p)" />
    </DrawerPro>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue';
import { JavaOps } from '@/api/interface/java-ops';
import {
    deleteJavaAppBackup,
    getJavaAppPipeline,
    listJavaAppBackups,
    rollbackJavaApp,
    saveJavaAppPipeline,
    triggerJavaAppPipeline,
    upgradeJavaApp,
} from '@/api/modules/java-ops';
import { listHostNginxSites } from '@/api/modules/host-nginx';
import type { HostNginx } from '@/api/interface/host-nginx';
import { uploadFileData } from '@/api/modules/files';
import FileList from '@/components/file-list/index.vue';
import CopyButton from '@/components/copy-button/index.vue';
import { useGlobalStore } from '@/composables/useGlobalStore';
import { MsgError, MsgSuccess } from '@/utils/message';
import { ElMessageBox } from 'element-plus';
import i18n from '@/lang';

const { isMobile } = useGlobalStore();

const emit = defineEmits(['close']);
const open = ref(false);
const activeTab = ref<'upgrade' | 'backups' | 'pipeline'>('upgrade');
const sourceType = ref<'local' | 'artifact'>('local');
const enableNginxDrain = ref(false);
const nginxSites = ref<HostNginx.SiteItem[]>([]);
const app = ref<JavaOps.JavaAppInfo | null>(null);
const loadingPipeline = ref(false);
const savingPipeline = ref(false);
const triggeringPipeline = ref(false);
const pipelineHasAuth = ref(false);
const pipelineMeta = ref<JavaOps.JavaAppPipelineInfo | null>(null);

const healthTargetLabel = computed(() => {
    if (app.value?.healthCheckURL) return `HTTP: ${app.value.healthCheckURL}`;
    if (app.value?.port && app.value.port > 0) return `TCP: 127.0.0.1:${app.value.port}`;
    return i18n.global.t('javaOps.healthTargetProcess');
});

const uploading = ref(false);
const upgrading = ref(false);
const overrideConfig = ref(false);
const loadingBackups = ref(false);
const backups = ref<JavaOps.JavaAppBackupInfo[]>([]);
const restoreConfigOnRollback = ref(true);
const fileListRef = ref();

const upgradeForm = reactive({
    packagePath: '',
    artifactURL: '',
    authHeader: '',
    expectedSha256: '',
    version: '',
    note: '',
    jvmOpts: '',
    programArgs: '',
    healthCheck: true,
    waitSeconds: 45,
    autoRollback: true,
    nginxSitePath: '',
    nginxBackend: '',
    drainSeconds: 3,
});

const pipelineForm = reactive({
    enabled: true,
    defaultArtifactURL: '',
    authHeader: '',
    nginxSitePath: '',
    nginxBackend: '',
    drainSeconds: 3,
    healthCheck: true,
    waitSeconds: 45,
    autoRollback: true,
});

const loadNginxSites = async () => {
    try {
        const res = await listHostNginxSites();
        nginxSites.value = res.data || [];
    } catch {
        nginxSites.value = [];
    }
};

const loadPipeline = async () => {
    if (!app.value) return;
    loadingPipeline.value = true;
    try {
        const res = await getJavaAppPipeline(app.value.id);
        pipelineMeta.value = res.data;
        pipelineHasAuth.value = Boolean(res.data?.hasAuthHeader);
        Object.assign(pipelineForm, {
            enabled: Boolean(res.data?.enabled),
            defaultArtifactURL: res.data?.defaultArtifactURL || '',
            authHeader: '',
            nginxSitePath: res.data?.nginxSitePath || '',
            nginxBackend: res.data?.nginxBackend || (app.value.port > 0 ? `127.0.0.1:${app.value.port}` : ''),
            drainSeconds: res.data?.drainSeconds ?? 3,
            healthCheck: res.data?.healthCheck ?? true,
            waitSeconds: res.data?.waitSeconds || 45,
            autoRollback: res.data?.autoRollback ?? true,
        });
    } catch {
        pipelineMeta.value = null;
    } finally {
        loadingPipeline.value = false;
    }
};

const acceptParams = async (row: JavaOps.JavaAppInfo, initialTab: 'upgrade' | 'backups' | 'pipeline' = 'upgrade') => {
    app.value = row;
    activeTab.value = initialTab;
    sourceType.value = 'local';
    enableNginxDrain.value = false;
    overrideConfig.value = false;
    Object.assign(upgradeForm, {
        packagePath: '',
        artifactURL: '',
        authHeader: '',
        expectedSha256: '',
        version: '',
        note: '',
        jvmOpts: row.jvmOpts,
        programArgs: row.programArgs,
        healthCheck: true,
        waitSeconds: 45,
        autoRollback: true,
        nginxSitePath: '',
        nginxBackend: row.port > 0 ? `127.0.0.1:${row.port}` : '',
        drainSeconds: 3,
    });
    open.value = true;
    await Promise.all([loadBackups(), loadNginxSites(), loadPipeline()]);
};

const loadBackups = async () => {
    if (!app.value) return;
    loadingBackups.value = true;
    try {
        const res = await listJavaAppBackups(app.value.id);
        backups.value = res.data || [];
    } finally {
        loadingBackups.value = false;
    }
};

const pickNewPkg = () => {
    fileListRef.value.acceptParams({ path: app.value?.workDir || '/', dir: false });
};

const handleUploadNewPkg = async (uploadFile: any) => {
    if (!uploadFile?.raw || !app.value) return;
    uploading.value = true;
    try {
        const uploadDir = `${app.value.workDir}/releases/upload`;
        const fd = new FormData();
        fd.append('file', uploadFile.raw);
        fd.append('path', uploadDir);
        fd.append('overwrite', 'true');
        await uploadFileData(fd, { timeout: 0 });
        upgradeForm.packagePath = `${uploadDir}/${uploadFile.name}`;
        MsgSuccess(i18n.global.t('commons.msg.uploadSuccess'));
    } finally {
        uploading.value = false;
    }
};

const submitUpgrade = async () => {
    if (!app.value) return;
    if (sourceType.value === 'local' && !upgradeForm.packagePath.trim()) return;
    if (sourceType.value === 'artifact' && !upgradeForm.artifactURL.trim()) return;
    upgrading.value = true;
    try {
        await upgradeJavaApp({
            id: app.value.id,
            packagePath: sourceType.value === 'local' ? upgradeForm.packagePath.trim() : '',
            artifactURL: sourceType.value === 'artifact' ? upgradeForm.artifactURL.trim() : '',
            authHeader: sourceType.value === 'artifact' ? upgradeForm.authHeader.trim() : '',
            expectedSha256: sourceType.value === 'artifact' ? upgradeForm.expectedSha256.trim() : '',
            version: upgradeForm.version,
            note: upgradeForm.note,
            jvmOpts: overrideConfig.value ? upgradeForm.jvmOpts : undefined,
            programArgs: overrideConfig.value ? upgradeForm.programArgs : undefined,
            healthCheck: upgradeForm.healthCheck,
            waitSeconds: upgradeForm.waitSeconds,
            autoRollback: upgradeForm.autoRollback,
            nginxSitePath: enableNginxDrain.value ? upgradeForm.nginxSitePath.trim() : '',
            nginxBackend: enableNginxDrain.value ? upgradeForm.nginxBackend.trim() : '',
            drainSeconds: enableNginxDrain.value ? upgradeForm.drainSeconds : 0,
        });
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        await loadBackups();
        emit('close');
        open.value = false;
    } finally {
        upgrading.value = false;
    }
};

const onSavePipeline = async () => {
    if (!app.value) return;
    savingPipeline.value = true;
    try {
        await saveJavaAppPipeline({
            appID: app.value.id,
            enabled: pipelineForm.enabled,
            defaultArtifactURL: pipelineForm.defaultArtifactURL.trim(),
            authHeader: pipelineForm.authHeader.trim() || undefined,
            nginxSitePath: pipelineForm.nginxSitePath.trim(),
            nginxBackend: pipelineForm.nginxBackend.trim(),
            drainSeconds: pipelineForm.drainSeconds,
            healthCheck: pipelineForm.healthCheck,
            waitSeconds: pipelineForm.waitSeconds,
            autoRollback: pipelineForm.autoRollback,
        });
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        await loadPipeline();
    } finally {
        savingPipeline.value = false;
    }
};

const onTriggerPipeline = async () => {
    if (!app.value) return;
    const artifactURL = pipelineForm.defaultArtifactURL.trim() || pipelineMeta.value?.defaultArtifactURL || '';
    if (!artifactURL) {
        MsgError(i18n.global.t('commons.rule.requiredInput'));
        return;
    }
    triggeringPipeline.value = true;
    try {
        await triggerJavaAppPipeline({
            appID: app.value.id,
            artifactURL,
        });
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        await Promise.all([loadPipeline(), loadBackups()]);
        emit('close');
    } finally {
        triggeringPipeline.value = false;
    }
};

const handleRollback = async (bk: JavaOps.JavaAppBackupInfo) => {
    if (!app.value) return;
    try {
        await ElMessageBox.confirm(
            i18n.global.t('javaOps.rollbackConfirm', [bk.version || bk.backupID]),
            i18n.global.t('commons.msg.infoTitle'),
            { type: 'warning' },
        );
    } catch {
        return;
    }
    await rollbackJavaApp({
        id: app.value.id,
        backupID: bk.backupID,
        restoreConfig: restoreConfigOnRollback.value,
        restartAfter: true,
    });
    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
    emit('close');
    open.value = false;
};

const handleDeleteBackup = async (bk: JavaOps.JavaAppBackupInfo) => {
    if (!app.value) return;
    try {
        await ElMessageBox.confirm(i18n.global.t('commons.msg.delete'), i18n.global.t('commons.msg.infoTitle'), {
            type: 'warning',
        });
    } catch {
        return;
    }
    await deleteJavaAppBackup(app.value.id, bk.backupID);
    MsgSuccess(i18n.global.t('commons.msg.deleteSuccess'));
    await loadBackups();
};

const formatSize = (bytes: number) => {
    if (!bytes) return '0 B';
    const units = ['B', 'KB', 'MB', 'GB'];
    let i = 0;
    let val = bytes;
    while (val >= 1024 && i < units.length - 1) {
        val /= 1024;
        i++;
    }
    return `${val.toFixed(1)} ${units[i]}`;
};

defineExpose({ acceptParams });
</script>

<style scoped lang="scss">
.java-sub-text {
    color: var(--el-text-color-secondary);
}
</style>
