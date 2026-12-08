import type { RouteLocationNormalizedLoaded } from 'vue-router';

export const OS_WINDOW_QUERY = 'osWindow';
export const OS_EMBEDDED_SESSION_KEY = 'zhi_os_embedded_window';

export const OS_MSG = {
    OPEN_SPOTLIGHT: 'zhi-os:open-spotlight',
    OPEN_TASK: 'zhi-os:open-task',
    ROUTE_CHANGE: 'zhi-os:route-change',
    SYNC_THEME: 'zhi-os:sync-theme',
    NODE_CHANGED: 'zhi-os:node-changed',
    AUTH_EXPIRED: 'zhi-os:auth-expired',
    SYNC_ECOSYSTEM: 'zhi-os:sync-ecosystem',
    OPEN_CUSTOM_APP: 'zhi-os:open-custom-app',
} as const;

export function isOsEmbeddedWindow(route?: RouteLocationNormalizedLoaded): boolean {
    if (typeof window === 'undefined') {
        return false;
    }
    const queryMatch =
        route?.query?.[OS_WINDOW_QUERY] === '1' ||
        new URLSearchParams(window.location.search).get(OS_WINDOW_QUERY) === '1';

    if (queryMatch && window.self !== window.top) {
        try {
            window.sessionStorage.setItem(OS_EMBEDDED_SESSION_KEY, '1');
        } catch {}
        return true;
    }

    if (window.self !== window.top) {
        try {
            return window.sessionStorage.getItem(OS_EMBEDDED_SESSION_KEY) === '1';
        } catch {
            return queryMatch;
        }
    }
    return false;
}

export function appendOsWindowQuery(rawPath: string): string {
    if (!rawPath || /^https?:\/\//i.test(rawPath)) {
        return rawPath;
    }
    try {
        const url = new URL(rawPath, 'http://zhiops.local');
        url.searchParams.set(OS_WINDOW_QUERY, '1');
        return `${url.pathname}${url.search}${url.hash}`;
    } catch {
        const sep = rawPath.includes('?') ? '&' : '?';
        return `${rawPath}${sep}${OS_WINDOW_QUERY}=1`;
    }
}

export function stripOsWindowQuery(rawPath: string): string {
    if (!rawPath || /^https?:\/\//i.test(rawPath)) {
        return rawPath;
    }
    try {
        const url = new URL(rawPath, 'http://zhiops.local');
        url.searchParams.delete(OS_WINDOW_QUERY);
        return `${url.pathname}${url.search}${url.hash}`;
    } catch {
        return rawPath.replace(/([?&])osWindow=1(&|$)/, (_, p1, p2) => (p2 === '&' ? p1 : '')).replace(/[?&]$/, '');
    }
}
