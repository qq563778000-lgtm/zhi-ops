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

                <el-form :model="upgradeForm" label-width="150px" label-position="left">
                    <el-form-item :label="$t('javaOps.currentVersion')">
                        <el-tag>{{ app?.version || '-' }}</el-tag>
                        <span class="ml-2 text-xs text-gray-400">{{ app?.packagePath || '-' }}</span>
                    </el-form-item>

                    <el-form-item :label="$t('javaOps.newPackagePath')" required>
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
        </el-tabs>

        <FileList ref="fileListRef" @choose="(p: string) => (upgradeForm.packagePath = p)" />
    </DrawerPro>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue';
import { JavaOps } from '@/api/interface/java-ops';
import { deleteJavaAppBackup, listJavaAppBackups, rollbackJavaApp, upgradeJavaApp } from '@/api/modules/java-ops';
import { uploadFileData } from '@/api/modules/files';
import FileList from '@/components/file-list/index.vue';
import CopyButton from '@/components/copy-button/index.vue';
import { MsgSuccess } from '@/utils/message';
import { ElMessageBox } from 'element-plus';
import i18n from '@/lang';

const emit = defineEmits(['close']);
const open = ref(false);
const activeTab = ref<'upgrade' | 'backups'>('upgrade');
const app = ref<JavaOps.JavaAppInfo | null>(null);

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
    version: '',
    note: '',
    jvmOpts: '',
    programArgs: '',
    healthCheck: true,
    waitSeconds: 45,
    autoRollback: true,
});

const acceptParams = async (row: JavaOps.JavaAppInfo, initialTab: 'upgrade' | 'backups' = 'upgrade') => {
    app.value = row;
    activeTab.value = initialTab;
    overrideConfig.value = false;
    Object.assign(upgradeForm, {
        packagePath: '',
        version: '',
        note: '',
        jvmOpts: row.jvmOpts,
        programArgs: row.programArgs,
        healthCheck: true,
        waitSeconds: 45,
        autoRollback: true,
    });
    open.value = true;
    await loadBackups();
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
    if (!app.value || !upgradeForm.packagePath) return;
    upgrading.value = true;
    try {
        await upgradeJavaApp({
            id: app.value.id,
            packagePath: upgradeForm.packagePath,
            version: upgradeForm.version,
            note: upgradeForm.note,
            jvmOpts: overrideConfig.value ? upgradeForm.jvmOpts : undefined,
            programArgs: overrideConfig.value ? upgradeForm.programArgs : undefined,
            healthCheck: upgradeForm.healthCheck,
            waitSeconds: upgradeForm.waitSeconds,
            autoRollback: upgradeForm.autoRollback,
        });
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        await loadBackups();
        emit('close');
        open.value = false;
    } finally {
        upgrading.value = false;
    }
};

const handleRollback = async (bk: JavaOps.JavaAppBackupInfo) => {
    if (!app.value) return;
    await ElMessageBox.confirm(
        i18n.global.t('javaOps.rollbackConfirm', [bk.version || bk.backupID]),
        i18n.global.t('commons.msg.infoTitle'),
        { type: 'warning' },
    );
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
    await ElMessageBox.confirm(i18n.global.t('commons.msg.delete'), i18n.global.t('commons.msg.infoTitle'), {
        type: 'warning',
    });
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
