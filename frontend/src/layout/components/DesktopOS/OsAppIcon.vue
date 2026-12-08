<template>
    <div class="os-squircle" :class="[sizeClass, `theme-${iconKey}`]" :style="customStyle">
        <img
            v-if="remoteIcon && !imgFailed"
            :src="remoteIcon"
            class="os-squircle-img"
            alt=""
            @error="imgFailed = true"
        />
        <svg
            v-else
            class="os-squircle-svg"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.85"
            stroke-linecap="round"
            stroke-linejoin="round"
            aria-hidden="true"
        >
            <template v-if="iconKey === 'ecosystem'">
                <path d="M12 3 4.5 7.2v9.6L12 21l7.5-4.2V7.2L12 3Z" />
                <path d="M12 12 4.5 7.2M12 12l7.5-4.8M12 12v9" />
            </template>
            <template v-else-if="iconKey === 'monitor'">
                <path d="M3 12h4l2.5-6 4 12 2.5-6H21" />
                <circle cx="19" cy="6" r="1.4" fill="currentColor" stroke="none" />
            </template>
            <template v-else-if="iconKey === 'files'">
                <path d="M3 7a2 2 0 0 1 2-2h4.2l1.8 2H19a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7Z" />
                <path d="M3 10.5h18" opacity="0.55" />
            </template>
            <template v-else-if="iconKey === 'appstore'">
                <rect x="3.5" y="3.5" width="7" height="7" rx="2" />
                <rect x="13.5" y="3.5" width="7" height="7" rx="2" />
                <rect x="3.5" y="13.5" width="7" height="7" rx="2" />
                <path d="M17 13.5v7M13.5 17h7" />
            </template>
            <template v-else-if="iconKey === 'containers'">
                <path d="M4 13.5h16l-1.3 4.2a2.2 2.2 0 0 1-2.1 1.5H7.4a2.2 2.2 0 0 1-2.1-1.5L4 13.5Z" />
                <rect x="5.5" y="9" width="3.5" height="3.2" rx="0.6" />
                <rect x="10.25" y="9" width="3.5" height="3.2" rx="0.6" />
                <rect x="15" y="9" width="3.5" height="3.2" rx="0.6" />
                <rect x="10.25" y="4.8" width="3.5" height="3.2" rx="0.6" />
            </template>
            <template v-else-if="iconKey === 'websites'">
                <circle cx="12" cy="12" r="8.5" />
                <path d="M3.8 12h16.4" />
                <path d="M12 3.5c2.4 2.5 3.6 5.4 3.6 8.5s-1.2 6-3.6 8.5c-2.4-2.5-3.6-5.4-3.6-8.5S9.6 6 12 3.5Z" />
            </template>
            <template v-else-if="iconKey === 'java'">
                <path d="M5.5 11.5h10v3.8a4.2 4.2 0 0 1-4.2 4.2H9.7a4.2 4.2 0 0 1-4.2-4.2v-3.8Z" />
                <path d="M15.5 12.2h1.7a2.1 2.1 0 0 1 0 4.2h-1.7" />
                <path d="M8.5 7.5c0-1.2 1.2-1.8 1.2-3M12 7.5c0-1.2 1.2-1.8 1.2-3" />
                <path d="M5 20.5h11.5" />
            </template>
            <template v-else-if="iconKey === 'nginx'">
                <path d="M12 3.2 19.5 7.5v9L12 20.8 4.5 16.5v-9L12 3.2Z" />
                <path d="M9 15.5v-7l6 7v-7" />
            </template>
            <template v-else-if="iconKey === 'databases'">
                <ellipse cx="12" cy="6.2" rx="7.2" ry="2.7" />
                <path d="M4.8 6.2v5.8c0 1.5 3.2 2.7 7.2 2.7s7.2-1.2 7.2-2.7V6.2" />
                <path d="M4.8 12v5.8c0 1.5 3.2 2.7 7.2 2.7s7.2-1.2 7.2-2.7V12" />
            </template>
            <template v-else-if="iconKey === 'terminal'">
                <rect x="3" y="4.5" width="18" height="15" rx="2.6" />
                <path d="m7.5 9.5 3 2.5-3 2.5" />
                <path d="M12.5 14.5h4" />
            </template>
            <template v-else-if="iconKey === 'cronjobs'">
                <circle cx="12" cy="12.5" r="7.5" />
                <path d="M12 8.2v4.3l3 1.8" />
                <path d="M9.5 2.8h5" />
            </template>
            <template v-else-if="iconKey === 'firewall' || iconKey === 'security'">
                <path d="M12 3.2 4.8 6.2v5.4c0 4.6 3.1 8.1 7.2 9.2 4.1-1.1 7.2-4.6 7.2-9.2V6.2L12 3.2Z" />
                <path d="m9.2 12.1 2 2 3.8-4" />
            </template>
            <template v-else-if="iconKey === 'disk'">
                <rect x="4" y="4" width="16" height="16" rx="3" />
                <circle cx="12" cy="11" r="4" />
                <circle cx="12" cy="11" r="1.1" fill="currentColor" stroke="none" />
                <path d="M7.5 17h9" />
            </template>
            <template v-else-if="iconKey === 'ai'">
                <path d="M12 3.5 14.2 9.2 20 11.5l-5.8 2.3L12 19.5l-2.2-5.7L4 11.5l5.8-2.3L12 3.5Z" />
                <circle cx="18.2" cy="5.5" r="1.2" fill="currentColor" stroke="none" />
            </template>
            <template v-else-if="iconKey === 'ollama' || iconKey === 'open-webui'">
                <path d="M5 10.5a7 7 0 0 1 14 0v4.2a3.3 3.3 0 0 1-3.3 3.3H8.3A3.3 3.3 0 0 1 5 14.7v-4.2Z" />
                <circle cx="9.5" cy="12" r="1" fill="currentColor" stroke="none" />
                <circle cx="14.5" cy="12" r="1" fill="currentColor" stroke="none" />
                <path d="M9.5 15.2c1.4.8 3.6.8 5 0" />
            </template>
            <template v-else-if="iconKey === 'gpu'">
                <rect x="4.5" y="6" width="15" height="12" rx="2.2" />
                <circle cx="10" cy="12" r="2.6" />
                <path d="M15 9.5v5M17.2 10.5v3" />
            </template>
            <template v-else-if="iconKey === 'mcp'">
                <circle cx="7" cy="7" r="2.2" />
                <circle cx="17" cy="7" r="2.2" />
                <circle cx="12" cy="17" r="2.2" />
                <path d="m8.8 8.3 2.3 6.5M15.2 8.3l-2.3 6.5M9.2 7h5.6" />
            </template>
            <template v-else-if="iconKey === 'process' || iconKey === 'supervisor'">
                <rect x="3.5" y="5" width="7" height="5" rx="1.4" />
                <rect x="13.5" y="5" width="7" height="5" rx="1.4" />
                <rect x="8.5" y="14" width="7" height="5" rx="1.4" />
                <path d="M7 10v2h10v-2M12 12v2" />
            </template>
            <template v-else-if="iconKey === 'network' || iconKey === 'lucky'">
                <circle cx="12" cy="5.5" r="2" />
                <circle cx="6" cy="17.5" r="2" />
                <circle cx="18" cy="17.5" r="2" />
                <path d="M12 7.5v4.5m0 0-5 3.6m5-3.6 5 3.6" />
            </template>
            <template v-else-if="iconKey === 'ssh'">
                <rect x="3.5" y="5" width="17" height="14" rx="2.5" />
                <path d="M8.5 11.5a2 2 0 1 1 0-4 2 2 0 0 1 0 4Zm0 0 4.5 4.5M14 14l2-2" />
            </template>
            <template v-else-if="iconKey === 'ssl'">
                <rect x="5" y="10.5" width="14" height="9.5" rx="2.2" />
                <path d="M8 10.5V7.8a4 4 0 0 1 8 0v2.7" />
                <circle cx="12" cy="15" r="1.2" fill="currentColor" stroke="none" />
            </template>
            <template v-else-if="iconKey === 'toolbox'">
                <path
                    d="M14.7 6.3a4 4 0 0 0-5.4 5.4l-4.8 4.8a1.6 1.6 0 0 0 2.3 2.3l4.8-4.8a4 4 0 0 0 5.4-5.4l-2.3 2.3-2.3-2.3 2.3-2.3Z"
                />
            </template>
            <template v-else-if="iconKey === 'logs' || iconKey === 'memos'">
                <rect x="5" y="3.5" width="14" height="17" rx="2.2" />
                <path d="M8.5 8.5h7M8.5 12h7M8.5 15.5h4.5" />
            </template>
            <template v-else-if="iconKey === 'settings'">
                <circle cx="12" cy="12" r="3" />
                <path
                    d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09a1.65 1.65 0 0 0-1-1.51 1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09a1.65 1.65 0 0 0 1.51-1 1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9c.26.6.85 1 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1Z"
                />
            </template>
            <template v-else-if="iconKey === 'vm' || iconKey === 'nodes'">
                <rect x="3.5" y="4.5" width="17" height="6" rx="1.6" />
                <rect x="3.5" y="13.5" width="17" height="6" rx="1.6" />
                <circle cx="7" cy="7.5" r="0.9" fill="currentColor" stroke="none" />
                <circle cx="7" cy="16.5" r="0.9" fill="currentColor" stroke="none" />
            </template>
            <template v-else-if="iconKey === 'launchpad'">
                <circle cx="6.5" cy="6.5" r="1.6" fill="currentColor" stroke="none" />
                <circle cx="12" cy="6.5" r="1.6" fill="currentColor" stroke="none" />
                <circle cx="17.5" cy="6.5" r="1.6" fill="currentColor" stroke="none" />
                <circle cx="6.5" cy="12" r="1.6" fill="currentColor" stroke="none" />
                <circle cx="12" cy="12" r="1.6" fill="currentColor" stroke="none" />
                <circle cx="17.5" cy="12" r="1.6" fill="currentColor" stroke="none" />
                <circle cx="6.5" cy="17.5" r="1.6" fill="currentColor" stroke="none" />
                <circle cx="12" cy="17.5" r="1.6" fill="currentColor" stroke="none" />
                <circle cx="17.5" cy="17.5" r="1.6" fill="currentColor" stroke="none" />
            </template>
            <template v-else-if="iconKey === 'desktop'">
                <rect x="3" y="4.5" width="18" height="13" rx="2.4" />
                <path d="M8.5 20h7M12 17.5V20" />
                <path d="M6.5 9h5v4h-5z" opacity="0.6" />
            </template>
            <!-- Ecosystem App Icons -->
            <template v-else-if="iconKey === 'jellyfin'">
                <polygon points="8,5.5 18.5,12 8,18.5" />
            </template>
            <template v-else-if="iconKey === 'navidrome'">
                <circle cx="9" cy="16.5" r="2.5" />
                <circle cx="17" cy="14.5" r="2.5" />
                <path d="M11.5 16.5V6.5l8-1.5v9.5" />
            </template>
            <template v-else-if="iconKey === 'qbittorrent'">
                <path d="M12 4.5v10m0 0-3.8-3.8M12 14.5l3.8-3.8" />
                <path d="M5 17.5h14" />
            </template>
            <template v-else-if="iconKey === 'openlist' || iconKey === 'nextcloud'">
                <path d="M7.5 17.5h9.5a3.5 3.5 0 0 0 .5-6.95A5.2 5.2 0 0 0 7.4 9.3 3.8 3.8 0 0 0 7.5 17.5Z" />
            </template>
            <template v-else-if="iconKey === 'immich'">
                <rect x="4" y="5" width="16" height="14" rx="2.4" />
                <circle cx="9" cy="9.5" r="1.3" fill="currentColor" stroke="none" />
                <path d="m6.5 16.5 4-4.2 3 3 2.5-2.3 2.5 3.5" />
            </template>
            <template v-else-if="iconKey === 'syncthing'">
                <path d="M18.5 12a6.5 6.5 0 0 1-11.2 4.5M5.5 12a6.5 6.5 0 0 1 11.2-4.5" />
                <path d="M16.5 5v3.2h3.2M4.3 15.8h3.2V19" />
            </template>
            <template v-else-if="iconKey === 'filebrowser'">
                <path d="M4 6.5a2 2 0 0 1 2-2h4l1.5 2H18a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2v-11Z" />
                <circle cx="11.5" cy="12.5" r="2.2" />
                <path d="m13.2 14.2 1.8 1.8" />
            </template>
            <template v-else-if="iconKey === 'gitea'">
                <circle cx="7" cy="6.5" r="2" />
                <circle cx="7" cy="17.5" r="2" />
                <circle cx="17" cy="9.5" r="2" />
                <path d="M7 8.5v7M9 17c4 0 8-2 8-5.5" />
            </template>
            <template v-else-if="iconKey === 'code-server'">
                <path d="m8.5 8-4.5 4 4.5 4M15.5 8l4.5 4-4.5 4M13 6.5l-2 11" />
            </template>
            <template v-else-if="iconKey === 'vaultwarden'">
                <rect x="4.5" y="10" width="15" height="10" rx="2.4" />
                <path d="M8 10V7.5a4 4 0 0 1 8 0V10" />
                <path d="M12 14v2.5" />
            </template>
            <template v-else-if="iconKey === 'home-assistant'">
                <path d="M4 11.5 12 4.5l8 7" />
                <path d="M6.5 9.8V19h11V9.8" />
                <path d="M10.5 19v-4.5h3V19" />
            </template>
            <template v-else-if="iconKey === 'uptime-kuma'">
                <path d="M3.5 13h3.8l2.2-5 3.2 8 2.2-4.5h5.6" />
                <circle cx="19" cy="7" r="1.5" fill="currentColor" stroke="none" />
            </template>
            <template v-else-if="iconKey === 'dozzle'">
                <rect x="4" y="5" width="16" height="14" rx="2" />
                <path d="M7.5 9.5h9M7.5 13h6M7.5 16h4" />
            </template>
            <template v-else-if="iconKey === 'adguardhome'">
                <path d="M12 3.5 5 6.8v4.8c0 4.6 2.9 7.8 7 8.9 4.1-1.1 7-4.3 7-8.9V6.8L12 3.5Z" />
                <path d="M9.5 12h5M12 9.5v5" />
            </template>
            <template v-else-if="iconKey === 'webapp-custom'">
                <rect x="3.8" y="4.8" width="16.4" height="14.4" rx="2.8" />
                <path d="M3.8 9.2h16.4" />
                <path d="M9.5 14h5M12 11.5v5" />
            </template>
            <template v-else>
                <rect x="4" y="4" width="16" height="16" rx="4" />
                <path d="M9 12h6M12 9v6" />
            </template>
        </svg>
    </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';

const props = withDefaults(
    defineProps<{
        iconKey: string;
        remoteIcon?: string;
        size?: 'xs' | 'sm' | 'md' | 'lg' | 'xl';
    }>(),
    {
        size: 'md',
    },
);

const imgFailed = ref(false);
watch(
    () => props.remoteIcon,
    () => {
        imgFailed.value = false;
    },
);

const sizeClass = computed(() => `is-${props.size}`);
const customStyle = computed(() => {
    if (props.remoteIcon && !imgFailed.value) {
        return {
            background: 'rgba(255, 255, 255, 0.92)',
        };
    }
    return undefined;
});
</script>

<style scoped lang="scss">
.os-squircle {
    position: relative;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    border-radius: 24%;
    color: #ffffff;
    overflow: hidden;
    flex-shrink: 0;
    box-shadow:
        0 8px 18px -4px rgba(2, 6, 23, 0.45),
        inset 0 1px 0 rgba(255, 255, 255, 0.34),
        inset 0 -1px 0 rgba(0, 0, 0, 0.18);
    background: linear-gradient(145deg, #14b8a6 0%, #0f766e 100%);

    &.is-xs {
        width: 18px;
        height: 18px;
        border-radius: 5px;
        box-shadow: none;
        .os-squircle-svg {
            width: 12px;
            height: 12px;
        }
    }
    &.is-sm {
        width: 30px;
        height: 30px;
        border-radius: 8px;
        .os-squircle-svg {
            width: 17px;
            height: 17px;
        }
    }
    &.is-md {
        width: 46px;
        height: 46px;
        .os-squircle-svg {
            width: 24px;
            height: 24px;
        }
    }
    &.is-lg {
        width: 56px;
        height: 56px;
        .os-squircle-svg {
            width: 29px;
            height: 29px;
        }
    }
    &.is-xl {
        width: 66px;
        height: 66px;
        .os-squircle-svg {
            width: 34px;
            height: 34px;
        }
    }

    &::after {
        content: '';
        position: absolute;
        inset: 0;
        background: linear-gradient(180deg, rgba(255, 255, 255, 0.18) 0%, transparent 48%);
        pointer-events: none;
    }
}

.os-squircle-img {
    width: 76%;
    height: 76%;
    object-fit: contain;
    border-radius: 16%;
    position: relative;
    z-index: 1;
}

.os-squircle-svg {
    position: relative;
    z-index: 1;
    filter: drop-shadow(0 1px 2px rgba(0, 0, 0, 0.22));
}

.theme-ecosystem {
    background: linear-gradient(145deg, #06b6d4 0%, #2563eb 100%);
}
.theme-monitor {
    background: linear-gradient(145deg, #10b981 0%, #047857 100%);
}
.theme-files {
    background: linear-gradient(145deg, #38bdf8 0%, #0284c7 100%);
}
.theme-appstore {
    background: linear-gradient(145deg, #2dd4bf 0%, #0d9488 100%);
}
.theme-containers {
    background: linear-gradient(145deg, #2563eb 0%, #1d4ed8 100%);
}
.theme-websites {
    background: linear-gradient(145deg, #06b6d4 0%, #0e7490 100%);
}
.theme-java {
    background: linear-gradient(145deg, #f97316 0%, #c2410c 100%);
}
.theme-nginx {
    background: linear-gradient(145deg, #10b981 0%, #047857 100%);
}
.theme-databases {
    background: linear-gradient(145deg, #8b5cf6 0%, #6d28d9 100%);
}
.theme-terminal {
    background: linear-gradient(145deg, #334155 0%, #0f172a 100%);
}
.theme-cronjobs {
    background: linear-gradient(145deg, #f59e0b 0%, #d97706 100%);
}
.theme-firewall,
.theme-security {
    background: linear-gradient(145deg, #ef4444 0%, #b91c1c 100%);
}
.theme-disk {
    background: linear-gradient(145deg, #64748b 0%, #334155 100%);
}
.theme-ai,
.theme-ollama,
.theme-gpu,
.theme-mcp {
    background: linear-gradient(145deg, #a855f7 0%, #7e22ce 100%);
}
.theme-process,
.theme-supervisor {
    background: linear-gradient(145deg, #14b8a6 0%, #0f766e 100%);
}
.theme-network {
    background: linear-gradient(145deg, #0ea5e9 0%, #0369a1 100%);
}
.theme-ssh {
    background: linear-gradient(145deg, #475569 0%, #1e293b 100%);
}
.theme-ssl {
    background: linear-gradient(145deg, #10b981 0%, #065f46 100%);
}
.theme-toolbox {
    background: linear-gradient(145deg, #f97316 0%, #c2410c 100%);
}
.theme-logs {
    background: linear-gradient(145deg, #14b8a6 0%, #115e59 100%);
}
.theme-settings {
    background: linear-gradient(145deg, #64748b 0%, #1e293b 100%);
}
.theme-vm,
.theme-nodes {
    background: linear-gradient(145deg, #0ea5e9 0%, #0369a1 100%);
}
.theme-launchpad {
    background: linear-gradient(145deg, rgba(255, 255, 255, 0.24) 0%, rgba(148, 163, 184, 0.14) 100%);
    backdrop-filter: blur(12px);
}
.theme-desktop {
    background: linear-gradient(145deg, #0d9488 0%, #115e59 100%);
}
.theme-jellyfin {
    background: linear-gradient(145deg, #6366f1 0%, #7e22ce 100%);
}
.theme-navidrome {
    background: linear-gradient(145deg, #ec4899 0%, #be185d 100%);
}
.theme-qbittorrent {
    background: linear-gradient(145deg, #3b82f6 0%, #1d4ed8 100%);
}
.theme-openlist {
    background: linear-gradient(145deg, #06b6d4 0%, #0284c7 100%);
}
.theme-immich {
    background: linear-gradient(145deg, #f43f5e 0%, #e11d48 100%);
}
.theme-nextcloud {
    background: linear-gradient(145deg, #0284c7 0%, #0369a1 100%);
}
.theme-syncthing {
    background: linear-gradient(145deg, #10b981 0%, #059669 100%);
}
.theme-filebrowser {
    background: linear-gradient(145deg, #f59e0b 0%, #b45309 100%);
}
.theme-gitea {
    background: linear-gradient(145deg, #22c55e 0%, #15803d 100%);
}
.theme-code-server {
    background: linear-gradient(145deg, #0ea5e9 0%, #1e40af 100%);
}
.theme-vaultwarden {
    background: linear-gradient(145deg, #2563eb 0%, #1e3a8a 100%);
}
.theme-memos {
    background: linear-gradient(145deg, #eab308 0%, #ca8a04 100%);
}
.theme-lucky {
    background: linear-gradient(145deg, #f97316 0%, #ea580c 100%);
}
.theme-home-assistant {
    background: linear-gradient(145deg, #0ea5e9 0%, #0284c7 100%);
}
.theme-uptime-kuma {
    background: linear-gradient(145deg, #10b981 0%, #047857 100%);
}
.theme-dozzle {
    background: linear-gradient(145deg, #14b8a6 0%, #0f766e 100%);
}
.theme-open-webui {
    background: linear-gradient(145deg, #8b5cf6 0%, #4c1d95 100%);
}
.theme-adguardhome {
    background: linear-gradient(145deg, #10b981 0%, #065f46 100%);
}
.theme-webapp-custom {
    background: linear-gradient(145deg, #38bdf8 0%, #6366f1 100%);
}
</style>
