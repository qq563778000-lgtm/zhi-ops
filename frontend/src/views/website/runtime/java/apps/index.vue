<template>
    <div v-loading="loading">
        <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
            <div class="flex flex-wrap items-center gap-2">
                <el-button type="primary" @click="openCreate">
                    {{ $t('javaOps.deployApp') }}
                </el-button>
                <el-button plain @click="goHostNginx">
                    {{ $t('javaOps.gotoHostNginx') }}
                </el-button>
            </div>
            <div class="flex flex-wrap items-center gap-2">
                <el-select v-model="searchReq.deployMode" clearable class="w-36" :placeholder="$t('javaOps.deployMode')" @change="search">
                    <el-option value="service" :label="$t('javaOps.modeService')" />
                    <el-option value="traditional" :label="$t('javaOps.modeTraditional')" />
                </el-select>
                <el-select v-model="searchReq.status" clearable class="w-32" :placeholder="$t('commons.table.status')" @change="search">
                    <el-option value="Running" label="Running" />
                    <el-option value="Stopped" label="Stopped" />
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
            :cache-pagination="false"
            :pagination-config="paginationConfig"
            :data="items"
            @search="search"
            :heightDiff="300"
        >
            <el-table-column :label="$t('commons.table.name')" min-width="150" show-overflow-tooltip>
                <template #default="{ row }">
                    <el-text type="primary" class="cursor-pointer font-medium" @click="openEdit(row)">
                        {{ row.name }}
                    </el-text>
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

            <el-table-column :label="$t('commons.table.status')" width="130">
                <template #default="{ row }">
                    <el-tag :type="statusTagType(row.status)" size="small">{{ row.status }}</el-tag>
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
                                <el-dropdown-item @click="handleDelete(row)" style="color: var(--el-color-danger)">
                                    {{ $t('commons.button.delete') }}
                                </el-dropdown-item>
                            </el-dropdown-menu>
                        </template>
                    </el-dropdown>
                </template>
            </el-table-column>
        </ComplexTable>

        <OperateJavaApp ref="operateRef" @close="search" />
        <UpgradeJavaApp ref="upgradeRef" @close="search" />
        <LogPreviewJavaApp ref="logPreviewRef" />
    </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue';
import { useRouter } from 'vue-router';
import { JavaOps } from '@/api/interface/java-ops';
import { deleteJavaApp, operateJavaApp, searchJavaApps, switchJavaAppMode } from '@/api/modules/java-ops';
import OperateJavaApp from './operate.vue';
import UpgradeJavaApp from './upgrade.vue';
import LogPreviewJavaApp from './log-preview.vue';
import { MsgSuccess } from '@/utils/message';
import { ElMessageBox } from 'element-plus';
import i18n from '@/lang';
import { routerToFileWithPath } from '@/utils/router';

const router = useRouter();
const loading = ref(false);
const items = ref<JavaOps.JavaAppInfo[]>([]);
const operateRef = ref();
const upgradeRef = ref();
const logPreviewRef = ref();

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

const search = async () => {
    loading.value = true;
    try {
        searchReq.page = paginationConfig.currentPage;
        searchReq.pageSize = paginationConfig.pageSize;
        const res = await searchJavaApps(searchReq);
        items.value = res.data?.items || [];
        paginationConfig.total = res.data?.total || 0;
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
const goHostNginx = () => router.push('/websites/nginx');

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

const handleDelete = async (row: JavaOps.JavaAppInfo) => {
    await ElMessageBox.confirm(i18n.global.t('javaOps.deleteAppConfirm', [row.name]), i18n.global.t('commons.msg.infoTitle'), {
        type: 'warning',
    });
    await deleteJavaApp(row.id, false);
    MsgSuccess(i18n.global.t('commons.msg.deleteSuccess'));
    await search();
};

onMounted(() => {
    search();
});
</script>
