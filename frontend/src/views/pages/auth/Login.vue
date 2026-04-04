<script setup>
import { ref, onMounted } from 'vue';
import { useRouter } from 'vue-router';

const router = useRouter();
const email = ref('');
const password = ref('');
const rememberMe = ref(false);
const loading = ref(false);
const terminalText = ref('');
const showCursor = ref(true);

const version = 'v2.4.0-build.892';
const serverStatus = 'ONLINE';

onMounted(() => {
    const text = "INITIALIZING SECURE CONNECTION...";
    let i = 0;
    const typeWriter = setInterval(() => {
        if (i < text.length) {
            terminalText.value += text.charAt(i);
            i++;
        } else {
            clearInterval(typeWriter);
        }
    }, 50);

    setInterval(() => {
        showCursor.value = !showCursor.value;
    }, 500);
});

function handleLogin() {
    loading.value = true;
    setTimeout(() => {
        router.push('/');
    }, 1500);
}
</script>

<template>
    <div class="login-wrapper font-mono">
        <div class="background-grid"></div>
        <div class="scanlines"></div>
        
        <div class="login-container relative z-10 w-full max-w-md p-6">
            
            <!-- Terminal Header -->
            <div class="border border-cyan-500/30 bg-black/80 backdrop-blur-md p-4 rounded-t-lg shadow-[0_0_15px_rgba(6,182,212,0.15)] relative overflow-hidden">
                <div class="absolute top-0 left-0 w-full h-1 bg-gradient-to-r from-transparent via-cyan-500 to-transparent opacity-50"></div>
                
                <div class="flex items-center justify-between mb-4 border-b border-cyan-500/20 pb-2">
                    <div class="flex items-center gap-2">
                        <div class="w-2 h-2 rounded-full bg-red-500/80 animate-pulse"></div>
                        <div class="w-2 h-2 rounded-full bg-yellow-500/80"></div>
                        <div class="w-2 h-2 rounded-full bg-green-500/80"></div>
                    </div>
                </div>
                <div class="font-mono text-sm text-cyan-300">
                    <span class="text-green-500">root@c2-server:~$</span> {{ terminalText }}<span class="inline-block w-2 h-4 bg-cyan-400 ml-1 align-middle" :class="{ 'opacity-0': !showCursor }"></span>
                </div>
            </div>

            <!-- Login Card -->
            <div class="border-x border-b border-cyan-500/30 bg-black/90 p-8 relative overflow-hidden group rounded-b-lg">
                <!-- Corner Accents -->
                <div class="absolute bottom-0 right-0 w-16 h-16 border-b-2 border-r-2 border-cyan-500/50 rounded-br-lg"></div>

                <div class="text-center mb-10">
                    <h1 class="text-4xl font-black text-white mb-2 tracking-tighter">SILO<span class="text-cyan-500">EDR</span></h1>
                    <div class="h-px w-24 bg-cyan-500/50 mx-auto my-4"></div>
                    <p class="text-cyan-400/60 text-xs tracking-[0.3em] uppercase">Command & Control Interface</p>
                </div>

                <form @submit.prevent="handleLogin" class="space-y-6">
                    <div class="space-y-2">
                        <label for="email" class="text-xs text-cyan-300 uppercase tracking-widest block pl-1">
                            > Operator ID
                        </label>
                        <div class="relative group">
                            <InputText 
                                id="email" 
                                v-model="email" 
                                class="w-full !bg-black/50 !border !border-cyan-500/30 !text-cyan-100 !p-3 !pl-4 focus:!border-cyan-400 focus:!ring-1 focus:!ring-cyan-400/50 transition-all font-mono placeholder:text-cyan-800"
                                placeholder="ENTER_ID"
                            />
                        </div>
                    </div>

                    <div class="space-y-2">
                        <label for="password" class="text-xs text-cyan-300 uppercase tracking-widest block pl-1">
                            > Access Key
                        </label>
                        <div class="relative">
                            <Password 
                                id="password" 
                                v-model="password" 
                                class="w-full"
                                :inputClass="'w-full !bg-black/50 !border !border-cyan-500/30 !text-cyan-100 !p-3 !pl-4 focus:!border-cyan-400 focus:!ring-1 focus:!ring-cyan-400/50 transition-all font-mono placeholder:text-cyan-800'"
                                :feedback="false"
                                toggleMask
                                placeholder="ENTER_KEY"
                            />
                        </div>
                    </div>

                    <div class="flex items-center justify-between pt-4">
                        <div class="flex items-center gap-2">
                            <Checkbox v-model="rememberMe" binary inputId="remember" class="!border-cyan-500/50" />
                            <label for="remember" class="text-xs text-cyan-400/80 cursor-pointer hover:text-cyan-300 transition-colors">PERSIST_SESSION</label>
                        </div>
                    </div>

                    <Button 
                        type="submit" 
                        label="ESTABLISH_UPLINK" 
                        :loading="loading"
                        class="w-full !bg-cyan-900/20 hover:!bg-cyan-800/30 !border !border-cyan-500/50 !text-cyan-300 hover:!text-white transition-all p-4 font-mono font-bold tracking-widest mt-6 group relative overflow-hidden"
                    >
                        <template #icon>
                            <span class="mr-2 animate-pulse text-cyan-400">></span>
                        </template>
                    </Button>
                </form>

                <div class="mt-8 pt-6 border-t border-cyan-500/10 flex justify-between items-center text-[10px] text-cyan-600/60 font-mono">
                    <span>SYS_STATUS: <span class="text-green-500/80 animate-pulse">{{ serverStatus }}</span></span>
                    <span>{{ version }}</span>
                </div>
            </div>
        </div>

        <div class="fixed bottom-4 left-4 text-[10px] text-cyan-900 font-mono select-none">
            UNAUTHORIZED ACCESS IS PROHIBITED. ALL ACTIVITIES LOGGED. IP: 192.168.1.X
        </div>
    </div>
</template>

<style scoped>
.login-wrapper {
    min-height: 100vh;
    background-color: #050505;
    display: flex;
    align-items: center;
    justify-content: center;
    position: relative;
    overflow: hidden;
}

.background-grid {
    position: absolute;
    inset: 0;
    background-image: 
        linear-gradient(rgba(6, 182, 212, 0.05) 1px, transparent 1px),
        linear-gradient(90deg, rgba(6, 182, 212, 0.05) 1px, transparent 1px);
    background-size: 40px 40px;
    mask-image: radial-gradient(circle at center, black 0%, transparent 80%);
}

.scanlines {
    background: linear-gradient(
        to bottom,
        rgba(255,255,255,0),
        rgba(255,255,255,0) 50%,
        rgba(0,0,0,0.2) 50%,
        rgba(0,0,0,0.2)
    );
    background-size: 100% 4px;
    position: absolute;
    inset: 0;
    pointer-events: none;
    z-index: 20;
    opacity: 0.6;
}

/* Override PrimeVue styles locally to ensure theme consistency */
:deep(.p-password) {
    width: 100%;
}
:deep(.p-checkbox-box) {
    background: rgba(0,0,0,0.5);
    border-color: rgba(6, 182, 212, 0.3);
}
:deep(.p-checkbox.p-highlight .p-checkbox-box) {
    background: rgba(6, 182, 212, 0.5);
    border-color: rgba(6, 182, 212, 0.8);
}
</style>
