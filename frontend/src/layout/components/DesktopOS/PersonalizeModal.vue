<template>
    <el-dialog
        v-model="desktopStore.personalizeOpen"
        :title="$t('os.personalize')"
        width="620px"
        align-center
        append-to-body
    >
        <div class="os-pers-section">
            <div class="os-pers-label">{{ $t('os.wallpaperPresets') }}</div>
            <div class="os-pers-wallpapers">
                <button
                    v-for="preset in WALLPAPER_PRESETS"
                    :key="preset.id"
                    type="button"
                    class="os-wp-card"
                    :class="{ 'is-active': !desktopStore.customWallpaper && desktopStore.wallpaperId === preset.id }"
                    @click="selectPreset(preset.id)"
                >
                    <span class="os-wp-preview" :style="{ background: preset.preview }" />
                    <span class="os-wp-name">{{ $t(preset.nameKey) }}</span>
                </button>
            </div>
        </div>

        <div class="os-pers-section">
            <div class="os-pers-label">{{ $t('os.customWallpaperUrl') }}</div>
            <div class="flex gap-2">
                <el-input v-model="customUrlInput" :placeholder="$t('os.customWallpaperPlaceholder')" clearable />
                <el-button type="primary" @click="applyCustomUrl">{{ $t('commons.button.confirm') }}</el-button>
            </div>
        </div>

        <div class="os-pers-section os-pers-toggles">
            <div class="os-pers-row os-pers-row-col">
                <div>
                    <div class="os-pers-row-title">{{ $t('os.desktopLayout') }}</div>
                    <div class="os-pers-row-desc">{{ $t('os.desktopLayoutDesc') }}</div>
                </div>
                <el-segmented v-model="desktopStore.desktopLayout" :options="layoutOptions" />
            </div>

            <div class="os-pers-row">
                <div>
                    <div class="os-pers-row-title">{{ $t('os.desktopIconSize') }}</div>
                    <div class="os-pers-row-desc">{{ $t('os.desktopIconSizeDesc') }}</div>
                </div>
                <el-segmented v-model="desktopStore.desktopIconSize" :options="iconSizeOptions" />
            </div>

            <div class="os-pers-row">
                <div>
                    <div class="os-pers-row-title">{{ $t('os.desktopSortMode') }}</div>
                    <div class="os-pers-row-desc">{{ $t('os.desktopSortModeDesc') }}</div>
                </div>
                <el-segmented v-model="desktopStore.desktopSortMode" :options="sortModeOptions" />
            </div>

            <div class="os-pers-row">
                <div>
                    <div class="os-pers-row-title">{{ $t('os.showDesktopWidgets') }}</div>
                    <div class="os-pers-row-desc">{{ $t('os.showDesktopWidgetsDesc') }}</div>
                </div>
                <el-switch v-model="desktopStore.showWidgets" />
            </div>

            <div class="os-pers-row">
                <div>
                    <div class="os-pers-row-title">{{ $t('os.singleClickLaunch') }}</div>
                    <div class="os-pers-row-desc">{{ $t('os.singleClickLaunchDesc') }}</div>
                </div>
                <el-switch v-model="desktopStore.openOnSingleClick" />
            </div>

            <div class="os-pers-row">
                <div>
                    <div class="os-pers-row-title">{{ $t('os.interfaceMode') }}</div>
                    <div class="os-pers-row-desc">{{ $t('os.interfaceModeDesc') }}</div>
                </div>
                <el-segmented v-model="uiModeModel" :options="uiModeOptions" />
            </div>

            <div class="os-pers-row">
                <div>
                    <div class="os-pers-row-title">{{ $t('os.resetDesktopLayout') }}</div>
                    <div class="os-pers-row-desc">{{ $t('os.resetDesktopLayoutDesc') }}</div>
                </div>
                <el-button plain @click="resetDefaults">{{ $t('commons.button.reset') }}</el-button>
            </div>
        </div>
    </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { DesktopStore, WALLPAPER_PRESETS } from '@/store/modules/desktop';
import GlobalStore from '@/store/modules/global';
import { MsgSuccess } from '@/utils/message';
import i18n from '@/lang';

const desktopStore = DesktopStore();
const globalStore = GlobalStore();

const customUrlInput = ref(desktopStore.customWallpaper);

watch(
    () => desktopStore.personalizeOpen,
    (open) => {
        if (open) {
            customUrlInput.value = desktopStore.customWallpaper;
        }
    },
);

const selectPreset = (id: string) => {
    customUrlInput.value = '';
    desktopStore.setWallpaper(id, '');
};

const applyCustomUrl = () => {
    const val = customUrlInput.value.trim();
    desktopStore.setWallpaper(desktopStore.wallpaperId, val);
};

const layoutOptions = computed(() => [
    { label: i18n.global.t('os.layoutLeftColumn'), value: 'left-column' },
    { label: i18n.global.t('os.layoutTopRow'), value: 'top-row' },
    { label: i18n.global.t('os.layoutCenterGrid'), value: 'center-grid' },
    { label: i18n.global.t('os.layoutRightColumn'), value: 'right-column' },
]);

const iconSizeOptions = computed(() => [
    { label: i18n.global.t('os.iconSizeSm'), value: 'sm' },
    { label: i18n.global.t('os.iconSizeMd'), value: 'md' },
    { label: i18n.global.t('os.iconSizeLg'), value: 'lg' },
]);

const sortModeOptions = computed(() => [
    { label: i18n.global.t('os.sortDefault'), value: 'default' },
    { label: i18n.global.t('os.sortName'), value: 'name' },
    { label: i18n.global.t('os.sortCategory'), value: 'category' },
]);

const uiModeOptions = computed(() => [
    { label: i18n.global.t('os.modeDesktop'), value: 'desktop' },
    { label: i18n.global.t('os.modeClassic'), value: 'classic' },
]);

const uiModeModel = computed({
    get: () => globalStore.uiMode,
    set: (val: 'desktop' | 'classic') => {
        globalStore.setUiMode(val);
        if (val === 'classic') {
            desktopStore.personalizeOpen = false;
        }
    },
});

const resetDefaults = () => {
    desktopStore.resetDesktopDefaults();
    MsgSuccess(String(i18n.global.t('os.resetDesktopDone')));
};
</script>

<style scoped lang="scss">
.os-pers-section {
    & + .os-pers-section {
        margin-top: 20px;
    }
}

.os-pers-label {
    font-size: 13px;
    font-weight: 600;
    color: var(--el-text-color-primary);
    margin-bottom: 10px;
}

.os-pers-wallpapers {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 10px;
}

.os-wp-card {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
    padding: 6px;
    border-radius: 10px;
    border: 2px solid var(--el-border-color-lighter);
    background: var(--el-fill-color-blank);
    cursor: pointer;
    transition:
        border-color 0.16s ease,
        transform 0.16s ease;

    &:hover {
        transform: translateY(-1px);
    }

    &.is-active {
        border-color: var(--el-color-primary);
        background: var(--el-color-primary-light-9);
    }
}

.os-wp-preview {
    width: 100%;
    height: 62px;
    border-radius: 7px;
    display: block;
}

.os-wp-name {
    font-size: 12px;
    color: var(--el-text-color-primary);
}

.os-pers-toggles {
    display: flex;
    flex-direction: column;
    gap: 14px;
    padding-top: 14px;
    border-top: 1px solid var(--el-border-color-lighter);
}

.os-pers-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;

    &.os-pers-row-col {
        flex-direction: column;
        align-items: stretch;
        gap: 10px;
    }
}

.os-pers-row-title {
    font-size: 13px;
    font-weight: 500;
    color: var(--el-text-color-primary);
}

.os-pers-row-desc {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    margin-top: 2px;
}
</style>
