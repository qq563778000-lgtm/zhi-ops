export namespace HostNginx {
    export interface Overview {
        installed: boolean;
        running: boolean;
        autoStart: boolean;
        serviceExist: boolean;
        serviceName: string;
        version: string;
        binaryPath: string;
        confPath: string;
        confDDir: string;
        logDir: string;
        pidPath: string;
        statusURL: string;
        masterPID: number;
        listenPorts: string[];
        compiledArgs: string;
        openRestyDetected: boolean;
        openRestyStatus: string;
        configTestOK: boolean;
        configTestOutput: string;
        activeConnections?: number;
        requestsTotal?: number;
        stubStatusRaw?: string;
        detectedCandidates: string[];
        siteDirs?: string[];
        inlineServerCount?: number;
    }

    export interface ProfileReq {
        binaryPath?: string;
        confPath?: string;
        confDDir?: string;
        logDir?: string;
        serviceName?: string;
        pidPath?: string;
        statusURL?: string;
    }

    export interface InstallReq {
        method: 'pkg' | 'adopt';
        binaryPath?: string;
        confPath?: string;
        confDDir?: string;
        logDir?: string;
        serviceName?: string;
        createUnit?: boolean;
        autoStart?: boolean;
        taskID?: string;
    }

    export interface OperateRes {
        success: boolean;
        output: string;
    }

    export interface PerfConfig {
        workerProcesses: string;
        workerConnections: number;
        keepaliveTimeout: string;
        clientMaxBodySize: string;
        serverTokens: string;
        gzip: string;
        gzipCompLevel: number;
        gzipMinLength: string;
        proxyConnectTimeout: string;
        proxySendTimeout: string;
        proxyReadTimeout: string;
    }

    export interface UpstreamServer {
        address: string;
        weight: number;
        backup: boolean;
    }

    export interface SiteItem {
        fileName: string;
        filePath: string;
        sourceDir?: string;
        isSymlink?: boolean;
        linkTarget?: string;
        enabled: boolean;
        serverNames: string[];
        listen: string[];
        proxyPass: string[];
        root: string;
        sslEnabled: boolean;
        content: string;
        updatedAt: string;
    }

    export interface SiteSaveReq {
        fileName: string;
        filePath?: string;
        mode: 'proxy' | 'static' | 'raw';
        serverName?: string;
        listenPort?: number;
        enableSSL?: boolean;
        sslPort?: number;
        sslCertPath?: string;
        sslKeyPath?: string;
        websiteSSLID?: number;
        forceHTTPS?: boolean;
        proxyTarget?: string;
        javaAppID?: number;
        upstreamName?: string;
        loadBalance?: '' | 'least_conn' | 'ip_hash';
        upstreamServers?: UpstreamServer[];
        rootDir?: string;
        indexFiles?: string;
        tryFilesSPA?: boolean;
        enableWebSocket?: boolean;
        clientMaxBodySize?: string;
        gzip?: boolean;
        accessLog?: string;
        errorLog?: string;
        customDirectives?: string;
        rawContent?: string;
        enable: boolean;
        reload: boolean;
    }

    export interface SnapshotItem {
        snapshotID: string;
        createdAt: string;
        note: string;
        fileCount: number;
        size: number;
    }

    export interface LogRes {
        path: string;
        content: string;
    }
}
