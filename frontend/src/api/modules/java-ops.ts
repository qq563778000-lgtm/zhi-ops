import http from '@/api';
import { ResPage } from '../interface';
import { JavaOps } from '../interface/java-ops';
import { TimeoutEnum } from '@/enums/http-enum';

// --- JDK Environments & Global Config ---

export const listJavaEnvs = () => {
    return http.get<JavaOps.JavaEnvInfo[]>('/java/envs');
};

export const validateJavaEnv = (jdkPath: string) => {
    return http.post<JavaOps.JavaEnvValidation>('/java/envs/validate', { jdkPath });
};

export const createJavaEnv = (req: JavaOps.JavaEnvCreate) => {
    return http.post<JavaOps.JavaEnvInfo>('/java/envs', req, TimeoutEnum.T_5M);
};

export const updateJavaEnv = (req: JavaOps.JavaEnvUpdate) => {
    return http.post<JavaOps.JavaEnvInfo>('/java/envs/update', req);
};

export const deleteJavaEnv = (id: number) => {
    return http.post('/java/envs/del', { id });
};

export const setDefaultJavaEnv = (id: number) => {
    return http.post('/java/envs/default', { id });
};

export const scanJavaEnvs = () => {
    return http.get<JavaOps.JavaEnvScanItem[]>('/java/envs/scan');
};

export const importScannedJavaEnvs = (items: { name: string; jdkPath: string; isDefault?: boolean; remark?: string }[]) => {
    return http.post<JavaOps.JavaEnvInfo[]>('/java/envs/scan/import', { items });
};

export const installJavaEnv = (req: JavaOps.JavaEnvInstallReq) => {
    return http.post('/java/envs/install', req);
};

export const getJavaGlobalEnv = () => {
    return http.get<JavaOps.JavaGlobalEnvInfo>('/java/envs/global');
};

export const updateJavaGlobalEnv = (req: JavaOps.JavaGlobalEnvUpdateReq) => {
    return http.post<JavaOps.JavaGlobalEnvInfo>('/java/envs/global', req);
};

// --- Java Applications ---

export const searchJavaApps = (req: JavaOps.JavaAppSearch) => {
    return http.post<ResPage<JavaOps.JavaAppInfo>>('/java/apps/search', req);
};

export const listAllJavaApps = () => {
    return http.get<JavaOps.JavaAppInfo[]>('/java/apps/all');
};

export const scanJavaApps = () => {
    return http.get<JavaOps.JavaAppScanItem[]>('/java/apps/scan');
};

export const adoptJavaApp = (req: JavaOps.JavaAppAdoptReq) => {
    return http.post<JavaOps.JavaAppInfo>('/java/apps/adopt', req, TimeoutEnum.T_3M);
};

export const getJavaApp = (id: number) => {
    return http.get<JavaOps.JavaAppInfo>(`/java/apps/${id}`);
};

export const createJavaApp = (req: JavaOps.JavaAppCreate) => {
    return http.post<JavaOps.JavaAppInfo>('/java/apps', req, TimeoutEnum.T_3M);
};

export const updateJavaApp = (req: JavaOps.JavaAppUpdate) => {
    return http.post<JavaOps.JavaAppInfo>('/java/apps/update', req, TimeoutEnum.T_3M);
};

export const deleteJavaApp = (id: number, removeWork = false, removeUnit = false) => {
    return http.post('/java/apps/del', { id, removeWork, removeUnit });
};

export const operateJavaApp = (id: number, operate: 'start' | 'stop' | 'restart' | 'enable' | 'disable') => {
    return http.post('/java/apps/operate', { id, operate }, TimeoutEnum.T_3M);
};

export const batchOperateJavaApps = (ids: number[], operate: 'start' | 'stop' | 'restart' | 'enable' | 'disable') => {
    return http.post('/java/apps/batch-operate', { ids, operate }, TimeoutEnum.T_5M);
};

export const checkJavaAppHealth = (id: number) => {
    return http.get<JavaOps.JavaAppHealthCheckRes>(`/java/apps/${id}/health`);
};

export const switchJavaAppMode = (id: number, deployMode: 'service' | 'traditional', restartAfter = false) => {
    return http.post<JavaOps.JavaAppInfo>('/java/apps/mode', { id, deployMode, restartAfter }, TimeoutEnum.T_3M);
};

export const upgradeJavaApp = (req: JavaOps.JavaAppUpgradeReq) => {
    return http.post<JavaOps.JavaAppInfo>('/java/apps/upgrade', req, TimeoutEnum.T_10M);
};

export const listJavaAppBackups = (id: number) => {
    return http.get<JavaOps.JavaAppBackupInfo[]>(`/java/apps/${id}/backups`);
};

export const rollbackJavaApp = (req: JavaOps.JavaAppRollbackReq) => {
    return http.post<JavaOps.JavaAppInfo>('/java/apps/rollback', req, TimeoutEnum.T_5M);
};

export const deleteJavaAppBackup = (id: number, backupID: string) => {
    return http.post('/java/apps/backup/del', { id, backupID });
};

export const getJavaAppLogs = (id: number, source: 'file' | 'journal' = 'file', lines = 300, filter = '') => {
    return http.post<JavaOps.JavaAppLogRes>('/java/apps/logs', { id, source, lines, filter });
};

export const previewJavaAppScripts = (id: number) => {
    return http.get<JavaOps.JavaAppScriptPreview>(`/java/apps/${id}/preview`);
};

export const getJavaAppPipeline = (id: number) => {
    return http.get<JavaOps.JavaAppPipelineInfo>(`/java/apps/${id}/pipeline`);
};

export const saveJavaAppPipeline = (req: JavaOps.JavaAppPipelineSaveReq) => {
    return http.post<JavaOps.JavaAppPipelineInfo>('/java/apps/pipeline', req);
};

export const rotateJavaAppPipelineToken = (id: number) => {
    return http.post<JavaOps.JavaAppPipelineInfo>(`/java/apps/${id}/pipeline/rotate`);
};

export const triggerJavaAppPipeline = (req: JavaOps.JavaAppPipelineTriggerReq) => {
    return http.post('/java/apps/pipeline/trigger', req, TimeoutEnum.T_10M);
};
