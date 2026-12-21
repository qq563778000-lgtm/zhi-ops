<template>
    <div>
        <div class="flex flex-wrap items-center gap-2">
            <span v-if="version" class="version">{{ version }}</span>
            <el-tag v-if="version === 'Waiting'" round size="small">{{ $t('setting.upgrading') }}</el-tag>
            <template v-if="canManageUpgrade">
                <el-link
                    v-if="hasNewVersion"
                    type="danger"
                    :underline="false"
                    class="upgrade-action"
                    @click="openUpgrade"
                >
                    <el-badge is-dot class="mr-1">
                        <span>{{ updateBadgeLabel }}</span>
                    </el-badge>
                </el-link>
                <el-link
                    v-else
                    type="primary"
                    :underline="false"
                    class="upgrade-action"
                    :disabled="checking"
                    @click="onCheck"
                >
                    {{ $t('setting.upgradeCheck') }}
                </el-link>
                <el-link type="info" :underline="false" class="upgrade-action" @click="openReleases">
                    {{ $t('setting.upgradeRecord') }}
                </el-link>
            </template>
        </div>
        <UpgradeDrawer ref="upgradeRef" @search="search" />
        <ReleasesDrawer ref="releasesRef" @rolled-back="search" />
    </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { getSettingBaseInfo, loadUpgradeInfo } from '@/api/modules/setting';
import type { Setting } from '@/api/interface/setting';
import { useGlobalStore } from '@/composables/useGlobalStore';
import { MsgInfo } from '@/utils/message';
import i18n from '@/lang';
import UpgradeDrawer from './upgrade/index.vue';
import ReleasesDrawer from './releases/index.vue';

const { isAdmin, isMaster, hasNewVersion } = useGlobalStore();

const version = ref<string>('');
const checking = ref(false);
const upgradeInfo = ref<Setting.UpgradeInfo | null>(null);
const upgradeRef = ref<InstanceType<typeof UpgradeDrawer>>();
const releasesRef = ref<InstanceType<typeof ReleasesDrawer>>();

const canManageUpgrade = computed(() => Boolean(isAdmin.value && isMaster.value));
const updateBadgeLabel = computed(() => {
    if (upgradeInfo.value?.updateType === 'build') {
        return i18n.global.t('setting.upgradeNewBuild');
    }
    return i18n.global.t('commons.button.upgrade');
});

const search = async () => {
    upgradeInfo.value = null;
    const res = await getSettingBaseInfo();
    version.value = res.data.systemVersion;
};

const onCheck = async () => {
    checking.value = true;
    try {
        const res = await loadUpgradeInfo();
        upgradeInfo.value = res.data;
        hasNewVersion.value = Boolean(res.data?.hasUpdate);
        if (res.data?.hasUpdate) {
            upgradeRef.value?.acceptParams({
                upgradeInfo: res.data,
                upgradeVersion: res.data.targetVersion || res.data.latestVersion,
            });
        } else {
            MsgInfo(i18n.global.t('setting.noUpgrade'));
        }
    } finally {
        checking.value = false;
    }
};

const openUpgrade = async () => {
    if (!upgradeInfo.value) {
        await onCheck();
        return;
    }
    upgradeRef.value?.acceptParams({
        upgradeInfo: upgradeInfo.value,
        upgradeVersion: upgradeInfo.value.targetVersion || upgradeInfo.value.latestVersion,
    });
};

const openReleases = () => {
    releasesRef.value?.acceptParams();
};

onMounted(() => {
    search();
});
</script>

<style lang="scss" scoped>
.version {
    margin-left: 8px;
    font-size: 13px;
    color: var(--el-text-color-secondary);
    text-decoration: none;
    letter-spacing: 0.5px;
}
.upgrade-action {
    font-size: 12px;
}
</style>
