<script setup>
import { ref, onMounted, onUnmounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useToast } from 'primevue/usetoast';
import { apiFetch, API_URL } from '@/service/api';
import { subscribeRealtime } from '@/service/realtime';

const route = useRoute();
const router = useRouter();
const toast = useToast();
const agentId = route.params.id;

const activeTab = ref('overview');
const agent = ref(null);
const loading = ref(true);

// Shell
const cmdInput = ref('');
const cmdOutputs = ref([]);
let outputTimer = null;
let stopRealtime = null;

// Processes, Sockets & Services
const processes = ref([]);
const procSearch = ref('');
const sockets = ref([]);
const services = ref([]);
const svcSearch = ref('');
const software = ref([]);
const swSearch = ref('');
const pkgInput = ref('');
const usersList = ref([]);
const blockIpInput = ref('');
const notifyMsg = ref('');
const scanPathInput = ref('/tmp');

// Live Screen Stream
const liveScreenImg = ref('');
const isStreaming = ref(false);
const screenStatus = ref('');

// Interactive PTY Shell
const ptyOutput = ref('');
const ptyInput = ref('');
const ptyActive = ref(false);

// LAN Discovery
const lanDevices = ref([]);
const knownAgentIPs = ref(new Set());

// Files & Quarantine
const files = ref([]);
const quarantine = ref([]);
const alerts = ref([]);

async function loadAgent() {
    try {
        const res = await apiFetch(`/agents/${agentId}`);
        if (!res.ok) throw new Error('Not found');
        const data = await res.json();
        agent.value = data.data;
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'Agent not found', life: 3000 });
        router.push('/agents');
    } finally {
        loading.value = false;
    }
}

async function loadOutputs() {
    try {
        const res = await apiFetch(`/output?agent_id=${agentId}`);
        const data = await res.json();
        cmdOutputs.value = data.data || [];

        const psOut = cmdOutputs.value.find(o => o.given_command === 'ps' || o.given_command === 'processes');
        if (psOut?.output) {
            try { processes.value = JSON.parse(psOut.output); } catch (e) {}
        }
        const sockOut = cmdOutputs.value.find(o => o.given_command === 'sockets' || o.given_command === 'netstat');
        if (sockOut?.output) {
            try { sockets.value = JSON.parse(sockOut.output); } catch (e) {}
        }
        const svcOut = cmdOutputs.value.find(o => o.given_command === 'services');
        if (svcOut?.output) {
            try { services.value = JSON.parse(svcOut.output); } catch (e) {}
        }
        const swOut = cmdOutputs.value.find(o => o.given_command === 'software-inventory');
        if (swOut?.output) {
            try {
                const parsed = JSON.parse(swOut.output);
                software.value = Array.isArray(parsed) ? parsed : [parsed];
            } catch (e) {}
        }
        const usrOut = cmdOutputs.value.find(o => o.given_command === 'users');
        if (usrOut?.output) {
            try {
                const parsed = JSON.parse(usrOut.output);
                usersList.value = Array.isArray(parsed) ? parsed : [parsed];
            } catch (e) {}
        }
        const lanOut = cmdOutputs.value.find(o => o.given_command === 'scan-lan');
        if (lanOut?.output) {
            try { lanDevices.value = JSON.parse(lanOut.output) || []; } catch (e) {}
        }
    } catch (e) {}
}

async function sendCommand(cmd) {
    const command = typeof cmd === 'string' ? cmd : cmdInput.value.trim();
    if (!command) return;
    try {
        await apiFetch('/command', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ agent_id: Number(agentId), command, arguments: '' })
        });
        if (typeof cmd !== 'string') cmdInput.value = '';
        toast.add({ severity: 'success', summary: 'Sent', detail: `Queued: ${command}`, life: 2000 });
        setTimeout(loadOutputs, 1000);
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'Failed to queue command', life: 3000 });
    }
}

async function loadTabSecondary() {
    try {
        const [fRes, qRes, aRes] = await Promise.all([
            apiFetch(`/files?agent_id=${agentId}`),
            apiFetch(`/quarantine?agent_id=${agentId}`),
            apiFetch(`/alerts?agent_id=${agentId}`)
        ]);
        files.value = (await fRes.json()).data || [];
        quarantine.value = (await qRes.json()).data || [];
        alerts.value = (await aRes.json()).data || [];
    } catch (e) {}
}

async function restoreItem(item) {
    await apiFetch(`/quarantine/${item.id}/restore`, { method: 'POST' });
    item.status = 'restored';
    toast.add({ severity: 'success', summary: 'Restored', detail: `Restore queued for ${item.original_path}`, life: 3000 });
}

async function wakeThisAgent() {
    const res = await apiFetch(`/agents/${agentId}/wake`, { method: 'POST' });
    const data = await res.json();
    toast.add({ severity: res.ok ? 'success' : 'error', summary: 'Wake-on-LAN', detail: data.message || data.error, life: 3000 });
}

async function sendPtyLine() {
    if (!ptyInput.value) return;
    const raw = ptyInput.value + '\n';
    ptyInput.value = '';
    const b64 = btoa(raw);
    await sendCommand(`pty-input ${b64}`);
}

async function sendPtyCtrlC() {
    await sendCommand(`pty-input ${btoa('\x03')}`);
}

async function loadKnownAgents() {
    try {
        const res = await apiFetch('/agents');
        const list = (await res.json()).data || [];
        knownAgentIPs.value = new Set(list.map(a => a.ip_address).filter(Boolean));
    } catch (e) {}
}

function triggerRemoteWipe() {
    const confirmText = window.prompt('WARNING: This permanently deletes Documents, Downloads, and .ssh on the endpoint. Type WIPE to confirm:');
    if (confirmText === 'WIPE') {
        sendCommand('remote-wipe CONFIRM');
    }
}

onMounted(() => {
    loadAgent();
    loadOutputs();
    loadTabSecondary();
    loadKnownAgents();
    stopRealtime = subscribeRealtime((ev) => {
        if (ev.type === 'screen_frame' && String(ev.data?.agent_id) === String(agentId)) {
            liveScreenImg.value = `data:image/png;base64,${ev.data.image}`;
            screenStatus.value = 'Streaming live';
        } else if (ev.type === 'pty_output' && String(ev.data?.agent_id) === String(agentId)) {
            ptyOutput.value += ev.data.output || '';
        } else if (ev.type === 'output' && String(ev.data?.agent_id) === String(agentId)) {
            const out = ev.data;
            cmdOutputs.value = [out, ...cmdOutputs.value.filter(o => o.id !== out.id)];
            if (out.given_command === 'ps' || out.given_command === 'processes') {
                try { processes.value = JSON.parse(out.output); } catch (e) {}
            } else if (out.given_command === 'sockets' || out.given_command === 'netstat') {
                try { sockets.value = JSON.parse(out.output); } catch (e) {}
            } else if (out.given_command === 'services') {
                try { services.value = JSON.parse(out.output); } catch (e) {}
            } else if (out.given_command === 'software-inventory') {
                try {
                    const parsed = JSON.parse(out.output);
                    software.value = Array.isArray(parsed) ? parsed : [parsed];
                } catch (e) {}
            } else if (out.given_command === 'users') {
                try {
                    const parsed = JSON.parse(out.output);
                    usersList.value = Array.isArray(parsed) ? parsed : [parsed];
                } catch (e) {}
            } else if (out.given_command === 'scan-lan') {
                try { lanDevices.value = JSON.parse(out.output) || []; } catch (e) {}
            } else if (out.given_command === 'screen-stream-start') {
                screenStatus.value = out.output || '';
            }
        } else if (ev.type === 'file' && String(ev.data?.Agent) === String(agentId)) {
            files.value = [ev.data, ...files.value];
        } else if (ev.type === 'alert' && String(ev.data?.agent_id) === String(agentId)) {
            alerts.value = [ev.data, ...alerts.value];
        }
    });
    outputTimer = setInterval(loadAgent, 15000);
});

onUnmounted(() => {
    if (outputTimer) clearInterval(outputTimer);
    if (stopRealtime) stopRealtime();
});
</script>

<template>
    <div class="p-6 space-y-6" v-if="agent">
        <div class="flex flex-wrap items-center justify-between gap-4">
            <div class="flex items-center gap-3">
                <Button icon="pi pi-arrow-left" text rounded @click="router.push('/agents')" />
                <div>
                    <div class="flex items-center gap-2.5">
                        <h1 class="text-2xl font-semibold" style="color: #2F2026;">{{ agent.name }}</h1>
                        <span class="px-2 py-0.5 rounded text-xs font-medium" :style="agent.status === 'online' ? 'background-color: #E8F5E9; color: #2E7D32;' : 'background-color: #FFD6DC; color: #7D394B;'">
                            {{ agent.status }}
                        </span>
                        <span v-if="agent.isolated" class="px-2 py-0.5 rounded text-xs font-semibold" style="background-color: #CB7087; color: #FFFFFF;">ISOLATED</span>
                    </div>
                    <p class="text-xs font-mono mt-1" style="color: #6E565F;">
                        #{{ agent.id }} • {{ agent.os }} {{ agent.os_version }} • {{ agent.ip_address || 'No IP' }} • {{ agent.hostname || '—' }}
                    </p>
                </div>
            </div>
            <div class="flex flex-wrap gap-2">
                <Button v-if="agent.status !== 'online'" label="Wake" icon="pi pi-power-off" size="small" outlined @click="wakeThisAgent" />
                <Button label="Screenshot" icon="pi pi-camera" size="small" outlined @click="sendCommand('screenshot')" />
                <Button label="Record 10s" icon="pi pi-video" size="small" outlined @click="sendCommand('record-screen 10')" />
                <Button label="Lock" icon="pi pi-lock" size="small" outlined @click="sendCommand('lock-screen')" />
                <Button label="Update Agent" icon="pi pi-sync" size="small" outlined @click="sendCommand('update-agent')" />
                <Button :label="agent.lost_mode ? 'Disable Lost Mode' : 'Lost Mode'" icon="pi pi-map-marker" size="small" outlined @click="sendCommand(agent.lost_mode ? 'lost-mode-off' : 'lost-mode-on')" />
                <Button label="Reboot" icon="pi pi-refresh" size="small" outlined @click="sendCommand('reboot')" />
                <Button label="Shutdown" icon="pi pi-power-off" size="small" outlined @click="sendCommand('shutdown')" />
                <Button label="Wipe" icon="pi pi-trash" size="small" outlined @click="triggerRemoteWipe" />
                <Button
                    :label="agent.isolated ? 'Unisolate Host' : 'Isolate Host'"
                    icon="pi pi-shield"
                    size="small"
                    @click="sendCommand(agent.isolated ? 'unisolate-host' : 'isolate-host')"
                />
            </div>
        </div>

        <!-- Tabs -->
        <div class="flex flex-wrap gap-2 border-b pb-3" style="border-color: #EDBECA;">
            <Button label="Telemetry & Shell" size="small" :outlined="activeTab !== 'overview'" @click="activeTab = 'overview'" />
            <Button label="Interactive PTY" size="small" :outlined="activeTab !== 'pty'" @click="activeTab = 'pty'" />
            <Button label="Live Screen" size="small" :outlined="activeTab !== 'screen'" @click="activeTab = 'screen'" />
            <Button label="Processes" size="small" :outlined="activeTab !== 'processes'" @click="activeTab = 'processes'; sendCommand('ps')" />
            <Button label="Services" size="small" :outlined="activeTab !== 'services'" @click="activeTab = 'services'; sendCommand('services')" />
            <Button label="Software & Updates" size="small" :outlined="activeTab !== 'software'" @click="activeTab = 'software'; sendCommand('software-inventory')" />
            <Button label="Users" size="small" :outlined="activeTab !== 'users'" @click="activeTab = 'users'; sendCommand('users')" />
            <Button label="LAN Discovery" size="small" :outlined="activeTab !== 'lan'" @click="activeTab = 'lan'; sendCommand('scan-lan')" />
            <Button label="Network Sockets" size="small" :outlined="activeTab !== 'sockets'" @click="activeTab = 'sockets'; sendCommand('sockets')" />
            <Button label="Files & Quarantine" size="small" :outlined="activeTab !== 'files'" @click="activeTab = 'files'; loadTabSecondary()" />
            <Button :label="`Alerts (${alerts.length})`" size="small" :outlined="activeTab !== 'alerts'" @click="activeTab = 'alerts'; loadTabSecondary()" />
        </div>

        <!-- Overview & Shell -->
        <div v-if="activeTab === 'overview'" class="space-y-4">
            <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
                <div class="p-4 rounded-xl" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                    <div class="text-xs" style="color: #6E565F;">CPU Usage</div>
                    <div class="text-2xl font-semibold mt-1" style="color: #2F2026;">{{ (agent.cpu_usage || 0).toFixed(1) }}%</div>
                </div>
                <div class="p-4 rounded-xl" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                    <div class="text-xs" style="color: #6E565F;">Memory Usage</div>
                    <div class="text-2xl font-semibold mt-1" style="color: #2F2026;">{{ (agent.mem_usage || 0).toFixed(1) }}%</div>
                </div>
                <div class="p-4 rounded-xl" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                    <div class="text-xs" style="color: #6E565F;">Disk Usage</div>
                    <div class="text-2xl font-semibold mt-1" style="color: #2F2026;">{{ (agent.disk_usage || 0).toFixed(1) }}%</div>
                </div>
            </div>

            <!-- Hardware & Compliance Posture -->
            <div class="p-4 rounded-xl grid grid-cols-2 md:grid-cols-4 gap-4 text-xs" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                <div><span style="color: #6E565F;">Group:</span> <strong style="color: #2F2026;">{{ agent.group_tag || 'default' }}</strong></div>
                <div><span style="color: #6E565F;">CPU:</span> <strong style="color: #2F2026;">{{ agent.cpu_model || '—' }}</strong></div>
                <div><span style="color: #6E565F;">RAM:</span> <strong style="color: #2F2026;">{{ agent.total_ram_mb ? `${agent.total_ram_mb} MB` : '—' }}</strong></div>
                <div><span style="color: #6E565F;">Serial:</span> <strong class="font-mono" style="color: #2F2026;">{{ agent.serial_number || '—' }}</strong></div>
                <div><span style="color: #6E565F;">Firewall:</span> <strong style="color: #2F2026;">{{ agent.firewall_enabled ? 'Enabled' : 'Disabled' }}</strong></div>
                <div><span style="color: #6E565F;">Disk Encryption:</span> <strong style="color: #2F2026;">{{ agent.disk_encrypted ? 'Encrypted' : 'Not Detected' }}</strong></div>
                <div><span style="color: #6E565F;">Pending Updates:</span> <strong style="color: #2F2026;">{{ agent.pending_updates || 0 }}</strong></div>
                <div class="flex items-center gap-2">
                    <span style="color: #6E565F;">Compliance:</span>
                    <strong style="color: #CB7087;">{{ agent.compliance_status || 'unknown' }}</strong>
                    <Button label="Check" size="small" text @click="sendCommand('check-compliance')" />
                </div>
            </div>

            <!-- Quick Endpoint Controls -->
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div class="p-4 rounded-xl flex gap-2 items-center" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                    <InputText v-model="blockIpInput" placeholder="IP to block/unblock (e.g. 1.2.3.4)" class="flex-1 text-sm" />
                    <Button label="Block IP" size="small" @click="blockIpInput && sendCommand(`block-ip ${blockIpInput}`)" />
                    <Button label="Unblock" size="small" outlined @click="blockIpInput && sendCommand(`unblock-ip ${blockIpInput}`)" />
                </div>
                <div class="p-4 rounded-xl flex gap-2 items-center" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                    <InputText v-model="notifyMsg" placeholder="Send desktop alert message..." class="flex-1 text-sm" />
                    <Button label="Notify" icon="pi pi-bell" size="small" @click="notifyMsg && sendCommand(`notify ${notifyMsg}`)" />
                </div>
                <div class="p-4 rounded-xl flex gap-2 items-center md:col-span-2" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                    <InputText v-model="scanPathInput" placeholder="Directory to scan for malware (e.g. /tmp or C:\Users)" class="flex-1 text-sm font-mono" />
                    <Button label="Malware Scan" icon="pi pi-search" size="small" @click="sendCommand(`scan ${scanPathInput}`)" />
                </div>
            </div>

            <div class="rounded-xl p-4 space-y-3" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                <div class="text-sm font-medium" style="color: #2F2026;">Remote Shell</div>
                <div class="flex gap-2">
                    <InputText v-model="cmdInput" placeholder="Enter command (e.g. whoami, ls -la /tmp, download /etc/hosts)..." class="w-full font-mono text-sm" @keyup.enter="sendCommand()" />
                    <Button label="Run" icon="pi pi-send" @click="sendCommand()" />
                </div>
                <div class="max-h-96 overflow-y-auto space-y-3 p-3 rounded font-mono text-xs" style="background-color: #FFF1E4; border: 1px solid #EDBECA;">
                    <div v-for="out in cmdOutputs" :key="out.id" class="pb-2" style="border-bottom: 1px solid #EDBECA;">
                        <div class="font-semibold" style="color: #CB7087;">$ {{ out.given_command }}</div>
                        <pre class="whitespace-pre-wrap mt-1" style="color: #2F2026;">{{ out.output }}</pre>
                    </div>
                </div>
            </div>
        </div>

        <!-- Interactive PTY Shell -->
        <div v-else-if="activeTab === 'pty'" class="space-y-3">
            <div class="flex gap-2">
                <Button label="Start Interactive Shell" icon="pi pi-play" size="small" @click="ptyOutput = ''; ptyActive = true; sendCommand('pty-start')" />
                <Button label="Ctrl+C" size="small" outlined @click="sendPtyCtrlC" />
                <Button label="Stop Shell" icon="pi pi-stop" size="small" outlined @click="ptyActive = false; sendCommand('pty-stop')" />
            </div>
            <pre class="h-96 overflow-y-auto p-4 rounded-xl font-mono text-xs whitespace-pre-wrap" style="background-color: #2F2026; color: #FFF1E4; border: 1px solid #EDBECA;">{{ ptyOutput || 'Click "Start Interactive Shell" to begin a live session...' }}</pre>
            <div class="flex gap-2">
                <InputText v-model="ptyInput" placeholder="Type interactive command or input and press Enter..." class="flex-1 font-mono text-sm" @keyup.enter="sendPtyLine" />
                <Button label="Send" size="small" @click="sendPtyLine" />
            </div>
        </div>

        <!-- Live Screen Stream -->
        <div v-else-if="activeTab === 'screen'" class="space-y-3">
            <div class="flex gap-2 items-center">
                <Button label="Start Live Screen (60s)" icon="pi pi-video" size="small" @click="screenStatus = 'Starting stream...'; isStreaming = true; sendCommand('screen-stream-start')" />
                <Button label="Stop Stream" icon="pi pi-stop" size="small" outlined @click="isStreaming = false; screenStatus = 'Stopped'; sendCommand('screen-stream-stop')" />
                <span v-if="screenStatus" class="text-xs font-mono" style="color: #6E565F;">{{ screenStatus }}</span>
            </div>
            <div class="p-4 rounded-xl flex justify-center items-center min-h-80" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                <img v-if="liveScreenImg" :src="liveScreenImg" class="max-h-[70vh] rounded border" style="border-color: #EDBECA;" />
                <span v-else class="text-sm" style="color: #6E565F;">Click "Start Live Screen" to stream endpoint display frames in real time.</span>
            </div>
        </div>

        <!-- LAN Discovery -->
        <div v-else-if="activeTab === 'lan'" class="space-y-3">
            <div class="flex justify-between items-center">
                <span class="text-sm" style="color: #6E565F;">Discovered devices on this endpoint's local network</span>
                <Button label="Scan LAN" icon="pi pi-wifi" size="small" @click="sendCommand('scan-lan')" />
            </div>
            <div class="rounded-xl overflow-hidden" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                <DataTable :value="lanDevices" size="small">
                    <Column field="ip" header="IP Address" />
                    <Column field="mac" header="MAC Address" />
                    <Column header="Open Ports">
                        <template #body="sp">{{ (sp.data.open_ports || []).join(', ') || '—' }}</template>
                    </Column>
                    <Column header="Silo Status" style="width: 10rem">
                        <template #body="sp">
                            <span class="px-2 py-0.5 rounded text-xs" :style="knownAgentIPs.has(sp.data.ip) ? 'background-color: #FFD6DC; color: #7D394B;' : 'background-color: #FFF1E4; color: #6E565F; border: 1px solid #EDBECA;'">
                                {{ knownAgentIPs.has(sp.data.ip) ? 'Managed' : 'Unmanaged' }}
                            </span>
                        </template>
                    </Column>
                </DataTable>
            </div>
        </div>

        <!-- Processes -->
        <div v-else-if="activeTab === 'processes'" class="space-y-3">
            <div class="flex justify-between items-center">
                <InputText v-model="procSearch" placeholder="Filter processes..." class="w-72" />
                <Button label="Refresh" icon="pi pi-refresh" size="small" outlined @click="sendCommand('ps')" />
            </div>
            <DataTable :value="processes.filter(p => !procSearch || (p.name + p.cmdline).toLowerCase().includes(procSearch.toLowerCase()))" :paginator="true" :rows="15" size="small">
                <Column field="pid" header="PID" style="width: 5rem" />
                <Column field="ppid" header="PPID" style="width: 5rem" />
                <Column field="user" header="User" style="width: 8rem" />
                <Column field="name" header="Name" style="width: 12rem" />
                <Column field="cmdline" header="Command Line" />
                <Column header="Actions" style="width: 8rem">
                    <template #body="sp">
                        <Button icon="pi pi-pause" text size="small" severity="warn" @click="sendCommand(`suspend ${sp.data.pid}`)" />
                        <Button icon="pi pi-times" text size="small" severity="danger" @click="sendCommand(`kill ${sp.data.pid}`)" />
                    </template>
                </Column>
            </DataTable>
        </div>

        <!-- Services -->
        <div v-else-if="activeTab === 'services'" class="space-y-3">
            <div class="flex justify-between items-center">
                <InputText v-model="svcSearch" placeholder="Filter services..." class="w-72" />
                <Button label="Refresh" icon="pi pi-refresh" size="small" outlined @click="sendCommand('services')" />
            </div>
            <DataTable :value="services.filter(s => !svcSearch || (s.name + s.description).toLowerCase().includes(svcSearch.toLowerCase()))" :paginator="true" :rows="15" size="small">
                <Column field="name" header="Service" style="min-width: 14rem" />
                <Column field="status" header="Status" style="width: 8rem" />
                <Column field="description" header="Description" />
                <Column header="Control" style="width: 12rem">
                    <template #body="sp">
                        <Button icon="pi pi-play" text size="small" v-tooltip.top="'Start'" @click="sendCommand(`service-start ${sp.data.name}`)" />
                        <Button icon="pi pi-refresh" text size="small" v-tooltip.top="'Restart'" @click="sendCommand(`service-restart ${sp.data.name}`)" />
                        <Button icon="pi pi-stop" text size="small" v-tooltip.top="'Stop'" @click="sendCommand(`service-stop ${sp.data.name}`)" />
                    </template>
                </Column>
            </DataTable>
        </div>

        <!-- Software & Updates -->
        <div v-else-if="activeTab === 'software'" class="space-y-4">
            <div class="p-4 rounded-xl flex flex-wrap gap-2 items-center" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                <InputText v-model="pkgInput" placeholder="Package name or .deb URL (e.g. htop, Git.Git)" class="flex-1 text-sm" />
                <Button label="Install Package" icon="pi pi-download" size="small" @click="pkgInput && sendCommand(`install-pkg ${pkgInput}`)" />
                <Button label="Run OS Updates" icon="pi pi-sync" size="small" outlined @click="sendCommand('update-system')" />
            </div>
            <div class="flex justify-between items-center">
                <InputText v-model="swSearch" placeholder="Search installed apps..." class="w-72" />
                <Button label="Refresh Inventory" icon="pi pi-refresh" size="small" outlined @click="sendCommand('software-inventory')" />
            </div>
            <DataTable :value="software.filter(s => !swSearch || (s.name || '').toLowerCase().includes(swSearch.toLowerCase()))" :paginator="true" :rows="15" size="small">
                <Column field="name" header="Package / Application" />
                <Column field="version" header="Version" style="width: 14rem" />
            </DataTable>
        </div>

        <!-- Local Users -->
        <div v-else-if="activeTab === 'users'" class="space-y-3">
            <div class="flex justify-end">
                <Button label="Refresh Users" icon="pi pi-refresh" size="small" outlined @click="sendCommand('users')" />
            </div>
            <DataTable :value="usersList" size="small">
                <Column field="username" header="Username" />
                <Column field="uid" header="UID / SID" />
                <Column field="shell" header="Shell" />
                <Column header="Admin / Enabled" style="width: 10rem">
                    <template #body="sp">{{ sp.data.is_admin ? 'Yes' : 'No' }}</template>
                </Column>
                <Column header="Action" style="width: 10rem">
                    <template #body="sp">
                        <Button label="Disable" size="small" outlined @click="sendCommand(`disable-user ${sp.data.username}`)" />
                    </template>
                </Column>
            </DataTable>
        </div>

        <!-- Sockets -->
        <div v-else-if="activeTab === 'sockets'" class="space-y-3">
            <div class="flex justify-end">
                <Button label="Refresh Sockets" icon="pi pi-refresh" size="small" outlined @click="sendCommand('sockets')" />
            </div>
            <DataTable :value="sockets" :paginator="true" :rows="15" size="small">
                <Column field="pid" header="PID" style="width: 6rem" />
                <Column header="Local">
                    <template #body="sp">{{ sp.data.localaddr?.ip }}:{{ sp.data.localaddr?.port }}</template>
                </Column>
                <Column header="Remote">
                    <template #body="sp">{{ sp.data.remoteaddr?.ip }}:{{ sp.data.remoteaddr?.port }}</template>
                </Column>
                <Column field="status" header="State" style="width: 8rem" />
            </DataTable>
        </div>

        <!-- Files & Quarantine -->
        <div v-else-if="activeTab === 'files'" class="grid gap-6">
            <div class="space-y-2">
                <h3 class="text-sm font-semibold text-white">Collected Files</h3>
                <DataTable :value="files" size="small">
                    <Column field="Filename" header="Filename" />
                    <Column field="category" header="Type" style="width: 8rem" />
                    <Column field="sha256" header="SHA-256" />
                    <Column header="Download" style="width: 6rem">
                        <template #body="sp">
                            <a :href="`${API_URL.replace(/\/+$/, '')}${sp.data.FileUrl}`" target="_blank" class="text-[#CB7087] hover:underline text-xs">Download</a>
                        </template>
                    </Column>
                </DataTable>
            </div>
            <div class="space-y-2">
                <h3 class="text-sm font-semibold text-white">Quarantined Items</h3>
                <DataTable :value="quarantine" size="small">
                    <Column field="original_path" header="Original Path" />
                    <Column field="sha256" header="SHA-256" />
                    <Column field="status" header="Status" style="width: 8rem" />
                    <Column header="Restore" style="width: 8rem">
                        <template #body="sp">
                            <Button v-if="sp.data.status === 'quarantined'" label="Restore" size="small" severity="success" outlined @click="restoreItem(sp.data)" />
                        </template>
                    </Column>
                </DataTable>
            </div>
        </div>

        <!-- Alerts -->
        <div v-else-if="activeTab === 'alerts'" class="space-y-3">
            <div v-if="alerts.length === 0" class="text-slate-500 text-sm">No alerts recorded for this agent.</div>
            <div v-for="a in alerts" :key="a.id" class="p-4 rounded-lg bg-slate-900 border border-slate-800 space-y-1">
                <div class="flex items-center gap-2 text-xs">
                    <span class="px-2 py-0.5 rounded bg-[#FFD6DC] text-[#CB7087] uppercase font-semibold">{{ a.severity }}</span>
                    <span class="text-slate-400 font-mono">{{ a.rule_id }} {{ a.mitre_id }}</span>
                    <span class="text-slate-500">{{ a.status }}</span>
                </div>
                <div class="text-white font-medium">{{ a.title }}</div>
                <div class="text-xs text-slate-400 font-mono">{{ a.description }}</div>
            </div>
        </div>
    </div>
</template>
