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
        latencyMs?: number;
        cpuTotal?: number;
        cpuUsedPercent?: number;
        memoryTotal?: number;
        memoryUsedPercent?: number;
        diskUsedPercent?: number;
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

    export interface NodeMonitorConfig {
        enabled: boolean;
        intervalSec: number;
        retentionDays: number;
        offlineFailCount: number;
        cpuThreshold: number;
        memoryThreshold: number;
        diskThreshold: number;
        cooldownMinutes: number;
    }

    export interface NodeRealtimeSnapshot {
        nodeID: number;
        nodeName: string;
        groupBelong: string;
        addr: string;
        port: number;
        isLocal: boolean;
        status: string;
        message: string;
        version: string;
        hostname: string;
        os: string;
        arch: string;
        latencyMs: number;
        cpuTotal: number;
        cpuUsedPercent: number;
        memoryTotal: number;
        memoryUsed: number;
        memoryUsedPercent: number;
        diskTotal: number;
        diskUsed: number;
        diskUsedPercent: number;
        load1: number;
        load5: number;
        load15: number;
        netBytesSent: number;
        netBytesRecv: number;
        sampledAt: string;
    }

    export interface ClusterOverviewRes {
        totalNodes: number;
        healthyNodes: number;
        unhealthyNodes: number;
        activeAlerts: number;
        totalCPUCores: number;
        avgCPUPercent: number;
        totalMemoryBytes: number;
        usedMemoryBytes: number;
        memoryUsedPercent: number;
        totalDiskBytes: number;
        usedDiskBytes: number;
        diskUsedPercent: number;
        versionConsistent: boolean;
        masterVersion: string;
        lastSampledAt: string;
        nodes: NodeRealtimeSnapshot[];
    }

    export interface NodeMetricHistoryReq {
        nodeName?: string;
        hours?: number;
    }

    export interface NodeMetricPoint {
        sampledAt: string;
        cpuUsedPercent: number;
        memoryUsedPercent: number;
        diskUsedPercent: number;
        load1: number;
        latencyMs: number;
    }

    export interface NodeMetricHistoryRes {
        nodeName: string;
        hours: number;
        points: NodeMetricPoint[];
    }

    export type AlertChannelType = 'feishu' | 'wecom' | 'dingtalk' | 'webhook';

    export interface NodeAlertChannelInfo {
        id: number;
        name: string;
        type: AlertChannelType;
        enabled: boolean;
        endpoint: string;
        hasSecret: boolean;
        description: string;
        createdAt: string;
    }

    export interface NodeAlertChannelCreate {
        name: string;
        type: AlertChannelType;
        enabled: boolean;
        endpoint: string;
        secret?: string;
        description?: string;
    }

    export interface NodeAlertChannelUpdate extends NodeAlertChannelCreate {
        id: number;
        clearSecret?: boolean;
    }

    export interface NodeAlertChannelTestReq {
        id?: number;
        type?: AlertChannelType;
        endpoint?: string;
        secret?: string;
    }

    export interface NodeAlertEventSearch extends ReqPage {
        nodeName?: string;
        status?: string;
        eventType?: string;
    }

    export interface NodeAlertEventInfo {
        id: number;
        nodeID: number;
        nodeName: string;
        eventType: string;
        severity: string;
        title: string;
        message: string;
        status: string;
        notified: boolean;
        notifyError: string;
        acknowledged: boolean;
        firedAt: string;
        resolvedAt: string;
    }

    export interface RemoteBackupItem {
        name: string;
        path: string;
        createdAt: string;
    }

    export interface RemoteNodeUpgradeStatus {
        nodeID: number;
        nodeName: string;
        addr: string;
        port: number;
        arch: string;
        deployMode: string;
        version: string;
        sha256: string;
        state: string;
        step: string;
        message: string;
        error?: string;
        targetVersion?: string;
        targetSha256?: string;
        updatedAt?: string;
        reachable: boolean;
        backups: RemoteBackupItem[];
    }

    export interface BatchUpgradeNodesReq {
        ids: number[];
        mode?: 'relay' | 'direct';
        channel?: 'stable' | 'edge';
        version?: string;
        concurrency?: number;
    }

    export interface BatchUpgradeNodesRes {
        mode: string;
        channel: string;
        targetVersion: string;
        nodes: RemoteNodeUpgradeStatus[];
    }

    export interface RemoteRollbackNodeReq {
        nodeID: number;
        backupDir?: string;
    }

    export interface BatchExecNodesReq {
        nodeNames: string[];
        command: string;
        timeoutSec?: number;
        workDir?: string;
        concurrency?: number;
    }

    export interface BatchExecNodeResult {
        nodeName: string;
        success: boolean;
        exitCode: number;
        stdout: string;
        stderr: string;
        durationMs: number;
        timedOut: boolean;
        truncated: boolean;
        error?: string;
    }

    export interface BatchExecNodesRes {
        total: number;
        succeeded: number;
        failed: number;
        results: BatchExecNodeResult[];
    }
}
