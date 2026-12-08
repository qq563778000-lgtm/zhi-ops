<template>
    <el-dialog
        v-model="visible"
        :title="isEditing ? $t('os.editCustomApp') : $t('os.addCustomApp')"
        width="500px"
        align-center
        append-to-body
    >
        <el-form ref="formRef" :model="form" :rules="rules" label-position="top">
            <el-form-item :label="$t('os.customAppName')" prop="title">
                <el-input v-model.trim="form.title" :placeholder="$t('os.customAppNamePlaceholder')" maxlength="40" />
            </el-form-item>

            <el-form-item :label="$t('os.customAppUrl')" prop="path">
                <el-input v-model.trim="form.path" :placeholder="$t('os.customAppUrlPlaceholder')" />
            </el-form-item>

            <el-form-item :label="$t('os.customAppIcon')">
                <div class="os-icon-picker">
                    <button
                        v-for="icon in ICON_CHOICES"
                        :key="icon"
                        type="button"
                        class="os-icon-choice"
                        :class="{ 'is-selected': form.iconKey === icon }"
                        @click="form.iconKey = icon"
                    >
                        <OsAppIcon :icon-key="icon" size="sm" />
                    </button>
                </div>
            </el-form-item>

            <el-form-item>
                <div class="flex items-center justify-between w-full gap-4">
                    <div>
                        <div class="text-[13px] font-medium">{{ $t('os.customAppOpenNewTab') }}</div>
                        <div class="text-[12px] text-[var(--el-text-color-secondary)]">
                            {{ $t('os.customAppOpenNewTabHint') }}
                        </div>
                    </div>
                    <el-switch v-model="form.openInNewTab" />
                </div>
            </el-form-item>
        </el-form>

        <template #footer>
            <el-button @click="visible = false">{{ $t('commons.button.cancel') }}</el-button>
            <el-button type="primary" @click="submit">{{ $t('commons.button.save') }}</el-button>
        </template>
    </el-dialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue';
import type { FormInstance, FormRules } from 'element-plus';
import { DesktopStore } from '@/store/modules/desktop';
import { MsgSuccess } from '@/utils/message';
import i18n from '@/lang';
import OsAppIcon from './OsAppIcon.vue';

const ICON_CHOICES = [
    'webapp-custom',
    'openlist',
    'jellyfin',
    'immich',
    'gitea',
    'code-server',
    'home-assistant',
    'uptime-kuma',
    'open-webui',
    'vaultwarden',
    'lucky',
    'network',
];

const desktopStore = DesktopStore();
const formRef = ref<FormInstance>();

const visible = computed({
    get: () => desktopStore.customAppModalOpen,
    set: (val: boolean) => {
        desktopStore.customAppModalOpen = val;
        if (!val) {
            desktopStore.editingCustomApp = null;
        }
    },
});

const isEditing = computed(() => Boolean(desktopStore.editingCustomApp?.id));

const form = reactive({
    title: '',
    path: '',
    iconKey: 'webapp-custom',
    openInNewTab: false,
});

const rules = computed<FormRules>(() => ({
    title: [{ required: true, message: String(i18n.global.t('commons.rule.requiredInput')), trigger: 'blur' }],
    path: [
        { required: true, message: String(i18n.global.t('commons.rule.requiredInput')), trigger: 'blur' },
        {
            validator: (_rule, val: string, cb) => {
                if (/^https?:\/\/.+/i.test((val || '').trim())) {
                    cb();
                    return;
                }
                cb(new Error(String(i18n.global.t('os.customAppInvalidUrl'))));
            },
            trigger: 'blur',
        },
    ],
}));

watch(
    () => desktopStore.customAppModalOpen,
    (open) => {
        if (open) {
            const editing = desktopStore.editingCustomApp;
            form.title = editing?.title || '';
            form.path = editing?.path || '';
            form.iconKey = editing?.iconKey || 'webapp-custom';
            form.openInNewTab = Boolean(editing?.openInNewTab);
            formRef.value?.clearValidate();
        }
    },
);

const submit = async () => {
    if (!formRef.value) return;
    const valid = await formRef.value.validate().catch(() => false);
    if (!valid) return;
    desktopStore.saveCustomWebApp({
        id: desktopStore.editingCustomApp?.id,
        title: form.title,
        path: form.path,
        iconKey: form.iconKey,
        openInNewTab: form.openInNewTab,
    });
    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
    visible.value = false;
};
</script>

<style scoped lang="scss">
.os-icon-picker {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
}

.os-icon-choice {
    padding: 4px;
    border-radius: 10px;
    border: 2px solid transparent;
    background: var(--el-fill-color-light);
    cursor: pointer;
    transition:
        border-color 0.14s ease,
        transform 0.14s ease;

    &:hover {
        transform: translateY(-1px);
    }

    &.is-selected {
        border-color: var(--el-color-primary);
        background: var(--el-color-primary-light-9);
    }
}
</style>
