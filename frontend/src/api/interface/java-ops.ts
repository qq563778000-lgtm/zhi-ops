import { ReqPage } from '.';

export namespace JavaOps {
    export interface EnvItem {
        key: string;
        value: string;
    }

    export interface JavaEnvInfo {
        id: number;
        createdAt: string;
        updatedAt: string;
        name: string;
        jdkPath: string;
        javaBin: string;
        version: string;
        majorVersion: number;
        vendor: string;
        arch: string;
        source: string;
        isDefault: boolean;
        envVars: EnvItem[];
        hasJar: boolean;
        hasJavac: boolean;
        status: string;
        remark: string;
    }

    export interface JavaEnvValidation {
        valid: boolean;
        jdkPath: string;
        javaBin: string;
        version: string;
        majorVersion: number;
        vendor: string;
        arch: string;
        hasJar: boolean;
        hasJavac: boolean;
        rawOutput: string;
        error?: string;
    }

    export interface JavaEnvCreate {
        name: string;
        jdkPath?: string;
        archivePath?: string;
        installDir?: string;
        source?: string;
        isDefault?: boolean;
        envVars?: EnvItem[];
        remark?: string;
    }

    export interface JavaEnvUpdate {
        id: number;
        name: string;
        jdkPath: string;
        isDefault: boolean;
        envVars?: EnvItem[];
        remark?: string;
    }

    export interface JavaEnvInstallReq {
        name: string;
        majorVersion: number;
        vendor?: string;
        downloadURL?: string;
        installDir?: string;
        setDefault?: boolean;
        remark?: string;
        taskID?: string;
    }

    export interface JavaEnvScanItem {
        name: string;
        jdkPath: string;
        javaBin: string;
        version: string;
        majorVersion: number;
        vendor: string;
        arch: string;
        registered: boolean;
    }

    export interface JavaGlobalEnvInfo {
        defaultJdkID: number;
        javaHome: string;
        activeJavaBin: string;
        activeVersion: string;
        profilePath: string;
        profileContent: string;
        envVars: EnvItem[];
        pathWarning: string;
    }

    export interface JavaGlobalEnvUpdateReq {
        defaultJdkID?: number;
        javaHome?: string;
        envVars?: EnvItem[];
        applyProfile: boolean;
    }

    export interface JavaAppSearch extends ReqPage {
        name?: string;
        deployMode?: string;
        status?: string;
    }

    export interface JavaAppInfo {
        id: number;
        createdAt: string;
        updatedAt: string;
        name: string;
        displayName: string;
        deployMode: 'service' | 'traditional';
        appType: 'jar' | 'war' | 'custom';
        jdkID: number;
        jdkName: string;
        jdkVersion: string;
        resolvedJava: string;
        customJavaHome: string;
        workDir: string;
        packagePath: string;
        currentRelease: string;
        version: string;
        customCmd: string;
        port: number;
        portListening: boolean;
        healthOK?: boolean;
        jvmOpts: string;
        programArgs: string;
        envVars: EnvItem[];
        runUser: string;
        autoStart: boolean;
        healthCheckURL: string;
        logPath: string;
        serviceName: string;
        maxBackups: number;
        adopted: boolean;
        preserveScripts: boolean;
        pidFile: string;
        unitPath: string;
        status: string;
        pid: number;
        memoryMB: number;
        message: string;
        remark: string;
    }

    export interface JavaAppScanItem {
        key: string;
        sourceType: string;
        name: string;
        displayName: string;
        deployMode: 'service' | 'traditional';
        appType: 'jar' | 'war' | 'custom';
        serviceName: string;
        unitPath: string;
        pid: number;
        port: number;
        ports: number[];
        memoryMB: number;
        workDir: string;
        packagePath: string;
        customJavaHome: string;
        javaBin: string;
        jvmOpts: string;
        programArgs: string;
        customCmd: string;
        runUser: string;
        logPath: string;
        pidFile: string;
        commandLine: string;
        running: boolean;
        autoStart: boolean;
        alreadyManaged: boolean;
        managedAppID?: number;
        managedAppName?: string;
    }

    export interface JavaAppCreate {
        name: string;
        displayName?: string;
        deployMode: 'service' | 'traditional';
        appType: 'jar' | 'war' | 'custom';
        jdkID?: number;
        customJavaHome?: string;
        workDir?: string;
        packagePath?: string;
        version?: string;
        customCmd?: string;
        port?: number;
        jvmOpts?: string;
        programArgs?: string;
        envVars?: EnvItem[];
        runUser?: string;
        autoStart?: boolean;
        healthCheckURL?: string;
        logPath?: string;
        serviceName?: string;
        maxBackups?: number;
        startNow?: boolean;
        remark?: string;
    }

    export interface JavaAppUpdate {
        id: number;
        displayName?: string;
        deployMode: 'service' | 'traditional';
        appType: 'jar' | 'war' | 'custom';
        jdkID?: number;
        customJavaHome?: string;
        workDir: string;
        packagePath?: string;
        version?: string;
        customCmd?: string;
        port?: number;
        jvmOpts?: string;
        programArgs?: string;
        envVars?: EnvItem[];
        runUser?: string;
        autoStart?: boolean;
        healthCheckURL?: string;
        logPath?: string;
        serviceName?: string;
        maxBackups?: number;
        preserveScripts?: boolean;
        pidFile?: string;
        restartAfter?: boolean;
        remark?: string;
    }

    export interface JavaAppAdoptReq {
        name: string;
        displayName?: string;
        deployMode: 'service' | 'traditional';
        appType: 'jar' | 'war' | 'custom';
        jdkID?: number;
        customJavaHome?: string;
        workDir: string;
        packagePath?: string;
        version?: string;
        customCmd?: string;
        port?: number;
        jvmOpts?: string;
        programArgs?: string;
        envVars?: EnvItem[];
        runUser?: string;
        autoStart?: boolean;
        healthCheckURL?: string;
        logPath?: string;
        serviceName?: string;
        unitPath?: string;
        pidFile?: string;
        maxBackups?: number;
        preserveScripts: boolean;
        remark?: string;
    }

    export interface JavaAppUpgradeReq {
        id: number;
        packagePath?: string;
        artifactURL?: string;
        authHeader?: string;
        expectedSha256?: string;
        version?: string;
        note?: string;
        jdkID?: number;
        customJavaHome?: string;
        jvmOpts?: string;
        programArgs?: string;
        envVars?: EnvItem[];
        updateEnv?: boolean;
        healthCheck?: boolean;
        waitSeconds?: number;
        autoRollback?: boolean;
        nginxSitePath?: string;
        nginxBackend?: string;
        drainSeconds?: number;
    }

    export interface JavaAppPipelineInfo {
        appID: number;
        appName: string;
        enabled: boolean;
        webhookToken: string;
        defaultArtifactURL: string;
        hasAuthHeader: boolean;
        nginxSitePath: string;
        nginxBackend: string;
        drainSeconds: number;
        healthCheck: boolean;
        waitSeconds: number;
        autoRollback: boolean;
        lastTriggeredAt: string;
        lastStatus: string;
        lastMessage: string;
    }

    export interface JavaAppPipelineSaveReq {
        appID: number;
        enabled: boolean;
        defaultArtifactURL: string;
        authHeader?: string;
        clearAuthHeader?: boolean;
        nginxSitePath: string;
        nginxBackend: string;
        drainSeconds: number;
        healthCheck: boolean;
        waitSeconds: number;
        autoRollback: boolean;
    }

    export interface JavaAppPipelineTriggerReq {
        appID: number;
        artifactURL?: string;
        expectedSha256?: string;
        version?: string;
        note?: string;
    }

    export interface JavaAppBackupInfo {
        backupID: string;
        version: string;
        packageName: string;
        size: number;
        sha256: string;
        note: string;
        createdAt: string;
        jdkID: number;
        customJavaHome: string;
        jvmOpts: string;
        programArgs: string;
        envVars: EnvItem[];
    }

    export interface JavaAppRollbackReq {
        id: number;
        backupID: string;
        restoreConfig: boolean;
        restartAfter: boolean;
    }

    export interface JavaAppScriptPreview {
        deployMode: string;
        serviceName: string;
        servicePath: string;
        serviceUnit: string;
        envScript: string;
        runScript: string;
        startScript: string;
        stopScript: string;
        statusInfo: string;
    }

    export interface JavaAppHealthCheckRes {
        healthy: boolean;
        processRunning: boolean;
        portListening: boolean;
        target: string;
        statusCode: number;
        latencyMs: number;
        message: string;
    }

    export interface JavaAppLogRes {
        source: string;
        path: string;
        content: string;
    }
}
