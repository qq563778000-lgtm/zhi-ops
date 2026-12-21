<template>
    <DrawerPro
        v-model="open"
        :header="`${$t('aiOps.title')} · ${subjectTitle}`"
        size="large"
        @close="handleClose"
    >
        <div class="ai-copilot">
            <!-- Model Selector Bar -->
            <div class="copilot-bar mb-3">
                <div class="flex flex-wrap items-center gap-2">
                    <el-select
                        v-model="selectedAccountId"
                        size="small"
                        class="copilot-select-account"
                        :placeholder="$t('aiOps.selectAccount')"
                        @change="onAccountChange"
                    >
                        <el-option
                            v-for="acc in accounts"
                            :key="acc.id"
                            :label="`${acc.name} (${acc.providerName || acc.provider})`"
                            :value="acc.id"
                        />
                    </el-select>
                    <el-select
                        v-model="selectedModel"
                        size="small"
                        filterable
                        allow-create
                        class="copilot-select-model"
                        :placeholder="$t('aiOps.selectModel')"
                        @change="onModelChange"
                    >
                        <el-option v-for="m in models" :key="m.id" :label="m.name || m.id" :value="m.id" />
                    </el-select>
                    <el-button
                        v-if="!streaming"
                        type="primary"
                        size="small"
                        :disabled="!canChat"
                        @click="runDiagnosis()"
                    >
                        {{ $t('aiOps.startDiagnose') }}
                    </el-button>
                    <el-button v-else type="danger" size="small" @click="abortStream">
                        {{ $t('aiOps.stopGenerate') }}
                    </el-button>
                </div>
                <div class="flex items-center gap-2">
                    <el-button v-if="answerText" size="small" @click="copyReport">
                        {{ $t('commons.button.copy') }}
                    </el-button>
                </div>
            </div>

            <!-- No Account Notice -->
            <el-alert
                v-if="!loadingAccounts && accounts.length === 0"
                type="warning"
                :closable="false"
                show-icon
                class="mb-3"
                :title="$t('aiOps.noAccountTip')"
            />

            <!-- Instant Local Heuristic Findings -->
            <div v-if="quickFindings.length > 0" class="mb-4">
                <div class="section-label mb-2">{{ $t('aiOps.instantFindings') }}</div>
                <div class="findings-list">
                    <el-alert
                        v-for="(item, idx) in quickFindings"
                        :key="idx"
                        :type="item.severity === 'critical' ? 'error' : item.severity"
                        :closable="false"
                        show-icon
                        :title="item.title"
                        :description="item.advice"
                    />
                </div>
            </div>

            <!-- AI Streaming Report -->
            <div class="copilot-output mb-3">
                <el-collapse v-if="reasoningText" class="mb-3">
                    <el-collapse-item :title="$t('aiOps.reasoningTitle')" name="reasoning">
                        <pre class="reasoning-pre">{{ reasoningText }}</pre>
                    </el-collapse-item>
                </el-collapse>

                <el-alert v-if="errorMsg" type="error" :closable="false" show-icon class="mb-3" :title="errorMsg" />

                <div v-if="answerText" class="md-wrap">
                    <MarkDownEditor :content="answerText" />
                </div>
                <div v-else-if="streaming" class="py-8 text-center text-sm text-gray-400">
                    {{ $t('aiOps.analyzing') }}...
                </div>
                <el-empty v-else :description="$t('aiOps.emptyHint')" />
            </div>

            <!-- Follow-up Input -->
            <div v-if="canChat && messages.length > 0" class="followup-bar">
                <el-input
                    v-model="followupInput"
                    :disabled="streaming"
                    :placeholder="$t('aiOps.followupPlaceholder')"
                    @keyup.enter="sendFollowup"
                >
                    <template #append>
                        <el-button :loading="streaming" :disabled="!followupInput.trim()" @click="sendFollowup">
                            {{ $t('aiOps.send') }}
                        </el-button>
                    </template>
                </el-input>
            </div>
        </div>
    </DrawerPro>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue';
import MarkDownEditor from '@/components/mkdown-editor/index.vue';
import { getAgentAccountModels, pageAgentAccounts } from '@/api/modules/ai';
import { chatModel, supportsModelChat, type ModelChatMessage } from '@/api/modules/model-chat';
import type { AI } from '@/api/interface/ai';
import { GlobalStore } from '@/store';
import { copyText } from '@/utils/clipboard';
import { MsgSuccess } from '@/utils/message';
import i18n from '@/lang';
import {
    buildCopilotPrompt,
    runLocalHeuristicDiagnosis,
    type CopilotScene,
    type QuickFinding,
} from './heuristics';

const STORAGE_ACCOUNT_KEY = 'zhiops_copilot_account_id';
const STORAGE_MODEL_KEY = 'zhiops_copilot_model';

const globalStore = GlobalStore();
const open = ref(false);
const scene = ref<CopilotScene>('java_log');
const subjectTitle = ref('');
const rawContext = ref('');

const loadingAccounts = ref(false);
const accounts = ref<AI.AgentAccountItem[]>([]);
const models = ref<AI.AgentAccountModel[]>([]);
const selectedAccountId = ref<number | undefined>();
const selectedModel = ref('');
const loadedNode = ref('');

const quickFindings = ref<QuickFinding[]>([]);
const messages = ref<ModelChatMessage[]>([]);
const answerText = ref('');
const reasoningText = ref('');
const errorMsg = ref('');
const streaming = ref(false);
const followupInput = ref('');

let abortController: AbortController | null = null;

const canChat = computed(() => Boolean(selectedAccountId.value && selectedModel.value.trim()));

const loadModelsForAccount = async (accountId: number) => {
    try {
        const res = await getAgentAccountModels({ accountId });
        models.value = res.data || [];
        const savedModel = localStorage.getItem(STORAGE_MODEL_KEY) || '';
        if (savedModel && models.value.some((m) => m.id === savedModel)) {
            selectedModel.value = savedModel;
        } else if (models.value.length > 0) {
            selectedModel.value = models.value[0].id;
        }
    } catch {
        models.value = [];
    }
};

const loadAccounts = async () => {
    loadingAccounts.value = true;
    const node = globalStore.currentNode || 'local';
    try {
        const res = await pageAgentAccounts({ page: 1, pageSize: 50, provider: '', name: '' });
        const all = res.data?.items || [];
        accounts.value = all.filter((acc) => !acc.apiType || supportsModelChat(acc.apiType));
        loadedNode.value = node;
        if (accounts.value.length > 0) {
            const savedId = Number(localStorage.getItem(STORAGE_ACCOUNT_KEY) || 0);
            const matched = accounts.value.find((a) => a.id === savedId) || accounts.value[0];
            selectedAccountId.value = matched.id;
            await loadModelsForAccount(matched.id);
        } else {
            selectedAccountId.value = undefined;
            selectedModel.value = '';
            models.value = [];
        }
    } catch {
        accounts.value = [];
        selectedAccountId.value = undefined;
        selectedModel.value = '';
        models.value = [];
    } finally {
        loadingAccounts.value = false;
    }
};

const onAccountChange = async (val: number) => {
    localStorage.setItem(STORAGE_ACCOUNT_KEY, String(val));
    selectedModel.value = '';
    await loadModelsForAccount(val);
};

const onModelChange = (val: string) => {
    if (val && val.trim()) {
        localStorage.setItem(STORAGE_MODEL_KEY, val.trim());
    }
};

const abortStream = () => {
    if (abortController) {
        abortController.abort();
        abortController = null;
    }
    streaming.value = false;
};

const streamTurn = async (promptText: string, appendTurn: boolean) => {
    if (!canChat.value || !selectedAccountId.value) return;
    abortStream();
    localStorage.setItem(STORAGE_ACCOUNT_KEY, String(selectedAccountId.value));
    localStorage.setItem(STORAGE_MODEL_KEY, selectedModel.value.trim());

    if (!appendTurn) {
        messages.value = [{ role: 'user', content: promptText }];
        answerText.value = '';
        reasoningText.value = '';
    } else {
        messages.value.push({ role: 'user', content: promptText });
        answerText.value += `\n\n---\n\n**${i18n.global.t('aiOps.followupLabel')}**: ${promptText}\n\n`;
    }

    errorMsg.value = '';
    streaming.value = true;
    abortController = new AbortController();

    let turnReply = '';
    const acc = accounts.value.find((a) => a.id === selectedAccountId.value);
    try {
        await chatModel(
            {
                kind: 'account',
                id: selectedAccountId.value,
                name: acc?.name || 'AI',
                model: selectedModel.value.trim(),
            },
            messages.value,
            globalStore.currentNode || 'local',
            abortController.signal,
            (delta, reasoning) => {
                if (reasoning) reasoningText.value += reasoning;
                if (delta) {
                    turnReply += delta;
                    answerText.value += delta;
                }
            },
        );
        if (turnReply) {
            messages.value.push({ role: 'assistant', content: turnReply });
        }
    } catch (err: any) {
        if (err?.name !== 'AbortError') {
            errorMsg.value = err?.message || String(err);
        }
    } finally {
        streaming.value = false;
        abortController = null;
    }
};

const runDiagnosis = async () => {
    const prompt = buildCopilotPrompt(scene.value, subjectTitle.value, rawContext.value);
    await streamTurn(prompt, false);
};

const sendFollowup = async () => {
    const q = followupInput.value.trim();
    if (!q || streaming.value) return;
    followupInput.value = '';
    await streamTurn(q, true);
};

const copyReport = async () => {
    if (!answerText.value) return;
    await copyText(answerText.value);
    MsgSuccess(i18n.global.t('commons.msg.copySuccess'));
};

const acceptParams = async (params: {
    scene: CopilotScene;
    title: string;
    context: string;
    autoStart?: boolean;
}) => {
    abortStream();
    scene.value = params.scene;
    subjectTitle.value = params.title;
    rawContext.value = params.context || '';
    quickFindings.value = runLocalHeuristicDiagnosis(params.scene, params.context || '');
    messages.value = [];
    answerText.value = '';
    reasoningText.value = '';
    errorMsg.value = '';
    followupInput.value = '';
    open.value = true;

    const activeNode = globalStore.currentNode || 'local';
    if (accounts.value.length === 0 || loadedNode.value !== activeNode) {
        await loadAccounts();
    }
    if (params.autoStart !== false && canChat.value) {
        await runDiagnosis();
    }
};

const handleClose = () => {
    abortStream();
    open.value = false;
};

onBeforeUnmount(() => {
    abortStream();
});

defineExpose({ acceptParams });
</script>

<style scoped lang="scss">
.ai-copilot {
    display: flex;
    flex-direction: column;
    min-height: 100%;
}

.copilot-bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
}

.copilot-select-account {
    width: 192px;
    max-width: 100%;
}

.copilot-select-model {
    width: 224px;
    max-width: 100%;
}

.section-label {
    font-size: 13px;
    font-weight: 600;
    color: var(--el-text-color-primary);
}

.findings-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
}

.copilot-output {
    flex: 1;
    min-height: 260px;
}

.reasoning-pre {
    margin: 0;
    white-space: pre-wrap;
    font-size: 12px;
    color: var(--el-text-color-secondary);
    max-height: 180px;
    overflow: auto;
}

.md-wrap {
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;
    padding: 8px 12px;
}
</style>
