<template>
    <div v-loading="loading" class="space-y-4">
        <!-- Global JAVA_HOME & System Profile Card -->
        <el-card shadow="never">
            <template #header>
                <div class="flex flex-wrap items-center justify-between gap-2">
                    <div class="flex items-center gap-2">
                        <span class="font-semibold">{{ $t('javaOps.globalEnvTitle') }}</span>
                        <el-tag v-if="globalEnv.activeVersion" type="success" size="small">
                            {{ globalEnv.activeVersion }}
                        </el-tag>
                        <el-tag v-else type="info" size="small">{{ $t('javaOps.notConfigured') }}</el-tag>
                    </div>
                    <div class="flex items-center gap-2">
                        <el-button size="small" @click="loadAll">{{ $t('commons.button.refresh') }}</el-button>
                        <el-button type="primary" size="small" :loading="savingGlobal" @click="saveGlobalEnv">
                            {{ $t('javaOps.saveGlobalEnv') }}
                        </el-button>
                    </div>
                </div>
            </template>

            <el-alert
                v-if="globalEnv.pathWarning"
                :title="globalEnv.pathWarning"
                type="warning"
                show-icon
                :closable="false"
                class="mb-4"
            />

            <el-form :model="globalForm" label-width="150px" label-position="left">
                <el-row :gutter="20">
                    <el-col :xs="24" :md="12">
                        <el-form-item :label="$t('javaOps.defaultJdk')">
                            <el-select
                                v-model="globalForm.defaultJdkID"
                                clearable
                                class="w-full"
                                :placeholder="$t('javaOps.selectRegisteredJdk')"
                                @change="onSelectGlobalJdk"
                            >
                                <el-option
                                    v-for="item in envs"
                                    :key="item.id"
                                    :label="`${item.name} (JDK ${item.majorVersion || item.version})`"
                                    :value="item.id"
                                />
                            </el-select>
                        </el-form-item>
                    </el-col>
                    <el-col :xs="24" :md="12">
                        <el-form-item label="JAVA_HOME">
                            <el-input v-model="globalForm.javaHome" placeholder="/opt/jdk/temurin-17">
                                <template #append>
                                    <el-button @click="pickDir('global')">
                                        <el-icon><FolderOpened /></el-icon>
                                    </el-button>
                                </template>
                            </el-input>
                        </el-form-item>
                    </el-col>
                </el-row>

                <el-row :gutter="20">
                    <el-col :xs="24" :md="12">
                        <el-form-item :label="$t('javaOps.profileFile')">
                            <el-input :model-value="globalEnv.profilePath || '/etc/profile.d/zhiops-java.sh'" disabled />
                            <div v-if="globalEnv.activeJavaBin" class="mt-1 flex items-center gap-1 text-xs text-gray-400">
                                <span>java: {{ globalEnv.activeJavaBin }}</span>
                                <CopyButton :content="globalEnv.activeJavaBin" />
                            </div>
                        </el-form-item>
                    </el-col>
                    <el-col :xs="24" :md="12">
                        <el-form-item :label="$t('javaOps.writeSystemProfile')">
                            <el-switch v-model="globalForm.applyProfile" />
                            <span class="ml-2 text-xs text-gray-400">source /etc/profile.d/zhiops-java.sh</span>
                        </el-form-item>
                    </el-col>
                </el-row>

                <el-form-item :label="$t('javaOps.globalEnvVars')">
                    <div class="w-full space-y-2">
                        <div v-for="(ev, idx) in globalForm.envVars" :key="idx" class="flex items-center gap-2">
                            <el-input v-model="ev.key" placeholder="KEY (e.g. JAVA_TOOL_OPTIONS)" class="w-60" />
                            <span>=</span>
                            <el-input v-model="ev.value" placeholder="VALUE (e.g. -Dfile.encoding=UTF-8)" class="flex-1" />
                            <el-button link type="danger" @click="globalForm.envVars.splice(idx, 1)">
                                {{ $t('commons.button.delete') }}
                            </el-button>
                        </div>
                        <el-button size="small" @click="globalForm.envVars.push({ key: '', value: '' })">
                            + {{ $t('javaOps.addEnvVar') }}
                        </el-button>
                    </div>
                </el-form-item>
            </el-form>

            <el-collapse v-if="globalEnv.profileContent" class="mt-3">
                <el-collapse-item :title="`${$t('javaOps.previewProfile')} (${globalEnv.profilePath || '/etc/profile.d/zhiops-java.sh'})`" name="profile">
                    <pre class="overflow-auto rounded bg-slate-950 p-3 font-mono text-xs text-slate-200 whitespace-pre-wrap">{{ globalEnv.profileContent }}</pre>
                </el-collapse-item>
            </el-collapse>
        </el-card>

        <!-- Registered JDK List -->
        <el-card shadow="never">
            <template #header>
                <div class="flex flex-wrap items-center justify-between gap-2">
                    <span class="font-semibold">{{ $t('javaOps.jdkListTitle') }}</span>
                    <div class="flex flex-wrap items-center gap-2">
                        <el-button type="primary" @click="openCustomJdkDialog">
                            {{ $t('javaOps.addCustomJdk') }}
                        </el-button>
                        <el-button type="success" plain @click="openInstallDialog">
                            {{ $t('javaOps.onlineInstallJdk') }}
                        </el-button>
                        <el-button @click="openScanDialog">
                            {{ $t('javaOps.scanHostJdk') }}
                        </el-button>
                    </div>
                </div>
            </template>

            <el-table :data="envs" border stripe>
                <template #empty>
                    <el-empty :description="$t('commons.msg.noneData')" />
                </template>
                <el-table-column :label="$t('commons.table.name')" prop="name" min-width="150" show-overflow-tooltip>
                    <template #default="{ row }">
                        <div class="flex items-center gap-1.5">
                            <span class="font-medium">{{ row.name }}</span>
                            <el-tag v-if="row.isDefault" type="primary" size="small" effect="dark">
                                {{ $t('commons.table.default') }}
                            </el-tag>
                        </div>
                    </template>
                </el-table-column>
                <el-table-column :label="$t('app.version')" min-width="170">
                    <template #default="{ row }">
                        <div>
                            <el-tag size="small" type="info">JDK {{ row.majorVersion || '-' }}</el-tag>
                            <span class="ml-1.5 text-xs">{{ row.version }}</span>
                        </div>
                        <div class="text-xs text-gray-400">{{ row.vendor }} · {{ row.arch }}</div>
                    </template>
                </el-table-column>
                <el-table-column label="JAVA_HOME" prop="jdkPath" min-width="220" show-overflow-tooltip />
                <el-table-column :label="$t('javaOps.jdkSource')" width="110">
                    <template #default="{ row }">
                        <el-tag size="small" :type="sourceTagType(row.source)">
                            {{ sourceLabel(row.source) }}
                        </el-tag>
                    </template>
                </el-table-column>
                <el-table-column :label="$t('javaOps.capabilities')" width="130">
                    <template #default="{ row }">
                        <div class="flex gap-1">
                            <el-tag size="small" :type="row.hasJar ? 'success' : 'info'">jar</el-tag>
                            <el-tag size="small" :type="row.hasJavac ? 'success' : 'info'">javac</el-tag>
                        </div>
                    </template>
                </el-table-column>
                <el-table-column :label="$t('commons.table.status')" width="100">
                    <template #default="{ row }">
                        <el-tag :type="row.status === 'Valid' ? 'success' : 'danger'" size="small">
                            {{ row.status }}
                        </el-tag>
                    </template>
                </el-table-column>
                <el-table-column :label="$t('commons.table.operate')" fixed="right" min-width="230">
                    <template #default="{ row }">
                        <el-button
                            v-if="!row.isDefault"
                            link
                            type="primary"
                            size="small"
                            @click="handleSetDefault(row)"
                        >
                            {{ $t('javaOps.setDefault') }}
                        </el-button>
                        <el-button link type="primary" size="small" @click="handleRevalidate(row)">
                            {{ $t('commons.button.verify') }}
                        </el-button>
                        <el-button link type="primary" size="small" @click="openEditJdkDialog(row)">
                            {{ $t('commons.button.edit') }}
                        </el-button>
                        <el-button link type="danger" size="small" @click="handleDeleteJdk(row)">
                            {{ $t('commons.button.delete') }}
                        </el-button>
                    </template>
                </el-table-column>
            </el-table>
        </el-card>

        <!-- Custom JDK / Archive Upload / Edit Dialog -->
        <el-dialog
            v-model="jdkDialogOpen"
            :title="jdkEditMode ? $t('javaOps.editJdk') : $t('javaOps.addCustomJdk')"
            width="620px"
            destroy-on-close
        >
            <el-form ref="jdkFormRef" :model="jdkForm" :rules="jdkRules" label-width="140px">
                <el-form-item v-if="!jdkEditMode" :label="$t('javaOps.importWay')">
                    <el-radio-group v-model="jdkImportWay">
                        <el-radio value="path">{{ $t('javaOps.existingDirPath') }}</el-radio>
                        <el-radio value="archive">{{ $t('javaOps.archiveExtract') }}</el-radio>
                    </el-radio-group>
                </el-form-item>

                <el-form-item :label="$t('commons.table.name')" prop="name">
                    <el-input v-model="jdkForm.name" placeholder="e.g. temurin-17 / custom-jdk21" />
                </el-form-item>

                <template v-if="jdkImportWay === 'path' || jdkEditMode">
                    <el-form-item :label="$t('javaOps.jdkPath')" prop="jdkPath">
                        <el-input v-model="jdkForm.jdkPath" placeholder="/opt/jdk/jdk-17.0.12 or .../bin/java">
                            <template #append>
                                <el-button @click="pickDir('jdkPath')">
                                    <el-icon><FolderOpened /></el-icon>
                                </el-button>
                            </template>
                        </el-input>
                        <div class="mt-2 flex items-center gap-2">
                            <el-button size="small" :loading="validatingJdk" @click="doValidateInputJdk">
                                {{ $t('javaOps.verifyJdkPath') }}
                            </el-button>
                            <el-tag v-if="jdkValidation?.valid" type="success" size="small">
                                {{ jdkValidation.vendor }} {{ jdkValidation.version }} ({{ jdkValidation.arch }})
                            </el-tag>
                            <span v-else-if="jdkValidation?.error" class="text-xs text-red-500">
                                {{ jdkValidation.error }}
                            </span>
                        </div>
                    </el-form-item>
                </template>

                <template v-else>
                    <el-form-item :label="$t('javaOps.archivePath')" prop="archivePath">
                        <el-input v-model="jdkForm.archivePath" placeholder="/tmp/OpenJDK17.tar.gz (.tar.gz / .tgz / .zip)">
                            <template #append>
                                <el-button @click="pickFile('archivePath')">
                                    <el-icon><FolderOpened /></el-icon>
                                </el-button>
                            </template>
                        </el-input>
                        <div class="mt-2 flex items-center gap-2">
                            <el-upload
                                :show-file-list="false"
                                :auto-upload="false"
                                accept=".tar.gz,.tgz,.zip"
                                :on-change="handleJdkArchiveUpload"
                            >
                                <el-button size="small" :loading="uploadingArchive">
                                    {{ $t('javaOps.uploadJdkArchive') }}
                                </el-button>
                            </el-upload>
                            <span class="text-xs text-gray-400">{{ $t('javaOps.archiveSupportTip') }}</span>
                        </div>
                    </el-form-item>
                    <el-form-item :label="$t('javaOps.installDir')">
                        <el-input v-model="jdkForm.installDir" :placeholder="`/opt/zhiops/jdk/${jdkForm.name || '<name>'}`">
                            <template #append>
                                <el-button @click="pickDir('installDir')">
                                    <el-icon><FolderOpened /></el-icon>
                                </el-button>
                            </template>
                        </el-input>
                    </el-form-item>
                </template>

                <el-form-item :label="$t('javaOps.setDefault')">
                    <el-switch v-model="jdkForm.isDefault" />
                </el-form-item>

                <el-form-item :label="$t('website.remark')">
                    <el-input v-model="jdkForm.remark" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="jdkDialogOpen = false">{{ $t('commons.button.cancel') }}</el-button>
                <el-button type="primary" :loading="submittingJdk" @click="submitJdkDialog">
                    {{ $t('commons.button.confirm') }}
                </el-button>
            </template>
        </el-dialog>

        <!-- Online Install LTS JDK Dialog -->
        <el-dialog v-model="installDialogOpen" :title="$t('javaOps.onlineInstallJdk')" width="560px" destroy-on-close>
            <el-form ref="installFormRef" :model="installForm" :rules="installRules" label-width="140px">
                <el-form-item :label="$t('javaOps.majorVersion')" prop="majorVersion">
                    <el-select v-model="installForm.majorVersion" class="w-full" @change="onInstallVersionChange">
                        <el-option :value="8" label="Java 8 (LTS)" />
                        <el-option :value="11" label="Java 11 (LTS)" />
                        <el-option :value="17" label="Java 17 (LTS)" />
                        <el-option :value="21" label="Java 21 (LTS)" />
                        <el-option :value="25" label="Java 25 (LTS)" />
                    </el-select>
                </el-form-item>
                <el-form-item :label="$t('javaOps.vendor')">
                    <el-select v-model="installForm.vendor" class="w-full" @change="onInstallVersionChange">
                        <el-option value="temurin" label="Eclipse Temurin (Adoptium)" />
                        <el-option value="corretto" label="Amazon Corretto" />
                    </el-select>
                </el-form-item>
                <el-form-item :label="$t('commons.table.name')" prop="name">
                    <el-input v-model="installForm.name" />
                </el-form-item>
                <el-form-item :label="$t('javaOps.customDownloadUrl')">
                    <el-input
                        v-model="installForm.downloadURL"
                        :placeholder="$t('javaOps.customDownloadUrlTip')"
                    />
                </el-form-item>
                <el-form-item :label="$t('javaOps.installDir')">
                    <el-input v-model="installForm.installDir" placeholder="/opt/zhiops/jdk/temurin-17">
                        <template #append>
                            <el-button @click="pickDir('onlineInstallDir')">
                                <el-icon><FolderOpened /></el-icon>
                            </el-button>
                        </template>
                    </el-input>
                </el-form-item>
                <el-form-item :label="$t('javaOps.setDefault')">
                    <el-switch v-model="installForm.setDefault" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="installDialogOpen = false">{{ $t('commons.button.cancel') }}</el-button>
                <el-button type="primary" :loading="installingJdk" @click="submitInstallJdk">
                    {{ $t('commons.button.install') }}
                </el-button>
            </template>
        </el-dialog>

        <!-- Scan Host JDK Dialog -->
        <el-dialog v-model="scanDialogOpen" :title="$t('javaOps.scanHostJdk')" width="760px">
            <div v-loading="scanning">
                <el-table :data="scanItems" @selection-change="onScanSelectChange" border max-height="360">
                    <el-table-column type="selection" width="48" :selectable="(r: any) => !r.registered" />
                    <el-table-column :label="$t('commons.table.name')" min-width="150">
                        <template #default="{ row }">
                            <el-input v-model="row.name" size="small" :disabled="row.registered" />
                        </template>
                    </el-table-column>
                    <el-table-column :label="$t('app.version')" min-width="160">
                        <template #default="{ row }">
                            JDK {{ row.majorVersion }} ({{ row.version }}) · {{ row.vendor }}
                        </template>
                    </el-table-column>
                    <el-table-column label="JAVA_HOME" prop="jdkPath" min-width="220" show-overflow-tooltip />
                    <el-table-column :label="$t('commons.table.status')" width="100">
                        <template #default="{ row }">
                            <el-tag size="small" :type="row.registered ? 'info' : 'success'">
                                {{ row.registered ? $t('javaOps.registered') : $t('javaOps.discovered') }}
                            </el-tag>
                        </template>
                    </el-table-column>
                </el-table>
            </div>
            <template #footer>
                <el-button @click="scanDialogOpen = false">{{ $t('commons.button.cancel') }}</el-button>
                <el-button
                    type="primary"
                    :disabled="selectedScanItems.length === 0"
                    :loading="importingScan"
                    @click="submitScanImport"
                >
                    {{ $t('javaOps.importSelected') }} ({{ selectedScanItems.length }})
                </el-button>
            </template>
        </el-dialog>

        <FileList ref="fileListRef" @choose="onChooseHostPath" />
        <TaskLog ref="taskLogRef" width="70%" @close="loadAll" />
    </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue';
import type { FormInstance, FormRules } from 'element-plus';
import { JavaOps } from '@/api/interface/java-ops';
import {
    createJavaEnv,
    deleteJavaEnv,
    getJavaGlobalEnv,
    importScannedJavaEnvs,
    installJavaEnv,
    listJavaEnvs,
    scanJavaEnvs,
    setDefaultJavaEnv,
    updateJavaEnv,
    updateJavaGlobalEnv,
    validateJavaEnv,
} from '@/api/modules/java-ops';
import { uploadFileData } from '@/api/modules/files';
import FileList from '@/components/file-list/index.vue';
import CopyButton from '@/components/copy-button/index.vue';
import TaskLog from '@/components/log/task/index.vue';
import { MsgError, MsgSuccess } from '@/utils/message';
import { ElMessageBox } from 'element-plus';
import i18n from '@/lang';
import { newUUID } from '@/utils/id';

const loading = ref(false);
const envs = ref<JavaOps.JavaEnvInfo[]>([]);
const globalEnv = ref<JavaOps.JavaGlobalEnvInfo>({
    defaultJdkID: 0,
    javaHome: '',
    activeJavaBin: '',
    activeVersion: '',
    profilePath: '/etc/profile.d/zhiops-java.sh',
    profileContent: '',
    envVars: [],
    pathWarning: '',
});

const globalForm = reactive<JavaOps.JavaGlobalEnvUpdateReq>({
    defaultJdkID: undefined,
    javaHome: '',
    envVars: [],
    applyProfile: true,
});
const savingGlobal = ref(false);

const jdkDialogOpen = ref(false);
const jdkEditMode = ref(false);
const jdkImportWay = ref<'path' | 'archive'>('path');
const jdkFormRef = ref<FormInstance>();
const jdkForm = reactive({
    id: 0,
    name: '',
    jdkPath: '',
    archivePath: '',
    installDir: '',
    isDefault: false,
    remark: '',
});
const jdkRules: FormRules = {
    name: [{ required: true, message: i18n.global.t('commons.rule.requiredInput'), trigger: 'blur' }],
    jdkPath: [
        {
            validator: (_rule, val, cb) => {
                if ((jdkImportWay.value === 'path' || jdkEditMode.value) && !String(val || '').trim()) {
                    cb(new Error(i18n.global.t('commons.rule.requiredInput')));
                } else {
                    cb();
                }
            },
            trigger: 'blur',
        },
    ],
    archivePath: [
        {
            validator: (_rule, val, cb) => {
                if (!jdkEditMode.value && jdkImportWay.value === 'archive' && !String(val || '').trim()) {
                    cb(new Error(i18n.global.t('commons.rule.requiredInput')));
                } else {
                    cb();
                }
            },
            trigger: 'blur',
        },
    ],
};
const validatingJdk = ref(false);
const uploadingArchive = ref(false);
const submittingJdk = ref(false);
const jdkValidation = ref<JavaOps.JavaEnvValidation | null>(null);

const installDialogOpen = ref(false);
const installingJdk = ref(false);
const installFormRef = ref<FormInstance>();
const installForm = reactive<JavaOps.JavaEnvInstallReq>({
    name: 'temurin-17',
    majorVersion: 17,
    vendor: 'temurin',
    downloadURL: '',
    installDir: '/opt/zhiops/jdk/temurin-17',
    setDefault: true,
});
const installRules: FormRules = {
    majorVersion: [{ required: true, message: i18n.global.t('commons.rule.requiredSelect'), trigger: 'change' }],
    name: [{ required: true, message: i18n.global.t('commons.rule.requiredInput'), trigger: 'blur' }],
};

const scanDialogOpen = ref(false);
const scanning = ref(false);
const importingScan = ref(false);
const scanItems = ref<JavaOps.JavaEnvScanItem[]>([]);
const selectedScanItems = ref<JavaOps.JavaEnvScanItem[]>([]);

const fileListRef = ref();
const taskLogRef = ref();
const pickTarget = ref('');

const loadAll = async () => {
    loading.value = true;
    try {
        const [envRes, globalRes] = await Promise.all([listJavaEnvs(), getJavaGlobalEnv()]);
        envs.value = envRes.data || [];
        if (globalRes.data) {
            globalEnv.value = globalRes.data;
            globalForm.defaultJdkID = globalRes.data.defaultJdkID || undefined;
            globalForm.javaHome = globalRes.data.javaHome || '';
            globalForm.envVars = (globalRes.data.envVars || []).map((x) => ({ ...x }));
        }
    } finally {
        loading.value = false;
    }
};

const onSelectGlobalJdk = (id: number) => {
    const found = envs.value.find((x) => x.id === id);
    if (found) {
        globalForm.javaHome = found.jdkPath;
    }
};

const saveGlobalEnv = async () => {
    savingGlobal.value = true;
    try {
        await updateJavaGlobalEnv(globalForm);
        MsgSuccess(i18n.global.t('commons.msg.updateSuccess'));
        await loadAll();
    } finally {
        savingGlobal.value = false;
    }
};

const sourceLabel = (s: string) => {
    if (s === 'online') return i18n.global.t('javaOps.sourceOnline');
    if (s === 'system') return i18n.global.t('javaOps.sourceSystem');
    return i18n.global.t('javaOps.sourceCustom');
};
const sourceTagType = (s: string) => {
    if (s === 'online') return 'success';
    if (s === 'system') return 'info';
    return 'warning';
};

const handleSetDefault = async (row: JavaOps.JavaEnvInfo) => {
    await setDefaultJavaEnv(row.id);
    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
    await loadAll();
};

const handleRevalidate = async (row: JavaOps.JavaEnvInfo) => {
    const res = await validateJavaEnv(row.jdkPath);
    if (res.data?.valid) {
        MsgSuccess(`${row.name}: ${res.data.vendor} ${res.data.version}`);
    } else {
        MsgError(res.data?.error || 'Invalid JDK');
    }
    await loadAll();
};

const handleDeleteJdk = async (row: JavaOps.JavaEnvInfo) => {
    await ElMessageBox.confirm(i18n.global.t('commons.msg.delete'), i18n.global.t('commons.msg.infoTitle'), {
        type: 'warning',
    });
    await deleteJavaEnv(row.id);
    MsgSuccess(i18n.global.t('commons.msg.deleteSuccess'));
    await loadAll();
};

const openCustomJdkDialog = () => {
    jdkEditMode.value = false;
    jdkImportWay.value = 'path';
    Object.assign(jdkForm, {
        id: 0,
        name: '',
        jdkPath: '',
        archivePath: '',
        installDir: '',
        isDefault: envs.value.length === 0,
        remark: '',
    });
    jdkValidation.value = null;
    jdkFormRef.value?.clearValidate();
    jdkDialogOpen.value = true;
};

const openEditJdkDialog = (row: JavaOps.JavaEnvInfo) => {
    jdkEditMode.value = true;
    jdkImportWay.value = 'path';
    Object.assign(jdkForm, {
        id: row.id,
        name: row.name,
        jdkPath: row.jdkPath,
        archivePath: '',
        installDir: '',
        isDefault: row.isDefault,
        remark: row.remark,
    });
    jdkValidation.value = null;
    jdkFormRef.value?.clearValidate();
    jdkDialogOpen.value = true;
};

const doValidateInputJdk = async () => {
    if (!jdkForm.jdkPath) return;
    validatingJdk.value = true;
    try {
        const res = await validateJavaEnv(jdkForm.jdkPath);
        jdkValidation.value = res.data;
        if (res.data?.valid) {
            jdkForm.jdkPath = res.data.jdkPath;
            if (!jdkForm.name) {
                jdkForm.name = `jdk-${res.data.majorVersion || res.data.version}`;
            }
        }
    } finally {
        validatingJdk.value = false;
    }
};

const handleJdkArchiveUpload = async (uploadFile: any) => {
    if (!uploadFile?.raw) return;
    uploadingArchive.value = true;
    try {
        const targetDir = '/tmp/zhiops-jdk-upload';
        const fd = new FormData();
        fd.append('file', uploadFile.raw);
        fd.append('path', targetDir);
        fd.append('overwrite', 'true');
        await uploadFileData(fd, { timeout: 0 });
        jdkForm.archivePath = `${targetDir}/${uploadFile.name}`;
        if (!jdkForm.name) {
            jdkForm.name = uploadFile.name.replace(/\.(tar\.gz|tgz|zip)$/i, '').slice(0, 32);
        }
        MsgSuccess(i18n.global.t('commons.msg.uploadSuccess'));
    } finally {
        uploadingArchive.value = false;
    }
};

const submitJdkDialog = async () => {
    const valid = await jdkFormRef.value?.validate().catch(() => false);
    if (!valid) return;
    submittingJdk.value = true;
    try {
        if (jdkEditMode.value) {
            await updateJavaEnv({
                id: jdkForm.id,
                name: jdkForm.name,
                jdkPath: jdkForm.jdkPath,
                isDefault: jdkForm.isDefault,
                remark: jdkForm.remark,
            });
            MsgSuccess(i18n.global.t('commons.msg.updateSuccess'));
        } else {
            await createJavaEnv({
                name: jdkForm.name,
                jdkPath: jdkImportWay.value === 'path' ? jdkForm.jdkPath : undefined,
                archivePath: jdkImportWay.value === 'archive' ? jdkForm.archivePath : undefined,
                installDir: jdkImportWay.value === 'archive' ? jdkForm.installDir || undefined : undefined,
                source: 'custom',
                isDefault: jdkForm.isDefault,
                remark: jdkForm.remark,
            });
            MsgSuccess(i18n.global.t('commons.msg.createSuccess'));
        }
        jdkDialogOpen.value = false;
        await loadAll();
    } finally {
        submittingJdk.value = false;
    }
};

const openInstallDialog = () => {
    onInstallVersionChange();
    installFormRef.value?.clearValidate();
    installDialogOpen.value = true;
};

const onInstallVersionChange = () => {
    const v = installForm.vendor || 'temurin';
    installForm.name = `${v}-${installForm.majorVersion}`;
    installForm.installDir = `/opt/zhiops/jdk/${v}-${installForm.majorVersion}`;
};

const submitInstallJdk = async () => {
    const valid = await installFormRef.value?.validate().catch(() => false);
    if (!valid) return;
    installingJdk.value = true;
    try {
        const taskID = newUUID();
        await installJavaEnv({ ...installForm, taskID });
        installDialogOpen.value = false;
        taskLogRef.value.openWithTaskID(taskID, true);
    } finally {
        installingJdk.value = false;
    }
};

const openScanDialog = async () => {
    scanDialogOpen.value = true;
    scanning.value = true;
    selectedScanItems.value = [];
    try {
        const res = await scanJavaEnvs();
        scanItems.value = res.data || [];
    } finally {
        scanning.value = false;
    }
};

const onScanSelectChange = (rows: JavaOps.JavaEnvScanItem[]) => {
    selectedScanItems.value = rows;
};

const submitScanImport = async () => {
    importingScan.value = true;
    try {
        await importScannedJavaEnvs(
            selectedScanItems.value.map((x) => ({
                name: x.name,
                jdkPath: x.jdkPath,
            })),
        );
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        scanDialogOpen.value = false;
        await loadAll();
    } finally {
        importingScan.value = false;
    }
};

const pickDir = (target: string) => {
    pickTarget.value = target;
    fileListRef.value.acceptParams({ path: '/', dir: true });
};
const pickFile = (target: string) => {
    pickTarget.value = target;
    fileListRef.value.acceptParams({ path: '/', dir: false });
};

const onChooseHostPath = (chosen: string) => {
    if (!chosen) return;
    if (pickTarget.value === 'global') globalForm.javaHome = chosen;
    else if (pickTarget.value === 'jdkPath') jdkForm.jdkPath = chosen;
    else if (pickTarget.value === 'archivePath') jdkForm.archivePath = chosen;
    else if (pickTarget.value === 'installDir') jdkForm.installDir = chosen;
    else if (pickTarget.value === 'onlineInstallDir') installForm.installDir = chosen;
};

onMounted(() => {
    loadAll();
});
</script>
