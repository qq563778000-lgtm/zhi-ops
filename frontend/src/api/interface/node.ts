import { ReqPage } from '.';

export namespace NodeMgr {
    export type TLSVerifyMode = 'fingerprint' | 'ca' | 'skip';

    export interface SearchReq extends ReqPage {
        info?: string;
        groupID?: number;
        status?: string;
    }

    export interface NodeInfo {
        id: number;
        name: string;
        groupID: number;
        groupBelong: string;
        addr: string;
        port: number;
        protocol: string;
        tlsVerifyMode: TLSVerifyMode;
        certFingerprint: string;
        hasCACert: boolean;
        hasClientCert: boolean;
        hasToken: boolean;
        status: string;
        message: string;
        version: string;
        hostname: string;
        os: string;
        arch: string;
        isFavorite: boolean;
        isLocal: boolean;
        description: string;
        createdAt: string;
    }

    export interface NodeCreate {
        name: string;
        groupID: number;
        addr: string;
        port: number;
        token: string;
        tlsVerifyMode: TLSVerifyMode;
        certFingerprint?: string;
        caCert?: string;
        clientCert?: string;
        clientKey?: string;
        description?: string;
        skipCheck?: boolean;
    }

    export interface NodeUpdate {
        id: number;
        name: string;
        groupID: number;
        addr: string;
        port: number;
        token?: string;
        tlsVerifyMode: TLSVerifyMode;
        certFingerprint?: string;
        caCert?: string;
        clientCert?: string;
        clientKey?: string;
        clearMTLS?: boolean;
        description?: string;
        skipCheck?: boolean;
    }

    export interface NodeTestReq {
        id?: number;
        addr: string;
        port: number;
        token?: string;
        tlsVerifyMode?: TLSVerifyMode;
        certFingerprint?: string;
        caCert?: string;
        clientCert?: string;
        clientKey?: string;
    }

    export interface NodeTestRes {
        reachable: boolean;
        status: string;
        version: string;
        hostname: string;
        os: string;
        arch: string;
        certFingerprint: string;
        latencyMs: number;
        message: string;
    }

    export interface NodeInstallScriptReq {
        port?: number;
        token?: string;
    }

    export interface NodeInstallScriptRes {
        port: number;
        token: string;
        installCmd: string;
        enableCmd: string;
        firewallCmd: string;
        checkStatusCmd: string;
    }
}
