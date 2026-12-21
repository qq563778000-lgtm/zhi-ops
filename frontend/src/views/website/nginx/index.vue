<template>
    <div>
        <RouterButton
            :buttons="[
                {
                    label: $t('menu.hostNginx'),
                    path: '/websites/nginx',
                },
            ]"
        />
        <LayoutContent :title="$t('hostNginx.title')" v-loading="loading">
            <template #main>
                <div class="space-y-4">
                    <!-- Overview & Operations Card -->
                    <el-card shadow="never">
                        <template #header>
                            <div class="flex flex-wrap items-center justify-between gap-2">
                                <div class="flex flex-wrap items-center gap-2">
                                    <span class="font-semibold">{{ $t('hostNginx.serviceOverview') }}</span>
                                    <el-tag v-if="!overview.installed" type="info" size="small">
                                        {{ $t('hostNginx.notInstalled') }}
                                    </el-tag>
                                    <template v-else>
                                        <el-tag :type="overview.running ? 'success' : 'danger'" size="small">
                                            {{ overview.running ? 'Running' : 'Stopped' }}
                                        </el-tag>
                                        <el-tag v-if="overview.version" type="info" size="small">
                                            {{ overview.version }}
                                        </el-tag>
                                        <el-tag
                                            :type="overview.configTestOK ? 'success' : 'warning'"
                                            size="small"
                                        >
                                            nginx -t: {{ overview.configTestOK ? 'OK' : 'WARN' }}
                                        </el-tag>
                                        <el-tag v-if="overview.stubStatusRaw" type="primary" size="small" effect="plain">
                                            {{ $t('hostNginx.activeConn') }}: {{ overview.activeConnections ?? 0 }} ·
                                            {{ $t('hostNginx.totalReq') }}: {{ overview.requestsTotal ?? 0 }}
                                        </el-tag>
                                    </template>
                                </div>

                                <div class="flex flex-wrap items-center gap-2">
                                    <template v-if="overview.installed">
                                        <el-button
                                            v-if="!overview.running"
                                            type="success"
                                            size="small"
                                            @click="doOperate('start')"
                                        >
                                            {{ $t('commons.operate.start') }}
                                        </el-button>
                                        <el-button
                                            v-else
                                            type="warning"
                                            size="small"
                                            @click="doOperate('stop')"
                                        >
                                            {{ $t('commons.operate.stop') }}
                                        </el-button>
                                        <el-button size="small" @click="doOperate('restart')">
                                            {{ $t('commons.button.restart') }}
                                        </el-button>
                                        <el-button type="primary" size="small" @click="doOperate('reload')">
                                            {{ $t('hostNginx.reloadConfig') }}
                                        </el-button>
                                        <el-button size="small" @click="doOperate('test')">
                                            {{ $t('hostNginx.testConfig') }}
                                        </el-button>
                                        <el-button
                                            size="small"
                                            @click="doOperate(overview.autoStart ? 'disable' : 'enable')"
                                        >
                                            {{ overview.autoStart ? $t('hostNginx.disableAutoStart') : $t('hostNginx.enableAutoStart') }}
                                        </el-button>
                                        <el-button
                                            v-if="!overview.stubStatusRaw"
                                            size="small"
                                            type="success"
                                            plain
                                            :loading="enablingStubStatus"
                                            @click="handleEnableStubStatus"
                                        >
                                            {{ $t('hostNginx.enableStubStatus') }}
                                        </el-button>
                                        <el-button
                                            v-if="overview.compiledArgs"
                                            size="small"
                                            @click="compiledArgsDialogOpen = true"
                                        >
                                            {{ $t('hostNginx.viewCompiledArgs') }}
                                        </el-button>
                                    </template>
                                    <el-button type="primary" plain size="small" @click="openInstallDialog">
                                        {{ $t('hostNginx.deployOrAdopt') }}
                                    </el-button>
                                    <el-button size="small" @click="openProfileDialog">
                                        {{ $t('hostNginx.pathProfile') }}
                                    </el-button>
                                    <el-button size="small" @click="loadAll">
                                        {{ $t('commons.button.refresh') }}
                                    </el-button>
                                </div>
                            </div>
                        </template>

                        <el-alert
                            v-if="overview.openRestyDetected"
                            :title="$t('hostNginx.openRestyNotice', [overview.openRestyStatus || 'Installed'])"
                            type="info"
                            show-icon
                            :closable="false"
                            class="mb-3"
                        />

                        <el-alert
                            v-if="overview.installed && !overview.configTestOK && overview.configTestOutput"
                            :title="overview.configTestOutput"
                            type="warning"
                            show-icon
                            :closable="false"
                            class="mb-3"
                        />

                        <el-descriptions v-if="overview.installed" :column="3" border size="small">
                            <el-descriptions-item :label="$t('hostNginx.binaryPath')">
                                <span class="font-mono text-xs">{{ overview.binaryPath || '-' }}</span>
                            </el-descriptions-item>
                            <el-descriptions-item :label="$t('hostNginx.confPath')">
                                <span class="font-mono text-xs">{{ overview.confPath || '-' }}</span>
                            </el-descriptions-item>
                            <el-descriptions-item :label="$t('hostNginx.confDDir')">
                                <span class="font-mono text-xs">{{ overview.confDDir || '-' }}</span>
                                <el-tooltip
                                    v-if="(overview.siteDirs?.length || 0) > 1"
                                    :content="overview.siteDirs?.join(', ')"
                                    placement="top"
                                >
                                    <el-tag size="small" type="info" class="ml-1">
                                        +{{ (overview.siteDirs?.length || 1) - 1 }} {{ $t('hostNginx.extraDirs') }}
                                    </el-tag>
                                </el-tooltip>
                            </el-descriptions-item>
                            <el-descriptions-item :label="$t('hostNginx.serviceName')">
                                {{ overview.serviceName || 'nginx' }}
                                <el-tag size="small" class="ml-1" :type="overview.serviceExist ? 'success' : 'info'">
                                    {{ overview.serviceExist ? 'systemd' : 'no-unit' }}
                                </el-tag>
                            </el-descriptions-item>
                            <el-descriptions-item label="Master PID">
                                {{ overview.masterPID || '-' }}
                            </el-descriptions-item>
                            <el-descriptions-item :label="$t('hostNginx.listenPorts')">
                                <span v-if="overview.listenPorts?.length">{{ overview.listenPorts.join(', ') }}</span>
                                <span v-else>-</span>
                            </el-descriptions-item>
                            <el-descriptions-item v-if="overview.stubStatusRaw" label="Stub Status" :span="3">
                                <span class="font-mono text-xs">
                                    {{ overview.statusURL }} · {{ $t('hostNginx.activeConn') }}:
                                    {{ overview.activeConnections ?? 0 }} · {{ $t('hostNginx.totalReq') }}:
                                    {{ overview.requestsTotal ?? 0 }}
                                </span>
                            </el-descriptions-item>
                        </el-descriptions>

                        <el-empty v-else :description="$t('hostNginx.notInstalledTip')">
                            <el-button type="primary" @click="openInstallDialog">
                                {{ $t('hostNginx.deployOrAdopt') }}
                            </el-button>
                        </el-empty>
                    </el-card>

                    <!-- Ops Tabs -->
                    <el-tabs v-if="overview.installed" v-model="activeTab" @tab-change="onTabChange">
                        <!-- 1. Sites & Reverse Proxy -->
                        <el-tab-pane :label="$t('hostNginx.tabSites')" name="sites">
                            <el-alert
                                v-if="(overview.inlineServerCount || 0) > 0"
                                type="info"
                                show-icon
                                :closable="false"
                                class="mb-3"
                            >
                                <template #title>
                                    <div class="flex flex-wrap items-center justify-between gap-2">
                                        <span>{{ $t('hostNginx.inlineServerNotice', [overview.inlineServerCount]) }}</span>
                                        <el-button size="small" type="primary" plain @click="jumpToMainConf">
                                            {{ $t('hostNginx.gotoMainConf') }}
                                        </el-button>
                                    </div>
                                </template>
                            </el-alert>
                            <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
                                <el-button type="primary" @click="openCreateSite">
                                    {{ $t('hostNginx.createSite') }}
                                </el-button>
                                <div class="flex flex-wrap items-center gap-2">
                                    <el-input
                                        v-model="siteSearch"
                                        clearable
                                        class="w-64"
                                        :placeholder="$t('hostNginx.siteSearchPlaceholder')"
                                    />
                                    <el-button @click="loadSites">{{ $t('commons.button.refresh') }}</el-button>
                                </div>
                            </div>
                            <el-table :data="filteredSites" border stripe>
                                <template #empty>
                                    <el-empty :description="$t('commons.msg.noneData')" />
                                </template>
                                <el-table-column :label="$t('hostNginx.siteFileName')" min-width="210" show-overflow-tooltip>
                                    <template #default="{ row }">
                                        <div class="flex flex-wrap items-center gap-1.5">
                                            <span class="font-medium">{{ row.fileName }}</span>
                                            <el-tag v-if="row.sourceDir" size="small" type="info" effect="plain">
                                                {{ row.sourceDir }}
                                            </el-tag>
                                            <el-tooltip
                                                v-if="row.isSymlink"
                                                :content="row.linkTarget || 'symlink'"
                                                placement="top"
                                            >
                                                <el-tag size="small" type="warning" effect="plain">symlink</el-tag>
                                            </el-tooltip>
                                        </div>
                                    </template>
                                </el-table-column>
                                <el-table-column :label="$t('hostNginx.serverName')" min-width="180" show-overflow-tooltip>
                                    <template #default="{ row }">
                                        {{ row.serverNames?.join(', ') || '_' }}
                                    </template>
                                </el-table-column>
                                <el-table-column :label="$t('commons.table.port')" min-width="120">
                                    <template #default="{ row }">
                                        <span class="text-xs">{{ row.listen?.join(', ') || '-' }}</span>
                                        <el-tag v-if="row.sslEnabled" type="success" size="small" class="ml-1">SSL</el-tag>
                                    </template>
                                </el-table-column>
                                <el-table-column :label="$t('hostNginx.target')" min-width="200" show-overflow-tooltip>
                                    <template #default="{ row }">
                                        <span v-if="row.proxyPass?.length" class="font-mono text-xs">
                                            {{ row.proxyPass.join(', ') }}
                                        </span>
                                        <span v-else-if="row.root" class="font-mono text-xs">root: {{ row.root }}</span>
                                        <span v-else>-</span>
                                    </template>
                                </el-table-column>
                                <el-table-column :label="$t('commons.table.status')" width="100">
                                    <template #default="{ row }">
                                        <el-switch
                                            :model-value="row.enabled"
                                            @change="(val: boolean) => handleToggleSite(row, val)"
                                        />
                                    </template>
                                </el-table-column>
                                <el-table-column :label="$t('commons.table.updatedAt')" prop="updatedAt" width="160" />
                                <el-table-column :label="$t('commons.table.operate')" fixed="right" width="220">
                                    <template #default="{ row }">
                                        <el-button link type="primary" size="small" @click="openSitePreview(row)">
                                            {{ $t('hostNginx.preview') }}
                                        </el-button>
                                        <el-button link type="primary" size="small" @click="openEditSite(row)">
                                            {{ $t('commons.button.edit') }}
                                        </el-button>
                                        <el-button link type="primary" size="small" @click="openCloneSite(row)">
                                            {{ $t('hostNginx.clone') }}
                                        </el-button>
                                        <el-button link type="danger" size="small" @click="handleDeleteSite(row)">
                                            {{ $t('commons.button.delete') }}
                                        </el-button>
                                    </template>
                                </el-table-column>
                            </el-table>
                        </el-tab-pane>

                        <!-- 2. Performance & Ops Tuning -->
                        <el-tab-pane :label="$t('hostNginx.tabPerf')" name="perf">
                            <el-card shadow="never">
                                <el-form :model="perfForm" label-width="200px" label-position="left" class="max-w-3xl">
                                    <el-form-item label="worker_processes">
                                        <el-input v-model="perfForm.workerProcesses" placeholder="auto / 4" />
                                    </el-form-item>
                                    <el-form-item label="worker_connections">
                                        <el-input-number v-model="perfForm.workerConnections" :min="128" :max="65535" />
                                    </el-form-item>
                                    <el-form-item label="keepalive_timeout">
                                        <el-input v-model="perfForm.keepaliveTimeout" placeholder="65s" />
                                    </el-form-item>
                                    <el-form-item label="client_max_body_size">
                                        <el-input v-model="perfForm.clientMaxBodySize" placeholder="50m" />
                                    </el-form-item>
                                    <el-form-item label="server_tokens">
                                        <el-radio-group v-model="perfForm.serverTokens">
                                            <el-radio value="off">off ({{ $t('hostNginx.recommendedHideVersion') }})</el-radio>
                                            <el-radio value="on">on</el-radio>
                                        </el-radio-group>
                                    </el-form-item>
                                    <el-form-item label="gzip">
                                        <el-radio-group v-model="perfForm.gzip">
                                            <el-radio value="on">on</el-radio>
                                            <el-radio value="off">off</el-radio>
                                        </el-radio-group>
                                    </el-form-item>
                                    <el-form-item v-if="perfForm.gzip === 'on'" label="gzip_comp_level">
                                        <el-slider v-model="perfForm.gzipCompLevel" :min="1" :max="9" show-stops />
                                    </el-form-item>
                                    <el-form-item v-if="perfForm.gzip === 'on'" label="gzip_min_length">
                                        <el-input v-model="perfForm.gzipMinLength" placeholder="1k" />
                                    </el-form-item>
                                    <el-form-item label="proxy_connect_timeout">
                                        <el-input v-model="perfForm.proxyConnectTimeout" placeholder="60s" />
                                    </el-form-item>
                                    <el-form-item label="proxy_send_timeout">
                                        <el-input v-model="perfForm.proxySendTimeout" placeholder="60s" />
                                    </el-form-item>
                                    <el-form-item label="proxy_read_timeout">
                                        <el-input v-model="perfForm.proxyReadTimeout" placeholder="60s" />
                                    </el-form-item>
                                    <el-form-item>
                                        <el-button type="primary" :loading="savingPerf" @click="savePerf">
                                            {{ $t('hostNginx.saveAndValidate') }}
                                        </el-button>
                                    </el-form-item>
                                </el-form>
                            </el-card>
                        </el-tab-pane>

                        <!-- 3. Main nginx.conf Editor -->
                        <el-tab-pane :label="$t('hostNginx.tabMainConf')" name="mainConf">
                            <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
                                <div class="flex items-center gap-4">
                                    <el-checkbox v-model="mainBackupBeforeSave">
                                        {{ $t('hostNginx.snapshotBeforeSave') }}
                                    </el-checkbox>
                                    <el-checkbox v-model="mainReloadAfterSave">
                                        {{ $t('hostNginx.reloadAfterSave') }}
                                    </el-checkbox>
                                </div>
                                <div class="flex items-center gap-2">
                                    <el-button
                                        type="success"
                                        plain
                                        :disabled="!mainConfContent"
                                        @click="openNginxConfReview"
                                    >
                                        {{ $t('aiOps.reviewConfigBtn') }}
                                    </el-button>
                                    <el-button @click="loadMainConf">{{ $t('commons.button.refresh') }}</el-button>
                                    <el-button type="primary" :loading="savingMainConf" @click="saveMainConf">
                                        {{ $t('hostNginx.saveAndValidate') }}
                                    </el-button>
                                </div>
                            </div>
                            <CodemirrorPro v-model="mainConfContent" mode="nginx" :height="520" />
                        </el-tab-pane>

                        <!-- 4. Config Snapshots & Rollback -->
                        <el-tab-pane :label="$t('hostNginx.tabSnapshots')" name="snapshots">
                            <div class="mb-3 flex flex-wrap items-center gap-2">
                                <el-input
                                    v-model="snapshotNote"
                                    class="w-72"
                                    :placeholder="$t('hostNginx.snapshotNotePlaceholder')"
                                />
                                <el-button type="primary" :loading="creatingSnapshot" @click="handleCreateSnapshot">
                                    {{ $t('hostNginx.createSnapshot') }}
                                </el-button>
                                <el-button @click="loadSnapshots">{{ $t('commons.button.refresh') }}</el-button>
                            </div>
                            <el-table :data="snapshots" border stripe>
                                <template #empty>
                                    <el-empty :description="$t('commons.msg.noneData')" />
                                </template>
                                <el-table-column :label="$t('hostNginx.snapshotId')" prop="snapshotID" width="180" />
                                <el-table-column :label="$t('commons.table.createdAt')" prop="createdAt" width="170" />
                                <el-table-column :label="$t('hostNginx.fileCount')" prop="fileCount" width="100" />
                                <el-table-column :label="$t('javaOps.releaseNote')" prop="note" min-width="180" show-overflow-tooltip />
                                <el-table-column :label="$t('commons.table.operate')" fixed="right" width="170">
                                    <template #default="{ row }">
                                        <el-button link type="primary" size="small" @click="handleRestoreSnapshot(row)">
                                            {{ $t('hostNginx.restoreSnapshot') }}
                                        </el-button>
                                        <el-button link type="danger" size="small" @click="handleDeleteSnapshot(row)">
                                            {{ $t('commons.button.delete') }}
                                        </el-button>
                                    </template>
                                </el-table-column>
                            </el-table>
                        </el-tab-pane>

                        <!-- 5. Access & Error Logs -->
                        <el-tab-pane :label="$t('hostNginx.tabLogs')" name="logs">
                            <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
                                <div class="flex flex-wrap items-center gap-2">
                                    <el-radio-group v-model="logReq.type" size="small" @change="loadLogs">
                                        <el-radio-button value="error">error.log</el-radio-button>
                                        <el-radio-button value="access">access.log</el-radio-button>
                                        <el-radio-button value="custom">{{ $t('hostNginx.customLog') }}</el-radio-button>
                                    </el-radio-group>
                                    <el-input
                                        v-if="logReq.type === 'custom'"
                                        v-model="logReq.path"
                                        size="small"
                                        class="w-60"
                                        placeholder="/var/log/nginx/app.log"
                                    />
                                    <el-select v-model="logReq.lines" size="small" class="w-28" @change="loadLogs">
                                        <el-option :value="100" label="100 lines" />
                                        <el-option :value="200" label="200 lines" />
                                        <el-option :value="500" label="500 lines" />
                                        <el-option :value="1000" label="1000 lines" />
                                    </el-select>
                                    <el-input
                                        v-model="logReq.filter"
                                        size="small"
                                        clearable
                                        class="w-44"
                                        :placeholder="$t('hostNginx.logFilterPlaceholder')"
                                        @keyup.enter="loadLogs"
                                        @clear="loadLogs"
                                    />
                                </div>
                                <div class="flex flex-wrap items-center gap-2">
                                    <el-button
                                        size="small"
                                        type="primary"
                                        plain
                                        :disabled="!logContent"
                                        @click="openNginxLogDiagnose"
                                    >
                                        {{ $t('aiOps.diagnoseBtn') }}
                                    </el-button>
                                    <el-button size="small" @click="copyNginxLog">{{ $t('commons.button.copy') }}</el-button>
                                    <el-button size="small" @click="downloadNginxLog">
                                        {{ $t('commons.button.download') }}
                                    </el-button>
                                    <el-button size="small" :loading="loadingLogs" @click="loadLogs">
                                        {{ $t('commons.button.refresh') }}
                                    </el-button>
                                </div>
                            </div>
                            <div v-if="logPath" class="mb-2 text-xs text-gray-400">{{ logPath }}</div>
                            <pre
                                v-loading="loadingLogs"
                                class="h-[60vh] overflow-auto rounded bg-slate-950 p-3 font-mono text-xs leading-relaxed text-slate-200 whitespace-pre-wrap break-all"
                                >{{ logContent || $t('commons.msg.noneData') }}</pre
                            >
                        </el-tab-pane>
                    </el-tabs>
                </div>
            </template>
        </LayoutContent>

        <!-- Install / Adopt Dialog -->
        <el-dialog v-model="installDialogOpen" :title="$t('hostNginx.deployOrAdopt')" width="620px" destroy-on-close>
            <el-form :model="installForm" label-width="150px">
                <el-form-item :label="$t('hostNginx.installMethod')">
                    <el-radio-group v-model="installForm.method">
                        <el-radio value="pkg">{{ $t('hostNginx.methodPkg') }}</el-radio>
                        <el-radio value="adopt">{{ $t('hostNginx.methodAdopt') }}</el-radio>
                    </el-radio-group>
                </el-form-item>

                <template v-if="installForm.method === 'adopt'">
                    <el-form-item :label="$t('hostNginx.binaryPath')" required>
                        <el-input v-model="installForm.binaryPath" placeholder="/usr/local/nginx/sbin/nginx">
                            <template #append>
                                <el-button @click="pickPath('install', 'binaryPath', false)">
                                    <el-icon><FolderOpened /></el-icon>
                                </el-button>
                            </template>
                        </el-input>
                        <div v-if="overview.detectedCandidates?.length" class="mt-1 flex flex-wrap gap-1">
                            <el-tag
                                v-for="c in overview.detectedCandidates"
                                :key="c"
                                size="small"
                                class="cursor-pointer"
                                @click="installForm.binaryPath = c"
                            >
                                {{ c }}
                            </el-tag>
                        </div>
                    </el-form-item>
                    <el-form-item :label="$t('hostNginx.confPath')">
                        <el-input v-model="installForm.confPath" placeholder="/usr/local/nginx/conf/nginx.conf">
                            <template #append>
                                <el-button @click="pickPath('install', 'confPath', false)">
                                    <el-icon><FolderOpened /></el-icon>
                                </el-button>
                            </template>
                        </el-input>
                    </el-form-item>
                    <el-form-item :label="$t('hostNginx.confDDir')">
                        <el-input v-model="installForm.confDDir" placeholder="/usr/local/nginx/conf/conf.d">
                            <template #append>
                                <el-button @click="pickPath('install', 'confDDir', true)">
                                    <el-icon><FolderOpened /></el-icon>
                                </el-button>
                            </template>
                        </el-input>
                    </el-form-item>
                    <el-form-item :label="$t('hostNginx.logDir')">
                        <el-input v-model="installForm.logDir" placeholder="/usr/local/nginx/logs">
                            <template #append>
                                <el-button @click="pickPath('install', 'logDir', true)">
                                    <el-icon><FolderOpened /></el-icon>
                                </el-button>
                            </template>
                        </el-input>
                    </el-form-item>
                    <el-form-item :label="$t('hostNginx.serviceName')">
                        <el-input v-model="installForm.serviceName" placeholder="nginx" />
                    </el-form-item>
                    <el-form-item :label="$t('hostNginx.createSystemdUnit')">
                        <el-switch v-model="installForm.createUnit" />
                    </el-form-item>
                </template>

                <el-form-item :label="$t('javaOps.autoStart')">
                    <el-switch v-model="installForm.autoStart" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="installDialogOpen = false">{{ $t('commons.button.cancel') }}</el-button>
                <el-button type="primary" :loading="installing" @click="submitInstall">
                    {{ $t('commons.button.confirm') }}
                </el-button>
            </template>
        </el-dialog>

        <!-- Path Profile Dialog -->
        <el-dialog v-model="profileDialogOpen" :title="$t('hostNginx.pathProfile')" width="600px">
            <el-form :model="profileForm" label-width="140px">
                <el-form-item :label="$t('hostNginx.binaryPath')">
                    <el-input v-model="profileForm.binaryPath" placeholder="/usr/sbin/nginx">
                        <template #append>
                            <el-button @click="pickPath('profile', 'binaryPath', false)">
                                <el-icon><FolderOpened /></el-icon>
                            </el-button>
                        </template>
                    </el-input>
                </el-form-item>
                <el-form-item :label="$t('hostNginx.confPath')">
                    <el-input v-model="profileForm.confPath" placeholder="/etc/nginx/nginx.conf">
                        <template #append>
                            <el-button @click="pickPath('profile', 'confPath', false)">
                                <el-icon><FolderOpened /></el-icon>
                            </el-button>
                        </template>
                    </el-input>
                </el-form-item>
                <el-form-item :label="$t('hostNginx.confDDir')">
                    <el-input v-model="profileForm.confDDir" placeholder="/etc/nginx/conf.d">
                        <template #append>
                            <el-button @click="pickPath('profile', 'confDDir', true)">
                                <el-icon><FolderOpened /></el-icon>
                            </el-button>
                        </template>
                    </el-input>
                </el-form-item>
                <el-form-item :label="$t('hostNginx.logDir')">
                    <el-input v-model="profileForm.logDir" placeholder="/var/log/nginx">
                        <template #append>
                            <el-button @click="pickPath('profile', 'logDir', true)">
                                <el-icon><FolderOpened /></el-icon>
                            </el-button>
                        </template>
                    </el-input>
                </el-form-item>
                <el-form-item :label="$t('hostNginx.serviceName')">
                    <el-input v-model="profileForm.serviceName" placeholder="nginx" />
                </el-form-item>
                <el-form-item label="PID Path">
                    <el-input v-model="profileForm.pidPath" placeholder="/run/nginx.pid" />
                </el-form-item>
                <el-form-item label="Stub Status URL">
                    <el-input v-model="profileForm.statusURL" placeholder="http://127.0.0.1:18080/nginx_status" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="profileDialogOpen = false">{{ $t('commons.button.cancel') }}</el-button>
                <el-button type="primary" :loading="savingProfile" @click="submitProfile">
                    {{ $t('commons.button.save') }}
                </el-button>
            </template>
        </el-dialog>

        <!-- Compiled Args Dialog -->
        <el-dialog v-model="compiledArgsDialogOpen" :title="$t('hostNginx.viewCompiledArgs')" width="680px">
            <pre class="max-h-[55vh] overflow-auto rounded bg-slate-950 p-3 font-mono text-xs text-slate-200 whitespace-pre-wrap break-all">{{ overview.compiledArgs }}</pre>
            <template #footer>
                <el-button @click="copyText(overview.compiledArgs || '')">{{ $t('commons.button.copy') }}</el-button>
                <el-button type="primary" @click="compiledArgsDialogOpen = false">
                    {{ $t('commons.button.confirm') }}
                </el-button>
            </template>
        </el-dialog>

        <!-- Site Raw Preview Dialog -->
        <el-dialog
            v-model="sitePreviewDialogOpen"
            :title="`${$t('hostNginx.preview')} - ${previewSiteItem?.fileName || ''}`"
            width="760px"
        >
            <CodemirrorPro :model-value="previewSiteItem?.content || ''" mode="nginx" :height="460" :readonly="true" />
            <template #footer>
                <el-button @click="copyText(previewSiteItem?.content || '')">{{ $t('commons.button.copy') }}</el-button>
                <el-button type="primary" @click="sitePreviewDialogOpen = false">
                    {{ $t('commons.button.confirm') }}
                </el-button>
            </template>
        </el-dialog>

        <FileList ref="fileListRef" @choose="onChoosePath" />
        <SiteDrawer ref="siteDrawerRef" @close="loadSitesAndOverview" />
        <TaskLog ref="taskLogRef" width="70%" @close="loadAll" />
        <AiOpsCopilot ref="copilotRef" />
    </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { HostNginx } from '@/api/interface/host-nginx';
import {
    createHostNginxSnapshot,
    deleteHostNginxSite,
    deleteHostNginxSnapshot,
    enableHostNginxStubStatus,
    getHostNginxMainConfig,
    getHostNginxOverview,
    getHostNginxPerfConfig,
    installHostNginx,
    listHostNginxSites,
    listHostNginxSnapshots,
    operateHostNginx,
    restoreHostNginxSnapshot,
    saveHostNginxMainConfig,
    saveHostNginxPerfConfig,
    saveHostNginxProfile,
    tailHostNginxLogs,
    toggleHostNginxSite,
} from '@/api/modules/host-nginx';
import CodemirrorPro from '@/components/codemirror-pro/index.vue';
import FileList from '@/components/file-list/index.vue';
import TaskLog from '@/components/log/task/index.vue';
import SiteDrawer from './site-drawer.vue';
import AiOpsCopilot from '@/components/ai-ops-copilot/index.vue';
import { copyText } from '@/utils/clipboard';
import { MsgError, MsgSuccess } from '@/utils/message';
import { ElMessageBox } from 'element-plus';
import i18n from '@/lang';
import { newUUID } from '@/utils/id';

const copilotRef = ref();
const openNginxConfReview = () => {
    copilotRef.value?.acceptParams({
        scene: 'nginx_config',
        title: `Host Nginx · nginx.conf`,
        context: mainConfContent.value,
    });
};
const openNginxLogDiagnose = () => {
    copilotRef.value?.acceptParams({
        scene: 'nginx_log',
        title: `Host Nginx · ${logReq.type}.log`,
        context: logContent.value,
    });
};

const route = useRoute();
const router = useRouter();
const loading = ref(false);
const activeTab = ref('sites');
const overview = ref<HostNginx.Overview>({
    installed: false,
    running: false,
    autoStart: false,
    serviceExist: false,
    serviceName: 'nginx',
    version: '',
    binaryPath: '',
    confPath: '',
    confDDir: '',
    logDir: '',
    pidPath: '',
    statusURL: '',
    masterPID: 0,
    listenPorts: [],
    compiledArgs: '',
    openRestyDetected: false,
    openRestyStatus: '',
    configTestOK: false,
    configTestOutput: '',
    detectedCandidates: [],
});

const enablingStubStatus = ref(false);
const compiledArgsDialogOpen = ref(false);

const sites = ref<HostNginx.SiteItem[]>([]);
const siteSearch = ref('');
const filteredSites = computed(() => {
    const q = siteSearch.value.trim().toLowerCase();
    if (!q) return sites.value;
    return sites.value.filter(
        (s) =>
            s.fileName.toLowerCase().includes(q) ||
            (s.serverNames || []).some((d) => d.toLowerCase().includes(q)) ||
            (s.proxyPass || []).some((p) => p.toLowerCase().includes(q)) ||
            (s.root || '').toLowerCase().includes(q),
    );
});

const sitePreviewDialogOpen = ref(false);
const previewSiteItem = ref<HostNginx.SiteItem | null>(null);

const siteDrawerRef = ref();
const taskLogRef = ref();
const fileListRef = ref();
const pickContext = ref<{ scope: 'install' | 'profile'; field: 'binaryPath' | 'confPath' | 'confDDir' | 'logDir' } | null>(
    null,
);

const perfForm = reactive<HostNginx.PerfConfig>({
    workerProcesses: 'auto',
    workerConnections: 1024,
    keepaliveTimeout: '65s',
    clientMaxBodySize: '50m',
    serverTokens: 'off',
    gzip: 'on',
    gzipCompLevel: 5,
    gzipMinLength: '1k',
    proxyConnectTimeout: '60s',
    proxySendTimeout: '60s',
    proxyReadTimeout: '60s',
});
const savingPerf = ref(false);

const mainConfContent = ref('');
const mainBackupBeforeSave = ref(true);
const mainReloadAfterSave = ref(true);
const savingMainConf = ref(false);

const snapshots = ref<HostNginx.SnapshotItem[]>([]);
const snapshotNote = ref('');
const creatingSnapshot = ref(false);

const logReq = reactive({
    type: 'error' as 'access' | 'error' | 'custom',
    path: '',
    lines: 200,
    filter: '',
});
const logPath = ref('');
const logContent = ref('');
const loadingLogs = ref(false);

const installDialogOpen = ref(false);
const installing = ref(false);
const installForm = reactive<HostNginx.InstallReq>({
    method: 'pkg',
    binaryPath: '',
    confPath: '',
    confDDir: '',
    logDir: '',
    serviceName: 'nginx',
    createUnit: true,
    autoStart: true,
});

const profileDialogOpen = ref(false);
const savingProfile = ref(false);
const profileForm = reactive<HostNginx.ProfileReq>({
    binaryPath: '',
    confPath: '',
    confDDir: '',
    logDir: '',
    serviceName: 'nginx',
    pidPath: '',
    statusURL: '',
});

const loadAll = async () => {
    loading.value = true;
    try {
        const res = await getHostNginxOverview();
        if (res.data) {
            overview.value = res.data;
        }
        if (overview.value.installed) {
            await loadSites();
        }
    } finally {
        loading.value = false;
    }
};

const loadSites = async () => {
    const res = await listHostNginxSites();
    sites.value = res.data || [];
};

const loadSitesAndOverview = async () => {
    await loadAll();
};

const loadPerf = async () => {
    const res = await getHostNginxPerfConfig();
    if (res.data) Object.assign(perfForm, res.data);
};

const loadMainConf = async () => {
    const res = await getHostNginxMainConfig();
    mainConfContent.value = res.data || '';
};

const loadSnapshots = async () => {
    const res = await listHostNginxSnapshots();
    snapshots.value = res.data || [];
};

const loadLogs = async () => {
    loadingLogs.value = true;
    try {
        const res = await tailHostNginxLogs(logReq.type, logReq.lines, logReq.filter, logReq.path);
        logPath.value = res.data?.path || '';
        logContent.value = res.data?.content || '';
    } finally {
        loadingLogs.value = false;
    }
};

const copyNginxLog = () => {
    if (!logContent.value) return;
    copyText(logContent.value);
};

const downloadNginxLog = () => {
    const content = logContent.value || '';
    const blob = new Blob([content], { type: 'text/plain;charset=utf-8' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `nginx-${logReq.type}.log`;
    a.click();
    URL.revokeObjectURL(url);
};

const onTabChange = (tab: string | number) => {
    if (tab === 'sites') loadSites();
    else if (tab === 'perf') loadPerf();
    else if (tab === 'mainConf') loadMainConf();
    else if (tab === 'snapshots') loadSnapshots();
    else if (tab === 'logs') loadLogs();
};

const jumpToMainConf = () => {
    activeTab.value = 'mainConf';
    loadMainConf();
};

const doOperate = async (op: 'start' | 'stop' | 'restart' | 'reload' | 'test' | 'enable' | 'disable') => {
    loading.value = true;
    try {
        const res = await operateHostNginx(op);
        if (op === 'test') {
            if (res.data?.success) {
                MsgSuccess(res.data.output || 'nginx -t OK');
            } else {
                MsgError(res.data?.output || 'nginx -t failed');
            }
        } else {
            MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        }
        await loadAll();
    } finally {
        loading.value = false;
    }
};

const handleEnableStubStatus = async () => {
    enablingStubStatus.value = true;
    try {
        const res = await enableHostNginxStubStatus();
        if (res.data) {
            overview.value = res.data;
        }
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        await loadSites();
    } finally {
        enablingStubStatus.value = false;
    }
};

const openCreateSite = () => siteDrawerRef.value.acceptParams();
const openEditSite = (row: HostNginx.SiteItem) => siteDrawerRef.value.acceptParams(row);
const openCloneSite = (row: HostNginx.SiteItem) => siteDrawerRef.value.acceptParams(row, { clone: true });
const openSitePreview = (row: HostNginx.SiteItem) => {
    previewSiteItem.value = row;
    sitePreviewDialogOpen.value = true;
};

const handleToggleSite = async (row: HostNginx.SiteItem, val: boolean) => {
    await toggleHostNginxSite(row.fileName, val, row.filePath);
    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
    await loadSites();
};

const handleDeleteSite = async (row: HostNginx.SiteItem) => {
    await ElMessageBox.confirm(i18n.global.t('commons.msg.delete'), i18n.global.t('commons.msg.infoTitle'), {
        type: 'warning',
    });
    await deleteHostNginxSite(row.fileName, row.filePath);
    MsgSuccess(i18n.global.t('commons.msg.deleteSuccess'));
    await loadSites();
};

const savePerf = async () => {
    savingPerf.value = true;
    try {
        await saveHostNginxPerfConfig(perfForm);
        MsgSuccess(i18n.global.t('commons.msg.updateSuccess'));
        await loadAll();
    } finally {
        savingPerf.value = false;
    }
};

const saveMainConf = async () => {
    savingMainConf.value = true;
    try {
        await saveHostNginxMainConfig(mainConfContent.value, mainBackupBeforeSave.value, mainReloadAfterSave.value);
        MsgSuccess(i18n.global.t('commons.msg.updateSuccess'));
        await loadAll();
    } finally {
        savingMainConf.value = false;
    }
};

const handleCreateSnapshot = async () => {
    creatingSnapshot.value = true;
    try {
        await createHostNginxSnapshot(snapshotNote.value);
        snapshotNote.value = '';
        MsgSuccess(i18n.global.t('commons.msg.createSuccess'));
        await loadSnapshots();
    } finally {
        creatingSnapshot.value = false;
    }
};

const handleRestoreSnapshot = async (row: HostNginx.SnapshotItem) => {
    await ElMessageBox.confirm(
        i18n.global.t('hostNginx.restoreConfirm', [row.snapshotID]),
        i18n.global.t('commons.msg.infoTitle'),
        { type: 'warning' },
    );
    await restoreHostNginxSnapshot(row.snapshotID);
    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
    await loadAll();
};

const handleDeleteSnapshot = async (row: HostNginx.SnapshotItem) => {
    await ElMessageBox.confirm(i18n.global.t('commons.msg.delete'), i18n.global.t('commons.msg.infoTitle'), {
        type: 'warning',
    });
    await deleteHostNginxSnapshot(row.snapshotID);
    MsgSuccess(i18n.global.t('commons.msg.deleteSuccess'));
    await loadSnapshots();
};

const openInstallDialog = () => {
    installForm.method = overview.value.detectedCandidates?.length ? 'adopt' : 'pkg';
    installForm.binaryPath = overview.value.binaryPath || overview.value.detectedCandidates?.[0] || '';
    installForm.confPath = overview.value.confPath || '';
    installForm.confDDir = overview.value.confDDir || '';
    installForm.logDir = overview.value.logDir || '';
    installForm.serviceName = overview.value.serviceName || 'nginx';
    installDialogOpen.value = true;
};

const submitInstall = async () => {
    installing.value = true;
    try {
        const taskID = installForm.method === 'pkg' ? newUUID() : '';
        await installHostNginx({ ...installForm, taskID });
        installDialogOpen.value = false;
        if (taskID) {
            taskLogRef.value.openWithTaskID(taskID, true);
        } else {
            MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
            await loadAll();
        }
    } finally {
        installing.value = false;
    }
};

const openProfileDialog = () => {
    Object.assign(profileForm, {
        binaryPath: overview.value.binaryPath,
        confPath: overview.value.confPath,
        confDDir: overview.value.confDDir,
        logDir: overview.value.logDir,
        serviceName: overview.value.serviceName || 'nginx',
        pidPath: overview.value.pidPath,
        statusURL: overview.value.statusURL,
    });
    profileDialogOpen.value = true;
};

const submitProfile = async () => {
    savingProfile.value = true;
    try {
        await saveHostNginxProfile(profileForm);
        MsgSuccess(i18n.global.t('commons.msg.updateSuccess'));
        profileDialogOpen.value = false;
        await loadAll();
    } finally {
        savingProfile.value = false;
    }
};

const pickPath = (
    scope: 'install' | 'profile',
    field: 'binaryPath' | 'confPath' | 'confDDir' | 'logDir',
    dir: boolean,
) => {
    pickContext.value = { scope, field };
    fileListRef.value.acceptParams({ path: '/', dir });
};

const onChoosePath = (chosen: string) => {
    if (!chosen || !pickContext.value) return;
    const { scope, field } = pickContext.value;
    if (scope === 'install') {
        installForm[field] = chosen;
    } else {
        profileForm[field] = chosen;
    }
};

onMounted(async () => {
    await loadAll();
    const bindRaw = route.query.bindJavaApp;
    const javaAppID = Number(Array.isArray(bindRaw) ? bindRaw[0] : bindRaw);
    if (overview.value.installed && Number.isFinite(javaAppID) && javaAppID > 0) {
        activeTab.value = 'sites';
        siteDrawerRef.value.acceptParams(undefined, { javaAppID });
        const nextQuery = { ...route.query };
        delete nextQuery.bindJavaApp;
        router.replace({ query: nextQuery });
    }
});
</script>
