<template>
    <div v-loading="loading" class="ecosystem-page">
        <docker-status
            v-model:isActive="isActive"
            v-model:isExist="isExist"
            v-model:loading="loading"
            @search="fetchStacks"
        />

        <LayoutContent v-if="isExist" :title="$t('ecosystem.title')" :class="{ mask: !isActive }">
            <template #prompt>
                <div class="eco-subtitle">
                    <span>{{ $t('ecosystem.subtitle') }}</span>
                    <div class="eco-stats">
                        <el-tag type="info" effect="plain" round>
                            {{ $t('ecosystem.deployedCount', [deployedTotal]) }}
                        </el-tag>
                        <el-tag type="success" effect="light" round>
                            {{ $t('ecosystem.runningCount', [runningTotal]) }}
                        </el-tag>
                    </div>
                </div>
            </template>

            <template #leftToolBar>
                <div class="eco-cat-tabs">
                    <button
                        v-for="cat in categories"
                        :key="cat.value"
                        type="button"
                        class="eco-cat-pill"
                        :class="{ 'is-active': activeCategory === cat.value }"
                        @click="activeCategory = cat.value"
                    >
                        {{ cat.label }}
                    </button>
                </div>
            </template>

            <template #rightToolBar>
                <TableSearch v-model:searchName="searchQuery" :placeholder="$t('ecosystem.searchPlaceholder')" />
                <el-button v-permission type="primary" plain @click="openCustomSuiteEditor()">
                    <el-icon class="mr-1"><Plus /></el-icon>
                    {{ $t('ecosystem.customSuiteBtn') }}
                </el-button>
                <el-button v-permission plain @click="openSourcesDialog">
                    {{ $t('ecosystem.remoteSourcesBtn') }}
                </el-button>
                <el-button plain @click="openCustomAppCreator">
                    {{ $t('ecosystem.addCustomShortcut') }}
                </el-button>
                <TableRefresh @search="refreshAll" />
            </template>

            <template #main>
                <div v-if="filteredSuites.length === 0" class="eco-empty">
                    <el-empty :description="$t('ecosystem.noMatchingApps')" />
                </div>

                <div v-else class="eco-grid">
                    <article
                        v-for="suite in filteredSuites"
                        :key="suite.key"
                        class="eco-card"
                        :class="{ 'is-running': getStatus(suite) === 'running' }"
                    >
                        <div class="eco-card-top">
                            <OsAppIcon :icon-key="suite.iconKey" size="md" />
                            <div class="eco-card-title-wrap">
                                <div class="eco-card-title-row">
                                    <h3 class="eco-card-title">{{ suite.name }}</h3>
                                    <div class="eco-card-badges">
                                        <el-tag
                                            v-if="suite.origin === 'custom'"
                                            size="small"
                                            type="primary"
                                            effect="plain"
                                            round
                                        >
                                            {{ $t('ecosystem.originCustom') }}
                                        </el-tag>
                                        <el-tag
                                            v-else-if="suite.origin === 'remote'"
                                            size="small"
                                            type="warning"
                                            effect="plain"
                                            round
                                        >
                                            {{ suite.sourceName || $t('ecosystem.originRemote') }}
                                        </el-tag>
                                        <el-tag
                                            v-if="getStatus(suite) === 'running'"
                                            size="small"
                                            type="success"
                                            effect="light"
                                            round
                                        >
                                            {{ $t('ecosystem.statusRunning') }}
                                        </el-tag>
                                        <el-tag
                                            v-else-if="getStatus(suite) === 'partial'"
                                            size="small"
                                            type="warning"
                                            effect="light"
                                            round
                                        >
                                            {{ $t('ecosystem.statusPartial') }}
                                        </el-tag>
                                        <el-tag
                                            v-else-if="getStatus(suite) === 'stopped'"
                                            size="small"
                                            type="info"
                                            effect="light"
                                            round
                                        >
                                            {{ $t('ecosystem.statusStopped') }}
                                        </el-tag>
                                        <el-tag v-else size="small" effect="plain" round>
                                            {{ $t('ecosystem.statusAvailable') }}
                                        </el-tag>
                                    </div>
                                </div>
                                <div class="eco-card-meta font-mono-num">
                                    <span>{{ $t('ecosystem.defaultPort') }}: {{ getSuitePort(suite) }}</span>
                                    <span v-if="findStack(suite)" class="eco-synced-badge">
                                        · {{ $t('ecosystem.desktopSyncTip') }}
                                    </span>
                                </div>
                            </div>
                        </div>

                        <p class="eco-card-desc">{{ suite.summary }}</p>

                        <div class="eco-tags">
                            <span v-for="tag in suite.tags" :key="tag" class="eco-tag">{{ tag }}</span>
                        </div>

                        <div class="eco-card-actions">
                            <template v-if="findStack(suite)">
                                <el-button
                                    v-if="getStatus(suite) === 'running' || getStatus(suite) === 'partial'"
                                    type="primary"
                                    size="small"
                                    @click="openSuiteWebUI(suite)"
                                >
                                    <el-icon class="mr-1"><TopRight /></el-icon>
                                    {{ $t('ecosystem.openWebUI') }}
                                </el-button>
                                <el-button
                                    v-else
                                    v-permission
                                    type="primary"
                                    size="small"
                                    :loading="operatingKey === suite.key"
                                    @click="operateStack(suite, 'up')"
                                >
                                    {{ $t('ecosystem.start') }}
                                </el-button>

                                <el-button
                                    v-if="getStatus(suite) === 'running' || getStatus(suite) === 'partial'"
                                    v-permission
                                    size="small"
                                    :loading="operatingKey === suite.key"
                                    @click="operateStack(suite, 'stop')"
                                >
                                    {{ $t('ecosystem.stop') }}
                                </el-button>
                                <el-button
                                    v-permission
                                    size="small"
                                    :loading="operatingKey === suite.key"
                                    @click="operateStack(suite, 'restart')"
                                >
                                    {{ $t('ecosystem.restart') }}
                                </el-button>
                                <el-button
                                    v-permission
                                    size="small"
                                    type="danger"
                                    plain
                                    :loading="operatingKey === suite.key"
                                    @click="openUninstallDialog(suite)"
                                >
                                    {{ $t('ecosystem.uninstall') }}
                                </el-button>
                            </template>

                            <template v-else>
                                <el-button v-permission type="primary" size="small" @click="openDeployDialog(suite)">
                                    <el-icon class="mr-1"><Promotion /></el-icon>
                                    {{ $t('ecosystem.deploy') }}
                                </el-button>
                                <el-button v-if="suite.repoUrl" size="small" link @click="openExternalUrl(suite.repoUrl)">
                                    {{ $t('ecosystem.projectLink') }}
                                </el-button>
                                <el-button
                                    v-if="suite.origin === 'custom'"
                                    v-permission
                                    size="small"
                                    link
                                    type="primary"
                                    @click="openCustomSuiteEditor(suite)"
                                >
                                    {{ $t('commons.button.edit') }}
                                </el-button>
                                <el-button
                                    v-if="suite.origin === 'custom'"
                                    v-permission
                                    size="small"
                                    link
                                    type="danger"
                                    @click="onDeleteCustomSuite(suite)"
                                >
                                    {{ $t('commons.button.delete') }}
                                </el-button>
                            </template>
                        </div>
                    </article>
                </div>
            </template>
        </LayoutContent>

        <!-- Deploy Wizard Dialog -->
        <DialogPro
            v-model="deployVisible"
            :title="$t('ecosystem.deployTitle', [activeSuite?.name || ''])"
            size="large"
            :show-close="!deploying"
        >
            <el-form v-if="activeSuite" label-position="top">
                <el-row :gutter="16">
                    <el-col :xs="24" :sm="12">
                        <el-form-item :label="$t('ecosystem.stackName')">
                            <el-input v-model.trim="deployForm.stackName" />
                        </el-form-item>
                    </el-col>
                    <el-col :xs="24" :sm="12">
                        <el-form-item :label="$t('ecosystem.webPort')">
                            <el-input-number v-model="deployForm.port" :min="1" :max="65535" class="w-full" />
                        </el-form-item>
                    </el-col>
                </el-row>

                <el-row :gutter="16">
                    <el-col :xs="24" :sm="14">
                        <el-form-item :label="$t('ecosystem.dataDir')">
                            <el-input v-model.trim="deployForm.dataDir" />
                        </el-form-item>
                    </el-col>
                    <el-col :xs="24" :sm="10">
                        <el-form-item :label="$t('ecosystem.timezone')">
                            <el-input v-model.trim="deployForm.tz" />
                        </el-form-item>
                    </el-col>
                </el-row>

                <div class="flex items-center justify-between mb-3">
                    <el-checkbox v-model="deployForm.forcePull">{{ $t('ecosystem.forcePull') }}</el-checkbox>
                    <el-button link type="primary" @click="showAdvancedYaml = !showAdvancedYaml">
                        {{ $t('ecosystem.advancedYaml') }}
                    </el-button>
                </div>

                <div v-if="showAdvancedYaml" class="eco-yaml-box">
                    <el-form-item :label="$t('ecosystem.composeYaml')">
                        <CodemirrorPro v-model="deployForm.composeYaml" mode="yaml" :heightDiff="460" />
                    </el-form-item>
                    <el-form-item :label="$t('ecosystem.envVars')">
                        <el-input v-model="deployForm.envText" type="textarea" :rows="3" />
                    </el-form-item>
                </div>
            </el-form>

            <template #footer>
                <el-button :disabled="deploying" @click="deployVisible = false">
                    {{ $t('commons.button.cancel') }}
                </el-button>
                <el-button type="primary" :loading="deploying" @click="submitDeploy">
                    {{ $t('ecosystem.deploy') }}
                </el-button>
            </template>
        </DialogPro>

        <!-- Uninstall Confirmation Dialog -->
        <DialogPro v-model="uninstallVisible" :title="$t('ecosystem.uninstall')" size="small">
            <p class="leading-6">
                {{ $t('ecosystem.uninstallConfirm', [uninstallSuite?.name || '']) }}
            </p>
            <div class="mt-4">
                <el-checkbox v-model="uninstallWithFile">
                    {{ $t('ecosystem.deleteDataFiles') }}
                </el-checkbox>
            </div>
            <template #footer>
                <el-button @click="uninstallVisible = false">{{ $t('commons.button.cancel') }}</el-button>
                <el-button type="danger" :loading="operatingKey !== ''" @click="confirmUninstall">
                    {{ $t('ecosystem.uninstall') }}
                </el-button>
            </template>
        </DialogPro>

        <!-- Custom Compose Suite Editor Dialog -->
        <DialogPro v-model="suiteEditorVisible" :title="$t('ecosystem.suiteEditorTitle')" size="large">
            <el-form :model="suiteEditorForm" label-position="top">
                <el-row :gutter="16">
                    <el-col :xs="24" :sm="8">
                        <el-form-item :label="$t('ecosystem.suiteKey')" required>
                            <el-input
                                v-model.trim="suiteEditorForm.key"
                                :disabled="suiteEditorEditing"
                                placeholder="my-app"
                            />
                        </el-form-item>
                    </el-col>
                    <el-col :xs="24" :sm="8">
                        <el-form-item :label="$t('ecosystem.suiteName')" required>
                            <el-input v-model.trim="suiteEditorForm.name" placeholder="My Internal Service" />
                        </el-form-item>
                    </el-col>
                    <el-col :xs="24" :sm="8">
                        <el-form-item :label="$t('ecosystem.suiteCategory')" required>
                            <el-select v-model="suiteEditorForm.category" class="w-full">
                                <el-option
                                    v-for="cat in categories.filter((c) => c.value !== 'all')"
                                    :key="cat.value"
                                    :label="cat.label"
                                    :value="cat.value"
                                />
                            </el-select>
                        </el-form-item>
                    </el-col>
                </el-row>
                <el-row :gutter="16">
                    <el-col :xs="24" :sm="8">
                        <el-form-item :label="$t('ecosystem.defaultPort')" required>
                            <el-input-number v-model="suiteEditorForm.defaultPort" :min="1" :max="65535" class="w-full" />
                        </el-form-item>
                    </el-col>
                    <el-col :xs="24" :sm="8">
                        <el-form-item :label="$t('ecosystem.suiteTags')">
                            <el-input v-model="suiteEditorTagsText" placeholder="Go, Internal, Web" />
                        </el-form-item>
                    </el-col>
                    <el-col :xs="24" :sm="8">
                        <el-form-item :label="$t('ecosystem.suiteRepoUrl')">
                            <el-input v-model.trim="suiteEditorForm.repoUrl" placeholder="https://..." />
                        </el-form-item>
                    </el-col>
                </el-row>
                <el-form-item :label="$t('ecosystem.suiteSummary')">
                    <el-input v-model="suiteEditorForm.summary" />
                </el-form-item>
                <el-form-item :label="$t('ecosystem.composeYaml')" required>
                    <div class="w-full">
                        <div class="text-xs text-gray-400 mb-1">{{ $t('ecosystem.suiteComposeTip') }}</div>
                        <CodemirrorPro v-model="suiteEditorForm.composeYaml" mode="yaml" :heightDiff="520" />
                    </div>
                </el-form-item>
                <el-form-item :label="$t('ecosystem.envVars')">
                    <el-input v-model="suiteEditorForm.envTemplate" type="textarea" :rows="2" placeholder="KEY=VALUE" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="suiteEditorVisible = false">{{ $t('commons.button.cancel') }}</el-button>
                <el-button type="primary" :loading="savingSuite" @click="onSaveCustomSuite">
                    {{ $t('commons.button.confirm') }}
                </el-button>
            </template>
        </DialogPro>

        <!-- Dynamic Remote Sources Dialog -->
        <DialogPro v-model="sourcesVisible" :title="$t('ecosystem.sourcesTitle')" size="large">
            <el-alert :title="$t('ecosystem.sourcesTip')" type="info" :closable="false" show-icon class="mb-4" />

            <div class="flex flex-wrap items-center gap-2 mb-3">
                <el-input v-model.trim="newSourceForm.name" :placeholder="$t('ecosystem.sourceName')" class="w-40" />
                <el-input v-model.trim="newSourceForm.url" :placeholder="$t('ecosystem.sourceUrl')" class="flex-1 min-w-60" />
                <el-button type="primary" :loading="savingSource" @click="onAddRemoteSource">
                    {{ $t('ecosystem.addSource') }}
                </el-button>
                <el-button :loading="syncingSources" @click="onSyncSources">
                    {{ $t('ecosystem.syncSources') }}
                </el-button>
            </div>

            <el-table :data="remoteSources" size="small" border>
                <el-table-column prop="name" :label="$t('ecosystem.sourceName')" width="140" />
                <el-table-column prop="url" :label="$t('ecosystem.sourceUrl')" min-width="240" show-overflow-tooltip />
                <el-table-column prop="suiteCount" label="Suites" width="80" align="center" />
                <el-table-column prop="lastSyncAt" :label="$t('commons.table.date')" width="155" />
                <el-table-column prop="lastError" :label="$t('commons.table.status')" min-width="140" show-overflow-tooltip>
                    <template #default="{ row }">
                        <el-tag v-if="row.lastError" size="small" type="danger">{{ row.lastError }}</el-tag>
                        <el-tag v-else-if="row.lastSyncAt" size="small" type="success">OK</el-tag>
                        <span v-else class="text-xs text-gray-400">-</span>
                    </template>
                </el-table-column>
                <el-table-column :label="$t('commons.table.operate')" width="90" align="center">
                    <template #default="{ row }">
                        <el-button link type="danger" size="small" @click="onDeleteRemoteSource(row)">
                            {{ $t('commons.button.delete') }}
                        </el-button>
                    </template>
                </el-table-column>
            </el-table>
            <template #footer>
                <el-button @click="sourcesVisible = false">{{ $t('commons.button.cancel') }}</el-button>
            </template>
        </DialogPro>

        <TaskLog ref="taskLogRef" width="70%" @close="onTaskLogClose" />
        <CustomAppModal v-if="!isEmbeddedIframe" />
    </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { Plus, Promotion, TopRight } from '@element-plus/icons-vue';
import DockerStatus from '@/views/container/docker-status/index.vue';
import CodemirrorPro from '@/components/codemirror-pro/index.vue';
import TaskLog from '@/components/log/task/index.vue';
import OsAppIcon from '@/layout/components/DesktopOS/OsAppIcon.vue';
import CustomAppModal from '@/layout/components/DesktopOS/CustomAppModal.vue';
import { composeOperate, searchCompose, testCompose, upCompose } from '@/api/modules/container';
import {
    deleteEcosystemCustomSuite,
    deleteEcosystemRemoteSource,
    getEcosystemCatalog,
    saveEcosystemCustomSuite,
    saveEcosystemRemoteSource,
    type EcosystemSourceDTO,
} from '@/api/modules/ecosystem';
import { loadBaseDir } from '@/api/modules/setting';
import type { Container } from '@/api/interface/container';
import { ElMessageBox } from 'element-plus';
import { DesktopStore } from '@/store/modules/desktop';
import { GlobalStore } from '@/store';
import { OS_MSG } from '@/utils/os-bridge';
import { MsgError, MsgSuccess } from '@/utils/message';
import { newUUID } from '@/utils/id';
import i18n from '@/lang';
import {
    ECOSYSTEM_CATALOG,
    buildEcosystemDesktopApps,
    buildSuiteDefFromDTO,
    extractPortFromContainers,
    parseEnvPort,
    resolveComposeStatus,
    type EcosystemCategory,
    type EcosystemSuiteDef,
} from './catalog';

const desktopStore = DesktopStore();
const globalStore = GlobalStore();
const isEmbeddedIframe = typeof window !== 'undefined' && window.self !== window.top;

const loading = ref(false);
const isActive = ref(false);
const isExist = ref(false);
const baseDir = ref('/opt/zhiops');
const composeList = ref<Container.ComposeInfo[]>([]);

const searchQuery = ref('');
const activeCategory = ref<EcosystemCategory>('all');
const operatingKey = ref('');
const taskLogRef = ref();

const categories = computed(() => [
    { value: 'all' as const, label: i18n.global.t('ecosystem.catAll') },
    { value: 'storage' as const, label: i18n.global.t('ecosystem.catStorage') },
    { value: 'media' as const, label: i18n.global.t('ecosystem.catMedia') },
    { value: 'dev' as const, label: i18n.global.t('ecosystem.catDev') },
    { value: 'ops' as const, label: i18n.global.t('ecosystem.catOps') },
    { value: 'ai' as const, label: i18n.global.t('ecosystem.catAi') },
    { value: 'home' as const, label: i18n.global.t('ecosystem.catHome') },
    { value: 'security' as const, label: i18n.global.t('ecosystem.catSecurity') },
]);

const stackMap = computed(() => {
    const map = new Map<string, Container.ComposeInfo>();
    for (const item of composeList.value) {
        map.set(item.name.toLowerCase(), item);
    }
    return map;
});

const findStack = (suite: EcosystemSuiteDef): Container.ComposeInfo | undefined => {
    return stackMap.value.get(`eco-${suite.key}`) || stackMap.value.get(suite.key);
};

const getStatus = (suite: EcosystemSuiteDef) => {
    return resolveComposeStatus(findStack(suite));
};

const getSuitePort = (suite: EcosystemSuiteDef): string => {
    const stack = findStack(suite);
    if (!stack) return String(suite.defaultPort);
    return extractPortFromContainers(stack.containers) || parseEnvPort(stack.env) || String(suite.defaultPort);
};

const dynamicSuites = ref<EcosystemSuiteDef[]>([]);
const remoteSources = ref<EcosystemSourceDTO[]>([]);

const allSuites = computed<EcosystemSuiteDef[]>(() => {
    const map = new Map<string, EcosystemSuiteDef>();
    for (const s of ECOSYSTEM_CATALOG) {
        map.set(s.key, { ...s, origin: 'builtin' });
    }
    for (const s of dynamicSuites.value) {
        map.set(s.key, s);
    }
    return Array.from(map.values());
});

const deployedTotal = computed(() => allSuites.value.filter((s) => Boolean(findStack(s))).length);
const runningTotal = computed(() => allSuites.value.filter((s) => getStatus(s) === 'running').length);

const filteredSuites = computed(() => {
    const q = searchQuery.value.trim().toLowerCase();
    return allSuites.value.filter((suite) => {
        if (activeCategory.value !== 'all' && suite.category !== activeCategory.value) {
            return false;
        }
        if (!q) return true;
        return (
            suite.name.toLowerCase().includes(q) ||
            suite.key.toLowerCase().includes(q) ||
            suite.summary.toLowerCase().includes(q) ||
            suite.tags.some((tag) => tag.toLowerCase().includes(q))
        );
    });
});

const loadDynamicCatalog = async (sync = false) => {
    try {
        const res = await getEcosystemCatalog(sync);
        const remoteList = (res.data?.remoteSuites || []).map((dto) => buildSuiteDefFromDTO({ ...dto, origin: 'remote' }));
        const customList = (res.data?.customSuites || []).map((dto) => buildSuiteDefFromDTO({ ...dto, origin: 'custom' }));
        dynamicSuites.value = [...remoteList, ...customList];
        remoteSources.value = res.data?.sources || [];
    } catch {
        // fallback gracefully to builtin catalog
    }
};

const refreshAll = async () => {
    await Promise.all([loadDynamicCatalog(false), fetchStacks()]);
};

const notifyParentEcosystemSync = () => {
    const hostname = typeof window !== 'undefined' ? window.location.hostname : 'localhost';
    const ecoApps = buildEcosystemDesktopApps(composeList.value, hostname, dynamicSuites.value);
    desktopStore.setEcosystemWebApps(ecoApps);
    if (isEmbeddedIframe) {
        window.parent.postMessage({ type: OS_MSG.SYNC_ECOSYSTEM }, window.location.origin);
    }
};

const fetchStacks = async () => {
    if (!isExist.value || !isActive.value) return;
    loading.value = true;
    try {
        const res = await searchCompose({
            info: '',
            page: 1,
            pageSize: 200,
            excludeAppStore: false,
        });
        composeList.value = res.data?.items || [];
        notifyParentEcosystemSync();
    } catch {
        composeList.value = [];
    } finally {
        loading.value = false;
    }
};

const openCustomAppCreator = () => {
    if (isEmbeddedIframe) {
        window.parent.postMessage({ type: OS_MSG.OPEN_CUSTOM_APP }, window.location.origin);
        return;
    }
    desktopStore.openCustomAppModal(null);
};

const openSuiteWebUI = (suite: EcosystemSuiteDef) => {
    const rawHost =
        globalStore.currentNode && globalStore.currentNode !== 'local' && globalStore.currentNodeAddr
            ? globalStore.currentNodeAddr.trim()
            : window.location.hostname;
    const formattedHost = rawHost.includes(':') && !rawHost.startsWith('[') ? `[${rawHost}]` : rawHost;
    const port = getSuitePort(suite);
    const url = `http://${formattedHost}:${port}`;
    window.open(url, '_blank', 'noopener,noreferrer');
};

const openExternalUrl = (url: string) => {
    window.open(url, '_blank', 'noopener,noreferrer');
};

// Deploy Wizard
const deployVisible = ref(false);
const deploying = ref(false);
const showAdvancedYaml = ref(false);
const activeSuite = ref<EcosystemSuiteDef | null>(null);
const deployForm = reactive({
    stackName: '',
    port: 8080,
    dataDir: '',
    tz: 'Asia/Shanghai',
    forcePull: false,
    composeYaml: '',
    envText: '',
});

const regenerateYamlFromForm = () => {
    if (!activeSuite.value) return;
    const built = activeSuite.value.buildCompose({
        port: Number(deployForm.port) || activeSuite.value.defaultPort,
        dataDir: deployForm.dataDir || `${baseDir.value}/ecosystem/${activeSuite.value.key}`,
        tz: deployForm.tz || 'Asia/Shanghai',
    });
    deployForm.composeYaml = built.compose;
    deployForm.envText = built.env;
};

watch(
    () => [deployForm.port, deployForm.dataDir, deployForm.tz],
    () => {
        if (deployVisible.value && !showAdvancedYaml.value) {
            regenerateYamlFromForm();
        }
    },
);

const openDeployDialog = async (suite: EcosystemSuiteDef) => {
    activeSuite.value = suite;
    showAdvancedYaml.value = false;
    deployForm.stackName = `eco-${suite.key}`;
    deployForm.port = suite.defaultPort;
    deployForm.dataDir = `${baseDir.value.replace(/\/$/, '')}/ecosystem/${suite.key}`;
    deployForm.tz = 'Asia/Shanghai';
    deployForm.forcePull = false;
    regenerateYamlFromForm();
    deployVisible.value = true;
};

const submitDeploy = async () => {
    if (!activeSuite.value || deploying.value) return;
    if (!/^[a-z0-9][a-z0-9_-]{0,255}$/.test(deployForm.stackName)) {
        MsgError(i18n.global.t('commons.rule.composeName'));
        return;
    }
    deploying.value = true;
    try {
        const taskID = newUUID();
        const payload = {
            taskID,
            name: deployForm.stackName,
            dirName: deployForm.stackName,
            from: 'edit',
            path: '',
            file: deployForm.composeYaml,
            template: 0,
            env: deployForm.envText,
            forcePull: deployForm.forcePull,
        };
        const check = await testCompose(payload);
        if (!check.data) return;
        await upCompose(payload);
        deployVisible.value = false;
        MsgSuccess(i18n.global.t('ecosystem.deploySuccess'));
        taskLogRef.value?.openWithTaskID(taskID);
    } finally {
        deploying.value = false;
    }
};

const operateStack = async (suite: EcosystemSuiteDef, operation: 'up' | 'stop' | 'restart') => {
    const stack = findStack(suite);
    if (!stack || operatingKey.value) return;
    operatingKey.value = suite.key;
    try {
        await composeOperate({
            name: stack.name,
            path: stack.path,
            operation,
            withFile: false,
            force: false,
        });
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        await fetchStacks();
    } finally {
        operatingKey.value = '';
    }
};

// Uninstall
const uninstallVisible = ref(false);
const uninstallSuite = ref<EcosystemSuiteDef | null>(null);
const uninstallWithFile = ref(false);

const openUninstallDialog = (suite: EcosystemSuiteDef) => {
    uninstallSuite.value = suite;
    uninstallWithFile.value = false;
    uninstallVisible.value = true;
};

const confirmUninstall = async () => {
    if (!uninstallSuite.value) return;
    const stack = findStack(uninstallSuite.value);
    if (!stack) return;
    operatingKey.value = uninstallSuite.value.key;
    try {
        await composeOperate({
            name: stack.name,
            path: stack.path,
            operation: 'delete',
            withFile: uninstallWithFile.value,
            force: true,
        });
        uninstallVisible.value = false;
        MsgSuccess(i18n.global.t('commons.msg.deleteSuccess'));
        await fetchStacks();
    } finally {
        operatingKey.value = '';
    }
};

const suiteEditorVisible = ref(false);
const suiteEditorEditing = ref(false);
const savingSuite = ref(false);
const suiteEditorTagsText = ref('');
const suiteEditorForm = reactive({
    key: '',
    name: '',
    category: 'ops' as Exclude<EcosystemCategory, 'all'>,
    iconKey: 'containers',
    defaultPort: 8080,
    summary: '',
    repoUrl: '',
    composeYaml: `services:\n  app:\n    image: nginx:alpine\n    restart: unless-stopped\n    ports:\n      - "\${PORT}:80"\n    environment:\n      - TZ=\${TZ}\n`,
    envTemplate: '',
});

const openCustomSuiteEditor = (suite?: EcosystemSuiteDef) => {
    if (suite) {
        suiteEditorEditing.value = true;
        suiteEditorForm.key = suite.key;
        suiteEditorForm.name = suite.name;
        suiteEditorForm.category = suite.category;
        suiteEditorForm.iconKey = suite.iconKey || 'containers';
        suiteEditorForm.defaultPort = suite.defaultPort;
        suiteEditorForm.summary = suite.summary;
        suiteEditorForm.repoUrl = suite.repoUrl;
        suiteEditorForm.composeYaml = suite.rawComposeYaml || '';
        suiteEditorForm.envTemplate = suite.rawEnvTemplate || '';
        suiteEditorTagsText.value = (suite.tags || []).join(', ');
    } else {
        suiteEditorEditing.value = false;
        suiteEditorForm.key = '';
        suiteEditorForm.name = '';
        suiteEditorForm.category = 'ops';
        suiteEditorForm.iconKey = 'containers';
        suiteEditorForm.defaultPort = 8080;
        suiteEditorForm.summary = '';
        suiteEditorForm.repoUrl = '';
        suiteEditorForm.composeYaml = `services:\n  app:\n    image: nginx:alpine\n    restart: unless-stopped\n    ports:\n      - "\${PORT}:80"\n    environment:\n      - TZ=\${TZ}\n`;
        suiteEditorForm.envTemplate = '';
        suiteEditorTagsText.value = '';
    }
    suiteEditorVisible.value = true;
};

const onSaveCustomSuite = async () => {
    if (!suiteEditorForm.key || !suiteEditorForm.name || !suiteEditorForm.composeYaml.trim()) {
        MsgError(i18n.global.t('commons.rule.requiredInput'));
        return;
    }
    savingSuite.value = true;
    try {
        const tags = suiteEditorTagsText.value
            .split(/[,，]/)
            .map((s) => s.trim())
            .filter(Boolean);
        await saveEcosystemCustomSuite({
            key: suiteEditorForm.key.toLowerCase(),
            name: suiteEditorForm.name,
            category: suiteEditorForm.category,
            iconKey: suiteEditorForm.iconKey,
            defaultPort: suiteEditorForm.defaultPort,
            tags,
            summary: suiteEditorForm.summary,
            repoUrl: suiteEditorForm.repoUrl,
            composeYaml: suiteEditorForm.composeYaml,
            envTemplate: suiteEditorForm.envTemplate,
        });
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        suiteEditorVisible.value = false;
        await loadDynamicCatalog(false);
    } finally {
        savingSuite.value = false;
    }
};

const onDeleteCustomSuite = async (suite: EcosystemSuiteDef) => {
    try {
        await ElMessageBox.confirm(i18n.global.t('commons.msg.delete'), i18n.global.t('commons.button.delete'), {
            type: 'warning',
        });
    } catch {
        return;
    }
    await deleteEcosystemCustomSuite(suite.key);
    MsgSuccess(i18n.global.t('commons.msg.deleteSuccess'));
    await loadDynamicCatalog(false);
};

const sourcesVisible = ref(false);
const savingSource = ref(false);
const syncingSources = ref(false);
const newSourceForm = reactive({ name: '', url: '' });

const openSourcesDialog = async () => {
    sourcesVisible.value = true;
    await loadDynamicCatalog(false);
};

const onAddRemoteSource = async () => {
    if (!newSourceForm.name || !newSourceForm.url) {
        MsgError(i18n.global.t('commons.rule.requiredInput'));
        return;
    }
    savingSource.value = true;
    try {
        await saveEcosystemRemoteSource({
            name: newSourceForm.name,
            url: newSourceForm.url,
            enabled: true,
        });
        newSourceForm.name = '';
        newSourceForm.url = '';
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        await loadDynamicCatalog(true);
    } finally {
        savingSource.value = false;
    }
};

const onSyncSources = async () => {
    syncingSources.value = true;
    try {
        await loadDynamicCatalog(true);
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
    } finally {
        syncingSources.value = false;
    }
};

const onDeleteRemoteSource = async (row: EcosystemSourceDTO) => {
    if (!row.id) return;
    await deleteEcosystemRemoteSource(row.id);
    MsgSuccess(i18n.global.t('commons.msg.deleteSuccess'));
    await loadDynamicCatalog(true);
};

const onTaskLogClose = () => {
    fetchStacks();
};

onMounted(async () => {
    await loadDynamicCatalog(false);
    try {
        const res = await loadBaseDir();
        if (res.data) baseDir.value = res.data;
    } catch {}
});
</script>

<style scoped lang="scss">
.ecosystem-page {
    min-height: 100%;
}

.eco-subtitle {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
}

.eco-stats {
    display: flex;
    align-items: center;
    gap: 8px;
}

.eco-cat-tabs {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
}

.eco-cat-pill {
    padding: 5px 12px;
    border-radius: 999px;
    border: 1px solid var(--el-border-color);
    background: var(--el-fill-color-blank);
    color: var(--el-text-color-regular);
    font-size: 12.5px;
    cursor: pointer;
    transition: all 0.16s ease;

    &:hover {
        border-color: var(--el-color-primary-light-5);
        color: var(--el-color-primary);
    }

    &.is-active {
        border-color: var(--el-color-primary);
        background: var(--el-color-primary-light-9);
        color: var(--el-color-primary);
        font-weight: 600;
    }
}

.eco-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
    gap: 16px;
}

.eco-card {
    display: flex;
    flex-direction: column;
    gap: 12px;
    padding: 16px;
    border-radius: 14px;
    border: 1px solid var(--el-border-color-light);
    background: var(--el-bg-color-overlay);
    transition:
        border-color 0.16s ease,
        box-shadow 0.16s ease,
        transform 0.16s ease;

    &:hover {
        border-color: var(--el-color-primary-light-5);
        box-shadow: 0 10px 24px -12px rgba(2, 6, 23, 0.25);
        transform: translateY(-1px);
    }

    &.is-running {
        border-color: rgba(16, 185, 129, 0.38);
    }
}

.eco-card-top {
    display: flex;
    align-items: center;
    gap: 12px;
}

.eco-card-title-wrap {
    flex: 1;
    min-width: 0;
}

.eco-card-title-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
}

.eco-card-badges {
    display: inline-flex;
    align-items: center;
    flex-wrap: wrap;
    justify-content: flex-end;
    gap: 4px;
    flex-shrink: 0;
}

.eco-card-title {
    margin: 0;
    font-size: 15.5px;
    font-weight: 600;
    color: var(--el-text-color-primary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.eco-card-meta {
    margin-top: 3px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
}

.eco-synced-badge {
    color: var(--el-color-primary);
}

.eco-card-desc {
    margin: 0;
    flex: 1;
    font-size: 12.5px;
    line-height: 1.55;
    color: var(--el-text-color-regular);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
}

.eco-tags {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
}

.eco-tag {
    padding: 2px 8px;
    border-radius: 6px;
    background: var(--el-fill-color-light);
    color: var(--el-text-color-secondary);
    font-size: 11px;
}

.eco-card-actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    padding-top: 8px;
    border-top: 1px solid var(--el-border-color-lighter);
}

.eco-empty {
    padding: 40px 0;
}

.eco-yaml-box {
    padding-top: 8px;
    border-top: 1px dashed var(--el-border-color);
}
</style>
