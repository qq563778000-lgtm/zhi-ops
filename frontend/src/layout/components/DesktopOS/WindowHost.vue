<template>
    <div class="os-window-host">
        <OsWindow
            v-for="win in desktopStore.windows"
            :key="win.id"
            :win="win"
            :is-active="desktopStore.activeWindowId === win.id && !win.minimized"
            :any-dragging="activeInteractingCount > 0"
            @interacting-change="onInteractingChange"
        />
    </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { DesktopStore } from '@/store/modules/desktop';
import OsWindow from './OsWindow.vue';

const desktopStore = DesktopStore();
const activeInteractingCount = ref(0);

const onInteractingChange = (val: boolean) => {
    activeInteractingCount.value = Math.max(0, activeInteractingCount.value + (val ? 1 : -1));
};
</script>

<style scoped>
.os-window-host {
    position: fixed;
    inset: 0;
    pointer-events: none;
    z-index: 150;
}

.os-window-host :deep(.os-window) {
    pointer-events: auto;
}
</style>
