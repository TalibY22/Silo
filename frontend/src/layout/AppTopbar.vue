<script setup>
import { useLayout } from '@/layout/composables/layout';
import { ref, onMounted, onBeforeUnmount } from 'vue';
import AppConfigurator from './AppConfigurator.vue';

const { toggleMenu, toggleDarkMode, isDarkTheme } = useLayout();

const currentTime = ref('');
const cpuLoad = ref(0);
const memUse = ref(0);
let timeInterval = null;
let statsInterval = null;

function updateTime() {
    const now = new Date();
    currentTime.value = now.toLocaleTimeString('en-US', {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
        hour12: false
    });
}

function updateStats() {
    cpuLoad.value = Math.floor(Math.random() * 30) + 10;
    memUse.value = Math.floor(Math.random() * 20) + 40;
}

onMounted(() => {
    updateTime();
    updateStats();
    timeInterval = setInterval(updateTime, 1000);
    statsInterval = setInterval(updateStats, 2000);
});

onBeforeUnmount(() => {
    if (timeInterval) clearInterval(timeInterval);
    if (statsInterval) clearInterval(statsInterval);
});
</script>

<template>
    <div class="layout-topbar !bg-black/90 !backdrop-blur-md !border-b !border-cyan-500/30 shadow-[0_4px_20px_rgba(6,182,212,0.1)]">
        <div class="layout-topbar-logo-container relative overflow-hidden group">
             <!-- Glitch effect overlay on hover could go here -->
            <button class="layout-menu-button layout-topbar-action !text-cyan-400 hover:!text-cyan-200 hover:!bg-cyan-900/20 transition-all rounded-none" @click="toggleMenu">
                <i class="pi pi-bars"></i>
            </button>
            <router-link to="/" class="layout-topbar-logo !gap-3">
                <div class="logo-icon animate-pulse-slow">
                    <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg" class="stroke-cyan-400 w-8 h-8">
                        <path d="M12 2L3 7V17L12 22L21 17V7L12 2Z" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
                        <path d="M12 22V12" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
                        <path d="M21 7L12 12L3 7" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
                        <circle cx="12" cy="12" r="3" class="fill-cyan-400/50"/>
                    </svg>
                </div>
                <div class="logo-text font-mono">
                    <span class="text-xl font-bold tracking-tighter text-white">SILO<span class="text-cyan-500">EDR</span></span>
                    <span class="text-[0.6rem] font-medium tracking-[0.3em] text-cyan-500/80 uppercase">Control Node</span>
                </div>
            </router-link>
        </div>

        <div class="topbar-center hidden md:flex flex-1 justify-center px-4">
            <div class="search-container relative w-full max-w-[500px] group">
                <span class="absolute left-3 top-1/2 -translate-y-1/2 text-cyan-500 font-mono text-sm">>_</span>
                <input 
                    type="text" 
                    placeholder="EXECUTE_COMMAND..." 
                    class="w-full bg-black/50 border border-gray-800 text-cyan-100 text-sm font-mono py-2 pl-10 pr-12 focus:outline-none focus:border-cyan-500/50 focus:bg-black/80 transition-all placeholder:text-gray-600 rounded-sm"
                />
                <div class="absolute right-2 top-1/2 -translate-y-1/2 flex items-center gap-1">
                    <span class="px-1.5 py-0.5 bg-gray-900 border border-gray-700 rounded text-[10px] text-gray-400 font-mono">CMD+K</span>
                </div>
                <!-- Scanning line effect for search -->
                <div class="absolute bottom-0 left-0 h-[1px] bg-cyan-500/50 w-0 group-focus-within:w-full transition-all duration-500"></div>
            </div>
        </div>

        <div class="layout-topbar-actions !gap-4 font-mono">
            <!-- System Stats (Mock) -->
            <div class="hidden xl:flex items-center gap-4 text-[10px] text-cyan-500/70 border-r border-gray-800 pr-4">
                <div class="flex flex-col items-end">
                    <span class="text-gray-500">CPU_LOAD</span>
                    <span :class="{'text-red-500': cpuLoad > 80, 'text-cyan-400': cpuLoad <= 80}">{{ cpuLoad }}%</span>
                </div>
                <div class="flex flex-col items-end">
                    <span class="text-gray-500">MEM_ALLOC</span>
                    <span class="text-cyan-400">{{ memUse }}%</span>
                </div>
                <div class="flex flex-col items-end">
                    <span class="text-gray-500">NET_UPLINK</span>
                    <span class="text-green-500 animate-pulse">ACTIVE</span>
                </div>
            </div>

            <div class="topbar-time flex items-center gap-2 text-cyan-400 bg-cyan-900/10 px-3 py-1 border border-cyan-500/20 rounded-sm">
                <i class="pi pi-clock text-xs"></i>
                <span class="font-bold tracking-widest text-sm">{{ currentTime }}</span>
            </div>

            <div class="flex items-center gap-1">
                 <button type="button" class="layout-topbar-action !w-10 !h-10 !rounded-sm !text-gray-400 hover:!text-cyan-400 hover:!bg-cyan-900/20 !transition-colors relative" v-tooltip.bottom="'Alerts'">
                    <i class="pi pi-bell text-lg"></i>
                    <span class="absolute top-2 right-2 w-2 h-2 bg-red-500 rounded-full animate-ping"></span>
                    <span class="absolute top-2 right-2 w-2 h-2 bg-red-500 rounded-full"></span>
                </button>
                
                <button type="button" class="layout-topbar-action !w-10 !h-10 !rounded-sm !text-gray-400 hover:!text-cyan-400 hover:!bg-cyan-900/20 !transition-colors" @click="toggleDarkMode">
                     <i :class="['pi', { 'pi-moon': isDarkTheme, 'pi-sun': !isDarkTheme }]"></i>
                </button>
            </div>

            <div class="layout-topbar-menu hidden lg:block ml-2 pl-2 border-l border-gray-800">
                <div class="cursor-pointer group flex items-center gap-3 p-1 rounded-sm hover:bg-cyan-900/10 transition-colors">
                    <div class="w-8 h-8 rounded-sm bg-cyan-900/20 border border-cyan-500/30 flex items-center justify-center text-cyan-400">
                        <i class="pi pi-user"></i>
                    </div>
                    <div class="flex flex-col">
                        <span class="text-xs font-bold text-white group-hover:text-cyan-400 transition-colors">ADMIN_01</span>
                        <span class="text-[10px] text-cyan-600/80">LEVEL_5_ACCESS</span>
                    </div>
                </div>
            </div>
             <button
                class="layout-topbar-menu-button layout-topbar-action !text-cyan-400"
                v-styleclass="{ selector: '@next', enterFromClass: 'hidden', enterActiveClass: 'animate-scalein', leaveToClass: 'hidden', leaveActiveClass: 'animate-fadeout', hideOnOutsideClick: true }"
            >
                <i class="pi pi-ellipsis-v"></i>
            </button>
        </div>
    </div>
</template>

<style scoped>
/* Scoped styles can be minimal now with Tailwind classes */
.animate-pulse-slow {
    animation: pulse 4s cubic-bezier(0.4, 0, 0.6, 1) infinite;
}
</style>
