<template>
    <footer class="footer" :class="{ 'footer--mobile': isMobile }">
        <div class="footer-content">
            <div class="footer-copyright">
                <span>Copyright © {{ year }} 中国人民群众</span>
            </div>
            <SystemUpgrade class="footer-upgrade font-mono-num" />
        </div>
    </footer>
</template>

<script setup lang="ts">
import SystemUpgrade from '@/components/system-upgrade/index.vue';
import { useGlobalStore } from '@/composables/useGlobalStore';

const { isMobile } = useGlobalStore();

const year = new Date().getFullYear();
</script>

<style scoped lang="scss">
.footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    min-height: 36px;
    height: auto;
    background: var(--panel-footer-bg);
    border-top: 1px solid var(--panel-footer-border);
    box-sizing: border-box;
    padding: 6px 12px;
    flex-shrink: 0;

    a,
    span {
        font-size: 12px;
        color: var(--el-text-color-secondary);
        text-decoration: none;
        letter-spacing: 0.02em;
    }
}

.footer--mobile {
    min-height: 44px;
}

.footer-content {
    display: flex;
    width: 100%;
    flex-wrap: wrap;
    align-items: center;
    justify-content: center;
    gap: 6px 12px;
}

.footer-copyright {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
}

.footer-upgrade {
    white-space: nowrap;
}

@media (min-width: 768px) {
    .footer-content {
        flex-wrap: nowrap;
        justify-content: flex-start;
        gap: 0;
    }

    .footer {
        padding: 6px 20px;
    }

    .footer-copyright {
        justify-content: flex-start;
    }

    .footer-upgrade {
        margin-left: auto;
    }
}
</style>
