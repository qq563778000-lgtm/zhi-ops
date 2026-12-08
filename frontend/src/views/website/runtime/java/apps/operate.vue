<template>
    <DrawerPro v-model="open" :header="isEdit ? $t('javaOps.editApp') : $t('javaOps.deployApp')" size="large">
        <el-form ref="formRef" :model="form" :rules="rules" label-width="145px" label-position="left">
            <el-form-item :label="$t('commons.table.name')" prop="name">
                <el-input v-model="form.name" :disabled="isEdit" placeholder="e.g. order-service" />
            </el-form-item>

            <el-form-item :label="$t('javaOps.displayName')" prop="displayName">
                <el-input v-model="form.displayName" placeholder="e.g. 订单微服务" />
            </el-form-item>

            <el-form-item :label="$t('javaOps.deployMode')" prop="deployMode">
                <el-radio-group v-model="form.deployMode">
                    <el-radio-button value="service">{{ $t('javaOps.modeService') }}</el-radio-button>
                    <el-radio-button value="traditional">{{ $t('javaOps.modeTraditional') }}</el-radio-button>
                </el-radio-group>
                <div class="mt-1 text-xs text-gray-400">
                    {{
                        form.deployMode === 'service'
                            ? $t('javaOps.modeServiceTip')
                            : $t('javaOps.modeTraditionalTip')
                    }}
                </div>
            </el-form-item>

            <el-form-item :label="$t('javaOps.appType')" prop="appType">
                <el-radio-group v-model="form.appType">
                    <el-radio value="jar">JAR</el-radio>
                    <el-radio value="war">WAR</el-radio>
                    <el-radio value="custom">{{ $t('javaOps.appTypeCustom') }}</el-radio>
                </el-radio-group>
                <el-alert
                    v-if="form.appType === 'war'"
                    :title="$t('javaOps.warDeployTip')"
                    type="info"
                    show-icon
                    :closable="false"
                    class="mt-2"
                />
            </el-form-item>

            <el-form-item :label="$t('javaOps.jdkSelectMode')">
                <el-radio-group v-model="jdkSelectMode" size="small">
                    <el-radio-button value="registered">{{ $t('javaOps.registeredJdk') }}</el-radio-button>
                    <el-radio-button value="custom">{{ $t('javaOps.customJavaHome') }}</el-radio-button>
                </el-radio-group>
            </el-form-item>

            <el-form-item v-if="jdkSelectMode === 'registered'" :label="$t('javaOps.jdkEnvironment')">
                <el-select
                    v-model="form.jdkID"
                    clearable
                    class="w-full"
                    :placeholder="$t('javaOps.useDefaultOrSystemJdk')"
                >
                    <el-option
                        v-for="item in envs"
                        :key="item.id"
                        :label="`${item.name} (JDK ${item.majorVersion || item.version})${item.isDefault ? ' [Default]' : ''}`"
                        :value="item.id"
                    />
                </el-select>
            </el-form-item>

            <el-form-item v-else :label="$t('javaOps.customJavaHome')">
                <el-input v-model="form.customJavaHome" placeholder="/opt/custom-jdk/jdk-17">
                    <template #append>
                        <el-button @click="pickPath('customJavaHome', true)">
                            <el-icon><FolderOpened /></el-icon>
                        </el-button>
                    </template>
                </el-input>
                <div class="mt-1.5 flex items-center gap-2">
                    <el-button size="small" :loading="validating" @click="doValidateJdk">
                        {{ $t('javaOps.verifyJdkPath') }}
                    </el-button>
                    <el-tag v-if="jdkCheck?.valid" type="success" size="small">
                        {{ jdkCheck.vendor }} {{ jdkCheck.version }}
                    </el-tag>
                    <span v-else-if="jdkCheck?.error" class="text-xs text-red-500">{{ jdkCheck.error }}</span>
                </div>
            </el-form-item>

            <el-form-item :label="$t('javaOps.workDir')" prop="workDir">
                <el-input
                    v-model="form.workDir"
                    :disabled="isEdit"
                    :placeholder="`/opt/zhiops/java/${form.name || 'app'}`"
                >
                    <template #append>
                        <el-button :disabled="isEdit" @click="pickPath('workDir', true)">
                            <el-icon><FolderOpened /></el-icon>
                        </el-button>
                    </template>
                </el-input>
            </el-form-item>

            <el-form-item v-if="form.appType !== 'custom'" :label="$t('javaOps.packagePath')" prop="packagePath">
                <el-input v-model="form.packagePath" placeholder="/opt/zhiops/java/app/releases/app.jar">
                    <template #append>
                        <el-button @click="pickPath('packagePath', false)">
                            <el-icon><FolderOpened /></el-icon>
                        </el-button>
                    </template>
                </el-input>
                <div class="mt-2 flex items-center gap-2">
                    <el-upload
                        :show-file-list="false"
                        :auto-upload="false"
                        accept=".jar,.war"
                        :on-change="handlePackageUpload"
                    >
                        <el-button size="small" :loading="uploadingPkg">
                            {{ $t('javaOps.uploadPackage') }}
                        </el-button>
                    </el-upload>
                    <span class="text-xs text-gray-400">{{ $t('javaOps.uploadPackageTip') }}</span>
                </div>
            </el-form-item>

            <el-form-item v-else :label="$t('javaOps.customCmd')" prop="customCmd">
                <el-input
                    v-model="form.customCmd"
                    type="textarea"
                    :rows="2"
                    placeholder="java -cp lib/*:app.jar com.example.MainApplication"
                />
            </el-form-item>

            <el-row :gutter="16">
                <el-col :xs="24" :sm="12">
                    <el-form-item :label="$t('javaOps.appVersion')">
                        <el-input v-model="form.version" placeholder="1.0.0" />
                    </el-form-item>
                </el-col>
                <el-col :xs="24" :sm="12">
                    <el-form-item :label="$t('commons.table.port')" prop="port">
                        <el-input-number v-model="form.port" :min="0" :max="65535" class="w-full" />
                    </el-form-item>
                </el-col>
            </el-row>

            <el-form-item :label="$t('javaOps.jvmOpts')">
                <el-input v-model="form.jvmOpts" placeholder="-Xms256m -Xmx512m -XX:+UseG1GC" />
                <div class="mt-1.5 flex flex-wrap gap-1.5">
                    <el-button size="small" @click="setJvmPreset('-Xms256m -Xmx512m')">512M</el-button>
                    <el-button size="small" @click="setJvmPreset('-Xms512m -Xmx1024m -XX:+UseG1GC')">1G</el-button>
                    <el-button size="small" @click="setJvmPreset('-Xms1g -Xmx2g -XX:+UseG1GC')">2G</el-button>
                    <el-button size="small" @click="setJvmPreset('-Xms2g -Xmx4g -XX:+UseG1GC')">4G</el-button>
                    <el-button size="small" plain @click="toggleJvmFlag('-Dfile.encoding=UTF-8')">UTF-8</el-button>
                    <el-button size="small" plain @click="toggleJvmFlag('-XX:+HeapDumpOnOutOfMemoryError')">
                        HeapDump
                    </el-button>
                </div>
            </el-form-item>

            <el-form-item :label="$t('javaOps.programArgs')">
                <el-input v-model="form.programArgs" placeholder="--spring.profiles.active=prod" />
            </el-form-item>

            <el-form-item :label="$t('javaOps.envVars')">
                <div class="w-full space-y-2">
                    <div v-for="(ev, idx) in form.envVars" :key="idx" class="flex items-center gap-2">
                        <el-input v-model="ev.key" placeholder="KEY" class="w-48" />
                        <span>=</span>
                        <el-input v-model="ev.value" placeholder="VALUE" class="flex-1" />
                        <el-button link type="danger" @click="form.envVars.splice(idx, 1)">
                            {{ $t('commons.button.delete') }}
                        </el-button>
                    </div>
                    <el-button size="small" @click="form.envVars.push({ key: '', value: '' })">
                        + {{ $t('javaOps.addEnvVar') }}
                    </el-button>
                </div>
            </el-form-item>

            <el-row :gutter="16">
                <el-col :xs="24" :sm="12">
                    <el-form-item :label="$t('javaOps.runUser')">
                        <el-input v-model="form.runUser" placeholder="root / www" />
                    </el-form-item>
                </el-col>
                <el-col :xs="24" :sm="12">
                    <el-form-item :label="$t('javaOps.maxBackups')">
                        <el-input-number v-model="form.maxBackups" :min="1" :max="50" class="w-full" />
                    </el-form-item>
                </el-col>
            </el-row>

            <el-form-item :label="$t('javaOps.logPath')">
                <el-input v-model="form.logPath" :placeholder="`${effectiveWorkDir}/logs/${form.name || 'app'}.log`" />
            </el-form-item>

            <el-form-item :label="$t('javaOps.healthCheckUrl')">
                <el-input v-model="form.healthCheckURL" placeholder="http://127.0.0.1:8080/actuator/health">
                    <template #append>
                        <el-button @click="fillActuatorUrl">{{ $t('javaOps.fillActuator') }}</el-button>
                    </template>
                </el-input>
            </el-form-item>

            <el-form-item v-if="form.deployMode === 'service'" :label="$t('javaOps.serviceName')">
                <el-input v-model="form.serviceName" :placeholder="`zhiops-java-${form.name || 'app'}.service`" />
            </el-form-item>

            <template v-if="isEdit && (isAdopted || form.preserveScripts || form.pidFile)">
                <el-form-item :label="$t('javaOps.pidFile')">
                    <el-input v-model="form.pidFile" placeholder="/var/run/app.pid" />
                </el-form-item>
                <el-form-item :label="$t('javaOps.preserveScripts')">
                    <el-switch v-model="form.preserveScripts" />
                    <span class="ml-2 text-xs text-gray-400">{{ $t('javaOps.preserveScriptsTip') }}</span>
                </el-form-item>
            </template>

            <el-row :gutter="16">
                <el-col :xs="24" :sm="12">
                    <el-form-item v-if="form.deployMode === 'service'" :label="$t('javaOps.autoStart')">
                        <el-switch v-model="form.autoStart" />
                    </el-form-item>
                </el-col>
                <el-col :xs="24" :sm="12">
                    <el-form-item :label="isEdit ? $t('javaOps.restartAfterSave') : $t('javaOps.startNow')">
                        <el-switch v-model="startOrRestart" />
                    </el-form-item>
                </el-col>
            </el-row>

            <el-form-item :label="$t('website.remark')">
                <el-input v-model="form.remark" />
            </el-form-item>
        </el-form>

        <template #footer>
            <el-button @click="open = false">{{ $t('commons.button.cancel') }}</el-button>
            <el-button type="primary" :loading="submitting" @click="submit">
                {{ $t('commons.button.confirm') }}
            </el-button>
        </template>

        <FileList ref="fileListRef" @choose="onChoosePath" />
    </DrawerPro>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue';
import type { FormInstance, FormRules } from 'element-plus';
import { JavaOps } from '@/api/interface/java-ops';
import { createJavaApp, listJavaEnvs, updateJavaApp, validateJavaEnv } from '@/api/modules/java-ops';
import { uploadFileData } from '@/api/modules/files';
import FileList from '@/components/file-list/index.vue';
import { MsgSuccess } from '@/utils/message';
import i18n from '@/lang';

const emit = defineEmits(['close']);
const formRef = ref<FormInstance>();
const open = ref(false);
const isEdit = ref(false);
const isAdopted = ref(false);
const editID = ref(0);
const submitting = ref(false);
const uploadingPkg = ref(false);
const validating = ref(false);
const envs = ref<JavaOps.JavaEnvInfo[]>([]);
const jdkSelectMode = ref<'registered' | 'custom'>('registered');
const jdkCheck = ref<JavaOps.JavaEnvValidation | null>(null);
const startOrRestart = ref(true);

const fileListRef = ref();
const pickField = ref('');

const form = reactive({
    name: '',
    displayName: '',
    deployMode: 'service' as 'service' | 'traditional',
    appType: 'jar' as 'jar' | 'war' | 'custom',
    jdkID: undefined as number | undefined,
    customJavaHome: '',
    workDir: '',
    packagePath: '',
    version: '1.0.0',
    customCmd: '',
    port: 8080,
    jvmOpts: '-Xms256m -Xmx512m',
    programArgs: '',
    envVars: [] as JavaOps.EnvItem[],
    runUser: '',
    autoStart: true,
    healthCheckURL: '',
    logPath: '',
    serviceName: '',
    maxBackups: 5,
    preserveScripts: false,
    pidFile: '',
    remark: '',
});

const rules: FormRules = {
    name: [
        { required: true, message: i18n.global.t('commons.rule.requiredInput'), trigger: 'blur' },
        {
            pattern: /^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$/,
            message: i18n.global.t('javaOps.namePatternRule'),
            trigger: 'blur',
        },
    ],
    workDir: [
        {
            validator: (_rule, val, cb) => {
                if (isEdit.value && !String(val || '').trim()) {
                    cb(new Error(i18n.global.t('commons.rule.requiredInput')));
                } else {
                    cb();
                }
            },
            trigger: 'blur',
        },
    ],
    packagePath: [
        {
            validator: (_rule, val, cb) => {
                if (form.appType !== 'custom' && !String(val || '').trim()) {
                    cb(new Error(i18n.global.t('commons.rule.requiredInput')));
                } else {
                    cb();
                }
            },
            trigger: 'blur',
        },
    ],
    customCmd: [
        {
            validator: (_rule, val, cb) => {
                if (form.appType === 'custom' && !String(val || '').trim()) {
                    cb(new Error(i18n.global.t('commons.rule.requiredInput')));
                } else {
                    cb();
                }
            },
            trigger: 'blur',
        },
    ],
};

const effectiveWorkDir = computed(() => form.workDir.trim() || `/opt/zhiops/java/${form.name.trim() || 'app'}`);

const acceptParams = async (row?: JavaOps.JavaAppInfo) => {
    try {
        const res = await listJavaEnvs();
        envs.value = res.data || [];
    } catch {}
    jdkCheck.value = null;

    if (row) {
        isEdit.value = true;
        isAdopted.value = Boolean(row.adopted);
        editID.value = row.id;
        Object.assign(form, {
            name: row.name,
            displayName: row.displayName,
            deployMode: row.deployMode,
            appType: row.appType,
            jdkID: row.jdkID || undefined,
            customJavaHome: row.customJavaHome || '',
            workDir: row.workDir,
            packagePath: row.packagePath,
            version: row.version,
            customCmd: row.customCmd,
            port: row.port,
            jvmOpts: row.jvmOpts,
            programArgs: row.programArgs,
            envVars: (row.envVars || []).map((x) => ({ ...x })),
            runUser: row.runUser,
            autoStart: row.autoStart,
            healthCheckURL: row.healthCheckURL,
            logPath: row.logPath,
            serviceName: row.serviceName,
            maxBackups: row.maxBackups || 5,
            preserveScripts: Boolean(row.preserveScripts),
            pidFile: row.pidFile || '',
            remark: row.remark,
        });
        jdkSelectMode.value = row.customJavaHome ? 'custom' : 'registered';
        startOrRestart.value = row.status === 'Running';
    } else {
        isEdit.value = false;
        isAdopted.value = false;
        editID.value = 0;
        const def = envs.value.find((e) => e.isDefault);
        Object.assign(form, {
            name: '',
            displayName: '',
            deployMode: 'service',
            appType: 'jar',
            jdkID: def?.id,
            customJavaHome: '',
            workDir: '',
            packagePath: '',
            version: '1.0.0',
            customCmd: '',
            port: 8080,
            jvmOpts: '-Xms256m -Xmx512m',
            programArgs: '',
            envVars: [],
            runUser: '',
            autoStart: true,
            healthCheckURL: '',
            logPath: '',
            serviceName: '',
            maxBackups: 5,
            preserveScripts: false,
            pidFile: '',
            remark: '',
        });
        jdkSelectMode.value = 'registered';
        startOrRestart.value = true;
    }
    formRef.value?.clearValidate();
    open.value = true;
};

const setJvmPreset = (preset: string) => {
    const extras = form.jvmOpts
        .split(/\s+/)
        .filter((tok) => tok === '-Dfile.encoding=UTF-8' || tok === '-XX:+HeapDumpOnOutOfMemoryError');
    form.jvmOpts = [preset, ...extras].join(' ').trim();
};

const toggleJvmFlag = (flag: string) => {
    const tokens = form.jvmOpts.split(/\s+/).filter(Boolean);
    const idx = tokens.indexOf(flag);
    if (idx >= 0) {
        tokens.splice(idx, 1);
    } else {
        tokens.push(flag);
    }
    form.jvmOpts = tokens.join(' ');
};

const fillActuatorUrl = () => {
    const p = form.port && form.port > 0 ? form.port : 8080;
    form.healthCheckURL = `http://127.0.0.1:${p}/actuator/health`;
};

const doValidateJdk = async () => {
    if (!form.customJavaHome) return;
    validating.value = true;
    try {
        const res = await validateJavaEnv(form.customJavaHome);
        jdkCheck.value = res.data;
        if (res.data?.valid) {
            form.customJavaHome = res.data.jdkPath;
        }
    } finally {
        validating.value = false;
    }
};

const deriveAppNameFromFile = (filename: string) => {
    const base = filename
        .replace(/\.(jar|war)$/i, '')
        .replace(/[^a-zA-Z0-9._-]+/g, '-')
        .replace(/^[^a-zA-Z0-9]+|[-_.]+$/g, '')
        .slice(0, 48);
    return base || 'java-app';
};

const handlePackageUpload = async (uploadFile: any) => {
    if (!uploadFile?.raw) return;
    if (!isEdit.value && !form.name.trim()) {
        form.name = deriveAppNameFromFile(uploadFile.name || 'java-app');
    }
    uploadingPkg.value = true;
    try {
        const uploadDir = `${effectiveWorkDir.value}/releases`;
        const fd = new FormData();
        fd.append('file', uploadFile.raw);
        fd.append('path', uploadDir);
        fd.append('overwrite', 'true');
        await uploadFileData(fd, { timeout: 0 });
        form.packagePath = `${uploadDir}/${uploadFile.name}`;
        MsgSuccess(i18n.global.t('commons.msg.uploadSuccess'));
    } finally {
        uploadingPkg.value = false;
    }
};

const pickPath = (field: string, dir: boolean) => {
    pickField.value = field;
    fileListRef.value.acceptParams({ path: '/', dir });
};

const onChoosePath = (chosen: string) => {
    if (!chosen) return;
    if (pickField.value === 'customJavaHome') form.customJavaHome = chosen;
    else if (pickField.value === 'workDir') form.workDir = chosen;
    else if (pickField.value === 'packagePath') form.packagePath = chosen;
};

const submit = async () => {
    const valid = await formRef.value?.validate().catch(() => false);
    if (!valid) return;
    submitting.value = true;
    try {
        const jdkID = jdkSelectMode.value === 'registered' ? form.jdkID || 0 : 0;
        const customJavaHome = jdkSelectMode.value === 'custom' ? form.customJavaHome : '';
        if (isEdit.value) {
            await updateJavaApp({
                id: editID.value,
                displayName: form.displayName,
                deployMode: form.deployMode,
                appType: form.appType,
                jdkID,
                customJavaHome,
                workDir: form.workDir,
                packagePath: form.packagePath,
                version: form.version,
                customCmd: form.customCmd,
                port: form.port,
                jvmOpts: form.jvmOpts,
                programArgs: form.programArgs,
                envVars: form.envVars.filter((x) => x.key.trim()),
                runUser: form.runUser,
                autoStart: form.autoStart,
                healthCheckURL: form.healthCheckURL,
                logPath: form.logPath,
                serviceName: form.serviceName,
                maxBackups: form.maxBackups,
                preserveScripts: form.preserveScripts,
                pidFile: form.pidFile,
                restartAfter: startOrRestart.value,
                remark: form.remark,
            });
            MsgSuccess(i18n.global.t('commons.msg.updateSuccess'));
        } else {
            await createJavaApp({
                name: form.name,
                displayName: form.displayName,
                deployMode: form.deployMode,
                appType: form.appType,
                jdkID,
                customJavaHome,
                workDir: form.workDir || undefined,
                packagePath: form.packagePath,
                version: form.version,
                customCmd: form.customCmd,
                port: form.port,
                jvmOpts: form.jvmOpts,
                programArgs: form.programArgs,
                envVars: form.envVars.filter((x) => x.key.trim()),
                runUser: form.runUser,
                autoStart: form.autoStart,
                healthCheckURL: form.healthCheckURL,
                logPath: form.logPath || undefined,
                serviceName: form.serviceName || undefined,
                maxBackups: form.maxBackups,
                startNow: startOrRestart.value,
                remark: form.remark,
            });
            MsgSuccess(i18n.global.t('commons.msg.createSuccess'));
        }
        open.value = false;
        emit('close');
    } finally {
        submitting.value = false;
    }
};

defineExpose({ acceptParams });
</script>
