<template>
    <DrawerPro v-model="open" :header="$t('nodeMgr.installTitle')" @close="handleClose" size="large" :back="handleClose">
        <template #content>
            <el-alert type="info" :closable="false" show-icon class="mb-4">
                <template #title>{{ $t('nodeMgr.installTip') }}</template>
            </el-alert>

            <el-form label-position="top" class="mb-4">
                <el-row :gutter="16">
                    <el-col :xs="24" :sm="8">
                        <el-form-item :label="$t('nodeMgr.genPort')">
                            <el-input-number v-model="form.port" :min="1" :max="65535" class="w-full" />
                        </el-form-item>
                    </el-col>
                    <el-col :xs="24" :sm="16">
                        <el-form-item :label="$t('nodeMgr.genToken')">
                            <div class="flex w-full gap-2">
                                <el-input v-model="form.token" readonly class="font-mono" />
                                <el-button :loading="loading" @click="loadScript(true)" icon="Refresh">
                                    {{ $t('nodeMgr.regenerateScript') }}
                                </el-button>
                                <el-button @click="copyText(form.token)" icon="DocumentCopy">
                                    {{ $t('commons.button.copy') }}
                                </el-button>
                            </div>
                        </el-form-item>
                    </el-col>
                </el-row>
            </el-form>

            <div v-loading="loading" class="install-steps">
                <div class="step-card">
                    <div class="step-head">
                        <span>{{ $t('nodeMgr.step1Install') }}</span>
                        <el-button link type="primary" icon="DocumentCopy" @click="copyText(script.installCmd)">
                            {{ $t('commons.button.copy') }}
                        </el-button>
                    </div>
                    <pre class="cmd-box">{{ script.installCmd }}</pre>
                </div>

                <div class="step-card">
                    <div class="step-head">
                        <span>{{ $t('nodeMgr.step2Enable') }}</span>
                        <el-button link type="primary" icon="DocumentCopy" @click="copyText(script.enableCmd)">
                            {{ $t('commons.button.copy') }}
                        </el-button>
                    </div>
                    <pre class="cmd-box">{{ script.enableCmd }}</pre>
                </div>

                <div class="step-card">
                    <div class="step-head">
                        <span>{{ $t('nodeMgr.step3Firewall') }}</span>
                        <el-button link type="primary" icon="DocumentCopy" @click="copyText(script.firewallCmd)">
                            {{ $t('commons.button.copy') }}
                        </el-button>
                    </div>
                    <pre class="cmd-box">{{ script.firewallCmd }}</pre>
                </div>

                <div class="step-card">
                    <div class="step-head">
                        <span>{{ $t('nodeMgr.step4Status') }}</span>
                        <el-button link type="primary" icon="DocumentCopy" @click="copyText(script.checkStatusCmd)">
                            {{ $t('commons.button.copy') }}
                        </el-button>
                    </div>
                    <pre class="cmd-box">{{ script.checkStatusCmd }}</pre>
                </div>
            </div>
        </template>
        <template #footer>
            <el-button @click="handleClose">{{ $t('commons.button.close') }}</el-button>
        </template>
    </DrawerPro>
</template>

<script setup lang="ts">
import { reactive, ref, watch } from 'vue';
import { getNodeInstallScript } from '@/api/modules/node';
import { NodeMgr } from '@/api/interface/node';
import { copyText } from '@/utils/clipboard';

const open = ref(false);
const loading = ref(false);

const form = reactive({
    port: 9999,
    token: '',
});

const script = reactive<NodeMgr.NodeInstallScriptRes>({
    port: 9999,
    token: '',
    installCmd: '',
    enableCmd: '',
    firewallCmd: '',
    checkStatusCmd: '',
});

const loadScript = async (regenerateToken = false) => {
    loading.value = true;
    try {
        const res = await getNodeInstallScript({
            port: form.port,
            token: regenerateToken ? '' : form.token,
        });
        Object.assign(script, res.data);
        form.port = res.data.port;
        form.token = res.data.token;
    } finally {
        loading.value = false;
    }
};

watch(
    () => form.port,
    () => {
        if (open.value) {
            void loadScript(false);
        }
    },
);

const acceptParams = () => {
    open.value = true;
    void loadScript(!form.token);
};

const handleClose = () => {
    open.value = false;
};

defineExpose({ acceptParams });
</script>

<style scoped lang="scss">
.install-steps {
    display: flex;
    flex-direction: column;
    gap: 14px;
}

.step-card {
    border: 1px solid var(--el-border-color);
    border-radius: 8px;
    padding: 12px 14px;
    background: var(--el-fill-color-lighter);
}

.step-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 13px;
    font-weight: 600;
    margin-bottom: 8px;
    color: var(--el-text-color-primary);
}

.cmd-box {
    margin: 0;
    padding: 10px 12px;
    border-radius: 6px;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-lighter);
    font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
    font-size: 12px;
    line-height: 1.55;
    white-space: pre-wrap;
    word-break: break-all;
    color: var(--el-text-color-primary);
}
</style>
