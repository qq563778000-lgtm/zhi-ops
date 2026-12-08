<template>
    <DrawerPro v-model="open" :header="isEdit ? $t('hostNginx.editSite') : $t('hostNginx.createSite')" size="large">
        <el-form ref="formRef" :model="form" :rules="rules" label-width="150px" label-position="left">
            <el-form-item :label="$t('hostNginx.siteFileName')" prop="fileName">
                <el-input v-model="form.fileName" :disabled="isEdit" placeholder="e.g. api.example.com.conf" />
                <div v-if="isEdit && form.filePath" class="mt-1 font-mono text-xs text-gray-400">
                    {{ form.filePath }}
                </div>
            </el-form-item>

            <el-form-item :label="$t('hostNginx.siteMode')">
                <el-radio-group v-model="form.mode">
                    <el-radio-button value="proxy">{{ $t('hostNginx.modeProxy') }}</el-radio-button>
                    <el-radio-button value="static">{{ $t('hostNginx.modeStatic') }}</el-radio-button>
                    <el-radio-button value="raw">{{ $t('hostNginx.modeRaw') }}</el-radio-button>
                </el-radio-group>
            </el-form-item>

            <template v-if="form.mode !== 'raw'">
                <el-form-item v-if="form.mode === 'proxy'" :label="$t('hostNginx.bindJavaApp')">
                    <el-select
                        v-model="form.javaAppID"
                        clearable
                        class="w-full"
                        :placeholder="$t('hostNginx.selectJavaAppTip')"
                        @change="onSelectJavaApp"
                    >
                        <el-option
                            v-for="app in javaApps"
                            :key="app.id"
                            :label="`${app.name}${app.port ? ` (127.0.0.1:${app.port})` : ''}`"
                            :value="app.id"
                        />
                    </el-select>
                </el-form-item>

                <el-row :gutter="16">
                    <el-col :xs="24" :sm="16">
                        <el-form-item :label="$t('hostNginx.serverName')" prop="serverName">
                            <el-input v-model="form.serverName" placeholder="example.com www.example.com or _" />
                        </el-form-item>
                    </el-col>
                    <el-col :xs="24" :sm="8">
                        <el-form-item :label="$t('hostNginx.listenPort')" label-width="95px">
                            <el-input-number v-model="form.listenPort" :min="1" :max="65535" class="w-full" />
                        </el-form-item>
                    </el-col>
                </el-row>

                <template v-if="form.mode === 'proxy'">
                    <el-form-item :label="$t('hostNginx.useUpstream')">
                        <el-switch v-model="useUpstream" />
                    </el-form-item>

                    <el-form-item v-if="!useUpstream" :label="$t('hostNginx.proxyTarget')" prop="proxyTarget">
                        <el-input v-model="form.proxyTarget" placeholder="http://127.0.0.1:8080" />
                    </el-form-item>

                    <template v-else>
                        <el-row :gutter="16">
                            <el-col :xs="24" :sm="12">
                                <el-form-item :label="$t('hostNginx.upstreamName')">
                                    <el-input v-model="form.upstreamName" placeholder="backend_app" />
                                </el-form-item>
                            </el-col>
                            <el-col :xs="24" :sm="12">
                                <el-form-item :label="$t('hostNginx.loadBalance')">
                                    <el-select v-model="form.loadBalance" class="w-full">
                                        <el-option value="" label="Round Robin (轮询)" />
                                        <el-option value="least_conn" label="least_conn (最少连接)" />
                                        <el-option value="ip_hash" label="ip_hash (会话保持)" />
                                    </el-select>
                                </el-form-item>
                            </el-col>
                        </el-row>

                        <el-form-item :label="$t('hostNginx.upstreamServers')" prop="upstreamServers">
                            <div class="w-full space-y-2">
                                <div
                                    v-for="(srv, idx) in form.upstreamServers"
                                    :key="idx"
                                    class="flex flex-wrap items-center gap-2"
                                >
                                    <el-input v-model="srv.address" placeholder="127.0.0.1:8080" class="w-48" />
                                    <el-input-number v-model="srv.weight" :min="1" :max="100" size="small" class="w-28" />
                                    <el-checkbox v-model="srv.backup">backup</el-checkbox>
                                    <el-button link type="danger" @click="form.upstreamServers.splice(idx, 1)">
                                        {{ $t('commons.button.delete') }}
                                    </el-button>
                                </div>
                                <el-button
                                    size="small"
                                    @click="form.upstreamServers.push({ address: '127.0.0.1:8080', weight: 1, backup: false })"
                                >
                                    + {{ $t('hostNginx.addUpstreamServer') }}
                                </el-button>
                            </div>
                        </el-form-item>
                    </template>

                    <el-form-item label="WebSocket / Gzip">
                        <div class="flex flex-wrap items-center gap-6">
                            <el-checkbox v-model="form.enableWebSocket">{{ $t('hostNginx.enableWebSocket') }}</el-checkbox>
                            <el-checkbox v-model="form.gzip">{{ $t('hostNginx.enableGzip') }}</el-checkbox>
                        </div>
                    </el-form-item>
                </template>

                <template v-else-if="form.mode === 'static'">
                    <el-form-item :label="$t('hostNginx.rootDir')" prop="rootDir">
                        <el-input v-model="form.rootDir" placeholder="/var/www/dist">
                            <template #append>
                                <el-button @click="pickPath('rootDir', true)">
                                    <el-icon><FolderOpened /></el-icon>
                                </el-button>
                            </template>
                        </el-input>
                    </el-form-item>
                    <el-form-item :label="$t('hostNginx.indexFiles')">
                        <el-input v-model="form.indexFiles" placeholder="index.html index.htm" />
                    </el-form-item>
                    <el-form-item label="SPA Routing">
                        <el-checkbox v-model="form.tryFilesSPA">{{ $t('hostNginx.tryFilesSPA') }}</el-checkbox>
                    </el-form-item>
                </template>

                <el-form-item label="HTTPS / SSL">
                    <el-switch v-model="form.enableSSL" />
                </el-form-item>

                <template v-if="form.enableSSL">
                    <el-row :gutter="16">
                        <el-col :xs="24" :sm="12">
                            <el-form-item :label="$t('hostNginx.sslPort')">
                                <el-input-number v-model="form.sslPort" :min="1" :max="65535" class="w-full" />
                            </el-form-item>
                        </el-col>
                        <el-col :xs="24" :sm="12">
                            <el-form-item :label="$t('hostNginx.forceHttps')">
                                <el-switch v-model="form.forceHTTPS" />
                            </el-form-item>
                        </el-col>
                    </el-row>

                    <el-form-item :label="$t('hostNginx.sslSource')">
                        <el-radio-group v-model="sslSource" size="small" @change="onSSLSourceChange">
                            <el-radio-button value="panel">{{ $t('hostNginx.sslSourcePanel') }}</el-radio-button>
                            <el-radio-button value="manual">{{ $t('hostNginx.sslSourceManual') }}</el-radio-button>
                        </el-radio-group>
                    </el-form-item>

                    <el-form-item v-if="sslSource === 'panel'" :label="$t('hostNginx.selectPanelSSL')" prop="websiteSSLID">
                        <el-select
                            v-model="form.websiteSSLID"
                            clearable
                            filterable
                            class="w-full"
                            :placeholder="$t('hostNginx.selectPanelSSLTip')"
                        >
                            <el-option
                                v-for="cert in sslList"
                                :key="cert.id"
                                :label="`${cert.primaryDomain}${cert.expireDate ? ` (${cert.expireDate.slice(0, 10)})` : ''}`"
                                :value="cert.id"
                            />
                        </el-select>
                    </el-form-item>

                    <template v-else>
                        <el-form-item :label="$t('hostNginx.sslCertPath')" prop="sslCertPath">
                            <el-input v-model="form.sslCertPath" placeholder="/etc/nginx/ssl/fullchain.pem">
                                <template #append>
                                    <el-button @click="pickPath('sslCertPath', false)">
                                        <el-icon><FolderOpened /></el-icon>
                                    </el-button>
                                </template>
                            </el-input>
                        </el-form-item>
                        <el-form-item :label="$t('hostNginx.sslKeyPath')" prop="sslKeyPath">
                            <el-input v-model="form.sslKeyPath" placeholder="/etc/nginx/ssl/privkey.key">
                                <template #append>
                                    <el-button @click="pickPath('sslKeyPath', false)">
                                        <el-icon><FolderOpened /></el-icon>
                                    </el-button>
                                </template>
                            </el-input>
                        </el-form-item>
                    </template>
                </template>

                <el-form-item label="client_max_body_size">
                    <el-input v-model="form.clientMaxBodySize" placeholder="50m" class="w-44" />
                </el-form-item>

                <el-form-item :label="$t('hostNginx.customDirectives')">
                    <el-input v-model="form.customDirectives" type="textarea" :rows="3" placeholder="# Optional directives inside server {}" />
                </el-form-item>
            </template>

            <template v-else>
                <el-form-item :label="$t('hostNginx.rawNginxConfig')" prop="rawContent">
                    <CodemirrorPro v-model="form.rawContent" mode="nginx" :height="380" />
                </el-form-item>
            </template>

            <el-row :gutter="16">
                <el-col :xs="24" :sm="12">
                    <el-form-item :label="$t('hostNginx.enableSite')">
                        <el-switch v-model="form.enable" />
                    </el-form-item>
                </el-col>
                <el-col :xs="24" :sm="12">
                    <el-form-item :label="$t('hostNginx.reloadAfterSave')">
                        <el-switch v-model="form.reload" />
                    </el-form-item>
                </el-col>
            </el-row>
        </el-form>

        <div v-if="previewVisible" class="mt-3 rounded border border-[var(--el-border-color-light)] p-3">
            <div class="mb-2 flex items-center justify-between">
                <span class="text-xs font-medium text-gray-500">{{ $t('hostNginx.generatedPreview') }}</span>
                <el-button link size="small" @click="previewVisible = false">
                    {{ $t('commons.button.close') }}
                </el-button>
            </div>
            <CodemirrorPro :model-value="previewContent" mode="nginx" :height="260" :readonly="true" />
        </div>

        <template #footer>
            <el-button @click="open = false">{{ $t('commons.button.cancel') }}</el-button>
            <el-button :loading="previewing" @click="handlePreviewConfig">
                {{ $t('hostNginx.previewGenerated') }}
            </el-button>
            <el-button type="primary" :loading="saving" @click="submit">
                {{ $t('hostNginx.saveAndValidate') }}
            </el-button>
        </template>

        <FileList ref="fileListRef" @choose="onChoosePath" />
    </DrawerPro>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue';
import type { FormInstance, FormRules } from 'element-plus';
import { HostNginx } from '@/api/interface/host-nginx';
import { JavaOps } from '@/api/interface/java-ops';
import { Website } from '@/api/interface/website';
import { previewHostNginxSite, saveHostNginxSite } from '@/api/modules/host-nginx';
import { listAllJavaApps } from '@/api/modules/java-ops';
import { listSSL } from '@/api/modules/website';
import CodemirrorPro from '@/components/codemirror-pro/index.vue';
import FileList from '@/components/file-list/index.vue';
import { MsgSuccess } from '@/utils/message';
import i18n from '@/lang';

const emit = defineEmits(['close']);
const formRef = ref<FormInstance>();
const open = ref(false);
const isEdit = ref(false);
const saving = ref(false);
const previewing = ref(false);
const previewVisible = ref(false);
const previewContent = ref('');
const useUpstream = ref(false);
const sslSource = ref<'panel' | 'manual'>('panel');
const javaApps = ref<JavaOps.JavaAppInfo[]>([]);
const sslList = ref<Website.SSLDTO[]>([]);
const fileListRef = ref();
const pickField = ref('');

const form = reactive<HostNginx.SiteSaveReq>({
    fileName: '',
    filePath: '',
    mode: 'proxy',
    serverName: '_',
    listenPort: 80,
    enableSSL: false,
    sslPort: 443,
    sslCertPath: '',
    sslKeyPath: '',
    websiteSSLID: undefined,
    forceHTTPS: false,
    proxyTarget: 'http://127.0.0.1:8080',
    javaAppID: undefined,
    upstreamName: '',
    loadBalance: '',
    upstreamServers: [],
    rootDir: '',
    indexFiles: 'index.html index.htm',
    tryFilesSPA: true,
    enableWebSocket: true,
    clientMaxBodySize: '50m',
    gzip: true,
    customDirectives: '',
    rawContent: '',
    enable: true,
    reload: true,
});

const rules: FormRules = {
    fileName: [{ required: true, message: i18n.global.t('commons.rule.requiredInput'), trigger: 'blur' }],
    serverName: [
        {
            validator: (_rule, val, cb) => {
                if (form.mode !== 'raw' && !String(val || '').trim()) {
                    cb(new Error(i18n.global.t('commons.rule.requiredInput')));
                } else {
                    cb();
                }
            },
            trigger: 'blur',
        },
    ],
    proxyTarget: [
        {
            validator: (_rule, val, cb) => {
                if (form.mode === 'proxy' && !useUpstream.value && !String(val || '').trim()) {
                    cb(new Error(i18n.global.t('commons.rule.requiredInput')));
                } else {
                    cb();
                }
            },
            trigger: 'blur',
        },
    ],
    upstreamServers: [
        {
            validator: (_rule, _val, cb) => {
                if (
                    form.mode === 'proxy' &&
                    useUpstream.value &&
                    !(form.upstreamServers || []).some((s) => s.address.trim())
                ) {
                    cb(new Error(i18n.global.t('commons.rule.requiredInput')));
                } else {
                    cb();
                }
            },
            trigger: 'change',
        },
    ],
    rootDir: [
        {
            validator: (_rule, val, cb) => {
                if (form.mode === 'static' && !String(val || '').trim()) {
                    cb(new Error(i18n.global.t('commons.rule.requiredInput')));
                } else {
                    cb();
                }
            },
            trigger: 'blur',
        },
    ],
    websiteSSLID: [
        {
            validator: (_rule, val, cb) => {
                if (form.mode !== 'raw' && form.enableSSL && sslSource.value === 'panel' && !val) {
                    cb(new Error(i18n.global.t('commons.rule.requiredSelect')));
                } else {
                    cb();
                }
            },
            trigger: 'change',
        },
    ],
    sslCertPath: [
        {
            validator: (_rule, val, cb) => {
                if (form.mode !== 'raw' && form.enableSSL && sslSource.value === 'manual' && !String(val || '').trim()) {
                    cb(new Error(i18n.global.t('commons.rule.requiredInput')));
                } else {
                    cb();
                }
            },
            trigger: 'blur',
        },
    ],
    sslKeyPath: [
        {
            validator: (_rule, val, cb) => {
                if (form.mode !== 'raw' && form.enableSSL && sslSource.value === 'manual' && !String(val || '').trim()) {
                    cb(new Error(i18n.global.t('commons.rule.requiredInput')));
                } else {
                    cb();
                }
            },
            trigger: 'blur',
        },
    ],
    rawContent: [
        {
            validator: (_rule, val, cb) => {
                if (form.mode === 'raw' && !String(val || '').trim()) {
                    cb(new Error(i18n.global.t('commons.rule.requiredInput')));
                } else {
                    cb();
                }
            },
            trigger: 'blur',
        },
    ],
};

const acceptParams = async (site?: HostNginx.SiteItem, opts?: { javaAppID?: number; clone?: boolean }) => {
    const [appsRes, sslRes] = await Promise.all([
        listAllJavaApps().catch(() => ({ data: [] as JavaOps.JavaAppInfo[] })),
        listSSL({}).catch(() => ({ data: [] as Website.SSLDTO[] })),
    ]);
    javaApps.value = appsRes.data || [];
    sslList.value = sslRes.data || [];

    useUpstream.value = false;
    previewVisible.value = false;
    previewContent.value = '';
    sslSource.value = sslList.value.length > 0 ? 'panel' : 'manual';

    if (site) {
        const isClone = Boolean(opts?.clone);
        isEdit.value = !isClone;
        const clonedName = `${site.fileName.replace(/\.conf$/i, '')}-copy.conf`;
        Object.assign(form, {
            fileName: isClone ? clonedName : site.fileName,
            filePath: isClone ? '' : site.filePath || '',
            mode: 'raw',
            serverName: site.serverNames?.[0] || '_',
            listenPort: 80,
            enableSSL: site.sslEnabled,
            sslPort: 443,
            sslCertPath: '',
            sslKeyPath: '',
            websiteSSLID: undefined,
            forceHTTPS: false,
            proxyTarget: site.proxyPass?.[0] || 'http://127.0.0.1:8080',
            javaAppID: undefined,
            upstreamName: '',
            loadBalance: '',
            upstreamServers: [],
            rootDir: site.root || '',
            indexFiles: 'index.html index.htm',
            tryFilesSPA: true,
            enableWebSocket: true,
            clientMaxBodySize: '50m',
            gzip: true,
            customDirectives: '',
            rawContent: site.content || '',
            enable: site.enabled,
            reload: true,
        });
    } else {
        isEdit.value = false;
        Object.assign(form, {
            fileName: '',
            filePath: '',
            mode: 'proxy',
            serverName: '_',
            listenPort: 80,
            enableSSL: false,
            sslPort: 443,
            sslCertPath: '',
            sslKeyPath: '',
            websiteSSLID: undefined,
            forceHTTPS: false,
            proxyTarget: 'http://127.0.0.1:8080',
            javaAppID: undefined,
            upstreamName: '',
            loadBalance: '',
            upstreamServers: [],
            rootDir: '',
            indexFiles: 'index.html index.htm',
            tryFilesSPA: true,
            enableWebSocket: true,
            clientMaxBodySize: '50m',
            gzip: true,
            customDirectives: '',
            rawContent: '',
            enable: true,
            reload: true,
        });
        if (opts?.javaAppID) {
            form.javaAppID = opts.javaAppID;
            onSelectJavaApp(opts.javaAppID);
        }
    }
    formRef.value?.clearValidate();
    open.value = true;
};

const onSSLSourceChange = (val: string | number | boolean | undefined) => {
    if (val === 'panel') {
        form.sslCertPath = '';
        form.sslKeyPath = '';
    } else {
        form.websiteSSLID = undefined;
    }
};

const onSelectJavaApp = (id: number) => {
    const app = javaApps.value.find((a) => a.id === id);
    if (!app) return;
    if (!isEdit.value && !form.fileName) {
        form.fileName = `${app.name}.conf`;
    }
    if (app.port > 0) {
        const target = `http://127.0.0.1:${app.port}`;
        form.proxyTarget = target;
        if (useUpstream.value && form.upstreamServers && form.upstreamServers.length === 0) {
            form.upstreamServers.push({ address: `127.0.0.1:${app.port}`, weight: 1, backup: false });
        }
    }
};

const pickPath = (field: string, dir: boolean) => {
    pickField.value = field;
    fileListRef.value.acceptParams({ path: '/', dir });
};

const onChoosePath = (chosen: string) => {
    if (!chosen) return;
    if (pickField.value === 'rootDir') form.rootDir = chosen;
    else if (pickField.value === 'sslCertPath') form.sslCertPath = chosen;
    else if (pickField.value === 'sslKeyPath') form.sslKeyPath = chosen;
};

const buildPayload = (): HostNginx.SiteSaveReq => ({
    ...form,
    websiteSSLID: form.enableSSL && sslSource.value === 'panel' ? form.websiteSSLID : undefined,
    sslCertPath: form.enableSSL && sslSource.value === 'manual' ? form.sslCertPath : '',
    sslKeyPath: form.enableSSL && sslSource.value === 'manual' ? form.sslKeyPath : '',
    upstreamServers: form.mode === 'proxy' && useUpstream.value ? form.upstreamServers : [],
});

const handlePreviewConfig = async () => {
    previewing.value = true;
    try {
        const res = await previewHostNginxSite(buildPayload());
        previewContent.value = res.data || '';
        previewVisible.value = true;
    } finally {
        previewing.value = false;
    }
};

const submit = async () => {
    const valid = await formRef.value?.validate().catch(() => false);
    if (!valid) return;
    saving.value = true;
    try {
        await saveHostNginxSite(buildPayload());
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        open.value = false;
        emit('close');
    } finally {
        saving.value = false;
    }
};

defineExpose({ acceptParams });
</script>
