<script setup>
import { ref } from 'vue';
import AppMenuItem from './AppMenuItem.vue';

const model = ref([
    {
        label: 'MONITORING',
        items: [
            { label: 'Dashboard', to: '/' },
            { label: 'Alerts & Rules', to: '/alerts' },
            { label: 'Live Monitor', to: '/live' },
            { label: 'Log History', to: '/logs' }
        ]
    },
    {
        label: 'ENDPOINTS',
        items: [
            { label: 'Agents', to: '/agents' },
            { label: 'File Manager', to: '/files' }
        ]
    },
    {
        label: 'OPERATIONS',
        items: [
            { label: 'Terminal', to: '/terminal' },
            { label: 'Automation', to: '/automation' },
            { label: 'Users & Audit', to: '/admin' }
        ]
    }
]);
</script>

<template>
    <ul class="layout-menu">
        <template v-for="(item, i) in model" :key="item">
            <app-menu-item v-if="!item.separator" :item="item" :index="i"></app-menu-item>
            <li v-if="item.separator" class="menu-separator"></li>
        </template>
    </ul>
</template>

<style lang="scss" scoped></style>
