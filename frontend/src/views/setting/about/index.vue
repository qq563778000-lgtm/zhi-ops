<template>
    <div>
        <LayoutContent v-loading="loading" :title="$t('setting.about')" :divider="true">
            <template #main>
                <div style="text-align: center; margin-top: 20px">
                    <div style="justify-self: center" class="logo">
                        <img
                            v-if="themeConfig.logo && !logoLoadFailed"
                            style="width: 80px"
                            :src="`/api/v2/images/logo?t=${Date.now()}`"
                            @error="logoLoadFailed = true"
                            alt="Zhi运维平台"
                        />
                        <PrimaryLogo v-else />
                    </div>
                    <h3 class="description">{{ themeConfig.title || themeConfig.panelName || 'Zhi运维平台' }}</h3>
                    <p class="subtitle">{{ $t('setting.description') }}</p>
                    <div class="flex justify-center mt-2">
                        <SystemUpgrade class="upgrade" />
                    </div>
                    <p class="copyright">Copyright © {{ year }} 中国人民群众</p>
                </div>
            </template>
        </LayoutContent>
    </div>
</template>

<script lang="ts" setup>
import { getSystemAvailable } from '@/api/modules/setting';
import { onMounted, ref } from 'vue';
import SystemUpgrade from '@/components/system-upgrade/index.vue';
import { useGlobalStore } from '@/composables/useGlobalStore';
import PrimaryLogo from '@/assets/images/zhi-logo.svg?component';

const { themeConfig } = useGlobalStore();
const loading = ref();
const logoLoadFailed = ref(false);
const year = new Date().getFullYear();

onMounted(() => {
    getSystemAvailable();
});
</script>

<style lang="scss" scoped>
.description {
    margin-top: 12px;
    color: var(--el-text-color-primary);
}
.subtitle {
    margin-top: 6px;
    font-size: 13px;
    color: var(--el-text-color-secondary);
}
.copyright {
    margin-top: 16px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
}
.logo {
    display: flex;
    align-items: center;
    justify-content: center;
    height: 55px;
    img {
        object-fit: contain;
        width: 95%;
        height: 45px;
    }
}
.upgrade {
    all: initial;
}
</style>
