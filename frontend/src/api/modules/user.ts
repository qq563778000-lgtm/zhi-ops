import http from '@/api';
import { ResPage } from '../interface';
import { UserMgr } from '../interface/user';

export const searchUsers = (params: UserMgr.SearchReq) => {
    return http.post<ResPage<UserMgr.UserInfo>>('/core/users/search', params);
};

export const createUser = (params: UserMgr.UserCreateReq) => {
    return http.post<UserMgr.UserInfo>('/core/users', params);
};

export const updateUser = (params: UserMgr.UserUpdateReq) => {
    return http.put('/core/users', params);
};

export const deleteUsers = (ids: number[]) => {
    return http.post('/core/users/del', { ids });
};

export const resetUserPassword = (id: number, password: string) => {
    return http.post('/core/users/reset-password', { id, password });
};

export const updateUserStatus = (id: number, status: UserMgr.UserStatus) => {
    return http.post('/core/users/status', { id, status });
};

export const getUserRolesMeta = () => {
    return http.get<UserMgr.RolesMetaRes>('/core/users/roles');
};

export const listSSOProviders = () => {
    return http.get<UserMgr.SSOProviderInfo[]>('/core/users/sso');
};

export const saveSSOProvider = (params: UserMgr.SSOProviderSaveReq) => {
    return http.post('/core/users/sso', params);
};
