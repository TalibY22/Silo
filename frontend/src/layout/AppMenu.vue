<script setup>
import { ref } from 'vue';
import AppMenuItem from './AppMenuItem.vue';

const model = ref([
    {
        label: 'MONITORING',
        items: [
            { label: 'Dashboard', icon: 'pi pi-fw pi-th-large', to: '/' },
            { label: 'Alerts & Rules', icon: 'pi pi-fw pi-shield', to: '/alerts' },
            { label: 'Live Monitor', icon: 'pi pi-fw pi-eye', to: '/live', badge: 'LIVE' },
            { label: 'Log History', icon: 'pi pi-fw pi-history', to: '/logs' }
        ]
    },
    {
        label: 'ENDPOINTS',
        items: [
            { label: 'Agents', icon: 'pi pi-fw pi-server', to: '/agents' },
            { label: 'File Manager', icon: 'pi pi-fw pi-folder-open', to: '/files' }
        ]
    },
    {
        label: 'OPERATIONS',
        items: [
            { label: 'Terminal', icon: 'pi pi-fw pi-code', to: '/terminal' }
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
