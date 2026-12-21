import http from '@/api';
import { ResPage } from '../interface';
import { NodeMgr } from '../interface/node';
import { TimeoutEnum } from '@/enums/http-enum';

export const searchNodes = (params: NodeMgr.SearchReq) => {
    return http.post<ResPage<NodeMgr.NodeInfo>>(`/core/nodes/search`, params);
};

export const createNode = (params: NodeMgr.NodeCreate) => {
    return http.post<NodeMgr.NodeInfo>(`/core/nodes`, params, TimeoutEnum.T_60S);
};

export const updateNode = (params: NodeMgr.NodeUpdate) => {
    return http.put<NodeMgr.NodeInfo>(`/core/nodes`, params, TimeoutEnum.T_60S);
};

export const deleteNodes = (ids: number[]) => {
    return http.post(`/core/nodes/del`, { ids });
};

export const testNodeConnection = (params: NodeMgr.NodeTestReq) => {
    return http.post<NodeMgr.NodeTestRes>(`/core/nodes/test`, params, TimeoutEnum.T_60S);
};

export const checkNodesHealth = (ids: number[]) => {
    return http.post(`/core/nodes/check`, { ids }, TimeoutEnum.T_60S);
};

export const toggleNodeFavorite = (id: number, isFavorite: boolean) => {
    return http.post(`/core/nodes/favorite`, { id, isFavorite });
};

export const getNodeInstallScript = (params: NodeMgr.NodeInstallScriptReq) => {
    return http.post<NodeMgr.NodeInstallScriptRes>(`/core/nodes/install-script`, params);
};

export const getClusterOverview = () => {
    return http.get<NodeMgr.ClusterOverviewRes>(`/core/nodes/overview`, {}, { timeout: TimeoutEnum.T_60S });
};

export const getNodeMetricHistory = (params: NodeMgr.NodeMetricHistoryReq) => {
    return http.post<NodeMgr.NodeMetricHistoryRes>(`/core/nodes/metrics/history`, params);
};

export const triggerNodeMonitorCollect = () => {
    return http.post<NodeMgr.ClusterOverviewRes>(`/core/nodes/monitor/trigger`, {}, TimeoutEnum.T_60S);
};

export const getNodeMonitorConfig = () => {
    return http.get<NodeMgr.NodeMonitorConfig>(`/core/nodes/monitor/config`);
};

export const updateNodeMonitorConfig = (params: NodeMgr.NodeMonitorConfig) => {
    return http.post(`/core/nodes/monitor/config`, params);
};

export const listNodeAlertChannels = () => {
    return http.get<NodeMgr.NodeAlertChannelInfo[]>(`/core/nodes/alerts/channels`);
};

export const createNodeAlertChannel = (params: NodeMgr.NodeAlertChannelCreate) => {
    return http.post<NodeMgr.NodeAlertChannelInfo>(`/core/nodes/alerts/channels`, params);
};

export const updateNodeAlertChannel = (params: NodeMgr.NodeAlertChannelUpdate) => {
    return http.put(`/core/nodes/alerts/channels`, params);
};

export const deleteNodeAlertChannels = (ids: number[]) => {
    return http.post(`/core/nodes/alerts/channels/del`, { ids });
};

export const testNodeAlertChannel = (params: NodeMgr.NodeAlertChannelTestReq) => {
    return http.post(`/core/nodes/alerts/channels/test`, params, TimeoutEnum.T_60S);
};

export const searchNodeAlertEvents = (params: NodeMgr.NodeAlertEventSearch) => {
    return http.post<ResPage<NodeMgr.NodeAlertEventInfo>>(`/core/nodes/alerts/events/search`, params);
};

export const ackNodeAlertEvents = (ids: number[] = []) => {
    return http.post(`/core/nodes/alerts/events/ack`, { ids });
};

export const cleanNodeAlertEvents = () => {
    return http.post(`/core/nodes/alerts/events/clean`);
};

export const getNodesUpgradeStatus = (ids: number[] = []) => {
    return http.post<NodeMgr.RemoteNodeUpgradeStatus[]>(`/core/nodes/upgrade/status`, { ids }, TimeoutEnum.T_60S);
};

export const batchUpgradeNodes = (params: NodeMgr.BatchUpgradeNodesReq) => {
    return http.post<NodeMgr.BatchUpgradeNodesRes>(`/core/nodes/upgrade/batch`, params, TimeoutEnum.T_60S);
};

export const rollbackRemoteNode = (params: NodeMgr.RemoteRollbackNodeReq) => {
    return http.post(`/core/nodes/upgrade/rollback`, params, TimeoutEnum.T_60S);
};

export const batchExecNodes = (params: NodeMgr.BatchExecNodesReq) => {
    return http.post<NodeMgr.BatchExecNodesRes>(`/core/nodes/exec/batch`, params, TimeoutEnum.T_10M);
};
