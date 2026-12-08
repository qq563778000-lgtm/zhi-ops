<template>
    <DrawerPro v-model="open" :header="isEdit ? $t('hostNginx.editSite') : $t('hostNginx.createSite')" size="large">
        <el-form :model="form" label-width="150px" label-position="left">
            <el-form-item :label="$t('hostNginx.siteFileName')" required>
                <el-input v-model="form.fileName" :disabled="isEdit" placeholder="e.g. api.example.com.conf" />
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
                        <el-form-item :label="$t('hostNginx.serverName')" required>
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

                    <el-form-item v-if="!useUpstream" :label="$t('hostNginx.proxyTarget')" required>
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

                        <el-form-item :label="$t('hostNginx.upstreamServers')">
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
                    <el-form-item :label="$t('hostNginx.rootDir')" required>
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
                    <el-form-item :label="$t('hostNginx.sslCertPath')" required>
                        <el-input v-model="form.sslCertPath" placeholder="/etc/nginx/ssl/fullchain.pem">
                            <template #append>
                                <el-button @click="pickPath('sslCertPath', false)">
                                    <el-icon><FolderOpened /></el-icon>
                                </el-button>
                            </template>
                        </el-input>
                    </el-form-item>
                    <el-form-item :label="$t('hostNginx.sslKeyPath')" required>
                        <el-input v-model="form.sslKeyPath" placeholder="/etc/nginx/ssl/privkey.key">
                            <template #append>
                                <el-button @click="pickPath('sslKeyPath', false)">
                                    <el-icon><FolderOpened /></el-icon>
                                </el-button>
                            </template>
                        </el-input>
                    </el-form-item>
                </template>

                <el-form-item label="client_max_body_size">
                    <el-input v-model="form.clientMaxBodySize" placeholder="50m" class="w-44" />
                </el-form-item>

                <el-form-item :label="$t('hostNginx.customDirectives')">
                    <el-input v-model="form.customDirectives" type="textarea" :rows="3" placeholder="# Optional directives inside server {}" />
                </el-form-item>
            </template>

            <template v-else>
                <el-form-item :label="$t('hostNginx.rawNginxConfig')" required>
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

        <template #footer>
            <el-button @click="open = false">{{ $t('commons.button.cancel') }}</el-button>
            <el-button type="primary" :loading="saving" @click="submit">
                {{ $t('hostNginx.saveAndValidate') }}
            </el-button>
        </template>

        <FileList ref="fileListRef" @choose="onChoosePath" />
    </DrawerPro>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue';
import { HostNginx } from '@/api/interface/host-nginx';
import { JavaOps } from '@/api/interface/java-ops';
import { saveHostNginxSite } from '@/api/modules/host-nginx';
import { listAllJavaApps } from '@/api/modules/java-ops';
import CodemirrorPro from '@/components/codemirror-pro/index.vue';
import FileList from '@/components/file-list/index.vue';
import { MsgSuccess } from '@/utils/message';
import i18n from '@/lang';

const emit = defineEmits(['close']);
const open = ref(false);
const isEdit = ref(false);
const saving = ref(false);
const useUpstream = ref(false);
const javaApps = ref<JavaOps.JavaAppInfo[]>([]);
const fileListRef = ref();
const pickField = ref('');

const form = reactive<HostNginx.SiteSaveReq>({
    fileName: '',
    mode: 'proxy',
    serverName: '_',
    listenPort: 80,
    enableSSL: false,
    sslPort: 443,
    sslCertPath: '',
    sslKeyPath: '',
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

const acceptParams = async (site?: HostNginx.SiteItem) => {
    try {
        const res = await listAllJavaApps();
        javaApps.value = res.data || [];
    } catch {}

    useUpstream.value = false;
    if (site) {
        isEdit.value = true;
        Object.assign(form, {
            fileName: site.fileName,
            mode: 'raw',
            serverName: site.serverNames?.[0] || '_',
            listenPort: 80,
            enableSSL: site.sslEnabled,
            sslPort: 443,
            sslCertPath: '',
            sslKeyPath: '',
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
            mode: 'proxy',
            serverName: '_',
            listenPort: 80,
            enableSSL: false,
            sslPort: 443,
            sslCertPath: '',
            sslKeyPath: '',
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
    }
    open.value = true;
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

const submit = async () => {
    saving.value = true;
    try {
        const payload: HostNginx.SiteSaveReq = {
            ...form,
            upstreamServers: form.mode === 'proxy' && useUpstream.value ? form.upstreamServers : [],
        };
        await saveHostNginxSite(payload);
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        open.value = false;
        emit('close');
    } finally {
        saving.value = false;
    }
};

defineExpose({ acceptParams });
</script>
