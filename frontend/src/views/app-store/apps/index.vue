<template>
    <div>
        <docker-status v-model:isActive="isActive" v-model:isExist="isExist" />
        <LayoutContent v-loading="loading" v-if="isExist" :class="{ mask: !isActive }" :title="$t('app.app', 2)">
            <template #search>
                <Tags @change="changeTag" />
            </template>
            <template #leftToolBar>
                <el-button v-permission @click="sync" type="primary" plain :disabled="syncing">
                    <span>
                        {{ customAppStoreEnabled ? $t('app.syncCustomApp') : $t('app.syncAppList') }}
                    </span>
                </el-button>
                <el-button v-permission @click="syncLocal" type="primary" plain :disabled="syncing" class="ml-2">
                    {{ $t('app.syncLocalApp') }}
                </el-button>
            </template>
            <template #rightToolBar>
                <el-checkbox class="!mr-2.5" v-model="req.showCurrentArch" @change="search(req)">
                    {{ $t('app.showCurrentArch') }}
                </el-checkbox>
                <el-checkbox
                    class="!mr-2.5"
                    v-model="req.resource"
                    true-value="all"
                    false-value="remote"
                    @change="search(req)"
                >
                    {{ $t('app.showLocal') }}
                </el-checkbox>
                <TableSearch @search="searchByName()" v-model:searchName="req.name" />
            </template>
            <template #main>
                <div>
                    <MainDiv :heightDiff="300">
                        <el-alert type="info" :title="$t('app.appHelper')" :closable="false" />
                        <el-row :gutter="5" v-if="apps.length > 0">
                            <el-col
                                class="app-col-12"
                                v-for="(app, index) in apps"
                                :key="index"
                                :xs="24"
                                :sm="12"
                                :md="8"
                                :lg="8"
                                :xl="6"
                            >
                                <AppCard :app="app" @open-install="openInstall" @open-detail="openDetail" />
                            </el-col>
                        </el-row>
                        <NoApp v-if="noApp" />
                    </MainDiv>
                    <div class="page-button">
                        <fu-table-pagination
                            v-model:current-page="paginationConfig.currentPage"
                            v-model:page-size="paginationConfig.pageSize"
                            v-bind="paginationConfig"
                            @change="search(req)"
                            :page-sizes="[30, 60, 90]"
                            :layout="isMobile ? 'total, prev, pager, next' : 'total, sizes, prev, pager, next, jumper'"
                        />
                    </div>
                </div>
            </template>
        </LayoutContent>
    </div>
    <Install ref="installRef" />
    <Detail ref="detailRef" />
    <TaskLog ref="taskLogRef" @close="refresh" />
</template>

<script lang="ts" setup>
import { useSearchState } from '@/utils/search-reset';
import { App } from '@/api/interface/app';
import { toRef, onMounted, onActivated, onDeactivated, onBeforeUnmount, reactive, ref } from 'vue';
import {
    searchApp,
    syncApp,
    syncCutomAppStore,
    syncLocalApp,
    getCurrentNodeCustomAppConfig,
    getLocalAppSyncConfig,
    dispatchLocalAppSync,
} from '@/api/modules/app';
import { searchTasks } from '@/api/modules/log';
import Install from '../detail/install/index.vue';
import router from '@/routers';
import { MsgSuccess } from '@/utils/message';
import { newUUID } from '@/utils/id';
import Detail from '../detail/index.vue';
import TaskLog from '@/components/log/task/index.vue';
import bus from '@/global/bus';
import Tags from '@/views/app-store/components/tag.vue';
import DockerStatus from '@/views/container/docker-status/index.vue';
import NoApp from '@/views/app-store/apps/no-app/index.vue';
import AppCard from '@/views/app-store/apps/app/index.vue';
import MainDiv from '@/components/main-div/index.vue';
import { jumpToInstall } from '@/utils/app';
import { useGlobalStore } from '@/composables/useGlobalStore';
const { isProductPro, isOffline, isMobile, isEnterprise, isMaster, isXpackOrEE, isAdmin } = useGlobalStore();

const paginationConfig = reactive({
    currentPage: 1,
    pageSize: 60,
    total: 0,
});

const req = reactive({
    name: '',
    tags: [],
    page: 1,
    pageSize: 60,
    resource: 'all',
    showCurrentArch: true,
});
useSearchState(
    'app-store/apps/index',
    {
        search: toRef(req, 'name'),
        page: toRef(paginationConfig, 'currentPage'),
        pageSize: toRef(paginationConfig, 'pageSize'),
    },
    { onRevisit: () => search(req) },
);

const apps = ref<App.AppItem[]>([]);
const loading = ref(false);
const canUpdate = ref(false);
const syncing = ref(false);
const installRef = ref();
const installKey = ref('');
const mainHeight = ref(0);
const detailRef = ref();
const taskLogRef = ref();
const syncCustomAppstore = ref(false);
const customAppStoreEnabled = ref(false);
const isActive = ref(false);
const isExist = ref(false);
const noApp = ref(false);

const refresh = () => {
    search(req);
};

const search = async (req: App.AppReq) => {
    loading.value = true;
    req.pageSize = paginationConfig.pageSize;
    req.page = paginationConfig.currentPage;

    const customReq = {
        page: req.page,
        pageSize: req.pageSize,
        tags: req.tags,
        name: req.name,
        resource: req.resource,
        showCurrentArch: req.showCurrentArch,
    };
    if (syncCustomAppstore.value && req.resource === 'remote') {
        customReq.resource = 'custom';
    }
    await searchApp(customReq)
        .then((res) => {
            apps.value = res.data.items;
            paginationConfig.total = res.data.total;
            if (noApp.value && apps.value.length > 0) {
                noApp.value = false;
            }
        })
        .finally(() => {
            loading.value = false;
        });
};

const openInstall = (app: App.App) => {
    if (!jumpToInstall(app.type, app.key)) {
        const params = {
            app: app,
        };
        installRef.value.acceptParams(params);
    }
};

const openDetail = (key: string) => {
    detailRef.value.acceptParams(key, 'install');
};

const openTaskLog = (taskID: string) => {
    taskLogRef.value.openWithTaskID(taskID);
};

const sync = async () => {
    syncing.value = true;
    const taskID = newUUID();
    const syncReq = {
        taskID: taskID,
    };
    try {
        let res;
        if ((isOffline.value && !isEnterprise.value) || (isProductPro.value && syncCustomAppstore.value)) {
            res = await syncCutomAppStore(syncReq);
        } else {
            res = await syncApp(syncReq);
        }
        if (res.message != '' && res.message != 'success') {
            MsgSuccess(res.message);
        } else {
            openTaskLog(taskID);
        }
        canUpdate.value = false;
        search(req);
    } finally {
        syncing.value = false;
    }
};

const syncLocal = async () => {
    const taskID = newUUID();
    const syncReq = {
        taskID: taskID,
    };
    syncing.value = true;
    try {
        const dispatch =
            isMaster.value && isXpackOrEE.value && isAdmin.value && (await getLocalAppSyncConfig()).data.enabled;
        if (dispatch) {
            await dispatchLocalAppSync(syncReq);
            taskLogRef.value.openWithTaskID(taskID, true, 'local');
        } else {
            await syncLocalApp(syncReq);
            openTaskLog(taskID);
        }
        canUpdate.value = false;
        search(req);
    } finally {
        syncing.value = false;
    }
};

const changeTag = (key: string) => {
    req.tags = [];
    if (key !== 'all') {
        req.tags = [key];
    }
    search(req);
};

const searchByName = () => {
    search(req);
};

const AUTO_SYNC_COOLDOWN_MS = 60 * 1000;
let lastAutoSyncAt = 0;
let autoSyncRunning = false;
let autoSyncPollTimer: ReturnType<typeof setTimeout> | undefined;
let mountedReady = false;
let viewActive = true;

const stopAutoSyncPoll = () => {
    if (autoSyncPollTimer !== undefined) {
        clearTimeout(autoSyncPollTimer);
        autoSyncPollTimer = undefined;
    }
};

const resolveCustomAppStoreConfig = async () => {
    if (isProductPro.value) {
        try {
            const res = await getCurrentNodeCustomAppConfig();
            if (res && res.data) {
                customAppStoreEnabled.value = res.data.status === 'Enable';
                syncCustomAppstore.value = customAppStoreEnabled.value;
            }
        } catch {}
    } else {
        syncCustomAppstore.value = isOffline.value;
    }
};

const pollAppStoreSyncCompletion = (attempt = 0) => {
    stopAutoSyncPoll();
    if (!viewActive || attempt >= 40) {
        return;
    }
    autoSyncPollTimer = setTimeout(async () => {
        if (!viewActive) {
            return;
        }
        try {
            const taskRes = await searchTasks({
                page: 1,
                pageSize: 5,
                type: 'AppStore',
                status: 'Executing',
            });
            if (!viewActive) {
                return;
            }
            if ((taskRes?.data?.total ?? 0) > 0) {
                pollAppStoreSyncCompletion(attempt + 1);
                return;
            }
        } catch {}
        await search(req);
        bus.emit('upgrade', true);
    }, 1500);
};

const autoSyncAppStore = async () => {
    if (autoSyncRunning || !viewActive) {
        return;
    }
    const now = Date.now();
    if (apps.value.length > 0 && now - lastAutoSyncAt < AUTO_SYNC_COOLDOWN_MS) {
        return;
    }
    autoSyncRunning = true;
    lastAutoSyncAt = now;
    const silentConfig = { errorMessageMode: 'manual' as const, skipErrorMessage: true };
    let startedRemoteTask = false;
    try {
        const localSyncPromise = (async () => {
            try {
                const dispatch =
                    isMaster.value &&
                    isXpackOrEE.value &&
                    isAdmin.value &&
                    (await getLocalAppSyncConfig().catch(() => null))?.data?.enabled;
                if (dispatch) {
                    await dispatchLocalAppSync({ taskID: '' }, silentConfig);
                } else {
                    await syncLocalApp({ taskID: '' }, silentConfig);
                }
            } catch {}
        })();

        const remoteSyncPromise = (async () => {
            try {
                const syncReq = { taskID: newUUID() };
                const res =
                    (isOffline.value && !isEnterprise.value) || (isProductPro.value && syncCustomAppstore.value)
                        ? await syncCutomAppStore(syncReq, silentConfig)
                        : await syncApp(syncReq, silentConfig);
                if (res && (res.message === '' || res.message === 'success')) {
                    startedRemoteTask = true;
                }
            } catch {}
        })();

        await Promise.all([localSyncPromise, remoteSyncPromise]);
        if (!viewActive) {
            return;
        }
        if (startedRemoteTask || apps.value.length === 0) {
            pollAppStoreSyncCompletion();
        } else {
            stopAutoSyncPoll();
            autoSyncPollTimer = setTimeout(() => {
                if (viewActive) {
                    void search(req);
                    bus.emit('upgrade', true);
                }
            }, 800);
        }
    } finally {
        autoSyncRunning = false;
    }
};

onMounted(async () => {
    viewActive = true;
    bus.on('refreshApp', () => {
        search(req);
    });
    if (router.currentRoute.value.query.install) {
        installKey.value = String(router.currentRoute.value.query.install);
        const params = {
            app: {
                key: installKey.value,
            },
        };
        if (installKey.value !== 'vllm' || !jumpToInstall('', installKey.value)) {
            installRef.value.acceptParams(params);
        }
    }
    await resolveCustomAppStoreConfig();
    await search(req);
    mountedReady = true;
    void autoSyncAppStore();
    mainHeight.value = window.innerHeight - 380;
    window.onresize = () => {
        return (() => {
            mainHeight.value = window.innerHeight - 380;
        })();
    };
});

onActivated(() => {
    viewActive = true;
    if (mountedReady) {
        void autoSyncAppStore();
    }
});

onDeactivated(() => {
    viewActive = false;
    stopAutoSyncPoll();
});

onBeforeUnmount(() => {
    viewActive = false;
    stopAutoSyncPoll();
});
</script>

<style lang="scss" scoped>
.header {
    padding-bottom: 10px;
}

@media only screen and (min-width: 768px) and (max-width: 1200px) {
    .app-col-12 {
        max-width: 50%;
        flex: 0 0 50%;
    }
}

.page-button {
    float: right;
    margin-bottom: 10px;
    margin-top: 10px;
}
</style>
