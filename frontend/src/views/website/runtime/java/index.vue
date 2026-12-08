<template>
    <div>
        <RouterMenu />
        <LayoutContent :title="$t('javaOps.hubTitle')">
            <template #main>
                <el-tabs v-model="activeTab" class="java-hub-tabs">
                    <el-tab-pane :label="$t('javaOps.tabApps')" name="apps">
                        <JavaAppsView v-if="activeTab === 'apps'" />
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
import { ref } from 'vue';
import RouterMenu from '../index.vue';
import JavaAppsView from './apps/index.vue';
import JavaJdkView from './jdk/index.vue';
import JavaDockerView from './docker/index.vue';

const activeTab = ref<'apps' | 'jdk' | 'docker'>('apps');
</script>

<style lang="scss" scoped>
.java-hub-tabs :deep(.el-tabs__content) {
    overflow: visible;
}
</style>
