<template>
    <div class="logo" :class="{ 'is-collapsed': isCollapse }" @click="goHome">
        <template v-if="isCollapse">
            <img
                v-if="themeConfig.logo && !logoLoadFailed"
                :src="`/api/v2/images/logo?t=${Date.now()}`"
                alt="logo"
                @error="logoLoadFailed = true"
            />
            <MenuLogo v-else class="brand-svg is-mini" />
        </template>
        <template v-else>
            <img
                v-if="themeConfig.logoWithText && !logoWithTextLoadFailed"
                :src="`/api/v2/images/logoWithText?t=${Date.now()}`"
                alt="logo"
                @error="logoWithTextLoadFailed = true"
            />
            <PrimaryLogo v-else class="brand-svg" />
        </template>
    </div>
</template>

<script setup lang="ts">
import { useGlobalStore } from '@/composables/useGlobalStore';
import PrimaryLogo from '@/assets/images/zhi-logo.svg?component';
import MenuLogo from '@/assets/images/zhi-menu-logo.svg?component';
import { ref } from 'vue';
import { routerToNameWithQuery } from '@/utils/router';

defineProps<{ isCollapse: boolean }>();

const logoLoadFailed = ref(false);
const logoWithTextLoadFailed = ref(false);
const { themeConfig } = useGlobalStore();

const goHome = () => {
    routerToNameWithQuery('home', { t: Date.now() });
};
</script>

<style scoped lang="scss">
.logo {
    display: flex;
    align-items: center;
    justify-content: flex-start;
    height: var(--zhi-topbar-height, 54px);
    padding: 0 18px;
    border-bottom: 1px solid var(--zhi-sidebar-border);
    color: #f8fafc;
    cursor: pointer;
    flex-shrink: 0;
    transition: color 0.16s ease;

    &.is-collapsed {
        justify-content: center;
        padding: 0;
    }

    &:hover {
        color: var(--zhi-sidebar-text-active, #2dd4bf);
    }

    img {
        object-fit: contain;
        max-width: 100%;
        height: 32px;
    }

    .brand-svg {
        height: 30px;
        width: auto;
        color: inherit;

        &.is-mini {
            width: 28px;
            height: 28px;
        }
    }
}
</style>
