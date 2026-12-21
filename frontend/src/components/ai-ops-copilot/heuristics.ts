export type CopilotScene = 'java_log' | 'nginx_config' | 'nginx_log' | 'cluster_alert';

export interface QuickFinding {
    severity: 'critical' | 'warning' | 'info';
    title: string;
    advice: string;
}

export function runLocalHeuristicDiagnosis(scene: CopilotScene, rawContext: string): QuickFinding[] {
    const text = rawContext || '';
    const lower = text.toLowerCase();
    const findings: QuickFinding[] = [];

    if (scene === 'java_log') {
        if (lower.includes('outofmemoryerror') || lower.includes('java heap space')) {
            findings.push({
                severity: 'critical',
                title: 'JVM 堆内存溢出 (OutOfMemoryError)',
                advice: '检查 -Xmx 堆上限并开启 -XX:+HeapDumpOnOutOfMemoryError，使用 jmap/MAT 定位大对象或缓存泄漏。',
            });
        }
        if (lower.includes('address already in use') || lower.includes('port') && lower.includes('already in use')) {
            findings.push({
                severity: 'critical',
                title: '监听端口冲突 (Address already in use)',
                advice: '执行 ss -tlnp | grep <端口> 检查旧进程或残留僵尸实例，确认无多实例争抢同一端口。',
            });
        }
        if (lower.includes('connection refused') || lower.includes('communications link failure')) {
            findings.push({
                severity: 'warning',
                title: '下游依赖连接失败 (DB / Redis / RPC)',
                advice: '核查数据库或中间件服务状态、安全组/防火墙白名单及 application.yml 中的连接地址与超时参数。',
            });
        }
        if (lower.includes('classnotfoundexception') || lower.includes('noclassdeffounderror')) {
            findings.push({
                severity: 'critical',
                title: '类加载或依赖包缺失',
                advice: '检查构建产物是否为完整 fat-jar，并核对当前应用绑定的 JDK 版本是否与编译目标版本一致。',
            });
        }
    }

    if (scene === 'nginx_config') {
        if (!lower.includes('server_tokens off')) {
            findings.push({
                severity: 'info',
                title: '建议隐藏 Nginx 版本号',
                advice: '在 http 块添加 server_tokens off; 避免响应头暴露服务端版本信息。',
            });
        }
        if (lower.includes('tlsv1 ') || lower.includes('tlsv1.1')) {
            findings.push({
                severity: 'warning',
                title: '检测到不安全的旧版 TLS 协议 (TLSv1 / TLSv1.1)',
                advice: '建议将 ssl_protocols 收敛为 TLSv1.2 TLSv1.3; 以满足现代安全合规要求。',
            });
        }
        if (lower.includes('proxy_pass') && !lower.includes('proxy_read_timeout')) {
            findings.push({
                severity: 'info',
                title: '反向代理未显式配置超时参数',
                advice: '建议根据后端业务耗时显式设置 proxy_connect_timeout 与 proxy_read_timeout，避免默认 60s 导致偶发 504。',
            });
        }
        if (!lower.includes('client_max_body_size')) {
            findings.push({
                severity: 'info',
                title: '未设置请求体大小上限 (client_max_body_size)',
                advice: '默认 1m 容易导致文件上传返回 413 Request Entity Too Large，按需显式配置。',
            });
        }
    }

    if (scene === 'nginx_log') {
        if (lower.includes('502') || lower.includes('connection refused) while connecting to upstream')) {
            findings.push({
                severity: 'critical',
                title: '上游服务不可达 (502 Bad Gateway)',
                advice: '检查 Upstream 后端应用（如 Java/PHP/Node 进程）是否存活、监听端口是否一致，以及 SELinux/防火墙放行状态。',
            });
        }
        if (lower.includes('504') || lower.includes('upstream timed out')) {
            findings.push({
                severity: 'warning',
                title: '上游响应超时 (504 Gateway Timeout)',
                advice: '排查后端慢 SQL、GC 停顿或外部接口阻塞，必要时适当调大 proxy_read_timeout。',
            });
        }
        if (lower.includes('permission denied')) {
            findings.push({
                severity: 'warning',
                title: '静态文件或上游 Socket 权限不足',
                advice: '检查 Nginx worker 运行用户对静态资源目录或 unix socket 的读/执行权限。',
            });
        }
        if (lower.includes('too many open files')) {
            findings.push({
                severity: 'critical',
                title: '文件描述符耗尽 (Too many open files)',
                advice: '提高 worker_rlimit_nofile 及系统 systemd LimitNOFILE 上限后重载 Nginx。',
            });
        }
    }

    if (scene === 'cluster_alert') {
        if (lower.includes('offline') || lower.includes('不可达')) {
            findings.push({
                severity: 'critical',
                title: '受控节点失联排查优先级',
                advice: '依次检查：1) 目标主机是否宕机/网络可达；2) systemctl status zhiops-agent；3) 9999 防火墙与证书指纹是否变更。',
            });
        }
        if (lower.includes('cpu')) {
            findings.push({
                severity: 'warning',
                title: 'CPU 持续高位排查',
                advice: '使用 top -H / ps aux --sort=-%cpu 定位热点线程；若为 Java 进程建议抓取 jstack 排查死循环或频繁 Full GC。',
            });
        }
        if (lower.includes('memory') || lower.includes('内存')) {
            findings.push({
                severity: 'warning',
                title: '内存使用率逼近阈值',
                advice: '执行 free -h 与 ps aux --sort=-%mem 检查内存大户及 dmesg 是否出现 OOM Killer 击杀记录。',
            });
        }
        if (lower.includes('disk') || lower.includes('磁盘')) {
            findings.push({
                severity: 'warning',
                title: '磁盘空间告急',
                advice: '执行 du -sh /* 排查大日志或 Docker 悬空镜像（docker system df），必要时清理旧备份并开启日志轮转。',
            });
        }
    }

    return findings;
}

export function buildCopilotPrompt(scene: CopilotScene, title: string, contextText: string): string {
    const trimmed = contextText.length > 14000 ? contextText.slice(-14000) : contextText;
    const rolePromptMap: Record<CopilotScene, string> = {
        java_log:
            '你是资深 Java 生产运维与 JVM 排障专家。请基于以下应用日志给出：1) 核心根因分析；2) 关键异常行解读；3) 立即止血与长期优化建议（含可直接参考的排查命令或 JVM 参数）。请使用清晰的中文 Markdown 输出。',
        nginx_config:
            '你是资深 Nginx 架构与安全审查专家。请对以下宿主机 Nginx 配置进行全面审查，按【高危/安全隐患】【性能优化建议】【语法与最佳实践】三部分输出中文 Markdown 报告，并给出可直接替换的配置片段。',
        nginx_log:
            '你是资深 Web 网关与 Nginx 排障专家。请分析以下宿主机 Nginx 日志中的错误与异常请求，输出：1) 主要故障模式（502/504/4xx/权限/连接数等）；2) 根因定位步骤；3) 针对性的 Nginx 或上游修复建议。请使用中文 Markdown 输出。',
        cluster_alert:
            '你是资深 Linux 集群 SRE 专家。请针对以下多节点集群告警事件，输出标准化的应急排查 SOP：1) 最可能的根因排序；2) 逐条可执行的 Linux 排查命令；3) 修复与防复发建议。请使用中文 Markdown 输出。',
    };
    return `${rolePromptMap[scene]}\n\n### 诊断对象\n${title}\n\n### 现场上下文\n\`\`\`\n${trimmed}\n\`\`\``;
}
