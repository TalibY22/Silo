<script setup>
import { ref, onMounted, computed } from 'vue';
import { useToast } from 'primevue/usetoast';
import { FilterMatchMode } from '@primevue/core/api';

const API_URL = 'http://localhost:8080';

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
        const response = await fetch(`${API_URL}/agents`);
        if (!response.ok) throw new Error(`HTTP error! Status: ${response.status}`);
        const data = await response.json();
        agents.value = data.data || [];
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

function openNew() {
    agent.value = { name: '', os: null, status: 'unknown', description: '' };
    submitted.value = false;
    agentDialog.value = true;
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
                os: agent.value.os.value || agent.value.os,
                status: agent.value.status?.value || agent.value.status || 'unknown',
                description: agent.value.description || ''
            };

            if (agent.value.id) {
                toast.add({ severity: 'warn', summary: 'Warning', detail: 'Update API not implemented yet', life: 3000 });
            } else {
                const response = await fetch(`${API_URL}/agents`, {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(agentData)
                });
                if (!response.ok) throw new Error(`HTTP error! Status: ${response.status}`);
                toast.add({ severity: 'success', summary: 'Success', detail: 'Agent created successfully', life: 3000 });
                await loadAgents();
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
        const response = await fetch(`${API_URL}/agents/${agent.value.id}`, { method: 'DELETE' });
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
            const response = await fetch(`${API_URL}/agents/${ag.id}`, { method: 'DELETE' });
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

function exportCSV() {
    dt.value.exportCSV();
}

onMounted(() => {
    loadAgents();
});
</script>

<template>
    <div class="agents-page">
        <div class="page-header">
            <div class="header-content">
                <div class="header-title">
                    <i class="pi pi-server text-cyan-400"></i>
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
                                <span class="agent-name">{{ slotProps.data.name }}</span>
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
                
                <Column field="status" header="Status" sortable style="min-width: 8rem">
                    <template #body="slotProps">
                        <div class="status-badge" :class="getStatusClass(slotProps.data.status)">
                            <span class="status-dot"></span>
                            <span>{{ slotProps.data.status }}</span>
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
                                icon="pi pi-download" 
                                severity="secondary" 
                                text 
                                rounded 
                                @click="downloadAgent(slotProps.data)" 
                                v-tooltip.top="'Download Agent'"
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

.stat-icon.total { background: rgba(6, 182, 212, 0.1); color: rgb(6, 182, 212); }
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
    background: rgba(6, 182, 212, 0.1);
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