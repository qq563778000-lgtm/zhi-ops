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
