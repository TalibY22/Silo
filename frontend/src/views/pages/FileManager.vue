<script setup>
import { ref, onMounted, onUnmounted, computed } from 'vue';
import { useToast } from 'primevue/usetoast';
import { apiFetch, API_URL } from '@/service/api';
import { subscribeRealtime } from '@/service/realtime';

const toast = useToast();
const activeTab = ref('collected');
const files = ref([]);
const agents = ref([]);
const loading = ref(false);

// Remote File Explorer
const browsePath = ref('/');
const browseEntries = ref([]);
const browseLoading = ref(false);

const selectedAgentFilter = ref('');
const selectedCategory = ref('');
const searchQuery = ref('');

// Extract / Capture controls
const targetAgentId = ref(null);
const remotePath = ref('');
const recordSeconds = ref(10);

// Preview & Analysis dialogs
const previewDialog = ref(false);
const previewFile = ref(null);
const analysisDialog = ref(false);
const analysisResult = ref(null);
const analysisLoading = ref(false);

const agentNameMap = computed(() => {
    const map = {};
    for (const a of agents.value) {
        map[String(a.id)] = a.name;
    }
    return map;
});

const filteredFiles = computed(() => {
    return files.value.filter(f => {
        if (selectedAgentFilter.value && String(f.Agent) !== String(selectedAgentFilter.value)) return false;
        if (selectedCategory.value && f.category !== selectedCategory.value) return false;
        if (searchQuery.value) {
            const q = searchQuery.value.toLowerCase();
            const matchName = (f.Filename || '').toLowerCase().includes(q);
            const matchHash = (f.sha256 || '').toLowerCase().includes(q);
            if (!matchName && !matchHash) return false;
        }
        return true;
    });
});

async function loadAll() {
    loading.value = true;
    try {
        const [fRes, aRes] = await Promise.all([apiFetch('/files'), apiFetch('/agents')]);
        const fData = await fRes.json();
        const aData = await aRes.json();
        files.value = fData.data || [];
        agents.value = aData.data || [];
        if (!targetAgentId.value && agents.value.length > 0) {
            const online = agents.value.find(a => a.status === 'online');
            targetAgentId.value = (online || agents.value[0]).id;
        }
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'Failed to load files', life: 3000 });
    } finally {
        loading.value = false;
    }
}

async function sendExtractCommand(cmd) {
    if (!targetAgentId.value) {
        toast.add({ severity: 'warn', summary: 'Select Agent', detail: 'Choose a target computer first', life: 2500 });
        return;
    }
    try {
        const res = await apiFetch('/command', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ agent_id: targetAgentId.value, command: cmd, arguments: '' })
        });
        if (!res.ok) throw new Error('Failed');
        toast.add({ severity: 'success', summary: 'Queued', detail: `Sent "${cmd}" to agent #${targetAgentId.value}`, life: 3000 });
        setTimeout(loadAll, 2500);
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'Could not queue command', life: 3000 });
    }
}

function pullRemoteFile() {
    if (!remotePath.value.trim()) return;
    sendExtractCommand(`download ${remotePath.value.trim()}`);
    remotePath.value = '';
}

async function browseDirectory(dirPath) {
    if (!targetAgentId.value) {
        toast.add({ severity: 'warn', summary: 'Select Agent', detail: 'Choose a target computer first', life: 2500 });
        return;
    }
    const target = dirPath || browsePath.value || '/';
    browsePath.value = target;
    browseLoading.value = true;
    try {
        const cmdText = `browse ${target}`;
        await apiFetch('/command', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ agent_id: targetAgentId.value, command: cmdText, arguments: '' })
        });
        setTimeout(async () => {
            try {
                const res = await apiFetch(`/output?agent_id=${targetAgentId.value}`);
                const data = await res.json();
                const match = (data.data || []).find(o => o.given_command === cmdText);
                if (match?.output) {
                    const parsed = JSON.parse(match.output);
                    if (parsed.error) {
                        toast.add({ severity: 'error', summary: 'Browse Error', detail: parsed.error, life: 3000 });
                    } else {
                        browsePath.value = parsed.dir || target;
                        browseEntries.value = (parsed.entries || []).sort((a, b) => Number(b.is_dir) - Number(a.is_dir) || a.name.localeCompare(b.name));
                    }
                }
            } catch (e) {
            } finally {
                browseLoading.value = false;
            }
        }, 1200);
    } catch (e) {
        browseLoading.value = false;
    }
}

function goParentDir() {
    const parts = browsePath.value.replace(/\/+$/, '').split('/').filter(Boolean);
    parts.pop();
    browseDirectory('/' + parts.join('/'));
}

function openPreview(file) {
    previewFile.value = file;
    previewDialog.value = true;
}

function fileFullUrl(file) {
    const base = API_URL.replace(/\/+$/, '');
    return `${base}${file.FileUrl}`;
}

async function analyzeFile(file) {
    analysisResult.value = null;
    analysisDialog.value = true;
    analysisLoading.value = true;
    try {
        const res = await apiFetch(`/files/${file.id}/analyze`);
        analysisResult.value = await res.json();
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'Analysis failed', life: 3000 });
        analysisDialog.value = false;
    } finally {
        analysisLoading.value = false;
    }
}

async function deleteFile(file) {
    try {
        await apiFetch(`/files/${file.id}`, { method: 'DELETE' });
        files.value = files.value.filter(f => f.id !== file.id);
        toast.add({ severity: 'info', summary: 'Deleted', detail: file.Filename, life: 2000 });
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'Failed to delete file', life: 3000 });
    }
}

function formatBytes(bytes) {
    if (!bytes) return '0 B';
    const units = ['B', 'KB', 'MB', 'GB'];
    let i = 0;
    let val = bytes;
    while (val >= 1024 && i < units.length - 1) {
        val /= 1024;
        i++;
    }
    return `${val.toFixed(i === 0 ? 0 : 1)} ${units[i]}`;
}

function verdictStyle(v) {
    if (v === 'suspicious') return 'background-color: #CB7087; color: #FFFFFF;';
    if (v === 'review') return 'background-color: #FFD6DC; color: #7D394B; border: 1px solid #CB7087;';
    return 'background-color: #FFF1E4; color: #2F2026; border: 1px solid #EDBECA;';
}

let stopRealtime = null;

onMounted(() => {
    loadAll();
    stopRealtime = subscribeRealtime((ev) => {
        if (ev.type === 'file' && ev.data) {
            if (!files.value.some(f => f.id === ev.data.id)) {
                files.value = [ev.data, ...files.value];
            }
        } else if (ev.type === 'output' && ev.data && String(ev.data.agent_id) === String(targetAgentId.value)) {
            if (ev.data.given_command === `browse ${browsePath.value}`) {
                try {
                    const parsed = JSON.parse(ev.data.output);
                    if (!parsed.error) {
                        browsePath.value = parsed.dir || browsePath.value;
                        browseEntries.value = (parsed.entries || []).sort((a, b) => Number(b.is_dir) - Number(a.is_dir) || a.name.localeCompare(b.name));
                    }
                } catch (e) {}
                browseLoading.value = false;
            }
        }
    });
});

onUnmounted(() => {
    if (stopRealtime) stopRealtime();
});
</script>

<template>
    <div class="p-6 space-y-6">
        <div class="flex flex-wrap items-center justify-between gap-4">
            <div>
                <h1 class="text-2xl font-semibold" style="color: #2F2026;">File Manager & Malware Triage</h1>
                <p class="text-sm mt-1" style="color: #6E565F;">Inspect extracted files, screenshots, and screen recordings across all endpoints</p>
            </div>
            <div class="flex items-center gap-2">
                <Button label="Collected Files" size="small" :severity="activeTab === 'collected' ? 'primary' : 'secondary'" :outlined="activeTab !== 'collected'" @click="activeTab = 'collected'" />
                <Button label="Browse Endpoint" icon="pi pi-folder" size="small" :severity="activeTab === 'browse' ? 'primary' : 'secondary'" :outlined="activeTab !== 'browse'" @click="activeTab = 'browse'; browseDirectory(browsePath)" />
                <Button label="Refresh" icon="pi pi-refresh" size="small" outlined :loading="loading" @click="loadAll" />
            </div>
        </div>

        <!-- Remote Capture & Extraction Bar -->
        <div class="p-4 rounded-xl flex flex-wrap items-end gap-3" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
            <div class="min-w-48">
                <label class="block text-xs mb-1" style="color: #6E565F;">Target Computer</label>
                <select v-model.number="targetAgentId" class="w-full text-sm rounded px-3 py-2" style="background-color: #FFF1E4; border: 1px solid #EDBECA; color: #2F2026;">
                    <option v-for="ag in agents" :key="ag.id" :value="ag.id">
                        #{{ ag.id }} {{ ag.name }} ({{ ag.status }})
                    </option>
                </select>
            </div>
            <div class="flex-1 min-w-60">
                <label class="block text-xs mb-1" style="color: #6E565F;">Extract Remote File Path</label>
                <div class="flex gap-2">
                    <InputText v-model="remotePath" placeholder="/tmp/suspicious.sh or /var/log/auth.log" class="w-full" @keyup.enter="pullRemoteFile" />
                    <Button label="Extract" icon="pi pi-download" size="small" @click="pullRemoteFile" />
                </div>
            </div>
            <div class="flex items-center gap-2">
                <Button label="Screenshot" icon="pi pi-camera" size="small" severity="secondary" outlined @click="sendExtractCommand('screenshot')" />
                <div class="flex items-center gap-1">
                    <InputText v-model.number="recordSeconds" type="number" class="w-16 text-center" min="3" max="120" />
                    <Button label="Record Screen (s)" icon="pi pi-video" size="small" severity="secondary" outlined @click="sendExtractCommand(`record-screen ${recordSeconds}`)" />
                </div>
            </div>
        </div>

        <!-- Browse Endpoint Tab -->
        <div v-if="activeTab === 'browse'" class="space-y-4">
            <div class="flex flex-wrap gap-2 items-center">
                <Button icon="pi pi-arrow-up" size="small" outlined @click="goParentDir" v-tooltip.top="'Parent Directory'" />
                <InputText v-model="browsePath" class="flex-1 font-mono text-sm" @keyup.enter="browseDirectory(browsePath)" />
                <Button label="Go" icon="pi pi-folder-open" size="small" :loading="browseLoading" @click="browseDirectory(browsePath)" />
            </div>
            <div class="rounded-lg border border-slate-800 bg-slate-900 overflow-hidden">
                <DataTable :value="browseEntries" :paginator="true" :rows="20" :loading="browseLoading" size="small">
                    <template #empty>
                        <div class="py-10 text-center text-slate-500">Click Go to list directory contents on the selected computer.</div>
                    </template>
                    <Column header="Name" style="min-width: 16rem">
                        <template #body="sp">
                            <button v-if="sp.data.is_dir" @click="browseDirectory(sp.data.path)" class="flex items-center gap-2 text-[#CB7087] hover:underline font-mono text-xs">
                                <i class="pi pi-folder"></i>
                                <span>{{ sp.data.name }}/</span>
                            </button>
                            <span v-else class="flex items-center gap-2 text-slate-200 font-mono text-xs">
                                <i class="pi pi-file text-slate-400"></i>
                                <span>{{ sp.data.name }}</span>
                            </span>
                        </template>
                    </Column>
                    <Column field="mode" header="Permissions" style="width: 9rem">
                        <template #body="sp"><span class="font-mono text-xs text-slate-400">{{ sp.data.mode }}</span></template>
                    </Column>
                    <Column header="Size" style="width: 7rem">
                        <template #body="sp">{{ sp.data.is_dir ? '—' : formatBytes(sp.data.size) }}</template>
                    </Column>
                    <Column header="Action" style="width: 9rem">
                        <template #body="sp">
                            <Button v-if="!sp.data.is_dir" label="Extract" icon="pi pi-download" size="small" text @click="sendExtractCommand(`download ${sp.data.path}`)" />
                        </template>
                    </Column>
                </DataTable>
            </div>
        </div>

        <!-- Collected Files Filters & Table -->
        <template v-else>
        <!-- Filters -->
        <div class="flex flex-wrap gap-3 items-center">
            <InputText v-model="searchQuery" placeholder="Search filename or SHA-256..." class="w-72" />
            <select v-model="selectedAgentFilter" class="text-sm rounded px-3 py-2" style="background-color: #FFFFFF; border: 1px solid #EDBECA; color: #2F2026;">
                <option value="">All Agents</option>
                <option v-for="ag in agents" :key="ag.id" :value="String(ag.id)">#{{ ag.id }} {{ ag.name }}</option>
            </select>
            <select v-model="selectedCategory" class="text-sm rounded px-3 py-2" style="background-color: #FFFFFF; border: 1px solid #EDBECA; color: #2F2026;">
                <option value="">All Types</option>
                <option value="extracted">Extracted Files</option>
                <option value="screenshot">Screenshots</option>
                <option value="recording">Screen Recordings</option>
            </select>
        </div>

        <!-- Files Table -->
        <div class="rounded-xl overflow-hidden" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
            <DataTable :value="filteredFiles" :paginator="true" :rows="15" :loading="loading" size="small" responsiveLayout="scroll">
                <template #empty>
                    <div class="py-10 text-center" style="color: #6E565F;">No files collected yet.</div>
                </template>
                <Column header="Agent" style="min-width: 10rem">
                    <template #body="sp">
                        <span class="font-medium" style="color: #2F2026;">{{ agentNameMap[String(sp.data.Agent)] || `Agent #${sp.data.Agent}` }}</span>
                        <span class="text-xs ml-1 font-mono" style="color: #6E565F;">#{{ sp.data.Agent }}</span>
                    </template>
                </Column>
                <Column field="Filename" header="Filename" style="min-width: 14rem">
                    <template #body="sp">
                        <span class="font-mono text-xs" style="color: #2F2026;">{{ sp.data.Filename }}</span>
                    </template>
                </Column>
                <Column field="category" header="Type" style="width: 8rem">
                    <template #body="sp">
                        <span class="px-2 py-0.5 rounded text-xs" style="background-color: #FFD6DC; color: #7D394B;">{{ sp.data.category || 'extracted' }}</span>
                    </template>
                </Column>
                <Column header="Size" style="width: 6rem">
                    <template #body="sp">{{ formatBytes(sp.data.size) }}</template>
                </Column>
                <Column header="SHA-256" style="min-width: 10rem">
                    <template #body="sp">
                        <span class="font-mono text-xs text-slate-400" :title="sp.data.sha256">
                            {{ sp.data.sha256 ? sp.data.sha256.slice(0, 16) + '…' : '—' }}
                        </span>
                    </template>
                </Column>
                <Column header="Actions" style="width: 12rem">
                    <template #body="sp">
                        <div class="flex items-center gap-1">
                            <Button v-if="sp.data.category === 'screenshot' || sp.data.category === 'recording'" icon="pi pi-eye" text size="small" v-tooltip.top="'Preview'" @click="openPreview(sp.data)" />
                            <Button icon="pi pi-search" text size="small" severity="warn" v-tooltip.top="'Static Analysis'" @click="analyzeFile(sp.data)" />
                            <a :href="fileFullUrl(sp.data)" target="_blank" class="p-2 text-slate-300 hover:text-white" title="Download">
                                <i class="pi pi-download"></i>
                            </a>
                            <Button icon="pi pi-trash" text size="small" severity="danger" v-tooltip.top="'Delete'" @click="deleteFile(sp.data)" />
                        </div>
                    </template>
                </Column>
            </DataTable>
        </div>
        </template>

        <!-- Media Preview Dialog -->
        <Dialog v-model:visible="previewDialog" :header="previewFile ? previewFile.Filename : 'Preview'" :modal="true" :style="{ width: '75%' }">
            <div v-if="previewFile" class="flex justify-center bg-black/50 p-4 rounded">
                <video v-if="previewFile.category === 'recording'" :src="fileFullUrl(previewFile)" controls autoplay class="max-h-[70vh] w-full rounded" />
                <img v-else :src="fileFullUrl(previewFile)" class="max-h-[70vh] object-contain rounded" />
            </div>
        </Dialog>

        <!-- Static Analysis Dialog -->
        <Dialog v-model:visible="analysisDialog" header="Static File Analysis" :modal="true" :style="{ width: '580px' }">
            <div v-if="analysisLoading" class="py-8 text-center text-slate-400">Analyzing file...</div>
            <div v-else-if="analysisResult" class="space-y-4 text-sm">
                <div class="flex items-center justify-between">
                    <span class="font-mono" style="color: #2F2026;">{{ analysisResult.file.Filename }}</span>
                    <span class="px-2.5 py-1 rounded text-xs font-semibold uppercase" :style="verdictStyle(analysisResult.verdict)">
                        {{ analysisResult.verdict }}
                    </span>
                </div>
                <div class="grid grid-cols-2 gap-3 p-3 rounded text-xs" style="background-color: #FFF1E4; border: 1px solid #EDBECA;">
                    <div><span style="color: #6E565F;">Type:</span> <span style="color: #2F2026;">{{ analysisResult.file_type }}</span></div>
                    <div><span style="color: #6E565F;">Entropy:</span> <span style="color: #2F2026;">{{ analysisResult.entropy }} / 8.0</span></div>
                    <div><span style="color: #6E565F;">Size:</span> <span style="color: #2F2026;">{{ formatBytes(analysisResult.size) }}</span></div>
                    <div><span style="color: #6E565F;">Agent:</span> <span style="color: #2F2026;">#{{ analysisResult.file.Agent }}</span></div>
                </div>
                <div class="space-y-1 text-xs font-mono">
                    <div class="text-slate-400">SHA-256: <span class="text-slate-200 break-all">{{ analysisResult.sha256 }}</span></div>
                    <div class="text-slate-400">MD5: <span class="text-slate-200">{{ analysisResult.md5 }}</span></div>
                </div>
                <div>
                    <div class="text-xs text-slate-400 mb-1">Suspicious Indicators</div>
                    <div v-if="analysisResult.indicators && analysisResult.indicators.length" class="flex flex-wrap gap-1.5">
                        <span v-for="ind in analysisResult.indicators" :key="ind" class="px-2 py-0.5 rounded bg-[#FFD6DC] text-[#CB7087] font-mono text-xs">{{ ind }}</span>
                    </div>
                    <div v-else class="text-xs text-slate-500">No common suspicious strings matched.</div>
                </div>
                <div class="pt-2 flex justify-end">
                    <a :href="analysisResult.vt_url" target="_blank" class="text-xs text-[#CB7087] hover:underline">
                        Check SHA-256 on VirusTotal →
                    </a>
                </div>
            </div>
        </Dialog>
    </div>
</template>
