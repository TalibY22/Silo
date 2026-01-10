<script setup>
import { useLayout } from '@/layout/composables/layout';
import { ref, onMounted, onBeforeUnmount } from 'vue';
import AppConfigurator from './AppConfigurator.vue';

const { toggleMenu, toggleDarkMode, isDarkTheme } = useLayout();

const currentTime = ref('');
let timeInterval = null;

function updateTime() {
    const now = new Date();
    currentTime.value = now.toLocaleTimeString('en-US', {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
        hour12: false
    });
}

onMounted(() => {
    updateTime();
    timeInterval = setInterval(updateTime, 1000);
});

onBeforeUnmount(() => {
    if (timeInterval) clearInterval(timeInterval);
});
</script>

<template>
    <div class="layout-topbar">
        <div class="layout-topbar-logo-container">
            <button class="layout-menu-button layout-topbar-action" @click="toggleMenu">
                <i class="pi pi-bars"></i>
            </button>
            <router-link to="/" class="layout-topbar-logo">
                <div class="logo-icon">
                    <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                        <path d="M12 2L3 7V17L12 22L21 17V7L12 2Z" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
                        <path d="M12 22V12" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
                        <path d="M21 7L12 12L3 7" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
                        <circle cx="12" cy="12" r="3" fill="currentColor"/>
                    </svg>
                </div>
                <div class="logo-text">
                    <span class="logo-name">SILO</span>
                    <span class="logo-tag">EDR</span>
                </div>
            </router-link>
        </div>

        <div class="topbar-center">
            <div class="search-container">
                <i class="pi pi-search"></i>
                <input type="text" placeholder="Search logs, agents, events..." class="global-search" />
                <span class="search-shortcut">⌘K</span>
            </div>
        </div>

        <div class="layout-topbar-actions">
            <div class="topbar-time">
                <i class="pi pi-clock"></i>
                <span>{{ currentTime }}</span>
            </div>

            <div class="topbar-divider"></div>

            <button type="button" class="layout-topbar-action" v-tooltip.bottom="'Alerts'">
                <i class="pi pi-bell"></i>
                <span class="notification-badge">3</span>
            </button>

            <div class="layout-config-menu">
                <button type="button" class="layout-topbar-action" @click="toggleDarkMode" v-tooltip.bottom="isDarkTheme ? 'Light Mode' : 'Dark Mode'">
                    <i :class="['pi', { 'pi-moon': isDarkTheme, 'pi-sun': !isDarkTheme }]"></i>
                </button>
                <div class="relative">
                    <button
                        v-styleclass="{ selector: '@next', enterFromClass: 'hidden', enterActiveClass: 'animate-scalein', leaveToClass: 'hidden', leaveActiveClass: 'animate-fadeout', hideOnOutsideClick: true }"
                        type="button"
                        class="layout-topbar-action"
                        v-tooltip.bottom="'Settings'"
                    >
                        <i class="pi pi-cog"></i>
                    </button>
                    <AppConfigurator />
                </div>
            </div>

            <button
                class="layout-topbar-menu-button layout-topbar-action"
                v-styleclass="{ selector: '@next', enterFromClass: 'hidden', enterActiveClass: 'animate-scalein', leaveToClass: 'hidden', leaveActiveClass: 'animate-fadeout', hideOnOutsideClick: true }"
            >
                <i class="pi pi-ellipsis-v"></i>
            </button>

            <div class="layout-topbar-menu hidden lg:block">
                <div class="layout-topbar-menu-content">
                    <div class="user-profile">
                        <div class="user-avatar">
                            <i class="pi pi-user"></i>
                        </div>
                        <div class="user-info">
                            <span class="user-name">Admin</span>
                            <span class="user-role">Security Analyst</span>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>

<style scoped>
.layout-topbar-logo {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    text-decoration: none;
}

.logo-icon {
    width: 2.5rem;
    height: 2.5rem;
    color: rgb(6, 182, 212);
}

.logo-icon svg {
    width: 100%;
    height: 100%;
}

.logo-text {
    display: flex;
    flex-direction: column;
    line-height: 1;
}

.logo-name {
    font-size: 1.25rem;
    font-weight: 800;
    color: var(--text-color);
    letter-spacing: 0.05em;
}

.logo-tag {
    font-size: 0.625rem;
    font-weight: 600;
    color: rgb(6, 182, 212);
    letter-spacing: 0.2em;
    text-transform: uppercase;
}

.topbar-center {
    flex: 1;
    display: flex;
    justify-content: center;
    padding: 0 2rem;
}

.search-container {
    position: relative;
    width: 100%;
    max-width: 480px;
}

.search-container i {
    position: absolute;
    left: 1rem;
    top: 50%;
    transform: translateY(-50%);
    color: var(--text-color-secondary);
    font-size: 0.875rem;
}

.global-search {
    width: 100%;
    padding: 0.625rem 3rem 0.625rem 2.5rem;
    border: 1px solid var(--surface-border);
    border-radius: 0.5rem;
    background: var(--surface-ground);
    color: var(--text-color);
    font-size: 0.875rem;
    transition: all 0.2s;
}

.global-search::placeholder {
    color: var(--text-color-secondary);
}

.global-search:focus {
    outline: none;
    border-color: rgb(6, 182, 212);
    box-shadow: 0 0 0 3px rgba(6, 182, 212, 0.1);
}

.search-shortcut {
    position: absolute;
    right: 1rem;
    top: 50%;
    transform: translateY(-50%);
    font-size: 0.625rem;
    font-weight: 500;
    color: var(--text-color-secondary);
    background: var(--surface-border);
    padding: 0.125rem 0.375rem;
    border-radius: 0.25rem;
}

.topbar-time {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-family: 'JetBrains Mono', monospace;
    font-size: 0.875rem;
    color: var(--text-color-secondary);
}

.topbar-time i {
    font-size: 0.875rem;
    color: rgb(6, 182, 212);
}

.topbar-divider {
    width: 1px;
    height: 1.5rem;
    background: var(--surface-border);
    margin: 0 0.5rem;
}

.layout-topbar-action {
    position: relative;
}

.notification-badge {
    position: absolute;
    top: 0.125rem;
    right: 0.125rem;
    width: 1rem;
    height: 1rem;
    background: rgb(239, 68, 68);
    color: white;
    font-size: 0.625rem;
    font-weight: 600;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
}

.user-profile {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.5rem;
}

.user-avatar {
    width: 2.25rem;
    height: 2.25rem;
    border-radius: 0.5rem;
    background: rgba(6, 182, 212, 0.1);
    border: 1px solid rgba(6, 182, 212, 0.3);
    display: flex;
    align-items: center;
    justify-content: center;
    color: rgb(6, 182, 212);
}

.user-info {
    display: flex;
    flex-direction: column;
}

.user-name {
    font-size: 0.875rem;
    font-weight: 600;
    color: var(--text-color);
}

.user-role {
    font-size: 0.75rem;
    color: var(--text-color-secondary);
}

@media screen and (max-width: 991px) {
    .topbar-center {
        display: none;
    }
    
    .topbar-time {
        display: none;
    }
    
    .topbar-divider {
        display: none;
    }
}
</style>
