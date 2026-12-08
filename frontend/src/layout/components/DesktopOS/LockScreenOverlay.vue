<template>
    <Teleport to="body">
        <Transition name="os-lock-fade">
            <div v-if="desktopStore.locked" class="os-lockscreen" role="dialog" aria-modal="true">
                <div class="os-lock-bg" :style="backdropStyle" />
                <div class="os-lock-scrim" />

                <div class="os-lock-content">
                    <div class="os-lock-clock font-mono-num">{{ timeStr }}</div>
                    <div class="os-lock-date">{{ dateStr }}</div>

                    <div class="os-lock-user">
                        <div class="os-lock-avatar">{{ userInitial }}</div>
                        <div class="os-lock-name">{{ userName }}</div>
                        <div class="os-lock-node">{{ nodeLabel }}</div>
                    </div>

                    <div class="os-lock-actions">
                        <button type="button" class="os-lock-unlock-btn" @click="desktopStore.unlockScreen()">
                            <el-icon><Unlock /></el-icon>
                            <span>{{ $t('os.unlockDesktop') }}</span>
                        </button>
                        <button type="button" class="os-lock-logout-btn" @click="emit('logout')">
                            {{ $t('header.exitSystem') }}
                        </button>
                    </div>
                </div>
            </div>
        </Transition>
    </Teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue';
import { Unlock } from '@element-plus/icons-vue';
import { DesktopStore } from '@/store/modules/desktop';

const props = defineProps<{
    userName: string;
    nodeLabel: string;
}>();

const emit = defineEmits<{
    (e: 'logout'): void;
}>();

const desktopStore = DesktopStore();
const now = ref(new Date());
let clockTimer: ReturnType<typeof setInterval> | undefined;

const userInitial = computed(() => (props.userName?.trim().charAt(0) || 'A').toUpperCase());

const timeStr = computed(() => {
    const h = String(now.value.getHours()).padStart(2, '0');
    const m = String(now.value.getMinutes()).padStart(2, '0');
    return `${h}:${m}`;
});

const dateStr = computed(() => {
    try {
        return now.value.toLocaleDateString(undefined, {
            weekday: 'long',
            month: 'long',
            day: 'numeric',
        });
    } catch {
        return now.value.toDateString();
    }
});

const backdropStyle = computed(() => {
    if (desktopStore.customWallpaper) {
        return {
            backgroundImage: `url(${desktopStore.customWallpaper})`,
            backgroundSize: 'cover',
            backgroundPosition: 'center',
        };
    }
    return {
        background: desktopStore.activeWallpaper.background,
    };
});

const onKeydown = (e: KeyboardEvent) => {
    if (desktopStore.locked && e.key === 'Enter') {
        desktopStore.unlockScreen();
    }
};

const stopLockEffects = () => {
    if (clockTimer !== undefined) {
        clearInterval(clockTimer);
        clockTimer = undefined;
    }
    window.removeEventListener('keydown', onKeydown);
};

watch(
    () => desktopStore.locked,
    (locked) => {
        stopLockEffects();
        if (!locked) return;
        now.value = new Date();
        clockTimer = setInterval(() => {
            now.value = new Date();
        }, 10000);
        window.addEventListener('keydown', onKeydown);
    },
    { immediate: true },
);

onBeforeUnmount(() => {
    stopLockEffects();
});
</script>

<style scoped lang="scss">
.os-lockscreen {
    position: fixed;
    inset: 0;
    z-index: 600;
    display: flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
}

.os-lock-bg {
    position: absolute;
    inset: -24px;
    transform: scale(1.06);
}

.os-lock-scrim {
    position: absolute;
    inset: 0;
    background: rgba(5, 9, 18, 0.66);
    backdrop-filter: blur(14px);
    -webkit-backdrop-filter: blur(14px);
}

.os-lock-content {
    position: relative;
    z-index: 2;
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    color: #f8fafc;
    padding: 24px;
}

.os-lock-clock {
    font-size: 76px;
    font-weight: 600;
    line-height: 1;
    letter-spacing: -0.04em;
    text-shadow: 0 8px 32px rgba(0, 0, 0, 0.4);
}

.os-lock-date {
    margin-top: 8px;
    font-size: 16px;
    color: rgba(226, 232, 240, 0.86);
}

.os-lock-user {
    margin-top: 44px;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
}

.os-lock-avatar {
    width: 72px;
    height: 72px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 28px;
    font-weight: 700;
    background: linear-gradient(135deg, #14b8a6, #0284c7);
    box-shadow: 0 12px 32px rgba(20, 184, 166, 0.35);
    border: 2px solid rgba(255, 255, 255, 0.35);
}

.os-lock-name {
    font-size: 20px;
    font-weight: 600;
}

.os-lock-node {
    font-size: 12.5px;
    color: rgba(203, 213, 225, 0.78);
}

.os-lock-actions {
    margin-top: 28px;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
}

.os-lock-unlock-btn {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 10px 26px;
    border-radius: 999px;
    border: 1px solid rgba(255, 255, 255, 0.28);
    background: rgba(20, 184, 166, 0.86);
    color: #ffffff;
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
    box-shadow: 0 10px 28px rgba(20, 184, 166, 0.35);
    transition:
        transform 0.15s ease,
        background-color 0.15s ease;

    &:hover {
        transform: translateY(-1px);
        background: #14b8a6;
    }
}

.os-lock-logout-btn {
    padding: 6px 14px;
    border: none;
    background: transparent;
    color: rgba(226, 232, 240, 0.72);
    font-size: 12.5px;
    cursor: pointer;

    &:hover {
        color: #ffffff;
        text-decoration: underline;
    }
}

.os-lock-fade-enter-active,
.os-lock-fade-leave-active {
    transition: opacity 0.22s ease;
}

.os-lock-fade-enter-from,
.os-lock-fade-leave-to {
    opacity: 0;
}
</style>
