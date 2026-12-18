<template>
    <section
        v-show="!win.minimized"
        class="os-window"
        :class="{
            'is-active': isActive,
            'is-maximized': win.maximized,
            'is-fullscreen': Boolean(win.fullscreen),
            'is-snapped': win.snapState !== 'none',
            'is-interacting': interacting,
            'is-dragging': dragState.active,
            'is-resizing': resizeState.active,
        }"
        :style="windowStyle"
        @mousedown="desktopStore.focusWindow(win.id)"
    >
        <button
            v-if="win.fullscreen"
            type="button"
            class="os-fullscreen-exit"
            :title="$t('commons.button.quitFullscreen')"
            @click.stop="desktopStore.toggleFullscreen(win.id)"
        >
            <el-icon><Close /></el-icon>
            <span>{{ $t('commons.button.quitFullscreen') }}</span>
        </button>

        <!-- Titlebar -->
        <header
            v-show="!win.fullscreen"
            class="os-win-titlebar"
            @mousedown="startDrag"
            @dblclick="desktopStore.toggleMaximize(win.id)"
        >
            <div class="os-win-controls" @mousedown.stop>
                <button
                    type="button"
                    class="os-traffic is-close"
                    :title="$t('commons.button.close')"
                    @click="desktopStore.closeWindow(win.id)"
                >
                    <svg viewBox="0 0 12 12"><path d="M3.2 3.2l5.6 5.6M8.8 3.2l-5.6 5.6" /></svg>
                </button>
                <button
                    type="button"
                    class="os-traffic is-min"
                    :title="$t('os.minimize')"
                    @click="desktopStore.minimizeWindow(win.id)"
                >
                    <svg viewBox="0 0 12 12"><path d="M2.6 6h6.8" /></svg>
                </button>
                <button
                    type="button"
                    class="os-traffic is-max"
                    :title="win.maximized ? $t('os.restore') : $t('os.maximize')"
                    @click="desktopStore.toggleMaximize(win.id)"
                >
                    <svg viewBox="0 0 12 12"><path d="M3 7.2L3 3h4.2M9 4.8L9 9H4.8" /></svg>
                </button>
            </div>

            <div class="os-win-title">
                <OsAppIcon :icon-key="win.iconKey" :remote-icon="win.remoteIcon" size="xs" />
                <span class="os-win-title-text">{{ win.title }}</span>
            </div>

            <div class="os-win-actions" @mousedown.stop>
                <el-tooltip :content="$t('os.snapLeft')" placement="bottom">
                    <button
                        type="button"
                        class="os-win-btn"
                        :class="{ 'is-on': win.snapState === 'left' }"
                        @click="desktopStore.snapWindow(win.id, 'left')"
                    >
                        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4">
                            <rect x="2" y="2.5" width="12" height="11" rx="2" />
                            <rect x="3.5" y="4" width="4.5" height="8" rx="0.8" fill="currentColor" stroke="none" />
                        </svg>
                    </button>
                </el-tooltip>
                <el-tooltip :content="$t('os.snapRight')" placement="bottom">
                    <button
                        type="button"
                        class="os-win-btn"
                        :class="{ 'is-on': win.snapState === 'right' }"
                        @click="desktopStore.snapWindow(win.id, 'right')"
                    >
                        <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4">
                            <rect x="2" y="2.5" width="12" height="11" rx="2" />
                            <rect x="8" y="4" width="4.5" height="8" rx="0.8" fill="currentColor" stroke="none" />
                        </svg>
                    </button>
                </el-tooltip>
                <el-tooltip
                    :content="win.fullscreen ? $t('commons.button.quitFullscreen') : $t('commons.button.fullscreen')"
                    placement="bottom"
                >
                    <button
                        type="button"
                        class="os-win-btn"
                        :class="{ 'is-on': Boolean(win.fullscreen) }"
                        @click="desktopStore.toggleFullscreen(win.id)"
                    >
                        <el-icon><FullScreen /></el-icon>
                    </button>
                </el-tooltip>
                <el-tooltip :content="$t('commons.button.refresh')" placement="bottom">
                    <button type="button" class="os-win-btn" @click="reloadIframe">
                        <el-icon><RefreshRight /></el-icon>
                    </button>
                </el-tooltip>
                <el-tooltip :content="$t('os.openNewTab')" placement="bottom">
                    <button type="button" class="os-win-btn" @click="openInNewTab">
                        <el-icon><TopRight /></el-icon>
                    </button>
                </el-tooltip>
            </div>
        </header>

        <!-- Window Content -->
        <div class="os-win-body">
            <div v-if="iframeLoading" class="os-win-loading">
                <div class="os-win-spinner" />
            </div>
            <iframe
                ref="iframeRef"
                :key="`${win.id}-${win.reloadNonce}`"
                :src="win.iframeSrc"
                :data-win-id="win.id"
                class="os-win-iframe"
                @load="iframeLoading = false"
            />
            <!-- Transparent pointer shield during drag/resize so iframe never steals mouse events -->
            <div v-if="interacting || anyDragging" class="os-win-shield" />
        </div>

        <!-- 8-way resize handles when not maximized -->
        <template v-if="!win.maximized && !win.fullscreen">
            <div class="os-resize n" @mousedown.stop="startResize('n', $event)" />
            <div class="os-resize s" @mousedown.stop="startResize('s', $event)" />
            <div class="os-resize e" @mousedown.stop="startResize('e', $event)" />
            <div class="os-resize w" @mousedown.stop="startResize('w', $event)" />
            <div class="os-resize ne" @mousedown.stop="startResize('ne', $event)" />
            <div class="os-resize nw" @mousedown.stop="startResize('nw', $event)" />
            <div class="os-resize se" @mousedown.stop="startResize('se', $event)" />
            <div class="os-resize sw" @mousedown.stop="startResize('sw', $event)" />
        </template>
    </section>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue';
import { Close, FullScreen, RefreshRight, TopRight } from '@element-plus/icons-vue';
import { DesktopStore, type OSWindow } from '@/store/modules/desktop';
import { stripOsWindowQuery } from '@/utils/os-bridge';
import OsAppIcon from './OsAppIcon.vue';

const props = defineProps<{
    win: OSWindow;
    isActive: boolean;
    anyDragging: boolean;
}>();

const emit = defineEmits<{
    (e: 'interactingChange', val: boolean): void;
}>();

const desktopStore = DesktopStore();
const iframeRef = ref<HTMLIFrameElement>();
const iframeLoading = ref(true);
const interacting = ref(false);

const dragState = reactive({
    active: false,
    dx: 0,
    dy: 0,
});

const resizeState = reactive({
    active: false,
    x: 0,
    y: 0,
    width: 0,
    height: 0,
});

const windowStyle = computed(() => {
    if (props.win.fullscreen) {
        return {
            left: '0px',
            top: '0px',
            width: '100vw',
            height: '100dvh',
            zIndex: Math.max(props.win.zIndex, 420),
        };
    }
    if (props.win.maximized) {
        return {
            left: '0px',
            top: '36px',
            width: '100vw',
            height: 'calc(100dvh - 36px)',
            zIndex: props.win.zIndex,
        };
    }
    if (resizeState.active) {
        return {
            left: `${resizeState.x}px`,
            top: `${resizeState.y}px`,
            width: `${resizeState.width}px`,
            height: `${resizeState.height}px`,
            zIndex: props.win.zIndex,
        };
    }
    return {
        left: `${props.win.x}px`,
        top: `${props.win.y}px`,
        width: `${props.win.width}px`,
        height: `${props.win.height}px`,
        zIndex: props.win.zIndex,
        transform: dragState.active ? `translate3d(${dragState.dx}px, ${dragState.dy}px, 0)` : undefined,
    };
});

const reloadIframe = () => {
    iframeLoading.value = true;
    desktopStore.reloadWindow(props.win.id);
};

const openInNewTab = () => {
    const target = props.win.isExternal
        ? props.win.rawPath
        : stripOsWindowQuery(props.win.currentPath || props.win.rawPath);
    window.open(target, '_blank', 'noopener,noreferrer');
};

let cleanupFn: (() => void) | null = null;
let rafId: number | null = null;

const cancelPendingRaf = () => {
    if (rafId !== null) {
        cancelAnimationFrame(rafId);
        rafId = null;
    }
};

const setInteracting = (val: boolean) => {
    interacting.value = val;
    emit('interactingChange', val);
};

const startDrag = (e: MouseEvent) => {
    if (e.button !== 0 || props.win.maximized || props.win.fullscreen) return;
    desktopStore.focusWindow(props.win.id);
    const startX = e.clientX;
    const startY = e.clientY;
    const origX = props.win.x;
    const origY = props.win.y;
    const winW = props.win.width;
    let moved = false;
    let latestClientX = startX;
    let latestClientY = startY;

    const applyDrag = () => {
        rafId = null;
        const dx = latestClientX - startX;
        const dy = latestClientY - startY;
        const maxX = Math.max(0, window.innerWidth - 160);
        const maxY = Math.max(36, window.innerHeight - 96);
        const clampedX = Math.min(Math.max(dx + origX, -winW + 160), maxX);
        const clampedY = Math.min(Math.max(dy + origY, 36), maxY);
        dragState.dx = clampedX - origX;
        dragState.dy = clampedY - origY;
    };

    const onMove = (ev: MouseEvent) => {
        latestClientX = ev.clientX;
        latestClientY = ev.clientY;
        const dx = latestClientX - startX;
        const dy = latestClientY - startY;
        if (!moved && Math.abs(dx) + Math.abs(dy) > 3) {
            moved = true;
            dragState.active = true;
            setInteracting(true);
        }
        if (!moved) return;
        if (rafId === null) {
            rafId = requestAnimationFrame(applyDrag);
        }
    };

    const onUp = () => {
        window.removeEventListener('mousemove', onMove);
        window.removeEventListener('mouseup', onUp);
        cancelPendingRaf();
        if (moved) {
            applyDrag();
            const nextX = origX + dragState.dx;
            const nextY = origY + dragState.dy;
            dragState.active = false;
            dragState.dx = 0;
            dragState.dy = 0;
            if (props.win.snapState !== 'none') {
                props.win.snapState = 'none';
            }
            desktopStore.updateWindowBounds(props.win.id, { x: nextX, y: nextY });
        }
        setInteracting(false);
        cleanupFn = null;
    };

    window.addEventListener('mousemove', onMove);
    window.addEventListener('mouseup', onUp);
    cleanupFn = onUp;
};

type ResizeDir = 'n' | 's' | 'e' | 'w' | 'ne' | 'nw' | 'se' | 'sw';

const startResize = (dir: ResizeDir, e: MouseEvent) => {
    if (e.button !== 0 || props.win.maximized) return;
    desktopStore.focusWindow(props.win.id);
    setInteracting(true);
    const startX = e.clientX;
    const startY = e.clientY;
    const orig = {
        x: props.win.x,
        y: props.win.y,
        width: props.win.width,
        height: props.win.height,
    };
    resizeState.x = orig.x;
    resizeState.y = orig.y;
    resizeState.width = orig.width;
    resizeState.height = orig.height;
    resizeState.active = true;

    const minW = 440;
    const minH = 340;
    let latestClientX = startX;
    let latestClientY = startY;

    const applyResize = () => {
        rafId = null;
        const dx = latestClientX - startX;
        const dy = latestClientY - startY;
        let { x, y, width, height } = orig;

        if (dir.includes('e')) {
            width = Math.max(minW, Math.min(window.innerWidth - x - 4, orig.width + dx));
        }
        if (dir.includes('s')) {
            height = Math.max(minH, Math.min(window.innerHeight - y - 16, orig.height + dy));
        }
        if (dir.includes('w')) {
            const nextW = Math.max(minW, orig.width - dx);
            const deltaW = orig.width - nextW;
            if (orig.x + deltaW >= 0) {
                x = orig.x + deltaW;
                width = nextW;
            }
        }
        if (dir.includes('n')) {
            const nextH = Math.max(minH, orig.height - dy);
            const deltaH = orig.height - nextH;
            if (orig.y + deltaH >= 36) {
                y = orig.y + deltaH;
                height = nextH;
            }
        }
        resizeState.x = x;
        resizeState.y = y;
        resizeState.width = width;
        resizeState.height = height;
    };

    const onMove = (ev: MouseEvent) => {
        latestClientX = ev.clientX;
        latestClientY = ev.clientY;
        if (rafId === null) {
            rafId = requestAnimationFrame(applyResize);
        }
    };

    const onUp = () => {
        window.removeEventListener('mousemove', onMove);
        window.removeEventListener('mouseup', onUp);
        cancelPendingRaf();
        applyResize();
        const bounds = {
            x: resizeState.x,
            y: resizeState.y,
            width: resizeState.width,
            height: resizeState.height,
        };
        resizeState.active = false;
        desktopStore.updateWindowBounds(props.win.id, bounds);
        setInteracting(false);
        cleanupFn = null;
    };

    window.addEventListener('mousemove', onMove);
    window.addEventListener('mouseup', onUp);
    cleanupFn = onUp;
};

const onEscapeFullscreen = (e: KeyboardEvent) => {
    if (e.key === 'Escape' && props.win.fullscreen && props.isActive) {
        desktopStore.toggleFullscreen(props.win.id);
    }
};

onMounted(() => {
    window.addEventListener('keydown', onEscapeFullscreen);
});

onBeforeUnmount(() => {
    window.removeEventListener('keydown', onEscapeFullscreen);
    cancelPendingRaf();
    cleanupFn?.();
});
</script>

<style scoped lang="scss">
.os-window {
    position: fixed;
    display: flex;
    flex-direction: column;
    border-radius: 14px;
    background: var(--os-window-bg, rgba(255, 255, 255, 0.94));
    border: 1px solid var(--os-window-border, rgba(15, 23, 42, 0.12));
    box-shadow: 0 14px 36px -10px rgba(2, 6, 23, 0.34);
    overflow: hidden;
    contain: layout style;
    transition: border-color 0.16s ease;

    &.is-active {
        border-color: var(--os-window-active-border, rgba(20, 184, 166, 0.42));
        box-shadow:
            0 20px 44px -10px rgba(2, 6, 23, 0.44),
            0 0 0 1px rgba(20, 184, 166, 0.16);
    }

    &.is-maximized,
    &.is-fullscreen {
        border-radius: 0;
        border: none;
    }

    &.is-fullscreen {
        box-shadow: none;
    }

    &.is-interacting {
        user-select: none;
        transition: none;
        box-shadow: 0 8px 22px rgba(2, 6, 23, 0.28);

        .os-win-titlebar {
            backdrop-filter: none;
            -webkit-backdrop-filter: none;
        }
    }

    &.is-dragging {
        will-change: transform;
    }

    &.is-resizing {
        will-change: left, top, width, height;
    }
}

html.dark .os-window {
    --os-window-bg: rgba(11, 17, 30, 0.96);
    --os-window-border: rgba(148, 163, 184, 0.18);
    --os-window-active-border: rgba(45, 212, 191, 0.44);
    --os-titlebar-bg: rgba(15, 23, 42, 0.92);
    --os-titlebar-text: #f1f5f9;
    --os-titlebar-muted: #94a3b8;
}

html:not(.dark) .os-window {
    --os-window-bg: rgba(255, 255, 255, 0.97);
    --os-window-border: rgba(15, 23, 42, 0.12);
    --os-window-active-border: rgba(13, 148, 136, 0.42);
    --os-titlebar-bg: rgba(248, 250, 252, 0.94);
    --os-titlebar-text: #0f172a;
    --os-titlebar-muted: #64748b;
}

.os-fullscreen-exit {
    position: absolute;
    top: 10px;
    right: 14px;
    z-index: 30;
    display: inline-flex;
    align-items: center;
    gap: 5px;
    height: 30px;
    padding: 0 11px;
    border-radius: 999px;
    border: 1px solid rgba(255, 255, 255, 0.22);
    background: rgba(15, 23, 42, 0.72);
    color: #f8fafc;
    font-size: 12px;
    font-weight: 500;
    cursor: pointer;
    opacity: 0.45;
    transition:
        opacity 0.16s ease,
        background-color 0.16s ease;

    &:hover {
        opacity: 1;
        background: rgba(15, 23, 42, 0.92);
    }
}

.os-win-titlebar {
    height: 40px;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 12px;
    gap: 10px;
    background: var(--os-titlebar-bg);
    border-bottom: 1px solid var(--os-window-border);
    cursor: grab;
    user-select: none;

    &:active {
        cursor: grabbing;
    }
}

.os-win-controls {
    display: flex;
    align-items: center;
    gap: 7px;
    flex-shrink: 0;

    &:hover .os-traffic svg {
        opacity: 1;
    }
}

.os-traffic {
    width: 13px;
    height: 13px;
    border-radius: 50%;
    border: none;
    padding: 0;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition:
        transform 0.12s ease,
        filter 0.12s ease;

    svg {
        width: 8px;
        height: 8px;
        stroke: rgba(15, 23, 42, 0.78);
        stroke-width: 1.7;
        fill: none;
        stroke-linecap: round;
        opacity: 0;
        transition: opacity 0.12s ease;
    }

    &:hover {
        transform: scale(1.08);
        filter: brightness(1.05);
    }

    &.is-close {
        background: #ef4444;
    }
    &.is-min {
        background: #f59e0b;
    }
    &.is-max {
        background: #10b981;
    }
}

.os-win-title {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 8px;
}

.os-win-title-text {
    font-size: 13px;
    font-weight: 600;
    color: var(--os-titlebar-text);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}

.os-win-path {
    font-size: 11px;
    padding: 1px 7px;
    border-radius: 999px;
    color: var(--os-titlebar-muted);
    background: rgba(148, 163, 184, 0.12);
    max-width: 240px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

.os-win-actions {
    display: flex;
    align-items: center;
    gap: 4px;
    flex-shrink: 0;
}

.os-win-btn {
    width: 26px;
    height: 26px;
    border-radius: 6px;
    border: none;
    background: transparent;
    color: var(--os-titlebar-muted);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition:
        background-color 0.14s ease,
        color 0.14s ease;

    svg {
        width: 14px;
        height: 14px;
    }

    &:hover,
    &.is-on {
        background: rgba(20, 184, 166, 0.14);
        color: var(--el-color-primary);
    }
}

.os-win-body {
    position: relative;
    flex: 1;
    min-height: 0;
    background: var(--panel-main-bg-color-9);
}

.os-win-iframe {
    width: 100%;
    height: 100%;
    border: none;
    display: block;
    background: transparent;
}

.os-win-loading {
    position: absolute;
    inset: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    background: var(--panel-main-bg-color-9);
    z-index: 2;
}

.os-win-spinner {
    width: 26px;
    height: 26px;
    border-radius: 50%;
    border: 2.5px solid rgba(20, 184, 166, 0.22);
    border-top-color: #14b8a6;
    animation: os-spin 0.75s linear infinite;
}

@keyframes os-spin {
    to {
        transform: rotate(360deg);
    }
}

.os-win-shield {
    position: absolute;
    inset: 0;
    z-index: 5;
    background: transparent;
}

.os-resize {
    position: absolute;
    z-index: 6;

    &.n {
        top: 0;
        left: 10px;
        right: 10px;
        height: 5px;
        cursor: ns-resize;
    }
    &.s {
        bottom: 0;
        left: 10px;
        right: 10px;
        height: 5px;
        cursor: ns-resize;
    }
    &.e {
        top: 10px;
        bottom: 10px;
        right: 0;
        width: 5px;
        cursor: ew-resize;
    }
    &.w {
        top: 10px;
        bottom: 10px;
        left: 0;
        width: 5px;
        cursor: ew-resize;
    }
    &.ne {
        top: 0;
        right: 0;
        width: 10px;
        height: 10px;
        cursor: nesw-resize;
    }
    &.nw {
        top: 0;
        left: 0;
        width: 10px;
        height: 10px;
        cursor: nwse-resize;
    }
    &.se {
        bottom: 0;
        right: 0;
        width: 10px;
        height: 10px;
        cursor: nwse-resize;
    }
    &.sw {
        bottom: 0;
        left: 0;
        width: 10px;
        height: 10px;
        cursor: nesw-resize;
    }
}

@media (max-width: 767px) {
    .os-win-path,
    .os-win-actions .os-win-btn:nth-child(1),
    .os-win-actions .os-win-btn:nth-child(2) {
        display: none;
    }
}
</style>
