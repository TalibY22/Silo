<script setup>
import { ref, onMounted, computed, onUnmounted } from 'vue';
import { useToast } from 'primevue/usetoast';
import { FilterMatchMode } from '@primevue/core/api';
import { apiFetch, API_URL } from '@/service/api';

const toast = useToast();
const dt = ref();
const agents = ref([]);
const agentDialog = ref(false);
const deleteAgentDialog = ref(false);
const deleteAgentsDialog = ref(false);
const agent = ref({});
const selectedAgents = ref();
const filters = ref({
    global: { value: null, matchMode: FilterMatchMode.CONTAINS }
});
const submitted = ref(false);
const loading = ref(false);

const filesDialog = ref(false);
const agentFiles = ref([]);
const filesLoading = ref(false);
const selectedFileAgent = ref(null);

const commandDialog = ref(false);
const commandInput = ref('');
const commandOutputs = ref([]);
const commandLoading = ref(false);
const commandAgent = ref(null);
let commandTimer = null;

const processDialog = ref(false);
const processAgent = ref(null);
const processList = ref([]);
const processLoading = ref(false);
const processSearch = ref('');

const quarantineDialog = ref(false);
const quarantineAgent = ref(null);
const quarantineItems = ref([]);

const deployDialog = ref(false);
const deployAgent = ref(null);
const deployDestPath = ref('/tmp/payload');
const deployFileInput = ref(null);

const installDialog = ref(false);
const installTarget = ref(null);
const publicServerUrl = ref('');

async function loadServerConfig() {
    try {
        const res = await fetch(`${API_URL}/config`);
        if (res.ok) {
            const data = await res.json();
            if (data.public_url) {
                publicServerUrl.value = data.public_url;
            }
        }
    } catch (e) {}
}

function getInstallCommand(ag) {
    if (!ag) return '';
    const srv = (ag.server_url || API_URL).replace(/\/+$/, '');
    if (ag.os === 'windows') {
        return `irm ${srv}/agents/${ag.id}/install.ps1 | iex`;
    }
    return `curl -sSL ${srv}/agents/${ag.id}/install | sudo bash`;
}

function copyInstallCommand(ag) {
    const cmd = getInstallCommand(ag);
    navigator.clipboard.writeText(cmd);
    toast.add({ severity: 'success', summary: 'Copied', detail: 'One-line install command copied to clipboard', life: 3000 });
}

const operatingSystems = ref([
    { label: 'Linux', value: 'linux' },
    { label: 'Windows', value: 'windows' },
    { label: 'macOS', value: 'macos' }
]);

const statuses = ref([
    { label: 'Online', value: 'online' },
    { label: 'Offline', value: 'offline' },
    { label: 'Unknown', value: 'unknown' }
]);

const agentStats = computed(() => {
    const total = agents.value.length;
    const online = agents.value.filter(a => a.status === 'online').length;
    const offline = agents.value.filter(a => a.status === 'offline').length;
    const linux = agents.value.filter(a => a.os === 'linux').length;
    const windows = agents.value.filter(a => a.os === 'windows').length;
    const macos = agents.value.filter(a => a.os === 'macos').length;
    return { total, online, offline, linux, windows, macos };
});

async function loadAgents() {
    loading.value = true;
    try {
        const response = await apiFetch('/agents');
        if (!response.ok) throw new Error(`HTTP error! Status: ${response.status}`);
        const data = await response.json();
        
        const now = new Date();
        agents.value = (data.data || []).map(a => {
            a.lastSeen = a.last_seen; // Alias for UI template
            if (a.last_seen && new Date(a.last_seen).getTime() > 0) {
                const diffMs = now - new Date(a.last_seen);
                if (diffMs > 120000) {
                    a.status = 'offline';
                } else {
                    a.status = 'online';
                }
            } else {
                a.status = 'offline';
            }
            return a;
        });
    } catch (error) {
        console.error('Error loading agents:', error);
        toast.add({ severity: 'error', summary: 'Error', detail: 'Failed to load agents', life: 3000 });
    } finally {
        loading.value = false;
    }
}

function formatDate(dateString) {
    if (!dateString) return 'Never';
    const date = new Date(dateString);
    return date.toLocaleString();
}

function getStatusClass(status) {
    if (status === 'online') return 'status-online';
    if (status === 'offline') return 'status-offline';
    return 'status-unknown';
}

function getOsIcon(os) {
    if (os === 'windows') return 'pi pi-microsoft';
    if (os === 'macos') return 'pi pi-apple';
    return 'pi pi-server';
}

function getFileIcon(filename) {
    if (!filename) return 'pi pi-file';
    const ext = filename.split('.').pop().toLowerCase();
    if (['jpg', 'jpeg', 'png', 'gif'].includes(ext)) return 'pi pi-image text-[#CB7087]';
    if (['txt', 'log'].includes(ext)) return 'pi pi-file-edit text-[#CB7087]';
    if (['pdf'].includes(ext)) return 'pi pi-file-pdf text-[#CB7087]';
    if (['zip', 'rar', 'tar', 'gz'].includes(ext)) return 'pi pi-file-archive text-[#CB7087]';
    return 'pi pi-file text-gray-500';
}

function openNew() {
    agent.value = {
        name: '',
        group_tag: 'default',
        os: null,
        status: 'offline',
        server_url: publicServerUrl.value || (API_URL.startsWith('http') ? API_URL : `${window.location.protocol}//${window.location.hostname}:8080`),
        description: ''
    };
    submitted.value = false;
    agentDialog.value = true;
}

const groupTarget = ref('default');
const groupCommand = ref('');

async function runGroupCommand() {
    if (!groupTarget.value.trim() || !groupCommand.value.trim()) return;
    const res = await apiFetch('/command', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ group: groupTarget.value.trim(), command: groupCommand.value.trim(), arguments: '' })
    });
    if (res.ok) {
        const data = await res.json();
        toast.add({ severity: 'success', summary: 'Group Command', detail: data.message || 'Queued', life: 3000 });
        groupCommand.value = '';
    }
}

function hideDialog() {
    agentDialog.value = false;
    submitted.value = false;
}

async function saveAgent() {
    submitted.value = true;
    if (agent.value.name?.trim() && agent.value.os) {
        try {
            const agentData = {
                name: agent.value.name,
                group_tag: agent.value.group_tag || 'default',
                os: agent.value.os.value || agent.value.os,
                status: agent.value.status?.value || agent.value.status || 'offline',
                server_url: agent.value.server_url || API_URL,
                description: agent.value.description || ''
            };

            if (agent.value.id) {
                await apiFetch(`/agents/${agent.value.id}`, {
                    method: 'PUT',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ name: agentData.name, group_tag: agentData.group_tag, description: agentData.description })
                });
                toast.add({ severity: 'success', summary: 'Updated', detail: 'Agent updated', life: 2500 });
                await loadAgents();
            } else {
                const response = await apiFetch('/agents', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(agentData)
                });
                if (!response.ok) throw new Error(`HTTP error! Status: ${response.status}`);
                const created = await response.json();
                toast.add({ severity: 'success', summary: 'Success', detail: 'Agent created — copy the one-liner to install', life: 3500 });
                await loadAgents();
                if (created.data) {
                    installTarget.value = created.data;
                    installDialog.value = true;
                }
            }
            agentDialog.value = false;
            agent.value = {};
        } catch (error) {
            console.error('Error saving agent:', error);
            toast.add({ severity: 'error', summary: 'Error', detail: 'Failed to save agent', life: 3000 });
        }
    }
}

function editAgent(ag) {
    agent.value = { ...ag };
    agentDialog.value = true;
}

function confirmDeleteAgent(ag) {
    agent.value = ag;
    deleteAgentDialog.value = true;
}

async function deleteAgent() {
    try {
        const response = await apiFetch(`/agents/${agent.value.id}`, { method: 'DELETE' });
        if (!response.ok) throw new Error(`HTTP error! Status: ${response.status}`);
        await loadAgents();
        deleteAgentDialog.value = false;
        agent.value = {};
        toast.add({ severity: 'success', summary: 'Success', detail: 'Agent deleted successfully', life: 3000 });
    } catch (error) {
        console.error('Error deleting agent:', error);
        toast.add({ severity: 'error', summary: 'Error', detail: 'Failed to delete agent', life: 3000 });
    }
}

function confirmDeleteSelected() {
    deleteAgentsDialog.value = true;
}

async function deleteSelectedAgents() {
    try {
        for (const ag of selectedAgents.value) {
            const response = await apiFetch(`/agents/${ag.id}`, { method: 'DELETE' });
            if (!response.ok) throw new Error(`HTTP error! Status: ${response.status}`);
        }
        await loadAgents();
        deleteAgentsDialog.value = false;
        selectedAgents.value = null;
        toast.add({ severity: 'success', summary: 'Success', detail: 'Agents deleted successfully', life: 3000 });
    } catch (error) {
        console.error('Error deleting agents:', error);
        toast.add({ severity: 'error', summary: 'Error', detail: 'Failed to delete agents', life: 3000 });
    }
}

function downloadAgent(ag) {
    try {
        window.location.href = `${API_URL}/agents/${ag.id}/download`;
        toast.add({ severity: 'info', summary: 'Download', detail: 'Agent download started', life: 3000 });
    } catch (error) {
        console.error('Error downloading agent:', error);
        toast.add({ severity: 'error', summary: 'Error', detail: 'Failed to download agent', life: 3000 });
    }
}

function installAgent(ag) {
    installTarget.value = ag;
    installDialog.value = true;
    copyInstallCommand(ag);
}

function exportCSV() {
    dt.value.exportCSV();
}

async function viewFiles(ag) {
    selectedFileAgent.value = ag;
    filesDialog.value = true;
    filesLoading.value = true;
    try {
        const response = await apiFetch(`/files?agent_id=${ag.id}`);
        if (!response.ok) throw new Error(`HTTP error! Status: ${response.status}`);
        const data = await response.json();
        // Server might return data.data or a direct array
        agentFiles.value = data.data || data || [];
    } catch (error) {
        console.error('Error loading files:', error);
        toast.add({ severity: 'error', summary: 'Error', detail: 'Failed to load files', life: 3000 });
    } finally {
        filesLoading.value = false;
    }
}

function downloadFile(file) {
    if (file.FileUrl) {
        window.open(`${API_URL}${file.FileUrl}`, '_blank');
    }
}

function openCommandDialog(ag) {
    commandAgent.value = ag;
    commandInput.value = '';
    commandOutputs.value = [];
    commandDialog.value = true;
    loadCommandOutputs();
    if (commandTimer) clearInterval(commandTimer);
    commandTimer = setInterval(loadCommandOutputs, 2000);
}

function closeCommandDialog() {
    commandDialog.value = false;
    if (commandTimer) clearInterval(commandTimer);
    commandTimer = null;
}

async function loadCommandOutputs() {
    if (!commandAgent.value) return;
    try {
        const response = await apiFetch(`/output?agent_id=${commandAgent.value.id}`);
        if (!response.ok) return;
        const data = await response.json();
        commandOutputs.value = data.data || [];
    } catch (e) {}
}

async function executeCommand(cmdStr) {
    const cmdToRun = typeof cmdStr === 'string' ? cmdStr : commandInput.value;
    if (!cmdToRun.trim() || !commandAgent.value) return;
    
    commandLoading.value = true;
    try {
        const response = await apiFetch('/command', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
                agent_id: commandAgent.value.id,
                command: cmdToRun,
                arguments: ''
            })
        });
        if (!response.ok) throw new Error('Query error');
        toast.add({ severity: 'success', summary: 'Sent', detail: 'Command Sent: ' + cmdToRun, life: 2000 });
        if (typeof cmdStr !== 'string') commandInput.value = ''; // clear input after sending only if from input box
        loadCommandOutputs(); // refresh immediately
    } catch (error) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'Could not send command', life: 3000 });
    } finally {
        commandLoading.value = false;
    }
}

let agentTimer = null;

onMounted(() => {
    loadServerConfig();
    loadAgents();
    // Auto-refresh agents list to keep healthchecks accurate
    agentTimer = setInterval(() => {
        loadAgents();
    }, 15000);
});

async function openProcessesDialog(ag) {
    processAgent.value = ag;
    processList.value = [];
    processDialog.value = true;
    await refreshProcesses();
}

async function refreshProcesses() {
    if (!processAgent.value) return;
    processLoading.value = true;
    try {
        await apiFetch('/command', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ agent_id: processAgent.value.id, command: 'ps', arguments: '' })
        });
        setTimeout(async () => {
            try {
                const res = await apiFetch(`/output?agent_id=${processAgent.value.id}`);
                const data = await res.json();
                const psOut = (data.data || []).find(o => o.given_command === 'ps' || o.given_command === 'processes');
                if (psOut && psOut.output) {
                    processList.value = JSON.parse(psOut.output);
                }
            } catch (e) {
            } finally {
                processLoading.value = false;
            }
        }, 1200);
    } catch (e) {
        processLoading.value = false;
    }
}

async function sendProcessAction(pid, action) {
    if (!processAgent.value) return;
    await apiFetch('/command', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ agent_id: processAgent.value.id, command: `${action} ${pid}`, arguments: '' })
    });
    toast.add({ severity: 'warn', summary: 'Action Sent', detail: `${action} ${pid} queued`, life: 2500 });
    setTimeout(refreshProcesses, 1000);
}

async function toggleHostIsolation(ag) {
    const cmd = ag.isolated ? 'unisolate-host' : 'isolate-host';
    await apiFetch('/command', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ agent_id: ag.id, command: cmd, arguments: '' })
    });
    toast.add({ severity: ag.isolated ? 'info' : 'warn', summary: 'Containment', detail: `${cmd} queued for ${ag.name}`, life: 3000 });
}

async function wakeAgent(ag) {
    const res = await apiFetch(`/agents/${ag.id}/wake`, { method: 'POST' });
    const data = await res.json();
    if (res.ok) {
        toast.add({ severity: 'success', summary: 'Wake-on-LAN', detail: data.message, life: 3000 });
    } else {
        toast.add({ severity: 'error', summary: 'Wake Failed', detail: data.error || 'Unable to wake', life: 3000 });
    }
}

async function openQuarantineDialog(ag) {
    quarantineAgent.value = ag;
    quarantineDialog.value = true;
    const res = await apiFetch(`/quarantine?agent_id=${ag.id}`);
    const data = await res.json();
    quarantineItems.value = data.data || [];
}

async function restoreQuarantineItem(item) {
    await apiFetch(`/quarantine/${item.id}/restore`, { method: 'POST' });
    item.status = 'restored';
    toast.add({ severity: 'success', summary: 'Restored', detail: `Restore queued for ${item.original_path}`, life: 3000 });
}

function openDeployDialog(ag) {
    deployAgent.value = ag;
    deployDestPath.value = '/tmp/payload';
    deployDialog.value = true;
}

async function submitDeploy() {
    const fileEl = deployFileInput.value;
    if (!fileEl || !fileEl.files || !fileEl.files[0] || !deployAgent.value) return;
    const fd = new FormData();
    fd.append('file', fileEl.files[0]);
    fd.append('agent_id', String(deployAgent.value.id));
    fd.append('dest_path', deployDestPath.value);
    const res = await apiFetch('/deploy', { method: 'POST', body: fd });
    if (res.ok) {
        toast.add({ severity: 'success', summary: 'Deployed', detail: 'File deploy queued to agent', life: 3000 });
        deployDialog.value = false;
    } else {
        toast.add({ severity: 'error', summary: 'Error', detail: 'Deploy failed', life: 3000 });
    }
}

onUnmounted(() => {
    if (agentTimer) clearInterval(agentTimer);
    if (commandTimer) clearInterval(commandTimer);
});
</script>

<template>
    <div class="agents-page">
        <div class="page-header">
            <div class="header-content">
                <div class="header-title">
                    <i class="pi pi-server text-[#CB7087]"></i>
                    <div>
                        <h1>Endpoint Agents</h1>
                        <p>Manage and monitor EDR agents across your infrastructure</p>
                    </div>
                </div>
                <div class="header-actions">
                    <Button 
                        label="Add Agent" 
                        icon="pi pi-plus" 
                        class="add-btn" 
                        @click="openNew" 
                    />
                </div>
            </div>
        </div>

        <div class="stats-row">
            <div class="stat-item">
                <div class="stat-icon total">
                    <i class="pi pi-server"></i>
                </div>
                <div class="stat-data">
                    <span class="stat-value">{{ agentStats.total }}</span>
                    <span class="stat-label">Total Agents</span>
                </div>
            </div>
            <div class="stat-item">
                <div class="stat-icon online">
                    <i class="pi pi-check-circle"></i>
                </div>
                <div class="stat-data">
                    <span class="stat-value">{{ agentStats.online }}</span>
                    <span class="stat-label">Online</span>
                </div>
            </div>
            <div class="stat-item">
                <div class="stat-icon offline">
                    <i class="pi pi-times-circle"></i>
                </div>
                <div class="stat-data">
                    <span class="stat-value">{{ agentStats.offline }}</span>
                    <span class="stat-label">Offline</span>
                </div>
            </div>
            <div class="stat-item">
                <div class="stat-icon linux">
                    <i class="pi pi-server"></i>
                </div>
                <div class="stat-data">
                    <span class="stat-value">{{ agentStats.linux }}</span>
                    <span class="stat-label">Linux</span>
                </div>
            </div>
            <div class="stat-item">
                <div class="stat-icon windows">
                    <i class="pi pi-microsoft"></i>
                </div>
                <div class="stat-data">
                    <span class="stat-value">{{ agentStats.windows }}</span>
                    <span class="stat-label">Windows</span>
                </div>
            </div>
            <div class="stat-item">
                <div class="stat-icon macos">
                    <i class="pi pi-apple"></i>
                </div>
                <div class="stat-data">
                    <span class="stat-value">{{ agentStats.macos }}</span>
                    <span class="stat-label">macOS</span>
                </div>
            </div>
        </div>

        <div class="p-3 rounded-xl flex flex-wrap gap-2 items-center mb-2" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
            <span class="text-xs font-medium" style="color: #6E565F;">Group Action:</span>
            <InputText v-model="groupTarget" placeholder="Group tag (e.g. home-servers)" class="w-44 text-sm" />
            <InputText v-model="groupCommand" placeholder="Command (e.g. check-compliance, update-agent, lock-screen)" class="flex-1 text-sm" @keyup.enter="runGroupCommand" />
            <Button label="Run on Group" icon="pi pi-send" size="small" @click="runGroupCommand" />
        </div>

        <div class="table-panel">
            <Toolbar class="table-toolbar">
                <template #start>
                    <div class="toolbar-left">
                        <Button 
                            label="Delete Selected" 
                            icon="pi pi-trash" 
                            severity="danger" 
                            outlined 
                            @click="confirmDeleteSelected" 
                            :disabled="!selectedAgents || !selectedAgents.length" 
                        />
                    </div>
                </template>
                <template #end>
                    <div class="toolbar-right">
                        <Button 
                            label="Export" 
                            icon="pi pi-download" 
                            severity="secondary" 
                            outlined 
                            @click="exportCSV($event)" 
                        />
                        <Button 
                            icon="pi pi-refresh" 
                            severity="secondary" 
                            outlined 
                            @click="loadAgents" 
                            :loading="loading"
                            v-tooltip.top="'Refresh'"
                        />
                    </div>
                </template>
            </Toolbar>

            <DataTable
                ref="dt"
                v-model:selection="selectedAgents"
                :value="agents"
                dataKey="id"
                :paginator="true"
                :rows="10"
                :filters="filters"
                :loading="loading"
                paginatorTemplate="FirstPageLink PrevPageLink PageLinks NextPageLink LastPageLink CurrentPageReport RowsPerPageDropdown"
                :rowsPerPageOptions="[5, 10, 25, 50]"
                currentPageReportTemplate="Showing {first} to {last} of {totalRecords} agents"
                class="agents-table"
                :globalFilterFields="['name', 'os', 'status', 'description']"
            >
                <template #header>
                    <div class="table-header">
                        <h3>Agent Registry</h3>
                        <IconField>
                            <InputIcon>
                                <i class="pi pi-search" />
                            </InputIcon>
                            <InputText v-model="filters['global'].value" placeholder="Search agents..." />
                        </IconField>
                    </div>
                </template>

                <template #empty>
                    <div class="empty-state">
                        <i class="pi pi-inbox"></i>
                        <h4>No Agents Found</h4>
                        <p>Get started by registering your first endpoint agent</p>
                        <Button label="Add Agent" icon="pi pi-plus" @click="openNew" />
                    </div>
                </template>

                <template #loading>
                    <div class="loading-state">
                        <i class="pi pi-spin pi-spinner"></i>
                        <p>Loading agents...</p>
                    </div>
                </template>

                <Column selectionMode="multiple" style="width: 3rem" :exportable="false"></Column>
                
                <Column field="id" header="ID" sortable style="width: 5rem">
                    <template #body="slotProps">
                        <span class="agent-id">#{{ slotProps.data.id }}</span>
                    </template>
                </Column>
                
                <Column field="name" header="Agent Name" sortable style="min-width: 14rem">
                    <template #body="slotProps">
                        <div class="agent-name-cell">
                            <div class="agent-avatar">
                                <i :class="getOsIcon(slotProps.data.os)"></i>
                            </div>
                            <div class="agent-name-info">
                                <router-link :to="`/agents/${slotProps.data.id}`" class="agent-name hover:text-[#CB7087] transition">
                                    {{ slotProps.data.name }}
                                </router-link>
                                <span class="agent-desc">{{ slotProps.data.description || 'No description' }}</span>
                            </div>
                        </div>
                    </template>
                </Column>
                
                <Column field="os" header="Platform" sortable style="min-width: 8rem">
                    <template #body="slotProps">
                        <div class="os-badge" :class="slotProps.data.os">
                            <i :class="getOsIcon(slotProps.data.os)"></i>
                            <span>{{ slotProps.data.os }}</span>
                        </div>
                    </template>
                </Column>
                
                <Column field="status" header="Status" sortable style="min-width: 12rem">
                    <template #body="slotProps">
                        <div class="flex flex-wrap items-center gap-1.5">
                            <div class="status-badge" :class="getStatusClass(slotProps.data.status)">
                                <span class="status-dot"></span>
                                <span>{{ slotProps.data.status }}</span>
                            </div>
                            <span class="px-2 py-0.5 rounded text-xs font-mono" style="background-color: #FFF1E4; border: 1px solid #EDBECA; color: #6E565F;">
                                {{ slotProps.data.group_tag || 'default' }}
                            </span>
                            <span v-if="slotProps.data.compliance_status && slotProps.data.compliance_status !== 'unknown'" class="px-2 py-0.5 rounded text-xs" style="background-color: #FFD6DC; color: #7D394B;">
                                {{ slotProps.data.compliance_status }}
                            </span>
                            <span v-if="slotProps.data.isolated" class="px-2 py-0.5 rounded text-xs font-semibold" style="background-color: #CB7087; color: #FFFFFF;">ISOLATED</span>
                            <span v-if="slotProps.data.lost_mode" class="px-2 py-0.5 rounded text-xs font-semibold" style="background-color: #CB7087; color: #FFFFFF;">LOST</span>
                        </div>
                    </template>
                </Column>

                <Column header="Telemetry" style="min-width: 12rem">
                    <template #body="slotProps">
                        <div class="text-xs font-mono text-[#6E565F] space-y-0.5">
                            <div>IP: {{ slotProps.data.ip_address || '—' }}</div>
                            <div>CPU {{ (slotProps.data.cpu_usage || 0).toFixed(0) }}% | RAM {{ (slotProps.data.mem_usage || 0).toFixed(0) }}%</div>
                        </div>
                    </template>
                </Column>
                
                <Column field="lastSeen" header="Last Seen" sortable style="min-width: 10rem">
                    <template #body="slotProps">
                        <span class="last-seen">{{ formatDate(slotProps.data.lastSeen) }}</span>
                    </template>
                </Column>
                
                <Column :exportable="false" style="min-width: 10rem" header="Actions">
                    <template #body="slotProps">
                        <div class="action-buttons">
                            <Button 
                                v-if="slotProps.data.status !== 'online'"
                                icon="pi pi-power-off" 
                                text 
                                rounded 
                                @click="wakeAgent(slotProps.data)" 
                                v-tooltip.top="'Wake-on-LAN'"
                            />
                            <Button 
                                icon="pi pi-code" 
                                severity="success" 
                                text 
                                rounded 
                                @click="openCommandDialog(slotProps.data)" 
                                v-tooltip.top="'Command Shell'"
                            />
                            <Button 
                                icon="pi pi-list" 
                                severity="info" 
                                text 
                                rounded 
                                @click="openProcessesDialog(slotProps.data)" 
                                v-tooltip.top="'Live Processes'"
                            />
                            <Button 
                                icon="pi pi-shield" 
                                :severity="slotProps.data.isolated ? 'warn' : 'danger'" 
                                text 
                                rounded 
                                @click="toggleHostIsolation(slotProps.data)" 
                                v-tooltip.top="slotProps.data.isolated ? 'Unisolate Host' : 'Isolate Host'"
                            />
                            <Button 
                                icon="pi pi-lock" 
                                severity="warn" 
                                text 
                                rounded 
                                @click="openQuarantineDialog(slotProps.data)" 
                                v-tooltip.top="'Quarantine'"
                            />
                            <Button 
                                icon="pi pi-upload" 
                                severity="secondary" 
                                text 
                                rounded 
                                @click="openDeployDialog(slotProps.data)" 
                                v-tooltip.top="'Deploy File'"
                            />
                            <Button 
                                icon="pi pi-folder-open" 
                                severity="help" 
                                text 
                                rounded 
                                @click="viewFiles(slotProps.data)" 
                                v-tooltip.top="'View Files'"
                            />
                            <Button 
                                icon="pi pi-download" 
                                severity="secondary" 
                                text 
                                rounded 
                                @click="downloadAgent(slotProps.data)" 
                                v-tooltip.top="'Download Agent Binary'"
                            />
                            <Button 
                                icon="pi pi-bolt" 
                                severity="info" 
                                text 
                                rounded 
                                @click="installAgent(slotProps.data)" 
                                v-tooltip.top="'Copy Install Command'"
                            />
                            <Button 
                                icon="pi pi-pencil" 
                                severity="secondary" 
                                text 
                                rounded 
                                @click="editAgent(slotProps.data)" 
                                v-tooltip.top="'Edit'"
                            />
                            <Button 
                                icon="pi pi-trash" 
                                severity="danger" 
                                text 
                                rounded 
                                @click="confirmDeleteAgent(slotProps.data)" 
                                v-tooltip.top="'Delete'"
                            />
                        </div>
                    </template>
                </Column>
            </DataTable>
        </div>

        <Dialog v-model:visible="agentDialog" :style="{ width: '500px' }" header="Agent Configuration" :modal="true" class="agent-dialog">
            <div class="dialog-content">
                <div class="form-group">
                    <label for="name">Agent Name</label>
                    <InputText 
                        id="name" 
                        v-model.trim="agent.name" 
                        :class="{ 'p-invalid': submitted && !agent.name }" 
                        placeholder="Enter agent name"
                    />
                    <small v-if="submitted && !agent.name" class="p-error">Name is required.</small>
                </div>
                
                <div class="form-group">
                    <label for="group_tag">Device Group</label>
                    <InputText 
                        id="group_tag" 
                        v-model.trim="agent.group_tag" 
                        placeholder="e.g. home-servers, laptops, windows"
                    />
                </div>

                <div class="form-group">
                    <label for="os">Operating System</label>
                    <Select 
                        id="os" 
                        v-model="agent.os" 
                        :options="operatingSystems" 
                        optionLabel="label" 
                        placeholder="Select OS" 
                        :class="{ 'p-invalid': submitted && !agent.os }"
                    />
                    <small v-if="submitted && !agent.os" class="p-error">OS is required.</small>
                </div>
                
                <div class="form-group">
                    <label for="status">Status</label>
                    <Select 
                        id="status" 
                        v-model="agent.status" 
                        :options="statuses" 
                        optionLabel="label" 
                        placeholder="Select status"
                    />
                </div>
                
                <div class="form-group">
                    <label for="server_url">Server URL (Reachable by Endpoint)</label>
                    <InputText 
                        id="server_url" 
                        v-model.trim="agent.server_url" 
                        placeholder="http://192.168.1.10:8080"
                    />
                    <small class="text-xs text-[#6E565F]">Use your server's LAN/public IP if installing on another machine.</small>
                </div>

                <div class="form-group">
                    <label for="description">Description</label>
                    <Textarea 
                        id="description" 
                        v-model="agent.description" 
                        rows="3" 
                        placeholder="Optional description"
                    />
                </div>
            </div>

            <template #footer>
                <Button label="Cancel" icon="pi pi-times" severity="secondary" outlined @click="hideDialog" />
                <Button label="Save Agent" icon="pi pi-check" @click="saveAgent" />
            </template>
        </Dialog>

        <Dialog v-model:visible="deleteAgentDialog" :style="{ width: '450px' }" header="Confirm Deletion" :modal="true" class="delete-dialog">
            <div class="delete-content">
                <i class="pi pi-exclamation-triangle"></i>
                <div>
                    <p>Are you sure you want to delete this agent?</p>
                    <strong>{{ agent.name }}</strong>
                </div>
            </div>
            <template #footer>
                <Button label="Cancel" icon="pi pi-times" severity="secondary" outlined @click="deleteAgentDialog = false" />
                <Button label="Delete" icon="pi pi-trash" severity="danger" @click="deleteAgent" />
            </template>
        </Dialog>

        <Dialog v-model:visible="deleteAgentsDialog" :style="{ width: '450px' }" header="Confirm Deletion" :modal="true" class="delete-dialog">
            <div class="delete-content">
                <i class="pi pi-exclamation-triangle"></i>
                <div>
                    <p>Are you sure you want to delete the selected agents?</p>
                    <strong>{{ selectedAgents?.length }} agents will be deleted</strong>
                </div>
            </div>
            <template #footer>
                <Button label="Cancel" icon="pi pi-times" severity="secondary" outlined @click="deleteAgentsDialog = false" />
                <Button label="Delete All" icon="pi pi-trash" severity="danger" @click="deleteSelectedAgents" />
            </template>
        </Dialog>

        <Dialog v-model:visible="filesDialog" :style="{ width: '800px' }" :header="'Files - ' + (selectedFileAgent ? selectedFileAgent.name : '')" :modal="true" class="files-dialog">
            <div class="files-container">
                <DataTable
                    :value="agentFiles"
                    :paginator="true"
                    :rows="5"
                    :loading="filesLoading"
                    class="files-table"
                >
                    <template #empty>
                        <div class="empty-state">
                            <i class="pi pi-folder-open"></i>
                            <h4>No Files Found</h4>
                            <p>This agent hasn't sent any files or logs yet.</p>
                        </div>
                    </template>
                    <Column field="Filename" header="File Name">
                        <template #body="slotProps">
                            <div class="file-name-cell">
                                <i :class="getFileIcon(slotProps.data.Filename)"></i>
                                <span>{{ slotProps.data.Filename }}</span>
                            </div>
                        </template>
                    </Column>
                    <Column header="Actions" style="width: 8rem">
                        <template #body="slotProps">
                            <Button 
                                icon="pi pi-download" 
                                severity="secondary" 
                                outlined 
                                rounded
                                size="small"
                                @click="downloadFile(slotProps.data)" 
                                v-tooltip.top="'Download'"
                            />
                        </template>
                    </Column>
                </DataTable>
            </div>
        </Dialog>

        <Dialog v-model:visible="commandDialog" :style="{ width: '80%' }" :header="'Terminal - ' + (commandAgent ? commandAgent.name : '')" :modal="true" class="terminal-dialog" @hide="closeCommandDialog">
            <div class="terminal-quick-actions">
                <Button label="Screenshot" icon="pi pi-camera" size="small" outlined severity="info" @click="executeCommand('screenshot')" />
                <Button label="Webcam" icon="pi pi-video" size="small" outlined severity="warning" @click="executeCommand('webcam')" />
                <Button label="Chrome History" icon="pi pi-history" size="small" outlined severity="help" @click="executeCommand('chrome-history')" />
                <Button label="Isolate File..." icon="pi pi-lock" size="small" severity="danger" outlined @click="commandInput = 'isolate /path/to/file'" v-tooltip.top="'Creates an isolated unreadable copy and renames given file'" />
                <Button label="Download File..." icon="pi pi-download" size="small" severity="success" outlined @click="commandInput = 'download /path/to/file'" v-tooltip.top="'Fetches specific file to Server Uploads'" />
            </div>
            <div class="terminal-container">
                <div class="terminal-output">
                    <div v-for="out in commandOutputs" :key="out.id" class="cmd-block">
                        <div class="cmd-input">
                            <span class="prompt">root@{{ commandAgent?.name }}:~$</span> {{ out.given_command }}
                        </div>
                        <div class="cmd-result">{{ out.output }}</div>
                    </div>
                </div>
                <div class="terminal-input-row">
                    <span class="prompt">root@{{ commandAgent?.name }}:~$</span>
                    <InputText 
                        v-model="commandInput" 
                        class="term-input" 
                        placeholder="Enter command (e.g., ls -la, webcam, isolate /tmp/malware.sh)..." 
                        @keyup.enter="executeCommand"
                        :disabled="commandLoading"
                    />
                    <Button 
                        icon="pi pi-send" 
                        severity="success" 
                        @click="executeCommand" 
                        :loading="commandLoading"
                    />
                </div>
            </div>
        </Dialog>

        <!-- One-Line Installer Dialog -->
        <Dialog v-model:visible="installDialog" :style="{ width: '620px' }" header="One-Line Agent Installer" :modal="true">
            <div v-if="installTarget" class="space-y-4">
                <p class="text-sm text-[#2F2026]">
                    Run this command on <strong>{{ installTarget.name }}</strong> ({{ installTarget.os }}) to download, install, and start the Silo agent automatically:
                </p>
                <div class="p-3 rounded bg-[#FFF1E4] border border-[#EDBECA] font-mono text-xs text-[#CB7087] break-all select-all">
                    {{ getInstallCommand(installTarget) }}
                </div>
                <div class="text-xs text-[#6E565F]">
                    Direct binary URL: <span class="font-mono text-[#2F2026]">{{ (installTarget.server_url || API_URL).replace(/\/+$/, '') }}/agents/{{ installTarget.id }}/download</span>
                </div>
            </div>
            <template #footer>
                <Button label="Copy Command" icon="pi pi-copy" @click="copyInstallCommand(installTarget)" />
                <Button label="Done" severity="secondary" text @click="installDialog = false" />
            </template>
        </Dialog>

        <!-- Live Processes Dialog -->
        <Dialog v-model:visible="processDialog" :style="{ width: '80%' }" :header="'Live Processes - ' + (processAgent ? processAgent.name : '')" :modal="true">
            <div class="flex justify-between items-center mb-3 gap-3">
                <InputText v-model="processSearch" placeholder="Filter by process name or cmdline..." class="w-80" />
                <Button label="Refresh" icon="pi pi-refresh" size="small" :loading="processLoading" @click="refreshProcesses" />
            </div>
            <DataTable :value="processList.filter(p => !processSearch || (p.name + p.cmdline).toLowerCase().includes(processSearch.toLowerCase()))" :paginator="true" :rows="10" size="small">
                <Column field="pid" header="PID" style="width: 5rem" />
                <Column field="ppid" header="PPID" style="width: 5rem" />
                <Column field="user" header="User" style="width: 8rem" />
                <Column field="name" header="Name" style="width: 12rem" />
                <Column field="cmdline" header="Command Line" />
                <Column header="Actions" style="width: 10rem">
                    <template #body="sp">
                        <Button icon="pi pi-pause" severity="warn" text size="small" v-tooltip.top="'Suspend (SIGSTOP)'" @click="sendProcessAction(sp.data.pid, 'suspend')" />
                        <Button icon="pi pi-times" severity="danger" text size="small" v-tooltip.top="'Kill (SIGKILL)'" @click="sendProcessAction(sp.data.pid, 'kill')" />
                    </template>
                </Column>
            </DataTable>
        </Dialog>

        <!-- Quarantine Dialog -->
        <Dialog v-model:visible="quarantineDialog" :style="{ width: '70%' }" :header="'Quarantine - ' + (quarantineAgent ? quarantineAgent.name : '')" :modal="true">
            <DataTable :value="quarantineItems" size="small">
                <Column field="original_path" header="Original Path" />
                <Column field="sha256" header="SHA-256" />
                <Column field="status" header="Status" style="width: 8rem" />
                <Column header="Actions" style="width: 8rem">
                    <template #body="sp">
                        <Button v-if="sp.data.status === 'quarantined'" label="Restore" size="small" severity="success" outlined @click="restoreQuarantineItem(sp.data)" />
                    </template>
                </Column>
            </DataTable>
        </Dialog>

        <!-- Deploy File Dialog -->
        <Dialog v-model:visible="deployDialog" :style="{ width: '450px' }" :header="'Deploy File to ' + (deployAgent ? deployAgent.name : '')" :modal="true">
            <div class="space-y-4">
                <div>
                    <label class="block text-xs text-[#6E565F] mb-1">Select File</label>
                    <input ref="deployFileInput" type="file" class="block w-full text-sm text-[#2F2026]" />
                </div>
                <div>
                    <label class="block text-xs text-[#6E565F] mb-1">Destination Path on Endpoint</label>
                    <InputText v-model="deployDestPath" class="w-full" />
                </div>
            </div>
            <template #footer>
                <Button label="Cancel" text @click="deployDialog = false" />
                <Button label="Deploy" icon="pi pi-upload" @click="submitDeploy" />
            </template>
        </Dialog>
    </div>
</template>

<style scoped>
.agents-page {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
}

.page-header {
    background: var(--surface-card);
    border: 1px solid var(--surface-border);
    border-radius: 1rem;
    padding: 1.5rem;
}

.header-content {
    display: flex;
    justify-content: space-between;
    align-items: center;
}

.header-title {
    display: flex;
    align-items: center;
    gap: 1rem;
}

.header-title i {
    font-size: 2rem;
}

.header-title h1 {
    margin: 0;
    font-size: 1.5rem;
    font-weight: 700;
    color: var(--text-color);
}

.header-title p {
    margin: 0.25rem 0 0 0;
    font-size: 0.875rem;
    color: var(--text-color-secondary);
}

.add-btn {
    background: rgb(6, 182, 212) !important;
    border-color: rgb(6, 182, 212) !important;
}

.add-btn:hover {
    background: rgb(8, 145, 178) !important;
    border-color: rgb(8, 145, 178) !important;
}

.stats-row {
    display: grid;
    grid-template-columns: repeat(6, 1fr);
    gap: 1rem;
}

.stat-item {
    background: var(--surface-card);
    border: 1px solid var(--surface-border);
    border-radius: 0.75rem;
    padding: 1rem;
    display: flex;
    align-items: center;
    gap: 1rem;
}

.stat-icon {
    width: 2.5rem;
    height: 2.5rem;
    border-radius: 0.5rem;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 1rem;
}

.stat-icon.total { background: rgba(203, 112, 135, 0.1); color: rgb(6, 182, 212); }
.stat-icon.online { background: rgba(34, 197, 94, 0.1); color: rgb(34, 197, 94); }
.stat-icon.offline { background: rgba(239, 68, 68, 0.1); color: rgb(239, 68, 68); }
.stat-icon.linux { background: rgba(251, 146, 60, 0.1); color: rgb(251, 146, 60); }
.stat-icon.windows { background: rgba(59, 130, 246, 0.1); color: rgb(59, 130, 246); }
.stat-icon.macos { background: rgba(156, 163, 175, 0.1); color: rgb(156, 163, 175); }

.stat-data {
    display: flex;
    flex-direction: column;
}

.stat-value {
    font-size: 1.25rem;
    font-weight: 700;
    color: var(--text-color);
    line-height: 1;
}

.stat-label {
    font-size: 0.75rem;
    color: var(--text-color-secondary);
    margin-top: 0.25rem;
}

.table-panel {
    background: var(--surface-card);
    border: 1px solid var(--surface-border);
    border-radius: 1rem;
    overflow: hidden;
}

.table-toolbar {
    border: none;
    border-bottom: 1px solid var(--surface-border);
    border-radius: 0;
    padding: 1rem 1.5rem;
    background: transparent;
}

.toolbar-right {
    display: flex;
    gap: 0.5rem;
}

.table-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0.5rem 0;
}

.table-header h3 {
    margin: 0;
    font-size: 1rem;
    font-weight: 600;
    color: var(--text-color);
}

.agents-table {
    border: none;
}

.agent-id {
    font-family: 'JetBrains Mono', monospace;
    font-size: 0.75rem;
    color: var(--text-color-secondary);
    background: var(--surface-ground);
    padding: 0.25rem 0.5rem;
    border-radius: 0.25rem;
}

.agent-name-cell {
    display: flex;
    align-items: center;
    gap: 0.75rem;
}

.agent-avatar {
    width: 2.25rem;
    height: 2.25rem;
    border-radius: 0.5rem;
    background: rgba(203, 112, 135, 0.1);
    display: flex;
    align-items: center;
    justify-content: center;
    color: rgb(6, 182, 212);
}

.agent-name-info {
    display: flex;
    flex-direction: column;
}

.agent-name {
    font-weight: 500;
    color: var(--text-color);
}

.agent-desc {
    font-size: 0.75rem;
    color: var(--text-color-secondary);
}

.os-badge {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.375rem 0.75rem;
    border-radius: 0.375rem;
    font-size: 0.75rem;
    font-weight: 500;
    text-transform: capitalize;
}

.os-badge.linux { background: rgba(251, 146, 60, 0.1); color: rgb(251, 146, 60); }
.os-badge.windows { background: rgba(59, 130, 246, 0.1); color: rgb(59, 130, 246); }
.os-badge.macos { background: rgba(156, 163, 175, 0.1); color: rgb(156, 163, 175); }

.status-badge {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.375rem 0.75rem;
    border-radius: 0.375rem;
    font-size: 0.75rem;
    font-weight: 500;
    text-transform: capitalize;
}

.status-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
}

.status-online { background: rgba(34, 197, 94, 0.1); color: rgb(34, 197, 94); }
.status-online .status-dot { background: rgb(34, 197, 94); }
.status-offline { background: rgba(239, 68, 68, 0.1); color: rgb(239, 68, 68); }
.status-offline .status-dot { background: rgb(239, 68, 68); }
.status-unknown { background: rgba(234, 179, 8, 0.1); color: rgb(234, 179, 8); }
.status-unknown .status-dot { background: rgb(234, 179, 8); }

.last-seen {
    font-size: 0.875rem;
    color: var(--text-color-secondary);
}

.action-buttons {
    display: flex;
    gap: 0.25rem;
}

.empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 4rem 2rem;
    text-align: center;
}

.empty-state i {
    font-size: 3rem;
    color: var(--text-color-secondary);
    opacity: 0.5;
}

.empty-state h4 {
    margin: 1rem 0 0.5rem 0;
    color: var(--text-color);
}

.empty-state p {
    margin: 0 0 1.5rem 0;
    color: var(--text-color-secondary);
}

.loading-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 3rem;
    color: var(--text-color-secondary);
}

.loading-state i {
    font-size: 2rem;
    margin-bottom: 1rem;
}

.dialog-content {
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
    padding: 0.5rem 0;
}

.form-group {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
}

.form-group label {
    font-size: 0.875rem;
    font-weight: 500;
    color: var(--text-color);
}

.delete-content {
    display: flex;
    align-items: flex-start;
    gap: 1rem;
}

.delete-content i {
    font-size: 2rem;
    color: rgb(239, 68, 68);
}

.delete-content p {
    margin: 0 0 0.5rem 0;
    color: var(--text-color);
}

.delete-content strong {
    color: var(--text-color);
}

.files-dialog .file-name-cell {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    font-weight: 500;
}

.files-dialog .file-name-cell i {
    font-size: 1.25rem;
}

.files-container {
    padding-top: 1rem;
}

.terminal-quick-actions {
    display: flex;
    gap: 0.5rem;
    padding-bottom: 1rem;
    flex-wrap: wrap;
}

.terminal-container {
    background-color: #1e1e1e;
    color: #00ff00;
    font-family: 'JetBrains Mono', 'Courier New', Courier, monospace;
    border-radius: 0.5rem;
    padding: 1rem;
    height: 60vh;
    display: flex;
    flex-direction: column;
}

.terminal-output {
    flex-grow: 1;
    overflow-y: auto;
    margin-bottom: 2rem;
    display: flex;
    flex-direction: column-reverse; /* Keep latest at bottom visually via API order if inverted, or just render normally. We ordered DESC in backend, so it's newest at the top. Let's make it column so newest shows first */
}

.cmd-block {
    margin-bottom: 1rem;
    border-bottom: 1px dotted #333;
    padding-bottom: 1rem;
}

.cmd-input {
    color: #fff;
    font-weight: 600;
    margin-bottom: 0.5rem;
}

.cmd-result {
    white-space: pre-wrap;
    word-break: break-all;
    color: #d4d4d4;
}

.prompt {
    color: #ff5555;
    margin-right: 0.5rem;
}

.terminal-input-row {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    background: #2d2d2d;
    padding: 0.5rem;
    border-radius: 0.25rem;
}

.term-input {
    flex-grow: 1;
    background: transparent;
    border: none;
    color: #00ff00;
    font-family: inherit;
}

.term-input:focus {
    box-shadow: none;
}

@media screen and (max-width: 1200px) {
    .stats-row {
        grid-template-columns: repeat(3, 1fr);
    }
}

@media screen and (max-width: 768px) {
    .header-content {
        flex-direction: column;
        gap: 1rem;
        align-items: flex-start;
    }
    
    .stats-row {
        grid-template-columns: repeat(2, 1fr);
    }
}
</style>