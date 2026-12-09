<script setup>
import { useLayout } from '@/layout/composables/layout';
import { ref, onMounted, onBeforeUnmount } from 'vue';
import { useRouter } from 'vue-router';
import { clearToken } from '@/service/api';

const { toggleMenu } = useLayout();
const router = useRouter();

const currentTime = ref('');
const currentUser = ref(localStorage.getItem('silo_user') || 'admin');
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

function signOut() {
    clearToken();
    router.push('/auth/login');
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
    <div class="layout-topbar" style="background-color: #FFF1E4; border-bottom: 1px solid #EDBECA;">
        <div class="layout-topbar-logo-container">
            <button class="layout-menu-button layout-topbar-action" style="color: #2F2026;" @click="toggleMenu">
                <i class="pi pi-bars"></i>
            </button>
            <router-link to="/" class="layout-topbar-logo gap-2.5">
                <i class="pi pi-shield text-xl" style="color: #CB7087;"></i>
                <span class="text-lg font-semibold tracking-tight" style="color: #2F2026;">Silo EDR</span>
            </router-link>
        </div>

        <div class="layout-topbar-actions flex items-center gap-3">
            <span class="hidden sm:inline-flex items-center gap-1.5 text-xs font-mono px-2.5 py-1 rounded-md" style="background-color: #FFFFFF; border: 1px solid #EDBECA; color: #6E565F;">
                <i class="pi pi-clock text-xs" style="color: #CB7087;"></i>
                {{ currentTime }}
            </span>

            <span class="inline-flex items-center gap-1.5 text-xs px-2.5 py-1 rounded-md font-medium" style="background-color: #FFD6DC; color: #2F2026;">
                <i class="pi pi-user text-xs" style="color: #CB7087;"></i>
                {{ currentUser }}
            </span>

            <button
                @click="signOut"
                class="inline-flex items-center gap-1.5 text-xs px-3 py-1.5 rounded-md font-medium transition cursor-pointer"
                style="background-color: #FFFFFF; border: 1px solid #EDBECA; color: #2F2026;"
                title="Sign Out"
            >
                <i class="pi pi-sign-out text-xs" style="color: #CB7087;"></i>
                <span class="hidden sm:inline">Sign Out</span>
            </button>
        </div>
    </div>
</template>
