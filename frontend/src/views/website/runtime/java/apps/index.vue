<template>
    <div v-loading="loading">
        <!-- KPI Summary Strip -->
        <div class="mb-3 grid grid-cols-2 gap-3 sm:grid-cols-5">
            <div class="rounded border border-[var(--el-border-color-light)] bg-[var(--el-bg-color)] px-3.5 py-2.5">
                <div class="text-xs text-gray-400">{{ $t('javaOps.kpiTotalApps') }}</div>
                <div class="mt-0.5 text-lg font-semibold">{{ kpiStats.total }}</div>
            </div>
            <div class="rounded border border-[var(--el-border-color-light)] bg-[var(--el-bg-color)] px-3.5 py-2.5">
                <div class="text-xs text-gray-400">{{ $t('javaOps.kpiRunning') }}</div>
                <div class="mt-0.5 text-lg font-semibold text-emerald-500">{{ kpiStats.running }}</div>
            </div>
            <div class="rounded border border-[var(--el-border-color-light)] bg-[var(--el-bg-color)] px-3.5 py-2.5">
                <div class="text-xs text-gray-400">{{ $t('javaOps.kpiStoppedOrError') }}</div>
                <div class="mt-0.5 text-lg font-semibold" :class="kpiStats.error > 0 ? 'text-red-500' : ''">
                    {{ kpiStats.stoppedOrError }}
                </div>
            </div>
            <div class="rounded border border-[var(--el-border-color-light)] bg-[var(--el-bg-color)] px-3.5 py-2.5">
                <div class="text-xs text-gray-400">Systemd Service</div>
                <div class="mt-0.5 text-lg font-semibold text-blue-500">{{ kpiStats.serviceMode }}</div>
            </div>
            <div class="rounded border border-[var(--el-border-color-light)] bg-[var(--el-bg-color)] px-3.5 py-2.5">
                <div class="text-xs text-gray-400">{{ $t('javaOps.kpiTotalMem') }}</div>
                <div class="mt-0.5 text-lg font-semibold">{{ kpiStats.totalMemMB }} MB</div>
            </div>
        </div>

        <!-- Missing JDK Guidance Banner -->
        <el-alert
            v-if="envsLoaded && envs.length === 0"
            type="warning"
            show-icon
            :closable="false"
            class="mb-3"
        >
            <template #title>
                <div class="flex flex-wrap items-center justify-between gap-2">
                    <span>{{ $t('javaOps.noJdkWarning') }}</span>
                    <el-button type="warning" size="small" plain @click="emit('go-jdk')">
                        {{ $t('javaOps.gotoJdkConfig') }}
                    </el-button>
                </div>
            </template>
        </el-alert>

        <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
            <div class="flex flex-wrap items-center gap-2">
                <el-button type="primary" @click="openCreate">
                    {{ $t('javaOps.deployApp') }}
                </el-button>
                <el-button type="success" plain @click="openScanDialog">
                    {{ $t('javaOps.scanAndAdopt') }}
                </el-button>
                <el-button plain @click="goHostNginx()">
                    {{ $t('javaOps.gotoHostNginx') }}
                </el-button>
                <template v-if="selects.length > 0">
                    <el-divider direction="vertical" />
                    <el-button size="small" type="success" plain @click="handleBatchOperate('start')">
                        {{ $t('commons.operate.start') }} ({{ selects.length }})
                    </el-button>
                    <el-button size="small" type="warning" plain @click="handleBatchOperate('stop')">
                        {{ $t('commons.operate.stop') }} ({{ selects.length }})
                    </el-button>
                    <el-button size="small" type="primary" plain @click="handleBatchOperate('restart')">
                        {{ $t('commons.button.restart') }} ({{ selects.length }})
                    </el-button>
                </template>
            </div>
            <div class="flex flex-wrap items-center gap-2">
                <el-select v-model="searchReq.deployMode" clearable class="w-36" :placeholder="$t('javaOps.deployMode')" @change="search">
                    <el-option value="service" :label="$t('javaOps.modeService')" />
                    <el-option value="traditional" :label="$t('javaOps.modeTraditional')" />
                </el-select>
                <el-select v-model="searchReq.status" clearable class="w-32" :placeholder="$t('commons.table.status')" @change="search">
                    <el-option value="Running" label="Running" />
                    <el-option value="Stopped" label="Stopped" />
                    <el-option value="Error" label="Error" />
                </el-select>
                <el-input
                    v-model="searchReq.name"
                    clearable
                    class="w-48"
                    :placeholder="$t('commons.table.name')"
                    @keyup.enter="search"
                    @clear="search"
                />
                <el-button @click="search">{{ $t('commons.button.search') }}</el-button>
                <el-button @click="search">{{ $t('commons.button.refresh') }}</el-button>
            </div>
        </div>

        <ComplexTable
            v-model:selects="selects"
            :cache-pagination="false"
            :pagination-config="paginationConfig"
            :data="items"
            @search="search"
            :heightDiff="340"
        >
            <el-table-column type="selection" fix />
            <el-table-column :label="$t('commons.table.name')" min-width="180" show-overflow-tooltip>
                <template #default="{ row }">
                    <div class="flex flex-wrap items-center gap-1.5">
                        <el-text type="primary" class="cursor-pointer font-medium" @click="openEdit(row)">
                            {{ row.name }}
                        </el-text>
                        <el-tag v-if="row.adopted" type="success" size="small" effect="plain">
                            {{ $t('javaOps.adoptedTag') }}
                        </el-tag>
                        <el-tag v-if="row.preserveScripts" type="info" size="small" effect="plain">
                            {{ $t('javaOps.preserveScriptsTag') }}
                        </el-tag>
                    </div>
                    <div v-if="row.displayName" class="text-xs text-gray-400">{{ row.displayName }}</div>
                </template>
            </el-table-column>

            <el-table-column :label="$t('javaOps.deployMode')" width="135">
                <template #default="{ row }">
                    <el-tag :type="row.deployMode === 'service' ? 'primary' : 'warning'" size="small">
                        {{ row.deployMode === 'service' ? 'Systemd Service' : $t('javaOps.modeTraditional') }}
                    </el-tag>
                </template>
            </el-table-column>

            <el-table-column :label="$t('javaOps.jdkAndVersion')" min-width="150" show-overflow-tooltip>
                <template #default="{ row }">
                    <div class="text-xs">{{ row.jdkName || 'System' }}</div>
                    <div class="text-xs text-gray-400">v{{ row.version || '-' }} · {{ row.appType.toUpperCase() }}</div>
                </template>
            </el-table-column>

            <el-table-column :label="$t('commons.table.port')" width="110">
                <template #default="{ row }">
                    <div v-if="row.port > 0" class="flex items-center gap-1.5">
                        <span
                            class="inline-block h-2 w-2 rounded-full"
                            :class="row.portListening ? 'bg-emerald-500' : 'bg-gray-400'"
                        />
                        <span>{{ row.port }}</span>
                    </div>
                    <span v-else>-</span>
                </template>
            </el-table-column>

            <el-table-column :label="$t('commons.table.status')" width="150">
                <template #default="{ row }">
                    <div class="flex items-center gap-1">
                        <el-tag :type="statusTagType(row.status)" size="small">{{ row.status }}</el-tag>
                        <el-tooltip v-if="row.message" :content="row.message" placement="top">
                            <el-button link type="danger" size="small" @click="openLogs(row)">
                                <el-icon><WarningFilled /></el-icon>
                            </el-button>
                        </el-tooltip>
                    </div>
                    <div v-if="row.pid > 0" class="mt-0.5 text-xs text-gray-400">
                        PID {{ row.pid }}<span v-if="row.memoryMB > 0"> · {{ row.memoryMB }}M</span>
                    </div>
                </template>
            </el-table-column>

            <el-table-column :label="$t('javaOps.workDir')" prop="workDir" min-width="160" show-overflow-tooltip>
                <template #default="{ row }">
                    <el-button link type="primary" size="small" @click="routerToFileWithPath(row.workDir)">
                        <el-icon class="mr-1"><FolderOpened /></el-icon>
                        <span class="truncate max-w-[130px]">{{ row.workDir }}</span>
                    </el-button>
                </template>
            </el-table-column>

            <el-table-column :label="$t('commons.table.operate')" fixed="right" min-width="340">
                <template #default="{ row }">
                    <el-button
                        v-if="row.status !== 'Running'"
                        link
                        type="success"
                        size="small"
                        @click="handleOperate(row, 'start')"
                    >
                        {{ $t('commons.operate.start') }}
                    </el-button>
                    <el-button
                        v-else
                        link
                        type="warning"
                        size="small"
                        @click="handleOperate(row, 'stop')"
                    >
                        {{ $t('commons.operate.stop') }}
                    </el-button>
                    <el-button link type="primary" size="small" @click="handleOperate(row, 'restart')">
                        {{ $t('commons.button.restart') }}
                    </el-button>
                    <el-button link type="primary" size="small" @click="openUpgrade(row, 'upgrade')">
                        {{ $t('javaOps.upgradeRollback') }}
                    </el-button>
                    <el-button link type="primary" size="small" @click="openLogs(row)">
                        {{ $t('commons.button.log') }}
                    </el-button>
                    <el-dropdown trigger="click" class="ml-2">
                        <el-button link type="primary" size="small">
                            {{ $t('commons.table.operate') }}
                            <el-icon class="el-icon--right"><ArrowDown /></el-icon>
                        </el-button>
                        <template #dropdown>
                            <el-dropdown-menu>
                                <el-dropdown-item @click="openEdit(row)">
                                    {{ $t('commons.button.edit') }}
                                </el-dropdown-item>
                                <el-dropdown-item @click="handleHealthCheck(row)">
                                    {{ $t('javaOps.runHealthCheck') }}
                                </el-dropdown-item>
                                <el-dropdown-item @click="goHostNginx(row.id)">
                                    {{ $t('javaOps.bindNginxProxy') }}
                                </el-dropdown-item>
                                <el-dropdown-item @click="openPreview(row)">
                                    {{ $t('javaOps.previewScripts') }}
                                </el-dropdown-item>
                                <el-dropdown-item @click="handleSwitchMode(row)">
                                    {{
                                        row.deployMode === 'service'
                                            ? $t('javaOps.switchToTraditional')
                                            : $t('javaOps.switchToService')
                                    }}
                                </el-dropdown-item>
                                <el-dropdown-item
                                    v-if="row.deployMode === 'service'"
                                    @click="handleOperate(row, row.autoStart ? 'disable' : 'enable')"
                                >
                                    {{ row.autoStart ? $t('javaOps.disableAutoStart') : $t('javaOps.enableAutoStart') }}
                                </el-dropdown-item>
                                <el-dropdown-item divided @click="openUpgrade(row, 'backups')">
                                    {{ $t('javaOps.backupHistory') }}
                                </el-dropdown-item>
                                <el-dropdown-item @click="openDeleteDialog(row)" style="color: var(--el-color-danger)">
                                    {{ $t('commons.button.delete') }}
                                </el-dropdown-item>
                            </el-dropdown-menu>
                        </template>
                    </el-dropdown>
                </template>
            </el-table-column>
        </ComplexTable>

        <!-- Delete App Confirmation Dialog -->
        <el-dialog v-model="deleteDialogOpen" :title="$t('commons.msg.infoTitle')" width="480px">
            <p class="mb-3 text-sm">
                {{
                    deleteTarget?.adopted || deleteTarget?.preserveScripts
                        ? $t('javaOps.deleteAdoptedConfirm', [deleteTarget?.name || ''])
                        : $t('javaOps.deleteAppConfirm', [deleteTarget?.name || ''])
                }}
            </p>
            <div class="space-y-2">
                <el-checkbox v-if="deleteTarget?.deployMode === 'service'" v-model="deleteRemoveUnit">
                    {{ $t('javaOps.deleteRemoveUnit') }}
                </el-checkbox>
                <div>
                    <el-checkbox v-model="deleteRemoveWork">
                        {{ $t('javaOps.deleteRemoveWorkDir') }}
                    </el-checkbox>
                    <div v-if="deleteRemoveWork && deleteTarget?.workDir" class="mt-1 text-xs text-red-500">
                        {{ deleteTarget.workDir }}
                    </div>
                </div>
            </div>
            <template #footer>
                <el-button @click="deleteDialogOpen = false">{{ $t('commons.button.cancel') }}</el-button>
                <el-button type="danger" :loading="deleting" @click="confirmDelete">
                    {{ $t('commons.button.delete') }}
                </el-button>
            </template>
        </el-dialog>

        <!-- Scan Existing Java Apps Dialog -->
        <el-dialog v-model="scanDialogOpen" :title="$t('javaOps.scanAndAdoptTitle')" width="960px">
            <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
                <span class="text-xs text-gray-500">{{ $t('javaOps.scanAndAdoptTip') }}</span>
                <el-button size="small" :loading="scanning" @click="loadScannedApps">
                    {{ $t('commons.button.refresh') }}
                </el-button>
            </div>
            <el-table v-loading="scanning" :data="scannedApps" border stripe max-height="460">
                <template #empty>
                    <el-empty :description="$t('javaOps.noScannedApps')" />
                </template>
                <el-table-column :label="$t('commons.table.name')" min-width="150" show-overflow-tooltip>
                    <template #default="{ row }">
                        <div class="font-medium">{{ row.name }}</div>
                        <el-tag size="small" :type="row.sourceType === 'systemd' ? 'primary' : 'warning'">
                            {{ row.sourceType === 'systemd' ? 'systemd' : 'process' }}
                        </el-tag>
                    </template>
                </el-table-column>
                <el-table-column :label="$t('commons.table.status')" width="135">
                    <template #default="{ row }">
                        <el-tag :type="row.running ? 'success' : 'info'" size="small">
                            {{ row.running ? 'Running' : 'Stopped' }}
                        </el-tag>
                        <div v-if="row.pid > 0" class="mt-0.5 text-xs text-gray-400">
                            PID {{ row.pid }}<span v-if="row.memoryMB > 0"> · {{ row.memoryMB }}M</span>
                        </div>
                    </template>
                </el-table-column>
                <el-table-column :label="$t('commons.table.port')" width="110">
                    <template #default="{ row }">
                        <span v-if="row.ports?.length">{{ row.ports.join(', ') }}</span>
                        <span v-else>-</span>
                    </template>
                </el-table-column>
                <el-table-column :label="$t('javaOps.detectedTarget')" min-width="280" show-overflow-tooltip>
                    <template #default="{ row }">
                        <div class="font-mono text-xs truncate">
                            {{ row.packagePath || row.customCmd || row.commandLine }}
                        </div>
                        <div v-if="row.workDir" class="text-xs text-gray-400 truncate">
                            dir: {{ row.workDir }}
                        </div>
                        <div v-if="row.serviceName" class="text-xs text-gray-400 truncate">
                            unit: {{ row.serviceName }}
                        </div>
                    </template>
                </el-table-column>
                <el-table-column :label="$t('commons.table.operate')" width="140" fixed="right">
                    <template #default="{ row }">
                        <el-tag v-if="row.alreadyManaged" type="success" size="small">
                            {{ $t('javaOps.alreadyManaged') }}
                        </el-tag>
                        <el-button v-else type="primary" size="small" @click="openAdoptConfirm(row)">
                            {{ $t('javaOps.adoptBtn') }}
                        </el-button>
                    </template>
                </el-table-column>
            </el-table>
        </el-dialog>

        <!-- Adopt Confirmation Form Dialog -->
        <el-dialog v-model="adoptDialogOpen" :title="$t('javaOps.adoptConfirmTitle')" width="620px">
            <el-form :model="adoptForm" label-width="145px" label-position="left">
                <el-alert type="info" show-icon :closable="false" class="mb-3" :title="$t('javaOps.adoptPreserveNotice')" />
                <el-form-item :label="$t('commons.table.name')" required>
                    <el-input v-model="adoptForm.name" />
                </el-form-item>
                <el-form-item :label="$t('javaOps.displayName')">
                    <el-input v-model="adoptForm.displayName" />
                </el-form-item>
                <el-form-item :label="$t('javaOps.deployMode')">
                    <el-radio-group v-model="adoptForm.deployMode">
                        <el-radio-button value="service">{{ $t('javaOps.modeService') }}</el-radio-button>
                        <el-radio-button value="traditional">{{ $t('javaOps.modeTraditional') }}</el-radio-button>
                    </el-radio-group>
                </el-form-item>
                <el-form-item :label="$t('javaOps.workDir')" required>
                    <el-input v-model="adoptForm.workDir" />
                </el-form-item>
                <el-form-item v-if="adoptForm.appType !== 'custom'" :label="$t('javaOps.packagePath')">
                    <el-input v-model="adoptForm.packagePath" />
                </el-form-item>
                <el-form-item v-else :label="$t('javaOps.customCmd')">
                    <el-input v-model="adoptForm.customCmd" type="textarea" :rows="2" />
                </el-form-item>
                <el-row :gutter="16">
                    <el-col :xs="24" :sm="12">
                        <el-form-item :label="$t('commons.table.port')">
                            <el-input-number v-model="adoptForm.port" :min="0" :max="65535" class="w-full" />
                        </el-form-item>
                    </el-col>
                    <el-col :xs="24" :sm="12">
                        <el-form-item :label="$t('javaOps.runUser')">
                            <el-input v-model="adoptForm.runUser" placeholder="root" />
                        </el-form-item>
                    </el-col>
                </el-row>
                <el-form-item v-if="adoptForm.deployMode === 'service'" :label="$t('javaOps.serviceName')">
                    <el-input v-model="adoptForm.serviceName" />
                </el-form-item>
                <el-form-item :label="$t('javaOps.logPath')">
                    <el-input v-model="adoptForm.logPath" placeholder="journalctl / custom log path" />
                </el-form-item>
                <el-form-item :label="$t('javaOps.preserveScripts')">
                    <el-switch v-model="adoptForm.preserveScripts" />
                    <span class="ml-2 text-xs text-gray-400">{{ $t('javaOps.preserveScriptsTip') }}</span>
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="adoptDialogOpen = false">{{ $t('commons.button.cancel') }}</el-button>
                <el-button type="primary" :loading="adopting" @click="submitAdopt">
                    {{ $t('commons.button.confirm') }}
                </el-button>
            </template>
        </el-dialog>

        <OperateJavaApp ref="operateRef" @close="search" />
        <UpgradeJavaApp ref="upgradeRef" @close="search" />
        <LogPreviewJavaApp ref="logPreviewRef" />
    </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import { useRouter } from 'vue-router';
import { JavaOps } from '@/api/interface/java-ops';
import {
    adoptJavaApp,
    batchOperateJavaApps,
    checkJavaAppHealth,
    deleteJavaApp,
    listJavaEnvs,
    operateJavaApp,
    scanJavaApps,
    searchJavaApps,
    switchJavaAppMode,
} from '@/api/modules/java-ops';
import OperateJavaApp from './operate.vue';
import UpgradeJavaApp from './upgrade.vue';
import LogPreviewJavaApp from './log-preview.vue';
import { MsgError, MsgSuccess } from '@/utils/message';
import { ElMessageBox } from 'element-plus';
import i18n from '@/lang';
import { routerToFileWithPath } from '@/utils/router';

const emit = defineEmits<{
    (e: 'go-jdk'): void;
}>();

const router = useRouter();
const loading = ref(false);
const items = ref<JavaOps.JavaAppInfo[]>([]);
const selects = ref<JavaOps.JavaAppInfo[]>([]);
const envs = ref<JavaOps.JavaEnvInfo[]>([]);
const envsLoaded = ref(false);

const operateRef = ref();
const upgradeRef = ref();
const logPreviewRef = ref();

const deleteDialogOpen = ref(false);
const deleteTarget = ref<JavaOps.JavaAppInfo | null>(null);
const deleteRemoveWork = ref(false);
const deleteRemoveUnit = ref(false);
const deleting = ref(false);

const scanDialogOpen = ref(false);
const scanning = ref(false);
const scannedApps = ref<JavaOps.JavaAppScanItem[]>([]);

const adoptDialogOpen = ref(false);
const adopting = ref(false);
const adoptForm = reactive<JavaOps.JavaAppAdoptReq>({
    name: '',
    displayName: '',
    deployMode: 'service',
    appType: 'jar',
    jdkID: 0,
    customJavaHome: '',
    workDir: '',
    packagePath: '',
    version: 'adopted',
    customCmd: '',
    port: 0,
    jvmOpts: '',
    programArgs: '',
    envVars: [],
    runUser: 'root',
    autoStart: false,
    healthCheckURL: '',
    logPath: '',
    serviceName: '',
    unitPath: '',
    pidFile: '',
    maxBackups: 5,
    preserveScripts: true,
    remark: '',
});

const paginationConfig = reactive({
    currentPage: 1,
    pageSize: 20,
    total: 0,
});

const searchReq = reactive<JavaOps.JavaAppSearch>({
    page: 1,
    pageSize: 20,
    name: '',
    deployMode: '',
    status: '',
});

const kpiStats = computed(() => {
    const total = paginationConfig.total || items.value.length;
    const running = items.value.filter((x) => x.status === 'Running').length;
    const error = items.value.filter((x) => x.status === 'Error').length;
    const stoppedOrError = items.value.filter((x) => x.status !== 'Running').length;
    const serviceMode = items.value.filter((x) => x.deployMode === 'service').length;
    const totalMemMB = items.value.reduce((acc, x) => acc + (x.memoryMB || 0), 0);
    return { total, running, error, stoppedOrError, serviceMode, totalMemMB };
});

const search = async () => {
    loading.value = true;
    try {
        searchReq.page = paginationConfig.currentPage;
        searchReq.pageSize = paginationConfig.pageSize;
        const [appRes, envRes] = await Promise.all([
            searchJavaApps(searchReq),
            listJavaEnvs().catch(() => ({ data: [] as JavaOps.JavaEnvInfo[] })),
        ]);
        items.value = appRes.data?.items || [];
        paginationConfig.total = appRes.data?.total || 0;
        envs.value = envRes.data || [];
        envsLoaded.value = true;
    } finally {
        loading.value = false;
    }
};

const statusTagType = (status: string) => {
    if (status === 'Running') return 'success';
    if (status === 'Error') return 'danger';
    return 'info';
};

const openCreate = () => operateRef.value.acceptParams();
const openEdit = (row: JavaOps.JavaAppInfo) => operateRef.value.acceptParams(row);
const openUpgrade = (row: JavaOps.JavaAppInfo, tab: 'upgrade' | 'backups' = 'upgrade') =>
    upgradeRef.value.acceptParams(row, tab);
const openLogs = (row: JavaOps.JavaAppInfo) => logPreviewRef.value.openLogs(row);
const openPreview = (row: JavaOps.JavaAppInfo) => logPreviewRef.value.openPreview(row);
const goHostNginx = (javaAppId?: number) => {
    if (javaAppId) {
        router.push({ path: '/websites/nginx', query: { bindJavaApp: String(javaAppId) } });
    } else {
        router.push('/websites/nginx');
    }
};

const loadScannedApps = async () => {
    scanning.value = true;
    try {
        const res = await scanJavaApps();
        scannedApps.value = res.data || [];
    } finally {
        scanning.value = false;
    }
};

const openScanDialog = () => {
    scanDialogOpen.value = true;
    loadScannedApps();
};

const openAdoptConfirm = (row: JavaOps.JavaAppScanItem) => {
    const matchedEnv = row.customJavaHome
        ? envs.value.find((e) => e.jdkPath.replace(/\/+$/, '') === row.customJavaHome.replace(/\/+$/, ''))
        : undefined;
    const fallbackWorkDir =
        row.workDir ||
        (row.packagePath ? row.packagePath.replace(/\/[^/]+$/, '') : '') ||
        `/opt/zhiops/java/${row.name || 'app'}`;
    Object.assign(adoptForm, {
        name: row.name,
        displayName: row.displayName || row.name,
        deployMode: row.deployMode || (row.serviceName ? 'service' : 'traditional'),
        appType: row.appType || 'jar',
        jdkID: matchedEnv?.id || 0,
        customJavaHome: matchedEnv ? '' : row.customJavaHome || '',
        workDir: fallbackWorkDir,
        packagePath: row.packagePath || '',
        version: 'adopted',
        customCmd: row.customCmd || '',
        port: row.port || row.ports?.[0] || 0,
        jvmOpts: row.jvmOpts || '',
        programArgs: row.programArgs || '',
        envVars: [],
        runUser: row.runUser || 'root',
        autoStart: Boolean(row.autoStart),
        healthCheckURL: '',
        logPath: row.logPath || '',
        serviceName: row.serviceName || '',
        unitPath: row.unitPath || '',
        pidFile: row.pidFile || '',
        maxBackups: 5,
        preserveScripts: true,
        remark: row.sourceType ? `Adopted from ${row.sourceType}` : '',
    });
    adoptDialogOpen.value = true;
};

const submitAdopt = async () => {
    if (!adoptForm.name?.trim() || !adoptForm.workDir?.trim()) {
        MsgError(i18n.global.t('commons.rule.requiredInput'));
        return;
    }
    adopting.value = true;
    try {
        await adoptJavaApp(adoptForm);
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        adoptDialogOpen.value = false;
        await Promise.all([search(), loadScannedApps()]);
    } finally {
        adopting.value = false;
    }
};

const handleOperate = async (row: JavaOps.JavaAppInfo, op: 'start' | 'stop' | 'restart' | 'enable' | 'disable') => {
    loading.value = true;
    try {
        await operateJavaApp(row.id, op);
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        await search();
    } finally {
        loading.value = false;
    }
};

const handleBatchOperate = async (op: 'start' | 'stop' | 'restart') => {
    const ids = selects.value.map((x) => x.id);
    if (!ids.length) return;
    await ElMessageBox.confirm(
        i18n.global.t('javaOps.batchOperateConfirm', [op.toUpperCase(), ids.length]),
        i18n.global.t('commons.msg.infoTitle'),
        { type: 'warning' },
    );
    loading.value = true;
    try {
        await batchOperateJavaApps(ids, op);
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        selects.value = [];
        await search();
    } finally {
        loading.value = false;
    }
};

const handleHealthCheck = async (row: JavaOps.JavaAppInfo) => {
    loading.value = true;
    try {
        const res = await checkJavaAppHealth(row.id);
        const d = res.data;
        if (!d) return;
        const summary = `${row.name}: ${d.message}${d.latencyMs ? ` (${d.latencyMs}ms)` : ''}${
            d.target ? ` [${d.target}]` : ''
        }`;
        if (d.healthy) {
            MsgSuccess(summary);
        } else {
            MsgError(summary);
        }
        await search();
    } finally {
        loading.value = false;
    }
};

const handleSwitchMode = async (row: JavaOps.JavaAppInfo) => {
    const targetMode = row.deployMode === 'service' ? 'traditional' : 'service';
    await ElMessageBox.confirm(
        i18n.global.t('javaOps.switchModeConfirm', [row.name, targetMode]),
        i18n.global.t('commons.msg.infoTitle'),
        { type: 'warning' },
    );
    loading.value = true;
    try {
        await switchJavaAppMode(row.id, targetMode, row.status === 'Running');
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        await search();
    } finally {
        loading.value = false;
    }
};

const openDeleteDialog = (row: JavaOps.JavaAppInfo) => {
    deleteTarget.value = row;
    deleteRemoveWork.value = false;
    deleteRemoveUnit.value = false;
    deleteDialogOpen.value = true;
};

const confirmDelete = async () => {
    if (!deleteTarget.value) return;
    deleting.value = true;
    try {
        await deleteJavaApp(deleteTarget.value.id, deleteRemoveWork.value, deleteRemoveUnit.value);
        MsgSuccess(i18n.global.t('commons.msg.deleteSuccess'));
        deleteDialogOpen.value = false;
        await search();
    } finally {
        deleting.value = false;
    }
};

onMounted(() => {
    search();
});
</script>
