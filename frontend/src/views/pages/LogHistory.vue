<script setup>
import { ref, onMounted, computed } from 'vue';
import { apiFetch } from '@/service/api';

const FilterMatchMode = {
    EQUALS: 'equals',
    CONTAINS: 'contains',
    DATE_RANGE: 'dateRange'
};

const logs = ref([]);
const loading = ref(false);
const totalRecords = ref(0);
const lazyParams = ref({
    first: 0,
    rows: 10,
    page: 1,
    sortField: 'created_at',
    sortOrder: -1
});

const filters = ref({
    event: { value: null, matchMode: FilterMatchMode.EQUALS },
    agent_id: { value: null, matchMode: FilterMatchMode.EQUALS },
    details: { value: null, matchMode: FilterMatchMode.CONTAINS },
    date_range: { value: null, matchMode: FilterMatchMode.DATE_RANGE }
});

const eventTypes = ref([
    'file_event',
    'process_created',
    'suspicious_process',
    'suspicious_commandline',
    'suspicious_dns_query',
    'external_network_connection',
    'persistence_change',
    'usb_storage_connected',
    'user_login'
]);

const logStats = computed(() => {
    return {
        total: totalRecords.value,
        errors: logs.value.filter(l => l.severity === 'critical' || l.severity === 'high').length,
        warnings: logs.value.filter(l => l.severity === 'medium').length,
        info: logs.value.filter(l => l.severity === 'low' || !l.severity).length
    };
});

async function loadLogs() {
    loading.value = true;
    try {
        const params = new URLSearchParams({
            page: lazyParams.value.page.toString(),
            limit: lazyParams.value.rows.toString()
        });

        if (filters.value.event.value) params.append('event', filters.value.event.value);
        if (filters.value.agent_id.value) params.append('agent_id', filters.value.agent_id.value);
        if (filters.value.date_range.value) {
            const [startDate, endDate] = filters.value.date_range.value;
            if (startDate) params.append('start_date', startDate.toISOString());
            if (endDate) params.append('end_date', endDate.toISOString());
        }

        const response = await apiFetch(`/logs?${params.toString()}`);
        const data = await response.json();
        
        logs.value = data.data || [];
        totalRecords.value = data.pagination?.total || logs.value.length;
    } catch (error) {
        console.error('Error loading logs:', error);
    } finally {
        loading.value = false;
    }
}

function onPage(event) {
    lazyParams.value = event;
    loadLogs();
}

function onFilter() {
    lazyParams.value.page = 1;
    loadLogs();
}

function clearFilters() {
    filters.value = {
        event: { value: null, matchMode: FilterMatchMode.EQUALS },
        agent_id: { value: null, matchMode: FilterMatchMode.EQUALS },
        details: { value: null, matchMode: FilterMatchMode.CONTAINS },
        date_range: { value: null, matchMode: FilterMatchMode.DATE_RANGE }
    };
    onFilter();
}

function exportCSV() {
    const csvContent = [
        ['ID', 'Event', 'Agent ID', 'Details', 'Created At'],
        ...logs.value.map(log => [
            log.id,
            log.event,
            log.agent_id,
            `"${(log.details || '').replace(/"/g, '""')}"`,
            new Date(log.created_at).toLocaleString()
        ])
    ].map(row => row.join(',')).join('\n');

    const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
    const link = document.createElement('a');
    link.href = URL.createObjectURL(blob);
    link.download = `edr_logs_export_${new Date().toISOString().split('T')[0]}.csv`;
    link.click();
}

function getEventConfig(event) {
    const configs = {
        'ERROR': { 
            bg: 'bg-red-500/10', 
            text: 'text-red-400', 
            border: 'border-red-500/30',
            icon: 'pi-exclamation-circle'
        },
        'WARNING': { 
            bg: 'bg-amber-500/10', 
            text: 'text-amber-400', 
            border: 'border-amber-500/30',
            icon: 'pi-exclamation-triangle'
        },
        'INFO': { 
            bg: 'bg-cyan-500/10', 
            text: 'text-[#CB7087]', 
            border: 'border-cyan-500/30',
            icon: 'pi-info-circle'
        },
        'BASH': { 
            bg: 'bg-purple-500/10', 
            text: 'text-purple-400', 
            border: 'border-purple-500/30',
            icon: 'pi-hashtag'
        },
        'COMMAND': { 
            bg: 'bg-blue-500/10', 
            text: 'text-blue-400', 
            border: 'border-blue-500/30',
            icon: 'pi-code'
        },
        'CONNECTION': { 
            bg: 'bg-green-500/10', 
            text: 'text-green-400', 
            border: 'border-green-500/30',
            icon: 'pi-link'
        }
    };
    return configs[event] || { bg: 'bg-gray-500/10', text: 'text-gray-400', border: 'border-gray-500/30', icon: 'pi-circle' };
}

function formatTimestamp(timestamp) {
    if (!timestamp) return '-';
    return new Date(timestamp).toLocaleString('en-US', {
        year: 'numeric',
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit'
    });
}

function copyToClipboard(text) {
    navigator.clipboard.writeText(text);
}

onMounted(() => {
    loadLogs();
});
</script>

<template>
    <div class="logs-page">
        <div class="page-header">
            <div class="header-content">
                <div class="header-title">
                    <i class="pi pi-history text-[#CB7087]"></i>
                    <div>
                        <h1>Log History</h1>
                        <p>Browse and analyze historical security events</p>
                    </div>
                </div>
                <div class="header-stats">
                    <div class="header-stat">
                        <span class="stat-num">{{ logStats.total.toLocaleString() }}</span>
                        <span class="stat-text">Total Events</span>
                    </div>
                    <div class="header-stat error">
                        <span class="stat-num">{{ logStats.errors }}</span>
                        <span class="stat-text">Errors</span>
                    </div>
                    <div class="header-stat warning">
                        <span class="stat-num">{{ logStats.warnings }}</span>
                        <span class="stat-text">Warnings</span>
                    </div>
                </div>
            </div>
        </div>

        <div class="filters-panel">
            <div class="filters-grid">
                <div class="filter-group">
                    <label>Event Type</label>
                    <Dropdown
                        v-model="filters.event.value"
                        :options="eventTypes"
                        placeholder="All Events"
                        showClear
                    />
                </div>
                <div class="filter-group">
                    <label>Agent ID</label>
                    <InputText
                        v-model="filters.agent_id.value"
                        placeholder="Enter Agent ID"
                    />
                </div>
                <div class="filter-group">
                    <label>Search Details</label>
                    <InputText
                        v-model="filters.details.value"
                        placeholder="Search in details..."
                    />
                </div>
                <div class="filter-group date-filter">
                    <label>Date Range</label>
                    <Calendar
                        v-model="filters.date_range.value"
                        selectionMode="range"
                        dateFormat="yy-mm-dd"
                        placeholder="Select date range"
                        showIcon
                    />
                </div>
            </div>
            <div class="filter-actions">
                <Button 
                    icon="pi pi-search" 
                    label="Apply Filters" 
                    @click="onFilter"
                    class="apply-btn"
                />
                <Button 
                    icon="pi pi-filter-slash" 
                    label="Clear" 
                    @click="clearFilters"
                    severity="secondary"
                    outlined
                />
                <Button 
                    icon="pi pi-download" 
                    label="Export CSV" 
                    @click="exportCSV"
                    severity="secondary"
                    outlined
                />
            </div>
        </div>

        <div class="table-panel">
            <DataTable
                :value="logs"
                :lazy="true"
                :paginator="true"
                :rows="10"
                :totalRecords="totalRecords"
                :loading="loading"
                :rowsPerPageOptions="[10, 25, 50, 100]"
                paginatorTemplate="FirstPageLink PrevPageLink PageLinks NextPageLink LastPageLink CurrentPageReport RowsPerPageDropdown"
                currentPageReportTemplate="Showing {first} to {last} of {totalRecords} events"
                @page="onPage"
                class="logs-table"
                stripedRows
            >
                <template #header>
                    <div class="table-title">
                        <h3>
                            <i class="pi pi-list mr-2"></i>
                            Event Log
                        </h3>
                        <Button 
                            icon="pi pi-refresh" 
                            severity="secondary" 
                            text 
                            rounded 
                            @click="loadLogs"
                            :loading="loading"
                            v-tooltip.left="'Refresh'"
                        />
                    </div>
                </template>

                <template #empty>
                    <div class="empty-state">
                        <i class="pi pi-inbox"></i>
                        <h4>No Events Found</h4>
                        <p>Try adjusting your filters or wait for new events</p>
                    </div>
                </template>

                <template #loading>
                    <div class="loading-state">
                        <i class="pi pi-spin pi-spinner"></i>
                        <p>Loading events...</p>
                    </div>
                </template>

                <Column field="id" header="ID" sortable style="width: 6rem">
                    <template #body="{ data }">
                        <span class="log-id">#{{ data.id }}</span>
                    </template>
                </Column>

                <Column field="event" header="Event" sortable style="width: 10rem">
                    <template #body="{ data }">
                        <div 
                            class="event-badge"
                            :class="[getEventConfig(data.event).bg, getEventConfig(data.event).text, getEventConfig(data.event).border]"
                        >
                            <i :class="['pi', getEventConfig(data.event).icon]"></i>
                            <span>{{ data.event }}</span>
                        </div>
                    </template>
                </Column>

                <Column field="agent_id" header="Agent" sortable style="width: 8rem">
                    <template #body="{ data }">
                        <span class="agent-badge">{{ data.agent_id || 'System' }}</span>
                    </template>
                </Column>

                <Column field="details" header="Details" style="min-width: 20rem">
                    <template #body="{ data }">
                        <div class="details-cell">
                            <div class="details-content">{{ data.details }}</div>
                        </div>
                    </template>
                </Column>

                <Column field="created_at" header="Timestamp" sortable style="width: 12rem">
                    <template #body="{ data }">
                        <span class="timestamp">{{ formatTimestamp(data.created_at) }}</span>
                    </template>
                </Column>

                <Column :exportable="false" style="width: 5rem" header="">
                    <template #body="{ data }">
                        <Button
                            icon="pi pi-copy"
                            severity="secondary"
                            text
                            rounded
                            @click="copyToClipboard(data.details)"
                            v-tooltip.left="'Copy Details'"
                        />
                    </template>
                </Column>
            </DataTable>
        </div>
    </div>
</template>

<style scoped>
.logs-page {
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

.header-stats {
    display: flex;
    gap: 2rem;
}

.header-stat {
    text-align: center;
    padding: 0.5rem 1rem;
    border-radius: 0.5rem;
    background: var(--surface-ground);
}

.header-stat.error {
    background: rgba(239, 68, 68, 0.1);
}

.header-stat.warning {
    background: rgba(234, 179, 8, 0.1);
}

.stat-num {
    display: block;
    font-size: 1.5rem;
    font-weight: 700;
    color: var(--text-color);
    line-height: 1;
}

.header-stat.error .stat-num { color: rgb(239, 68, 68); }
.header-stat.warning .stat-num { color: rgb(234, 179, 8); }

.stat-text {
    font-size: 0.75rem;
    color: var(--text-color-secondary);
    text-transform: uppercase;
    letter-spacing: 0.05em;
}

.filters-panel {
    background: var(--surface-card);
    border: 1px solid var(--surface-border);
    border-radius: 1rem;
    padding: 1.5rem;
}

.filters-grid {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 1rem;
    margin-bottom: 1rem;
}

.filter-group {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
}

.filter-group label {
    font-size: 0.75rem;
    font-weight: 500;
    color: var(--text-color-secondary);
    text-transform: uppercase;
    letter-spacing: 0.05em;
}

.filter-actions {
    display: flex;
    gap: 0.75rem;
    padding-top: 1rem;
    border-top: 1px solid var(--surface-border);
}

.apply-btn {
    background: rgb(6, 182, 212) !important;
    border-color: rgb(6, 182, 212) !important;
}

.apply-btn:hover {
    background: rgb(8, 145, 178) !important;
    border-color: rgb(8, 145, 178) !important;
}

.table-panel {
    background: var(--surface-card);
    border: 1px solid var(--surface-border);
    border-radius: 1rem;
    overflow: hidden;
}

.table-title {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0.5rem 0;
}

.table-title h3 {
    margin: 0;
    font-size: 1rem;
    font-weight: 600;
    color: var(--text-color);
    display: flex;
    align-items: center;
}

.table-title h3 i {
    color: rgb(6, 182, 212);
}

.logs-table {
    border: none;
}

.log-id {
    font-family: 'JetBrains Mono', monospace;
    font-size: 0.75rem;
    color: var(--text-color-secondary);
    background: var(--surface-ground);
    padding: 0.25rem 0.5rem;
    border-radius: 0.25rem;
}

.event-badge {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.375rem 0.75rem;
    border-radius: 0.375rem;
    font-size: 0.75rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.025em;
    border: 1px solid;
}

.agent-badge {
    font-family: 'JetBrains Mono', monospace;
    font-size: 0.75rem;
    color: var(--text-color);
    background: var(--surface-ground);
    padding: 0.25rem 0.5rem;
    border-radius: 0.25rem;
}

.details-cell {
    max-width: 400px;
}

.details-content {
    font-size: 0.875rem;
    color: var(--text-color);
    line-height: 1.5;
    white-space: pre-wrap;
    word-break: break-word;
    overflow: hidden;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
}

.timestamp {
    font-family: 'JetBrains Mono', monospace;
    font-size: 0.75rem;
    color: var(--text-color-secondary);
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
    margin: 0;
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

@media screen and (max-width: 1200px) {
    .filters-grid {
        grid-template-columns: repeat(2, 1fr);
    }
    
    .header-stats {
        display: none;
    }
}

@media screen and (max-width: 768px) {
    .filters-grid {
        grid-template-columns: 1fr;
    }
    
    .filter-actions {
        flex-wrap: wrap;
    }
}
</style>