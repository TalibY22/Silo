<script setup>
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import { API_URL, setToken } from '@/service/api';

const router = useRouter();
const email = ref('admin');
const password = ref('');
const loading = ref(false);
const errorMsg = ref('');

async function handleLogin() {
    loading.value = true;
    errorMsg.value = '';
    try {
        const res = await fetch(`${API_URL}/auth/login`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username: email.value, password: password.value })
        });
        const data = await res.json();
        if (!res.ok) {
            throw new Error(data.error || 'Authentication failed');
        }
        setToken(data.token, data.user);
        router.push('/');
    } catch (err) {
        errorMsg.value = err.message || 'Connection failed';
    } finally {
        loading.value = false;
    }
}
</script>

<template>
    <div class="min-h-screen flex items-center justify-center px-4" style="background-color: #FFF1E4;">
        <div class="w-full max-w-sm rounded-2xl p-8 shadow-sm" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
            <div class="mb-8">
                <div class="flex items-center gap-2.5 mb-2">
                    <div class="w-9 h-9 rounded-lg flex items-center justify-center" style="background-color: #FFD6DC;">
                        <i class="pi pi-shield text-lg" style="color: #CB7087;"></i>
                    </div>
                    <h1 class="text-xl font-semibold tracking-tight" style="color: #2F2026;">Silo EDR</h1>
                </div>
                <p class="text-sm" style="color: #6E565F;">Sign in to manage endpoints and telemetry.</p>
            </div>

            <form @submit.prevent="handleLogin" class="space-y-4">
                <div v-if="errorMsg" class="p-3 rounded-lg text-xs" style="background-color: #FFD6DC; border: 1px solid #CB7087; color: #7D394B;">
                    {{ errorMsg }}
                </div>

                <div>
                    <label for="email" class="block text-xs font-medium mb-1.5" style="color: #6E565F;">Username</label>
                    <InputText id="email" v-model="email" class="w-full" placeholder="admin" autocomplete="username" />
                </div>

                <div>
                    <label for="password" class="block text-xs font-medium mb-1.5" style="color: #6E565F;">Password</label>
                    <Password
                        id="password"
                        v-model="password"
                        class="w-full"
                        inputClass="w-full"
                        :feedback="false"
                        toggleMask
                        placeholder="Enter password"
                    />
                </div>

                <Button type="submit" label="Sign in" class="w-full mt-2" :loading="loading" />
            </form>
        </div>
    </div>
</template>
