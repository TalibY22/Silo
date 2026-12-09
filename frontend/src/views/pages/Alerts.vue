<script setup>
import { ref, onMounted, computed } from 'vue';
import { useToast } from 'primevue/usetoast';
import { apiFetch } from '@/service/api';

const toast = useToast();
const activeTab = ref('alerts');
const alerts = ref([]);
const rules = ref([]);
const loading = ref(false);
const statusFilter = ref('');
const severityFilter = ref('');
const ruleDialog = ref(false);
const newRule = ref({
    name: '',
    description: '',
    event_pattern: '',
    detail_pattern: '',
    severity: 'high',
    mitre_id: '',
    enabled: true
});

const openCount = computed(() => alerts.value.filter(a => a.status === 'open').length);
const criticalCount = computed(() => alerts.value.filter(a => a.severity === 'critical' && a.status === 'open').length);

async function loadAlerts() {
    loading.value = true;
    try {
        let q = '?limit=200';
        if (statusFilter.value) q += `&status=${statusFilter.value}`;
        if (severityFilter.value) q += `&severity=${severityFilter.value}`;
        const res = await apiFetch(`/alerts${q}`);
        const data = await res.json();
        alerts.value = data.data || [];
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'Failed to load alerts', life: 3000 });
    } finally {
        loading.value = false;
    }
}

async function loadRules() {
    try {
        const res = await apiFetch('/rules');
        const data = await res.json();
        rules.value = data.data || [];
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'Failed to load rules', life: 3000 });
    }
}

async function updateAlertStatus(alert, status) {
    try {
        const res = await apiFetch(`/alerts/${alert.id}`, {
            method: 'PATCH',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ status })
        });
        if (!res.ok) throw new Error('Update failed');
        alert.status = status;
        toast.add({ severity: 'success', summary: 'Updated', detail: `Alert marked as ${status}`, life: 2000 });
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'Failed to update alert', life: 3000 });
    }
}

async function toggleRule(rule) {
    try {
        const res = await apiFetch(`/rules/${rule.id}/toggle`, { method: 'PATCH' });
        const data = await res.json();
        rule.enabled = data.data.enabled;
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'Failed to toggle rule', life: 3000 });
    }
}

async function createRule() {
    if (!newRule.value.name) return;
    try {
        const res = await apiFetch('/rules', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(newRule.value)
        });
        if (!res.ok) throw new Error('Create failed');
        toast.add({ severity: 'success', summary: 'Created', detail: 'Detection rule added', life: 2500 });
        ruleDialog.value = false;
        newRule.value = { name: '', description: '', event_pattern: '', detail_pattern: '', severity: 'high', mitre_id: '', enabled: true };
        loadRules();
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'Failed to create rule', life: 3000 });
    }
}

async function deleteRule(rule) {
    try {
        await apiFetch(`/rules/${rule.id}`, { method: 'DELETE' });
        rules.value = rules.value.filter(r => r.id !== rule.id);
        toast.add({ severity: 'info', summary: 'Deleted', detail: 'Rule removed', life: 2000 });
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Error', detail: 'Failed to delete rule', life: 3000 });
    }
}

function severityStyle(sev) {
    switch ((sev || '').toLowerCase()) {
        case 'critical': return 'background-color: #CB7087; color: #FFFFFF;';
        case 'high': return 'background-color: #FFD6DC; color: #7D394B; border: 1px solid #CB7087;';
        case 'medium': return 'background-color: #FFF1E4; color: #6E565F; border: 1px solid #EDBECA;';
        default: return 'background-color: #FFF1E4; color: #6E565F;';
    }
}

function statusStyle(status) {
    switch (status) {
        case 'open': return 'background-color: #FFD6DC; color: #7D394B;';
        case 'investigating': return 'background-color: #FFF1E4; color: #CB7087; border: 1px solid #EDBECA;';
        case 'resolved': return 'background-color: #E8F5E9; color: #2E7D32;';
        default: return 'background-color: #F5F5F5; color: #6E565F;';
    }
}

onMounted(() => {
    loadAlerts();
    loadRules();
});
</script>

<template>
    <div class="p-6 space-y-6">
        <div class="flex flex-wrap items-center justify-between gap-4">
            <div>
                <h1 class="text-2xl font-semibold flex items-center gap-2" style="color: #2F2026;">
                    <i class="pi pi-shield" style="color: #CB7087;"></i>
                    Detection Alerts & Rules
                </h1>
                <p class="text-sm mt-1" style="color: #6E565F;">Triage endpoint detections mapped to MITRE ATT&CK and manage detection rules</p>
            </div>
            <div class="flex items-center gap-3">
                <div class="px-3 py-1.5 rounded-md text-xs font-mono" style="background-color: #FFD6DC; border: 1px solid #EDBECA; color: #7D394B;">
                    OPEN: {{ openCount }} | CRITICAL: {{ criticalCount }}
                </div>
                <Button label="Alerts" :severity="activeTab === 'alerts' ? 'primary' : 'secondary'" size="small" @click="activeTab = 'alerts'" />
                <Button label="Detection Rules" :severity="activeTab === 'rules' ? 'primary' : 'secondary'" size="small" @click="activeTab = 'rules'" />
            </div>
        </div>

        <!-- Alerts Tab -->
        <div v-if="activeTab === 'alerts'" class="space-y-4">
            <div class="flex flex-wrap gap-3 items-center p-3 rounded-lg" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                <select v-model="statusFilter" @change="loadAlerts" class="text-sm rounded px-3 py-1.5" style="background-color: #FFF1E4; border: 1px solid #EDBECA; color: #2F2026;">
                    <option value="">All Statuses</option>
                    <option value="open">Open</option>
                    <option value="investigating">Investigating</option>
                    <option value="resolved">Resolved</option>
                    <option value="false_positive">False Positive</option>
                </select>
                <select v-model="severityFilter" @change="loadAlerts" class="text-sm rounded px-3 py-1.5" style="background-color: #FFF1E4; border: 1px solid #EDBECA; color: #2F2026;">
                    <option value="">All Severities</option>
                    <option value="critical">Critical</option>
                    <option value="high">High</option>
                    <option value="medium">Medium</option>
                    <option value="low">Low</option>
                </select>
                <Button icon="pi pi-refresh" label="Refresh" size="small" outlined @click="loadAlerts" :loading="loading" />
            </div>

            <div class="space-y-3">
                <div v-if="alerts.length === 0" class="text-center py-12 rounded-lg" style="background-color: #FFFFFF; border: 1px solid #EDBECA; color: #6E565F;">
                    No alerts matching current filters.
                </div>
                <div v-for="alert in alerts" :key="alert.id" class="p-4 rounded-lg transition flex flex-col md:flex-row md:items-center justify-between gap-4" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                    <div class="space-y-1.5">
                        <div class="flex flex-wrap items-center gap-2">
                            <span class="px-2 py-0.5 rounded text-xs font-semibold uppercase" :style="severityStyle(alert.severity)">{{ alert.severity }}</span>
                            <span class="px-2 py-0.5 rounded text-xs font-mono" :style="statusStyle(alert.status)">{{ alert.status }}</span>
                            <span v-if="alert.rule_id" class="px-2 py-0.5 rounded text-xs font-mono" style="background-color: #FFF1E4; color: #CB7087;">{{ alert.rule_id }}</span>
                            <span v-if="alert.mitre_id" class="px-2 py-0.5 rounded text-xs font-mono" style="background-color: #FFD6DC; color: #7D394B;">{{ alert.mitre_id }}</span>
                            <span class="text-xs font-mono" style="color: #6E565F;">Agent #{{ alert.agent_id }}</span>
                        </div>
                        <div class="font-semibold" style="color: #2F2026;">{{ alert.title }}</div>
                        <div class="text-sm font-mono break-all" style="color: #6E565F;">{{ alert.description }}</div>
                        <div class="text-xs" style="color: #6E565F;">{{ new Date(alert.created_at).toLocaleString() }}</div>
                    </div>
                    <div class="flex flex-wrap gap-2 shrink-0">
                        <Button v-if="alert.status === 'open'" label="Investigate" size="small" severity="warn" outlined @click="updateAlertStatus(alert, 'investigating')" />
                        <Button v-if="alert.status !== 'resolved'" label="Resolve" size="small" severity="success" outlined @click="updateAlertStatus(alert, 'resolved')" />
                        <Button v-if="alert.status !== 'false_positive'" label="False Positive" size="small" severity="secondary" outlined @click="updateAlertStatus(alert, 'false_positive')" />
                    </div>
                </div>
            </div>
        </div>

        <!-- Rules Tab -->
        <div v-else class="space-y-4">
            <div class="flex justify-end">
                <Button label="New Rule" icon="pi pi-plus" size="small" @click="ruleDialog = true" />
            </div>
            <div class="grid gap-3">
                <div v-for="rule in rules" :key="rule.id" class="p-4 rounded-lg flex flex-col md:flex-row md:items-center justify-between gap-4" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                    <div class="space-y-1">
                        <div class="flex items-center gap-2">
                            <span class="font-mono text-xs px-2 py-0.5 rounded" style="background-color: #FFF1E4; color: #CB7087;">{{ rule.rule_code }}</span>
                            <span class="px-2 py-0.5 rounded text-xs font-semibold uppercase" :style="severityStyle(rule.severity)">{{ rule.severity }}</span>
                            <span v-if="rule.mitre_id" class="px-2 py-0.5 rounded text-xs font-mono" style="background-color: #FFD6DC; color: #7D394B;">{{ rule.mitre_id }}</span>
                        </div>
                        <div class="font-semibold" style="color: #2F2026;">{{ rule.name }}</div>
                        <div class="text-xs" style="color: #6E565F;">{{ rule.description }}</div>
                        <div class="text-xs font-mono" style="color: #6E565F;">
                            event~="{{ rule.event_pattern || '*' }}" | details~="{{ rule.detail_pattern || '*' }}"
                        </div>
                    </div>
                    <div class="flex items-center gap-2">
                        <Button :label="rule.enabled ? 'Enabled' : 'Disabled'" :severity="rule.enabled ? 'success' : 'secondary'" size="small" outlined @click="toggleRule(rule)" />
                        <Button icon="pi pi-trash" severity="danger" size="small" text @click="deleteRule(rule)" />
                    </div>
                </div>
            </div>
        </div>

        <Dialog v-model:visible="ruleDialog" header="Create Detection Rule" :modal="true" :style="{ width: '480px' }">
            <div class="space-y-3">
                <div>
                    <label class="block text-xs text-slate-400 mb-1">Rule Name</label>
                    <InputText v-model="newRule.name" class="w-full" placeholder="e.g. Reverse Shell via Netcat" />
                </div>
                <div>
                    <label class="block text-xs text-slate-400 mb-1">Event Pattern (substring or *)</label>
                    <InputText v-model="newRule.event_pattern" class="w-full" placeholder="process_created" />
                </div>
                <div>
                    <label class="block text-xs text-slate-400 mb-1">Detail Pattern (substring)</label>
                    <InputText v-model="newRule.detail_pattern" class="w-full" placeholder="nc -e /bin/sh" />
                </div>
                <div class="grid grid-cols-2 gap-3">
                    <div>
                        <label class="block text-xs text-slate-400 mb-1">Severity</label>
                        <select v-model="newRule.severity" class="w-full bg-slate-950 border border-slate-700 text-slate-200 text-sm rounded px-3 py-2">
                            <option value="low">Low</option>
                            <option value="medium">Medium</option>
                            <option value="high">High</option>
                            <option value="critical">Critical</option>
                        </select>
                    </div>
                    <div>
                        <label class="block text-xs text-slate-400 mb-1">MITRE ATT&CK ID</label>
                        <InputText v-model="newRule.mitre_id" class="w-full" placeholder="T1059.004" />
                    </div>
                </div>
                <div>
                    <label class="block text-xs text-slate-400 mb-1">Description</label>
                    <InputText v-model="newRule.description" class="w-full" />
                </div>
            </div>
            <template #footer>
                <Button label="Cancel" text @click="ruleDialog = false" />
                <Button label="Create" @click="createRule" />
            </template>
        </Dialog>
    </div>
</template>
