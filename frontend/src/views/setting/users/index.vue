<template>
    <div class="users-rbac-page" v-loading="loading">
        <LayoutContent :title="$t('userMgr.title')">
            <template #prompt>
                <el-alert type="info" :closable="false" class="mb-3">
                    <template #title>{{ $t('userMgr.subtitle') }}</template>
                </el-alert>
                <el-tabs v-model="activeTab">
                    <el-tab-pane :label="$t('userMgr.tabUsers')" name="users" />
                    <el-tab-pane :label="$t('userMgr.tabSSO')" name="sso" />
                </el-tabs>
            </template>

            <template v-if="activeTab === 'users'" #leftToolBar>
                <el-button type="primary" icon="Plus" @click="openUserDrawer()">
                    {{ $t('userMgr.addUser') }}
                </el-button>
                <el-button :disabled="selects.length === 0" icon="Delete" @click="onDeleteUsers(null)">
                    {{ $t('commons.button.delete') }}
                </el-button>
            </template>

            <template v-if="activeTab === 'users'" #rightToolBar>
                <el-select v-model="searchRole" clearable class="p-w-200" @change="onFilterSearch()">
                    <template #prefix>{{ $t('userMgr.role') }}</template>
                    <el-option v-for="r in rolesMeta.roles" :key="r.code" :label="roleDisplayName(r)" :value="r.code" />
                </el-select>
                <el-select v-model="searchStatus" clearable class="p-w-200" @change="onFilterSearch()">
                    <template #prefix>{{ $t('commons.table.status') }}</template>
                    <el-option :label="$t('userMgr.enabled')" value="enabled" />
                    <el-option :label="$t('userMgr.disabled')" value="disabled" />
                </el-select>
                <TableSearch v-model:searchName="searchInfo" @search="onFilterSearch()" />
                <TableRefresh @search="search()" />
            </template>

            <template #main>
                <template v-if="activeTab === 'users'">
                    <div class="role-cards-grid mb-4">
                        <el-card v-for="r in rolesMeta.roles" :key="r.code" shadow="never" class="role-card">
                            <div class="flex items-center justify-between mb-1.5">
                                <span class="font-semibold text-sm">{{ roleDisplayName(r) }}</span>
                                <el-tag size="small" :type="roleTagType(r.code)" effect="plain">
                                    {{ r.code }}
                                </el-tag>
                            </div>
                            <div class="role-card-desc">
                                {{ isZh ? r.descZH : r.descEN }}
                            </div>
                        </el-card>
                    </div>

                    <ComplexTable
                        row-key="id"
                        :pagination-config="paginationConfig"
                        v-model:selects="selects"
                        @search="search"
                        :data="users"
                        :heightDiff="350"
                    >
                        <el-table-column type="selection" width="46" />
                        <el-table-column prop="username" :label="$t('userMgr.username')" min-width="140" show-overflow-tooltip>
                            <template #default="{ row }">
                                <div class="font-medium">{{ row.username }}</div>
                                <div v-if="row.displayName && row.displayName !== row.username" class="text-xs text-gray-400">
                                    {{ row.displayName }}
                                </div>
                            </template>
                        </el-table-column>

                        <el-table-column prop="role" :label="$t('userMgr.role')" width="135">
                            <template #default="{ row }">
                                <el-tag size="small" :type="roleTagType(row.role)">
                                    {{ roleNameByCode(row.role) }}
                                </el-tag>
                            </template>
                        </el-table-column>

                        <el-table-column :label="$t('userMgr.nodeScope')" min-width="200">
                            <template #default="{ row }">
                                <el-tag v-if="row.allowAllNodes || row.role === 'super_admin'" size="small" type="success" effect="plain">
                                    {{ $t('userMgr.allNodes') }}
                                </el-tag>
                                <div v-else class="flex flex-wrap gap-1">
                                    <el-tag v-if="row.allowLocalNode" size="small" type="info" effect="plain">
                                        local
                                    </el-tag>
                                    <el-tag
                                        v-for="name in row.nodeGroupNames || []"
                                        :key="name"
                                        size="small"
                                        effect="plain"
                                    >
                                        {{ name }}
                                    </el-tag>
                                    <span
                                        v-if="!row.allowLocalNode && (!row.nodeGroupNames || row.nodeGroupNames.length === 0)"
                                        class="text-xs text-gray-400"
                                    >
                                        -
                                    </span>
                                </div>
                            </template>
                        </el-table-column>

                        <el-table-column :label="$t('commons.table.status')" width="95" align="center">
                            <template #default="{ row }">
                                <el-switch
                                    :model-value="row.status === 'enabled'"
                                    size="small"
                                    @change="(val: string | number | boolean) => onToggleStatus(row, Boolean(val))"
                                />
                            </template>
                        </el-table-column>

                        <el-table-column prop="authSource" :label="$t('userMgr.authSource')" width="95" />
                        <el-table-column prop="lastLoginAt" :label="$t('userMgr.lastLoginAt')" width="160">
                            <template #default="{ row }">{{ row.lastLoginAt || '-' }}</template>
                        </el-table-column>
                        <el-table-column prop="description" :label="$t('commons.table.description')" min-width="140" show-overflow-tooltip />

                        <el-table-column :label="$t('commons.table.operate')" width="210" fixed="right" align="center">
                            <template #default="{ row }">
                                <el-button link type="primary" size="small" @click="openUserDrawer(row)">
                                    {{ $t('commons.button.edit') }}
                                </el-button>
                                <el-button link type="warning" size="small" @click="onResetPassword(row)">
                                    {{ $t('userMgr.resetPassword') }}
                                </el-button>
                                <el-button link type="danger" size="small" @click="onDeleteUsers(row)">
                                    {{ $t('commons.button.delete') }}
                                </el-button>
                            </template>
                        </el-table-column>
                    </ComplexTable>
                </template>

                <template v-else>
                    <el-alert type="info" :closable="false" show-icon class="mb-4">
                        <template #title>{{ $t('userMgr.ssoTip') }}</template>
                    </el-alert>

                    <div class="sso-grid">
                        <el-card v-for="p in ssoProviders" :key="p.provider" shadow="never" class="sso-card">
                            <div class="flex items-center justify-between mb-2">
                                <div class="font-semibold">{{ p.displayName }}</div>
                                <el-tag size="small" :type="p.enabled ? 'success' : 'info'">
                                    {{ p.enabled ? $t('userMgr.enabled') : $t('userMgr.disabled') }}
                                </el-tag>
                            </div>
                            <div class="text-xs text-gray-400 space-y-1 mb-3">
                                <div class="truncate">{{ $t('userMgr.issuerUrl') }}: {{ p.issuerUrl || '-' }}</div>
                                <div class="truncate">{{ $t('userMgr.clientId') }}: {{ p.clientId || '-' }}</div>
                                <div>{{ $t('userMgr.defaultRole') }}: {{ roleNameByCode(p.defaultRole) }}</div>
                            </div>
                            <el-button size="small" type="primary" plain @click="openSSODialog(p)">
                                {{ $t('userMgr.configure') }}
                            </el-button>
                        </el-card>
                    </div>
                </template>
            </template>
        </LayoutContent>

        <!-- Create / Edit User Drawer -->
        <DrawerPro
            v-model="drawerOpen"
            :header="editingUserId ? $t('userMgr.editUser') : $t('userMgr.addUser')"
            size="normal"
            @close="drawerOpen = false"
        >
            <el-form :model="userForm" label-position="top">
                <el-form-item :label="$t('userMgr.username')" required>
                    <el-input v-model="userForm.username" :disabled="Boolean(editingUserId)" maxlength="64" />
                </el-form-item>
                <el-form-item :label="$t('userMgr.displayName')">
                    <el-input v-model="userForm.displayName" maxlength="64" />
                </el-form-item>
                <el-form-item :label="$t('userMgr.email')">
                    <el-input v-model="userForm.email" maxlength="128" />
                </el-form-item>
                <el-form-item v-if="!editingUserId" :label="$t('userMgr.password')" required>
                    <el-input v-model="userForm.password" type="password" show-password maxlength="64" />
                </el-form-item>
                <el-form-item :label="$t('userMgr.role')" required>
                    <el-select v-model="userForm.role" class="w-full">
                        <el-option
                            v-for="r in rolesMeta.roles"
                            :key="r.code"
                            :label="roleDisplayName(r)"
                            :value="r.code"
                        />
                    </el-select>
                </el-form-item>

                <template v-if="userForm.role !== 'super_admin'">
                    <el-form-item :label="$t('userMgr.nodeScope')">
                        <div class="flex flex-col gap-2 w-full">
                            <el-checkbox v-model="userForm.allowAllNodes">{{ $t('userMgr.allNodes') }}</el-checkbox>
                            <template v-if="!userForm.allowAllNodes">
                                <el-checkbox v-model="userForm.allowLocalNode">
                                    {{ $t('userMgr.localNodeAllowed') }}
                                </el-checkbox>
                                <el-select
                                    v-model="userForm.nodeGroupIDs"
                                    multiple
                                    filterable
                                    class="w-full"
                                    :placeholder="$t('userMgr.authorizedGroups')"
                                >
                                    <el-option
                                        v-for="g in nodeGroups"
                                        :key="g.id"
                                        :label="g.name"
                                        :value="g.id"
                                    />
                                </el-select>
                            </template>
                        </div>
                    </el-form-item>

                    <el-form-item v-if="userForm.role !== 'auditor'" :label="$t('userMgr.extraModules')">
                        <el-select v-model="userForm.extraModules" multiple filterable class="w-full">
                            <el-option
                                v-for="m in rolesMeta.modules"
                                :key="m.code"
                                :label="isZh ? m.nameZH : m.nameEN"
                                :value="m.code"
                            />
                        </el-select>
                        <div class="text-xs text-gray-400 mt-1">{{ $t('userMgr.extraModulesTip') }}</div>
                    </el-form-item>
                </template>

                <el-form-item :label="$t('commons.table.description')">
                    <el-input v-model="userForm.description" type="textarea" :rows="2" />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="drawerOpen = false">{{ $t('commons.button.cancel') }}</el-button>
                <el-button type="primary" :loading="saving" @click="onSaveUser">
                    {{ $t('commons.button.confirm') }}
                </el-button>
            </template>
        </DrawerPro>

        <!-- SSO Config Dialog -->
        <el-dialog v-model="ssoDialogOpen" :title="ssoForm.displayName" width="540px" destroy-on-close>
            <el-form :model="ssoForm" label-position="top">
                <el-form-item :label="$t('commons.table.status')">
                    <el-switch v-model="ssoForm.enabled" />
                </el-form-item>
                <el-form-item :label="$t('userMgr.issuerUrl')">
                    <el-input v-model="ssoForm.issuerUrl" placeholder="https://idp.example.com" />
                </el-form-item>
                <el-form-item :label="$t('userMgr.clientId')">
                    <el-input v-model="ssoForm.clientId" />
                </el-form-item>
                <el-form-item :label="$t('userMgr.clientSecret')">
                    <el-input
                        v-model="ssoForm.clientSecret"
                        type="password"
                        show-password
                        :placeholder="ssoHasSecret ? $t('userMgr.clientSecretKeep') : ''"
                    />
                </el-form-item>
                <el-form-item :label="$t('userMgr.redirectUri')">
                    <el-input v-model="ssoForm.redirectUri" />
                </el-form-item>
                <el-form-item :label="$t('userMgr.scopes')">
                    <el-input v-model="ssoForm.scopes" placeholder="openid profile email" />
                </el-form-item>
                <el-form-item :label="$t('userMgr.defaultRole')">
                    <el-select v-model="ssoForm.defaultRole" class="w-full">
                        <el-option
                            v-for="r in rolesMeta.roles"
                            :key="r.code"
                            :label="roleDisplayName(r)"
                            :value="r.code"
                        />
                    </el-select>
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="ssoDialogOpen = false">{{ $t('commons.button.cancel') }}</el-button>
                <el-button type="primary" :loading="savingSSO" @click="onSaveSSO">
                    {{ $t('commons.button.confirm') }}
                </el-button>
            </template>
        </el-dialog>
    </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import { ElMessageBox } from 'element-plus';
import {
    createUser,
    deleteUsers,
    getUserRolesMeta,
    listSSOProviders,
    resetUserPassword,
    saveSSOProvider,
    searchUsers,
    updateUser,
    updateUserStatus,
} from '@/api/modules/user';
import { getGroupList } from '@/api/modules/group';
import type { UserMgr } from '@/api/interface/user';
import type { Group } from '@/api/interface/group';
import { MsgError, MsgSuccess } from '@/utils/message';
import i18n from '@/lang';

const activeTab = ref<'users' | 'sso'>('users');
const loading = ref(false);
const saving = ref(false);
const savingSSO = ref(false);

const users = ref<UserMgr.UserInfo[]>([]);
const selects = ref<UserMgr.UserInfo[]>([]);
const nodeGroups = ref<Group.GroupInfo[]>([]);
const ssoProviders = ref<UserMgr.SSOProviderInfo[]>([]);
const rolesMeta = reactive<UserMgr.RolesMetaRes>({ roles: [], modules: [] });

const searchInfo = ref('');
const searchRole = ref('');
const searchStatus = ref('');
const paginationConfig = reactive({
    cacheSizeKey: 'user-page-size',
    currentPage: 1,
    pageSize: Number(localStorage.getItem('user-page-size')) || 20,
    total: 0,
});

const drawerOpen = ref(false);
const editingUserId = ref<number | null>(null);
const userForm = reactive({
    username: '',
    displayName: '',
    email: '',
    password: '',
    role: 'developer' as UserMgr.RoleCode,
    status: 'enabled' as UserMgr.UserStatus,
    allowAllNodes: false,
    allowLocalNode: true,
    nodeGroupIDs: [] as number[],
    extraModules: [] as string[],
    description: '',
});

const ssoDialogOpen = ref(false);
const ssoHasSecret = ref(false);
const ssoForm = reactive<UserMgr.SSOProviderSaveReq>({
    provider: 'oidc',
    displayName: '',
    enabled: false,
    issuerUrl: '',
    clientId: '',
    clientSecret: '',
    redirectUri: '',
    scopes: '',
    defaultRole: 'developer',
    extraJson: '',
});

const isZh = computed(() => String(i18n.global.locale.value || '').startsWith('zh'));

const roleDisplayName = (r: UserMgr.RoleMeta) => (isZh.value ? r.nameZH : r.nameEN);

const roleNameByCode = (code: string) => {
    const found = rolesMeta.roles.find((r) => r.code === code);
    return found ? roleDisplayName(found) : code;
};

const roleTagType = (code: string) => {
    switch (code) {
        case 'super_admin':
            return 'danger';
        case 'ops_admin':
            return 'warning';
        case 'developer':
            return 'primary';
        default:
            return 'info';
    }
};

const onFilterSearch = async () => {
    paginationConfig.currentPage = 1;
    await search();
};

const search = async () => {
    loading.value = true;
    try {
        const res = await searchUsers({
            page: paginationConfig.currentPage,
            pageSize: paginationConfig.pageSize,
            info: searchInfo.value || undefined,
            role: searchRole.value || undefined,
            status: searchStatus.value || undefined,
        });
        users.value = res.data?.items || [];
        paginationConfig.total = res.data?.total || 0;
    } finally {
        loading.value = false;
    }
};

const loadMetaAndAux = async () => {
    const [metaRes, grpRes, ssoRes] = await Promise.all([
        getUserRolesMeta().catch(() => null),
        getGroupList('node').catch(() => null),
        listSSOProviders().catch(() => null),
    ]);
    if (metaRes?.data) {
        rolesMeta.roles = metaRes.data.roles || [];
        rolesMeta.modules = metaRes.data.modules || [];
    }
    if (grpRes?.data) {
        nodeGroups.value = grpRes.data || [];
    }
    if (ssoRes?.data) {
        ssoProviders.value = ssoRes.data || [];
    }
};

const openUserDrawer = (row?: UserMgr.UserInfo) => {
    if (row) {
        editingUserId.value = row.id;
        userForm.username = row.username;
        userForm.displayName = row.displayName;
        userForm.email = row.email;
        userForm.password = '';
        userForm.role = row.role;
        userForm.status = row.status;
        userForm.allowAllNodes = row.allowAllNodes;
        userForm.allowLocalNode = row.allowLocalNode;
        userForm.nodeGroupIDs = [...(row.nodeGroupIDs || [])];
        userForm.extraModules = [...(row.extraModules || [])];
        userForm.description = row.description;
    } else {
        editingUserId.value = null;
        userForm.username = '';
        userForm.displayName = '';
        userForm.email = '';
        userForm.password = '';
        userForm.role = 'developer';
        userForm.status = 'enabled';
        userForm.allowAllNodes = false;
        userForm.allowLocalNode = true;
        userForm.nodeGroupIDs = [];
        userForm.extraModules = [];
        userForm.description = '';
    }
    drawerOpen.value = true;
};

const onSaveUser = async () => {
    if (!editingUserId.value && (!userForm.username.trim() || userForm.password.length < 6)) {
        MsgError(i18n.global.t('commons.rule.requiredInput'));
        return;
    }
    saving.value = true;
    try {
        if (editingUserId.value) {
            await updateUser({
                id: editingUserId.value,
                displayName: userForm.displayName.trim(),
                email: userForm.email.trim(),
                role: userForm.role,
                status: userForm.status,
                allowAllNodes: userForm.allowAllNodes,
                allowLocalNode: userForm.allowLocalNode,
                nodeGroupIDs: userForm.nodeGroupIDs,
                extraModules: userForm.extraModules,
                description: userForm.description.trim(),
            });
        } else {
            await createUser({
                username: userForm.username.trim(),
                displayName: userForm.displayName.trim(),
                email: userForm.email.trim(),
                password: userForm.password,
                role: userForm.role,
                status: 'enabled',
                allowAllNodes: userForm.allowAllNodes,
                allowLocalNode: userForm.allowLocalNode,
                nodeGroupIDs: userForm.nodeGroupIDs,
                extraModules: userForm.extraModules,
                description: userForm.description.trim(),
            });
        }
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        drawerOpen.value = false;
        await search();
    } finally {
        saving.value = false;
    }
};

const onToggleStatus = async (row: UserMgr.UserInfo, enabled: boolean) => {
    const next: UserMgr.UserStatus = enabled ? 'enabled' : 'disabled';
    await updateUserStatus(row.id, next);
    row.status = next;
    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
};

const onResetPassword = async (row: UserMgr.UserInfo) => {
    let value = '';
    try {
        const res = await ElMessageBox.prompt(
            i18n.global.t('userMgr.resetPasswordPrompt', [row.username]),
            i18n.global.t('userMgr.resetPassword'),
            {
                inputType: 'password',
                inputValidator: (v) => (v && v.length >= 6 ? true : i18n.global.t('commons.rule.requiredInput')),
            },
        );
        value = res.value;
    } catch {
        return;
    }
    await resetUserPassword(row.id, value);
    MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
};

const onDeleteUsers = async (row: UserMgr.UserInfo | null) => {
    const ids = row ? [row.id] : selects.value.map((s) => s.id);
    if (ids.length === 0) return;
    try {
        await ElMessageBox.confirm(
            i18n.global.t('userMgr.deleteConfirm', [ids.length]),
            i18n.global.t('commons.button.delete'),
            {
                type: 'warning',
            },
        );
    } catch {
        return;
    }
    await deleteUsers(ids);
    MsgSuccess(i18n.global.t('commons.msg.deleteSuccess'));
    await search();
};

const openSSODialog = (p: UserMgr.SSOProviderInfo) => {
    ssoHasSecret.value = p.hasClientSecret;
    ssoForm.provider = p.provider;
    ssoForm.displayName = p.displayName;
    ssoForm.enabled = p.enabled;
    ssoForm.issuerUrl = p.issuerUrl;
    ssoForm.clientId = p.clientId;
    ssoForm.clientSecret = '';
    ssoForm.redirectUri = p.redirectUri;
    ssoForm.scopes = p.scopes;
    ssoForm.defaultRole = p.defaultRole || 'developer';
    ssoForm.extraJson = p.extraJson || '';
    ssoDialogOpen.value = true;
};

const onSaveSSO = async () => {
    savingSSO.value = true;
    try {
        await saveSSOProvider({ ...ssoForm });
        MsgSuccess(i18n.global.t('commons.msg.operationSuccess'));
        ssoDialogOpen.value = false;
        const res = await listSSOProviders();
        ssoProviders.value = res.data || [];
    } finally {
        savingSSO.value = false;
    }
};

onMounted(async () => {
    await Promise.all([loadMetaAndAux(), search()]);
});
</script>

<style scoped lang="scss">
.role-cards-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
    gap: 12px;
}

.role-card {
    border-radius: 8px;
}

.role-card-desc {
    font-size: 12px;
    line-height: 1.5;
    color: var(--el-text-color-secondary);
}

.sso-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
    gap: 14px;
}

.sso-card {
    border-radius: 8px;
}
</style>
