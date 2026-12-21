import http from '@/api';
import type { EcosystemCategory } from '@/views/ecosystem/catalog';

export interface EcosystemSuiteDTO {
    key: string;
    name: string;
    category: Exclude<EcosystemCategory, 'all'>;
    iconKey: string;
    defaultPort: number;
    openInNewTab?: boolean;
    tags: string[];
    summary: string;
    repoUrl: string;
    composeYaml: string;
    envTemplate: string;
    origin?: 'custom' | 'remote';
    sourceName?: string;
}

export interface EcosystemSourceDTO {
    id?: string;
    name: string;
    url: string;
    enabled: boolean;
    lastSyncAt?: string;
    lastError?: string;
    suiteCount?: number;
}

export interface EcosystemCatalogRes {
    customSuites: EcosystemSuiteDTO[];
    remoteSuites: EcosystemSuiteDTO[];
    sources: EcosystemSourceDTO[];
}

export const getEcosystemCatalog = (sync = false) => {
    return http.get<EcosystemCatalogRes>(`/core/ecosystem/catalog${sync ? '?sync=1' : ''}`);
};

export const saveEcosystemCustomSuite = (req: EcosystemSuiteDTO) => {
    return http.post('/core/ecosystem/suites', req);
};

export const deleteEcosystemCustomSuite = (key: string) => {
    return http.post('/core/ecosystem/suites/del', { key });
};

export const saveEcosystemRemoteSource = (req: EcosystemSourceDTO) => {
    return http.post('/core/ecosystem/sources', req);
};

export const deleteEcosystemRemoteSource = (id: string) => {
    return http.post('/core/ecosystem/sources/del', { key: id });
};
