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
            <template v-if="iconKey === 'monitor'">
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
            <template v-else-if="iconKey === 'firewall'">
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
            <template v-else-if="iconKey === 'toolbox'">
                <path
                    d="M14.7 6.3a4 4 0 0 0-5.4 5.4l-4.8 4.8a1.6 1.6 0 0 0 2.3 2.3l4.8-4.8a4 4 0 0 0 5.4-5.4l-2.3 2.3-2.3-2.3 2.3-2.3Z"
                />
            </template>
            <template v-else-if="iconKey === 'logs'">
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
        width: 58px;
        height: 58px;
        .os-squircle-svg {
            width: 30px;
            height: 30px;
        }
    }
    &.is-xl {
        width: 68px;
        height: 68px;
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
.theme-databases {
    background: linear-gradient(145deg, #8b5cf6 0%, #6d28d9 100%);
}
.theme-terminal {
    background: linear-gradient(145deg, #334155 0%, #0f172a 100%);
}
.theme-cronjobs {
    background: linear-gradient(145deg, #f59e0b 0%, #d97706 100%);
}
.theme-firewall {
    background: linear-gradient(145deg, #ef4444 0%, #b91c1c 100%);
}
.theme-disk {
    background: linear-gradient(145deg, #64748b 0%, #334155 100%);
}
.theme-ai {
    background: linear-gradient(145deg, #a855f7 0%, #7e22ce 100%);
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
</style>
