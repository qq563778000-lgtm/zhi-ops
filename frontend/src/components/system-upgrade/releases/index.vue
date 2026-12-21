<template>
    <DrawerPro v-model="drawerVisible" :header="$t('setting.release')" @close="handleClose" size="large">
        <div class="note" v-loading="loading">
            <el-form ref="formRef" :model="form" :rules="rules">
                <div class="release-settings">
                    <el-form-item :label="$t('setting.versionItem')" prop="version" class="compact-form-item">
                        <div class="setting-control">
                            <el-input disabled v-model="form.version" />
                            <CopyButton
                                class="setting-action-btn"
                                :isIcon="false"
                                :content="form.version"
                                type="primary"
                            />
                        </div>
                    </el-form-item>
                    <el-form-item :label="$t('setting.upgradeChannel')" prop="upgradeChannel" class="compact-form-item">
                        <div class="setting-control">
                            <el-radio-group v-model="form.upgradeChannel" @change="onChangeChannel">
                                <el-radio-button value="stable">
                                    {{ $t('setting.upgradeChannelStable') }}
                                </el-radio-button>
                                <el-radio-button value="edge">
                                    {{ $t('setting.upgradeChannelEdge') }}
                                </el-radio-button>
                            </el-radio-group>
                        </div>
                        <span class="input-help">{{ $t('setting.upgradeChannelHelper') }}</span>
                    </el-form-item>
                    <el-form-item :label="$t('setting.backupCopies')" prop="backupCopies" class="compact-form-item">
                        <div class="setting-control">
                            <el-input-number v-model="form.backupCopies" :min="0" controls-position="right" />
                            <el-button @click="onSave(formRef)" class="setting-action-btn" type="primary">
                                {{ $t('commons.button.save') }}
                            </el-button>
                        </div>
                        <span class="input-help">{{ $t('setting.backupCopiesHelper') }}</span>
                    </el-form-item>
                </div>
            </el-form>

            <div v-if="historyLogs.length > 0" class="mb-4">
                <div class="section-title">{{ $t('setting.upgradeHistory') }}</div>
                <el-table :data="historyLogs" size="small" border>
                    <el-table-column prop="createdAt" :label="$t('commons.table.date')" width="160" />
                    <el-table-column :label="$t('setting.versionItem')" min-width="150">
                        <template #default="{ row }">
                            <span>{{ row.oldVersion || '-' }} → {{ row.newVersion || '-' }}</span>
                        </template>
                    </el-table-column>
                    <el-table-column :label="$t('commons.table.operate')" width="100" align="center">
                        <template #default="{ row }">
                            <el-button
                                v-if="row.canRollback"
                                type="warning"
                                link
                                size="small"
                                @click="onRollback(row)"
                            >
                                {{ $t('setting.rollback') }}
                            </el-button>
                            <span v-else class="text-xs text-gray-400">-</span>
                        </template>
                    </el-table-column>
                </el-table>
            </div>

            <div class="section-title">{{ $t('setting.upgradeNotes') }}</div>
            <el-collapse v-if="notes && notes.length !== 0" v-model="currentVersion" :accordion="true">
                <div v-for="(item, index) in notes" :key="index">
                    <el-collapse-item :name="index">
                        <template #title>
                            <span class="version">{{ item.version }}</span>
                            <el-tag v-if="item.prerelease" size="small" type="warning" class="mr-2">Edge</el-tag>
                            <span v-if="!isMobile" class="date">{{ formatDate(item.createdAt) }}</span>
                            <svg-icon class="icon" iconName="p-featureshitu"></svg-icon>
                            <span class="icon-span">{{ item.newCount }}</span>
                            <svg-icon class="icon" iconName="p-youhuawendang"></svg-icon>
                            <span class="icon-span">{{ item.optimizationCount }}</span>
                            <svg-icon class="icon" iconName="p-bug"></svg-icon>
                            <span class="icon-span">{{ item.fixCount }}</span>
                        </template>
                        <div class="panel-MdEditor">
                            <MarkDownEditor :content="item.content" />
                        </div>
                    </el-collapse-item>
                </div>
            </el-collapse>
            <el-empty v-else>
                <template #description>
                    <span class="input-help">
                        {{ $t('setting.releaseHelper') }}
                    </span>
                </template>
            </el-empty>
        </div>
        <template #footer>
            <span class="dialog-footer">
                <el-button @click="drawerVisible = false">{{ $t('commons.button.cancel') }}</el-button>
            </span>
        </template>
    </DrawerPro>
</template>

<script setup lang="ts">
import MarkDownEditor from '@/components/mkdown-editor/index.vue';
import {
    getSettingBaseInfo,
    getUpgradeStatus,
    listReleases,
    rollbackUpgrade,
    updateSetting,
} from '@/api/modules/setting';
import type { Setting } from '@/api/interface/setting';
import { reactive, ref } from 'vue';
import { ElMessageBox, FormInstance } from 'element-plus';
import { MsgSuccess } from '@/utils/message';
import i18n from '@/lang';
import { Rules } from '@/global/form-rules';
import { useGlobalStore } from '@/composables/useGlobalStore';

const { isMobile, isOnRestart } = useGlobalStore();
const emit = defineEmits(['rolled-back']);

const drawerVisible = ref(false);
const currentVersion = ref(0);
const notes = ref<Setting.ReleasesNotes[]>([]);
const historyLogs = ref<Setting.UpgradeLogItem[]>([]);
const loading = ref(false);
const formRef = ref<FormInstance>();

const form = reactive({
    version: '',
    backupCopies: 0,
    upgradeChannel: 'stable' as 'stable' | 'edge',
});
const rules = reactive({
    version: [Rules.requiredInput],
    backupCopies: [Rules.integerNumberWith0],
});

const formatDate = (raw?: string) => (raw ? raw.slice(0, 10) : '');

const acceptParams = (): void => {
    search();
    loadInfo();
    drawerVisible.value = true;
};

const loadInfo = async () => {
    const [baseRes, statusRes] = await Promise.all([
        getSettingBaseInfo(),
        getUpgradeStatus().catch(() => null),
    ]);
    form.version = baseRes.data.systemVersion;
    form.backupCopies = Number(baseRes.data.upgradeBackupCopies) || 0;
    form.upgradeChannel = baseRes.data.upgradeChannel === 'edge' ? 'edge' : 'stable';
    historyLogs.value = statusRes?.data?.logs || [];
};

const onChangeChannel = async (val: string | number | boolean | undefined) => {
    const channel = val === 'edge' ? 'edge' : 'stable';
    loading.value = true;
    try {
        await updateSetting({ key: 'UpgradeChannel', value: channel });
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        emit('rolled-back');
    } finally {
        loading.value = false;
    }
};

const onSave = async (formEl: FormInstance | undefined) => {
    if (!formEl) return;
    formEl.validate(async (valid) => {
        if (!valid) return;
        loading.value = true;
        await updateSetting({ key: 'UpgradeBackupCopies', value: form.backupCopies + '' })
            .then(() => {
                MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
            })
            .finally(() => {
                loading.value = false;
            });
    });
};

const onRollback = async (row: Setting.UpgradeLogItem) => {
    ElMessageBox.confirm(
        i18n.global.t('setting.upgradeRollbackConfirm', [row.oldVersion || row.backupFile]),
        i18n.global.t('setting.rollback'),
        {
            confirmButtonText: i18n.global.t('commons.button.confirm'),
            cancelButtonText: i18n.global.t('commons.button.cancel'),
            type: 'warning',
        },
    ).then(async () => {
        loading.value = true;
        try {
            await rollbackUpgrade(row.id);
            isOnRestart.value = true;
            MsgSuccess(i18n.global.t('setting.upgradeRollbackStarted'));
            drawerVisible.value = false;
            emit('rolled-back');
        } finally {
            loading.value = false;
        }
    }).catch(() => {});
};

const handleClose = () => {
    drawerVisible.value = false;
};

const search = async () => {
    loading.value = true;
    await listReleases()
        .then((res) => {
            notes.value = res.data || [];
        })
        .catch(() => {
            notes.value = [];
        })
        .finally(() => {
            loading.value = false;
        });
};

defineExpose({
    acceptParams,
});
</script>

<style lang="scss" scoped>
.section-title {
    font-size: 13px;
    font-weight: 600;
    margin-bottom: 8px;
    color: var(--el-text-color-primary);
}
.version {
    margin-left: 10px;
    display: inline-block;
    width: 72px;
}
.date {
    margin-left: 12px;
    margin-right: 24px;
    display: inline-block;
    width: 90px;
}
.icon-span {
    display: inline-block;
    width: 14px;
}
.panel-MdEditor {
    :deep(.md-editor-preview) {
        font-size: 12px;
    }
}
:deep(.md-editor-dark) {
    background-color: var(--panel-main-bg-color-9);
}
:deep(.el-collapse-item__content) {
    padding: 0px;
}
.icon {
    display: inline-block;
    font-size: 7px;
    margin-left: 24px;
}
.release-settings {
    margin-bottom: 16px;
    padding: 14px 14px 10px;
    border: 1px solid var(--el-border-color-light);
    border-radius: 10px;
}
.compact-form-item {
    margin-bottom: 12px;
}
.compact-form-item :deep(.el-form-item__label) {
    padding-bottom: 6px;
}
.setting-control {
    display: flex;
    align-items: center;
    gap: 8px;
    max-width: 340px;
    width: 100%;
}
.setting-control :deep(.el-input),
.setting-control :deep(.el-input-number) {
    flex: 1;
    width: 100%;
}
.setting-action-btn {
    min-width: 64px;
}
</style>
