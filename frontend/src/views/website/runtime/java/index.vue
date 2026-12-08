<template>
    <div>
        <RouterMenu />
        <LayoutContent :title="$t('javaOps.hubTitle')">
            <template #main>
                <el-tabs v-model="activeTab" class="java-hub-tabs">
                    <el-tab-pane :label="$t('javaOps.tabApps')" name="apps">
                        <JavaAppsView v-if="activeTab === 'apps'" @go-jdk="activeTab = 'jdk'" />
                    </el-tab-pane>
                    <el-tab-pane :label="$t('javaOps.tabJdk')" name="jdk">
                        <JavaJdkView v-if="activeTab === 'jdk'" />
                    </el-tab-pane>
                    <el-tab-pane :label="$t('javaOps.tabDocker')" name="docker">
                        <JavaDockerView v-if="activeTab === 'docker'" />
                    </el-tab-pane>
                </el-tabs>
            </template>
        </LayoutContent>
    </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import RouterMenu from '../index.vue';
import JavaAppsView from './apps/index.vue';
import JavaJdkView from './jdk/index.vue';
import JavaDockerView from './docker/index.vue';

const route = useRoute();
const router = useRouter();
const validTabs = ['apps', 'jdk', 'docker'] as const;
type JavaTab = (typeof validTabs)[number];

const normalizeTab = (val: unknown): JavaTab => {
    if (typeof val === 'string' && (validTabs as readonly string[]).includes(val)) {
        return val as JavaTab;
    }
    return 'apps';
};

const activeTab = ref<JavaTab>(normalizeTab(route.query.tab));

watch(
    () => route.query.tab,
    (val) => {
        const next = normalizeTab(val);
        if (next !== activeTab.value) {
            activeTab.value = next;
        }
    },
);

watch(activeTab, (tab) => {
    if (route.query.tab !== tab) {
        router.replace({ query: { ...route.query, tab } });
    }
});
</script>

<style lang="scss" scoped>
.java-hub-tabs :deep(.el-tabs__content) {
    overflow: visible;
}
</style>
