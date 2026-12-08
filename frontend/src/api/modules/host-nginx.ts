import http from '@/api';
import { HostNginx } from '../interface/host-nginx';
import { TimeoutEnum } from '@/enums/http-enum';

export const getHostNginxOverview = () => {
    return http.get<HostNginx.Overview>('/host-nginx/overview');
};

export const saveHostNginxProfile = (req: HostNginx.ProfileReq) => {
    return http.post('/host-nginx/profile', req);
};

export const installHostNginx = (req: HostNginx.InstallReq) => {
    return http.post('/host-nginx/install', req, TimeoutEnum.T_5M);
};

export const operateHostNginx = (
    operate: 'start' | 'stop' | 'restart' | 'reload' | 'test' | 'enable' | 'disable',
) => {
    return http.post<HostNginx.OperateRes>('/host-nginx/operate', { operate }, TimeoutEnum.T_3M);
};

export const getHostNginxMainConfig = () => {
    return http.get<string>('/host-nginx/config');
};

export const saveHostNginxMainConfig = (content: string, backup = true, reload = true) => {
    return http.post('/host-nginx/config', { content, backup, reload });
};

export const getHostNginxPerfConfig = () => {
    return http.get<HostNginx.PerfConfig>('/host-nginx/perf');
};

export const saveHostNginxPerfConfig = (req: HostNginx.PerfConfig) => {
    return http.post('/host-nginx/perf', req);
};

export const listHostNginxSites = () => {
    return http.get<HostNginx.SiteItem[]>('/host-nginx/sites');
};

export const previewHostNginxSite = (req: HostNginx.SiteSaveReq) => {
    return http.post<string>('/host-nginx/sites/preview', req);
};

export const saveHostNginxSite = (req: HostNginx.SiteSaveReq) => {
    return http.post('/host-nginx/sites', req);
};

export const enableHostNginxStubStatus = () => {
    return http.post<HostNginx.Overview>('/host-nginx/stub-status/enable', {});
};

export const toggleHostNginxSite = (fileName: string, enable: boolean, filePath?: string) => {
    return http.post('/host-nginx/sites/toggle', { fileName, filePath, enable });
};

export const deleteHostNginxSite = (fileName: string, filePath?: string) => {
    return http.post('/host-nginx/sites/del', { fileName, filePath });
};

export const listHostNginxSnapshots = () => {
    return http.get<HostNginx.SnapshotItem[]>('/host-nginx/snapshots');
};

export const createHostNginxSnapshot = (note: string) => {
    return http.post<HostNginx.SnapshotItem>('/host-nginx/snapshots', { note });
};

export const restoreHostNginxSnapshot = (snapshotID: string) => {
    return http.post('/host-nginx/snapshots/restore', { snapshotID });
};

export const deleteHostNginxSnapshot = (snapshotID: string) => {
    return http.post('/host-nginx/snapshots/del', { snapshotID });
};

export const tailHostNginxLogs = (type: 'access' | 'error' | 'custom', lines = 200, filter = '', path = '') => {
    return http.post<HostNginx.LogRes>('/host-nginx/logs', { type, lines, filter, path });
};
