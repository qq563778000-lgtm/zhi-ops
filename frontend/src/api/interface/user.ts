import { ReqPage } from '.';

export namespace UserMgr {
    export type RoleCode = 'super_admin' | 'ops_admin' | 'developer' | 'auditor';
    export type UserStatus = 'enabled' | 'disabled';
    export type SSOProviderType = 'oidc' | 'ldap' | 'wecom' | 'feishu';

    export interface SearchReq extends ReqPage {
        info?: string;
        role?: string;
        status?: string;
    }

    export interface UserInfo {
        id: number;
        username: string;
        displayName: string;
        email: string;
        role: RoleCode;
        status: UserStatus;
        allowAllNodes: boolean;
        allowLocalNode: boolean;
        nodeGroupIDs: number[];
        nodeGroupNames: string[];
        extraModules: string[];
        authSource: string;
        lastLoginAt: string;
        description: string;
        createdAt: string;
    }

    export interface UserCreateReq {
        username: string;
        displayName?: string;
        email?: string;
        password: string;
        role: RoleCode;
        status?: UserStatus;
        allowAllNodes: boolean;
        allowLocalNode: boolean;
        nodeGroupIDs: number[];
        extraModules: string[];
        description?: string;
    }

    export interface UserUpdateReq {
        id: number;
        displayName?: string;
        email?: string;
        role: RoleCode;
        status: UserStatus;
        allowAllNodes: boolean;
        allowLocalNode: boolean;
        nodeGroupIDs: number[];
        extraModules: string[];
        description?: string;
    }

    export interface RoleMeta {
        code: RoleCode;
        sessionRole: string;
        nameZH: string;
        nameEN: string;
        descZH: string;
        descEN: string;
        readOnly: boolean;
        nodeAdmin: boolean;
        permissions: string[];
    }

    export interface ModuleOption {
        code: string;
        nameZH: string;
        nameEN: string;
    }

    export interface RolesMetaRes {
        roles: RoleMeta[];
        modules: ModuleOption[];
    }

    export interface SSOProviderInfo {
        provider: SSOProviderType;
        displayName: string;
        enabled: boolean;
        issuerUrl: string;
        clientId: string;
        hasClientSecret: boolean;
        redirectUri: string;
        scopes: string;
        defaultRole: RoleCode;
        extraJson: string;
    }

    export interface SSOProviderSaveReq {
        provider: SSOProviderType;
        displayName: string;
        enabled: boolean;
        issuerUrl: string;
        clientId: string;
        clientSecret?: string;
        clearClientSecret?: boolean;
        redirectUri?: string;
        scopes?: string;
        defaultRole: RoleCode;
        extraJson?: string;
    }
}
