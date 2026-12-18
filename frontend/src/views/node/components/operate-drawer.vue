<template>
    <DrawerPro
        v-model="open"
        :header="isEdit ? $t('nodeMgr.editNode') : $t('nodeMgr.addNode')"
        :resource="isEdit ? form.name : ''"
        @close="handleClose"
        size="large"
        :back="handleClose"
    >
        <template #content>
            <el-form
                ref="formRef"
                :model="form"
                :rules="rules"
                label-position="top"
                v-loading="saving"
                @submit.prevent
            >
                <el-row :gutter="16">
                    <el-col :xs="24" :sm="12">
                        <el-form-item :label="$t('nodeMgr.nodeName')" prop="name">
                            <el-input v-model.trim="form.name" placeholder="prod-hk-01" />
                        </el-form-item>
                    </el-col>
                    <el-col :xs="24" :sm="12">
                        <el-form-item :label="$t('commons.table.group')" prop="groupID">
                            <el-select v-model="form.groupID" class="w-full" clearable>
                                <el-option v-for="g in groups" :key="g.id" :label="g.name" :value="g.id" />
                            </el-select>
                        </el-form-item>
                    </el-col>
                </el-row>

                <el-row :gutter="16">
                    <el-col :xs="24" :sm="16">
                        <el-form-item :label="$t('nodeMgr.nodeAddr')" prop="addr">
                            <el-input v-model.trim="form.addr" placeholder="10.0.1.20 or node.example.com" />
                        </el-form-item>
                    </el-col>
                    <el-col :xs="24" :sm="8">
                        <el-form-item :label="$t('nodeMgr.nodePort')" prop="port">
                            <el-input-number v-model="form.port" :min="1" :max="65535" class="w-full" />
                        </el-form-item>
                    </el-col>
                </el-row>

                <el-form-item :label="$t('nodeMgr.token')" :prop="isEdit ? undefined : 'token'">
                    <el-input
                        v-model.trim="form.token"
                        type="password"
                        show-password
                        :placeholder="isEdit ? $t('nodeMgr.tokenKeepHelper') : $t('nodeMgr.tokenPlaceholder')"
                    />
                    <span v-if="isEdit && hasExistingToken" class="input-help">
                        {{ $t('nodeMgr.tokenKeepHelper') }}
                    </span>
                </el-form-item>

                <el-form-item :label="$t('nodeMgr.tlsMode')" prop="tlsVerifyMode">
                    <el-radio-group v-model="form.tlsVerifyMode">
                        <el-radio-button value="fingerprint">{{ $t('nodeMgr.tlsFingerprint') }}</el-radio-button>
                        <el-radio-button value="ca">{{ $t('nodeMgr.tlsCA') }}</el-radio-button>
                        <el-radio-button value="skip">{{ $t('nodeMgr.tlsSkip') }}</el-radio-button>
                    </el-radio-group>
                </el-form-item>

                <el-form-item v-if="form.tlsVerifyMode === 'fingerprint'" :label="$t('nodeMgr.certFingerprint')">
                    <div class="flex w-full gap-2">
                        <el-input
                            v-model.trim="form.certFingerprint"
                            class="font-mono"
                            :placeholder="$t('nodeMgr.certFingerprintPlaceholder')"
                        />
                        <el-button :loading="probing" type="primary" plain @click="probeRemoteNode">
                            {{ $t('nodeMgr.probeFingerprint') }}
                        </el-button>
                    </div>
                </el-form-item>

                <div v-if="form.tlsVerifyMode === 'ca'" class="mtls-box">
                    <el-form-item :label="$t('nodeMgr.caCert')">
                        <el-input
                            v-model="form.caCert"
                            type="textarea"
                            :rows="4"
                            placeholder="-----BEGIN CERTIFICATE-----"
                        />
                    </el-form-item>
                    <el-row :gutter="16">
                        <el-col :xs="24" :sm="12">
                            <el-form-item :label="$t('nodeMgr.clientCert')">
                                <el-input
                                    v-model="form.clientCert"
                                    type="textarea"
                                    :rows="3"
                                    placeholder="-----BEGIN CERTIFICATE-----"
                                />
                            </el-form-item>
                        </el-col>
                        <el-col :xs="24" :sm="12">
                            <el-form-item :label="$t('nodeMgr.clientKey')">
                                <el-input
                                    v-model="form.clientKey"
                                    type="textarea"
                                    :rows="3"
                                    placeholder="-----BEGIN PRIVATE KEY-----"
                                />
                            </el-form-item>
                        </el-col>
                    </el-row>
                    <el-checkbox v-if="isEdit && (hasExistingCA || hasExistingClientCert)" v-model="form.clearMTLS">
                        {{ $t('nodeMgr.clearMTLS') }}
                    </el-checkbox>
                </div>

                <el-alert
                    v-if="probeResult"
                    :type="probeResult.reachable ? 'success' : 'warning'"
                    :closable="false"
                    class="mb-4"
                >
                    <template #title>
                        <span v-if="probeResult.reachable">
                            {{ $t('nodeMgr.probeSuccess', [probeResult.hostname || form.addr, probeResult.latencyMs]) }}
                            <template v-if="probeResult.version"> · {{ probeResult.version }}</template>
                            <template v-if="probeResult.os"> · {{ probeResult.os }}/{{ probeResult.arch }}</template>
                        </span>
                        <span v-else>{{ probeResult.message || $t('nodeMgr.probeFailed') }}</span>
                    </template>
                </el-alert>

                <el-form-item>
                    <div class="flex items-center gap-3">
                        <el-button :loading="probing" @click="probeRemoteNode" icon="Connection">
                            {{ $t('nodeMgr.checkNow') }}
                        </el-button>
                        <el-checkbox v-model="form.skipCheck">
                            {{ $t('nodeMgr.skipCheckOnSave') }}
                        </el-checkbox>
                    </div>
                    <div class="input-help">{{ $t('nodeMgr.skipCheckHelper') }}</div>
                </el-form-item>

                <el-form-item :label="$t('commons.table.description')">
                    <el-input v-model="form.description" type="textarea" :rows="2" />
                </el-form-item>
            </el-form>
        </template>
        <template #footer>
            <el-button @click="handleClose">{{ $t('commons.button.cancel') }}</el-button>
            <el-button type="primary" :loading="saving" @click="onSubmit">
                {{ $t('commons.button.confirm') }}
            </el-button>
        </template>
    </DrawerPro>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue';
import type { FormInstance, FormRules } from 'element-plus';
import { createNode, testNodeConnection, updateNode } from '@/api/modules/node';
import { NodeMgr } from '@/api/interface/node';
import { Group } from '@/api/interface/group';
import { Rules } from '@/global/form-rules';
import { MsgError, MsgSuccess } from '@/utils/message';
import i18n from '@/lang';

const emit = defineEmits(['search']);

const open = ref(false);
const saving = ref(false);
const probing = ref(false);
const isEdit = ref(false);
const editId = ref(0);
const hasExistingToken = ref(false);
const hasExistingCA = ref(false);
const hasExistingClientCert = ref(false);
const groups = ref<Group.GroupInfo[]>([]);
const formRef = ref<FormInstance>();
const probeResult = ref<NodeMgr.NodeTestRes | null>(null);

const form = reactive({
    name: '',
    groupID: 0,
    addr: '',
    port: 9996,
    token: '',
    tlsVerifyMode: 'fingerprint' as NodeMgr.TLSVerifyMode,
    certFingerprint: '',
    caCert: '',
    clientCert: '',
    clientKey: '',
    clearMTLS: false,
    description: '',
    skipCheck: false,
});

const rules: FormRules = {
    name: [Rules.requiredInput],
    addr: [Rules.requiredInput],
    port: [Rules.requiredInput],
    token: [Rules.requiredInput],
};

interface OpenParams {
    node?: NodeMgr.NodeInfo;
    groups: Group.GroupInfo[];
}

const resetForm = () => {
    form.name = '';
    form.groupID = groups.value.find((g) => g.isDefault)?.id || groups.value[0]?.id || 0;
    form.addr = '';
    form.port = 9996;
    form.token = '';
    form.tlsVerifyMode = 'fingerprint';
    form.certFingerprint = '';
    form.caCert = '';
    form.clientCert = '';
    form.clientKey = '';
    form.clearMTLS = false;
    form.description = '';
    form.skipCheck = false;
    probeResult.value = null;
};

const acceptParams = (params: OpenParams) => {
    groups.value = params.groups || [];
    resetForm();
    if (params.node) {
        isEdit.value = true;
        editId.value = params.node.id;
        hasExistingToken.value = params.node.hasToken;
        hasExistingCA.value = params.node.hasCACert;
        hasExistingClientCert.value = params.node.hasClientCert;
        form.name = params.node.name;
        form.groupID = params.node.groupID;
        form.addr = params.node.addr;
        form.port = params.node.port || 9996;
        form.tlsVerifyMode = params.node.tlsVerifyMode || 'fingerprint';
        form.certFingerprint = params.node.certFingerprint || '';
        form.description = params.node.description || '';
    } else {
        isEdit.value = false;
        editId.value = 0;
        hasExistingToken.value = false;
        hasExistingCA.value = false;
        hasExistingClientCert.value = false;
    }
    open.value = true;
};

const probeRemoteNode = async () => {
    if (!form.addr) {
        MsgError(i18n.global.t('nodeMgr.nodeAddr'));
        return;
    }
    probing.value = true;
    try {
        const res = await testNodeConnection({
            id: isEdit.value ? editId.value : undefined,
            addr: form.addr,
            port: form.port,
            token: form.token,
            tlsVerifyMode: form.tlsVerifyMode,
            certFingerprint: form.certFingerprint,
            caCert: form.caCert,
            clientCert: form.clientCert,
            clientKey: form.clientKey,
        });
        probeResult.value = res.data;
        if (res.data.certFingerprint && form.tlsVerifyMode === 'fingerprint' && !form.certFingerprint) {
            form.certFingerprint = res.data.certFingerprint;
            MsgSuccess(i18n.global.t('nodeMgr.probeGotFingerprint', [res.data.certFingerprint]));
        } else if (res.data.reachable) {
            MsgSuccess(
                i18n.global.t('nodeMgr.probeSuccess', [res.data.hostname || form.addr, res.data.latencyMs]),
            );
        } else if (res.data.message) {
            MsgError(res.data.message);
        }
    } finally {
        probing.value = false;
    }
};

const onSubmit = async () => {
    if (!formRef.value) return;
    await formRef.value.validate(async (valid) => {
        if (!valid) return;
        saving.value = true;
        try {
            if (isEdit.value) {
                await updateNode({
                    id: editId.value,
                    name: form.name,
                    groupID: form.groupID || 0,
                    addr: form.addr,
                    port: form.port,
                    token: form.token || undefined,
                    tlsVerifyMode: form.tlsVerifyMode,
                    certFingerprint: form.certFingerprint || undefined,
                    caCert: form.caCert || undefined,
                    clientCert: form.clientCert || undefined,
                    clientKey: form.clientKey || undefined,
                    clearMTLS: form.clearMTLS,
                    description: form.description,
                    skipCheck: form.skipCheck,
                });
            } else {
                await createNode({
                    name: form.name,
                    groupID: form.groupID || 0,
                    addr: form.addr,
                    port: form.port,
                    token: form.token,
                    tlsVerifyMode: form.tlsVerifyMode,
                    certFingerprint: form.certFingerprint || undefined,
                    caCert: form.caCert || undefined,
                    clientCert: form.clientCert || undefined,
                    clientKey: form.clientKey || undefined,
                    description: form.description,
                    skipCheck: form.skipCheck,
                });
            }
            MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
            open.value = false;
            emit('search');
        } finally {
            saving.value = false;
        }
    });
};

const handleClose = () => {
    open.value = false;
};

defineExpose({ acceptParams });
</script>

<style scoped lang="scss">
.mtls-box {
    padding: 12px 14px;
    margin-bottom: 12px;
    border-radius: 8px;
    border: 1px dashed var(--el-border-color);
    background: var(--el-fill-color-lighter);
}

.font-mono :deep(input),
.font-mono :deep(textarea) {
    font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}
</style>
