<template>
    <el-form ref="formRef" :model="form" :rules="rules" label-position="top" v-loading="loading">
        <el-form-item :label="t('aiTools.agents.account')" prop="accountId">
            <div class="account-select-row">
                <el-select v-model="form.accountId" filterable class="account-select" @change="handleAccountChange">
                    <el-option v-for="item in accountOptions" :key="item.id" :label="item.name" :value="item.id" />
                </el-select>
                <el-button :icon="Refresh" @click="reloadAccounts">{{ t('commons.button.refresh') }}</el-button>
                <el-button v-permission type="primary" plain :icon="Plus" @click="openAccountCreate">
                    {{ t('commons.button.add') }}
                </el-button>
            </div>
            <div v-if="selectedAccount" class="account-meta-summary">
                <el-tag size="small" effect="plain">
                    {{ selectedAccount.providerName || selectedAccount.provider }}
                </el-tag>
                <el-tag v-if="selectedAccount.apiType" size="small" type="info" effect="plain">
                    {{ selectedAccount.apiType }}
                </el-tag>
                <span v-if="selectedAccount.baseUrl" class="account-meta-url" :title="selectedAccount.baseUrl">
                    {{ selectedAccount.baseUrl }}
                </span>
            </div>
        </el-form-item>
        <el-form-item :label="t('aiTools.agents.primaryModel')" prop="model">
            <el-select v-model="form.model" filterable @change="handleModelChange">
                <el-option v-for="item in modelOptions" :key="item.id" :label="item.name" :value="item.id" />
            </el-select>
            <span class="input-help">{{ t('aiTools.agents.accountModelsHelper') }}</span>
        </el-form-item>
        <el-form-item v-if="showFallbacks" :label="t('aiTools.agents.fallbackModels')">
            <div class="fallback-editor">
                <div class="fallback-toolbar">
                    <el-select v-model="fallbackCandidate" filterable clearable class="fallback-select">
                        <el-option
                            v-for="item in fallbackCandidateOptions"
                            :key="item.id"
                            :label="item.name"
                            :value="item.id"
                        />
                    </el-select>
                    <el-button v-permission type="primary" plain :disabled="!fallbackCandidate" @click="addFallback">
                        {{ t('aiTools.agents.addFallbackModel') }}
                    </el-button>
                </div>
                <el-table :data="fallbackRows" size="small">
                    <el-table-column :label="t('aiTools.model.model')" min-width="220">
                        <template #default="{ row }">
                            {{ row.name }}
                        </template>
                    </el-table-column>
                    <el-table-column :label="t('commons.table.operate')" width="180" fixed="right">
                        <template #default="{ $index }">
                            <el-button
                                link
                                :icon="ArrowUp"
                                :disabled="$index === 0"
                                @click="moveFallback($index, -1)"
                            />
                            <el-button
                                link
                                :icon="ArrowDown"
                                :disabled="$index === fallbackRows.length - 1"
                                @click="moveFallback($index, 1)"
                            />
                            <el-button v-permission link :icon="Delete" @click="removeFallback($index)" />
                        </template>
                    </el-table-column>
                    <template #empty>
                        <div class="fallback-empty">{{ t('aiTools.agents.fallbackModelsEmpty') }}</div>
                    </template>
                </el-table>
            </div>
        </el-form-item>
        <template v-if="showMetadata">
            <el-divider content-position="left">{{ t('aiTools.agents.modelMetadata') }}</el-divider>
            <span class="input-help metadata-help">{{ t('aiTools.agents.modelMetadataHelper') }}</span>
            <el-table :data="metadataRows" size="small">
                <el-table-column :label="t('aiTools.model.model')" min-width="180">
                    <template #default="{ row }">
                        {{ modelOptions.find((item) => item.id === row.model)?.name || row.model }}
                    </template>
                </el-table-column>
                <el-table-column :label="t('aiTools.agents.modelInputTypes')" min-width="160">
                    <template #default="{ row }">
                        <el-select v-model="row.inputMode">
                            <el-option :label="t('aiTools.agents.inputModeAuto')" value="auto" />
                            <el-option :label="t('aiTools.agents.inputModeText')" value="text" />
                            <el-option :label="t('aiTools.agents.inputModeImage')" value="image" />
                        </el-select>
                    </template>
                </el-table-column>
                <el-table-column :label="t('aiTools.agents.contextWindow')" min-width="150">
                    <template #default="{ row }">
                        <el-input-number
                            v-model="row.contextWindow"
                            :min="1"
                            :controls="false"
                            :placeholder="t('aiTools.agents.useModelDefault')"
                        />
                    </template>
                </el-table-column>
                <el-table-column label="Max Tokens" min-width="150">
                    <template #default="{ row }">
                        <el-input-number
                            v-model="row.maxTokens"
                            :min="1"
                            :controls="false"
                            :placeholder="t('aiTools.agents.useModelDefault')"
                        />
                    </template>
                </el-table-column>
            </el-table>
        </template>
        <el-form-item>
            <el-button v-permission type="primary" :loading="saving" @click="saveModel">
                {{ t('commons.button.save') }}
            </el-button>
        </el-form-item>
    </el-form>
    <AccountForm ref="accountAddRef" @search="handleAccountCreated" />
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue';
import type { FormInstance } from 'element-plus';
import { ArrowDown, ArrowUp, Delete, Plus, Refresh } from '@element-plus/icons-vue';
import { useI18n } from 'vue-i18n';
import { AI } from '@/api/interface/ai';
import { getAgentModelConfig, pageAgentAccounts, updateAgentModelConfig } from '@/api/modules/ai';
import { Rules } from '@/global/form-rules';
import { MsgSuccess } from '@/utils/message';
import { useGlobalStore } from '@/composables/useGlobalStore';
import AccountForm from '@/views/ai/model/account-form/index.vue';

const emit = defineEmits(['updated']);
const { t } = useI18n();

const loading = ref(false);
const saving = ref(false);
const formRef = ref<FormInstance>();
const accountAddRef = ref<InstanceType<typeof AccountForm>>();
const previousAccountIds = ref<number[]>([]);
const { isIntl } = useGlobalStore();
const blockedProviders = new Set(['ark-coding-plan', 'bailian-coding-plan']);

const agentId = ref(0);
const agentType = ref<AI.AgentType>('openclaw');
const accountOptions = ref<AI.AgentAccountItem[]>([]);
const modelOptions = ref<AI.AgentAccountModel[]>([]);
const showFallbacks = computed(() => agentType.value === 'openclaw');
const metadataRows = ref<
    Array<
        Omit<AI.AgentModelMetadata, 'contextWindow' | 'maxTokens'> & {
            contextWindow?: number;
            maxTokens?: number;
        }
    >
>([]);
const selectedAccount = computed(() => accountOptions.value.find((item) => item.id === form.accountId));
const showMetadata = computed(() => agentType.value === 'openclaw' && selectedAccount.value?.provider !== 'gemini');

interface AgentModelLoadParams {
    agentId: number;
    agentType: AI.AgentType;
}

const form = reactive({
    accountId: undefined as unknown as number,
    model: '',
    fallbacks: [] as string[],
});

const rules = reactive({
    accountId: [Rules.requiredSelect],
    model: [Rules.requiredSelect],
});

const fallbackCandidate = ref('');

const fallbackRows = computed(() =>
    form.fallbacks
        .map((id) => modelOptions.value.find((item) => item.id === id))
        .filter((item): item is AI.AgentAccountModel => item !== undefined),
);

const fallbackCandidateOptions = computed(() =>
    modelOptions.value.filter((item) => item.id !== form.model && !form.fallbacks.includes(item.id)),
);

const setModelOptionsByAccount = (accountId: number) => {
    const selected = accountOptions.value.find((item) => item.id === accountId);
    modelOptions.value = selected?.models || [];
};

const ensureSelectedModel = (preferred?: string) => {
    if (preferred && modelOptions.value.some((item) => item.id === preferred)) {
        form.model = preferred;
        return;
    }
    if (!modelOptions.value.some((item) => item.id === form.model)) {
        form.model = modelOptions.value[0]?.id || '';
    }
};

const syncFallbacks = (fallbacks?: string[]) => {
    const current = fallbacks || form.fallbacks;
    form.fallbacks = current.filter(
        (id, index) =>
            id !== form.model &&
            modelOptions.value.some((item) => item.id === id) &&
            current.findIndex((item) => item === id) === index,
    );
    if (!fallbackCandidateOptions.value.some((item) => item.id === fallbackCandidate.value)) {
        fallbackCandidate.value = '';
    }
};

const syncMetadata = (metadata: AI.AgentModelMetadata[] = []) => {
    const configured = new Map(metadata.map((item) => [item.model, item]));
    metadataRows.value = modelOptions.value.map((model) => {
        const item = configured.get(model.id);
        return {
            model: model.id,
            inputMode: item?.inputMode || 'auto',
            contextWindow: item?.contextWindow || undefined,
            maxTokens: item?.maxTokens || undefined,
        };
    });
};

const handleAccountChange = () => {
    setModelOptionsByAccount(form.accountId);
    ensureSelectedModel();
    form.fallbacks = [];
    fallbackCandidate.value = '';
    syncMetadata();
};

const handleModelChange = () => {
    syncFallbacks();
};

const addFallback = () => {
    if (!fallbackCandidate.value) {
        return;
    }
    syncFallbacks([...form.fallbacks, fallbackCandidate.value]);
};

const moveFallback = (index: number, offset: number) => {
    const target = index + offset;
    if (target < 0 || target >= form.fallbacks.length) {
        return;
    }
    const next = [...form.fallbacks];
    [next[index], next[target]] = [next[target], next[index]];
    form.fallbacks = next;
};

const removeFallback = (index: number) => {
    form.fallbacks = form.fallbacks.filter((_, current) => current !== index);
};

const fetchAccounts = async () => {
    const accountsRes = await pageAgentAccounts({
        page: 1,
        pageSize: 200,
        provider: '',
        textOnly: true,
        name: '',
    });
    const items = accountsRes.data.items || [];
    accountOptions.value = isIntl.value
        ? items.filter(
              (item) =>
                  !blockedProviders.has(item.provider) &&
                  !(['bailian', 'ark'].includes(item.provider) && item.accountType === 'codingPlan'),
          )
        : items;
};

const reloadAccounts = async () => {
    loading.value = true;
    try {
        const previousAccountId = form.accountId;
        const previousModel = form.model;
        await fetchAccounts();
        if (accountOptions.value.length === 0) {
            form.accountId = undefined as unknown as number;
            form.model = '';
            form.fallbacks = [];
            modelOptions.value = [];
            metadataRows.value = [];
            return;
        }
        const matched = accountOptions.value.find((item) => item.id === previousAccountId) || accountOptions.value[0];
        form.accountId = matched.id;
        setModelOptionsByAccount(matched.id);
        ensureSelectedModel(previousModel);
        syncFallbacks();
        syncMetadata();
    } finally {
        loading.value = false;
    }
};

const openAccountCreate = () => {
    previousAccountIds.value = accountOptions.value.map((item) => item.id);
    accountAddRef.value?.open({ provider: selectedAccount.value?.provider || 'custom' });
};

const handleAccountCreated = async () => {
    const existingIds = new Set(previousAccountIds.value);
    await fetchAccounts();
    const createdAccount = accountOptions.value.find((item) => !existingIds.has(item.id));
    if (createdAccount) {
        form.accountId = createdAccount.id;
        handleAccountChange();
    }
};

const load = async (params: AgentModelLoadParams) => {
    loading.value = true;
    try {
        agentId.value = params.agentId;
        agentType.value = params.agentType;
        const [, configRes] = await Promise.all([fetchAccounts(), getAgentModelConfig({ agentId: params.agentId })]);
        if (accountOptions.value.length === 0) {
            form.accountId = undefined as unknown as number;
            form.model = '';
            form.fallbacks = [];
            modelOptions.value = [];
            metadataRows.value = [];
            return;
        }
        const config = configRes.data;
        const currentAccount =
            accountOptions.value.find((item) => item.id === config.accountId) || accountOptions.value[0];
        form.accountId = currentAccount.id;
        setModelOptionsByAccount(currentAccount.id);
        ensureSelectedModel(config.model);
        syncFallbacks(showFallbacks.value ? config.fallbacks || [] : []);
        syncMetadata(showMetadata.value ? config.metadata || [] : []);
    } finally {
        loading.value = false;
    }
};

const saveModel = async () => {
    if (!agentId.value || !formRef.value) {
        return;
    }
    await formRef.value.validate();
    saving.value = true;
    try {
        await updateAgentModelConfig({
            agentId: agentId.value,
            accountId: form.accountId,
            model: form.model,
            fallbacks: showFallbacks.value ? form.fallbacks : [],
            metadata: showMetadata.value
                ? metadataRows.value.map((item) => ({
                      model: item.model,
                      inputMode: item.inputMode,
                      contextWindow: item.contextWindow || 0,
                      maxTokens: item.maxTokens || 0,
                  }))
                : [],
        });
        MsgSuccess(t('aiTools.agents.switchModelSuccess'));
        emit('updated');
    } finally {
        saving.value = false;
    }
};

defineExpose({
    load,
});
</script>

<style scoped lang="scss">
.account-select-row {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
}

.account-select {
    flex: 1;
    min-width: 0;
}

.account-meta-summary {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px;
    margin-top: 8px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
}

.account-meta-url {
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.fallback-editor {
    width: 100%;
}

.fallback-toolbar {
    display: flex;
    gap: 12px;
    margin-bottom: 12px;
}

.fallback-select {
    width: 360px;
}

.fallback-empty {
    padding: 12px 0;
    color: var(--el-text-color-secondary);
}

.metadata-help {
    display: block;
    margin: -8px 0 12px;
}

:deep(.el-input-number) {
    width: 100%;
}
</style>
