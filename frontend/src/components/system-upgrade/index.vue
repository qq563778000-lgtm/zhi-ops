<template>
    <div>
        <div class="flex flex-wrap items-center">
            <div class="flex flex-wrap items-center">
                <span v-if="version" class="version">{{ version }}</span>
                <el-tag v-if="version === 'Waiting'" round class="ml-2.5">{{ $t('setting.upgrading') }}</el-tag>
            </div>
        </div>
    </div>
</template>

<script setup lang="ts">
import { getSettingBaseInfo } from '@/api/modules/setting';
import { onMounted, ref } from 'vue';

const version = ref<string>('');

const search = async () => {
    const res = await getSettingBaseInfo();
    version.value = res.data.systemVersion;
};

onMounted(() => {
    search();
});
</script>

<style lang="scss" scoped>
.line-height {
    line-height: 25px;
}
.version {
    margin-left: 8px;
    font-size: 13px;
    color: var(--el-text-color-secondary);
    text-decoration: none;
    letter-spacing: 0.5px;
}
</style>
