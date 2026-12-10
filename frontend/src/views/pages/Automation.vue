<script setup>
import { ref, onMounted } from 'vue';
import { useToast } from 'primevue/usetoast';
import { apiFetch } from '@/service/api';

const toast = useToast();
const activeTab = ref('jobs');

const jobs = ref([]);
const playbooks = ref([]);
const hashes = ref([]);
const usbs = ref([]);

const newJob = ref({ name: '', target_agent_id: 0, target_group: '', command: 'check-compliance', interval_minutes: 60 });
const newPlaybook = ref({ name: '', rule_code: 'SILO-001', action_command: 'screenshot' });
const newHash = ref({ name: '', sha256: '', severity: 'critical' });
const newUSB = ref({ agent_id: '*', device_name: '' });

async function loadAll() {
    const [j, p, h, u] = await Promise.all([
        apiFetch('/jobs'),
        apiFetch('/playbooks'),
        apiFetch('/malware-hashes'),
        apiFetch('/usb-allowlist')
    ]);
    jobs.value = (await j.json()).data || [];
    playbooks.value = (await p.json()).data || [];
    hashes.value = (await h.json()).data || [];
    usbs.value = (await u.json()).data || [];
}

async function addJob() {
    if (!newJob.value.name || !newJob.value.command) return;
    await apiFetch('/jobs', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(newJob.value) });
    newJob.value = { name: '', target_agent_id: 0, target_group: '', command: 'check-compliance', interval_minutes: 60 };
    toast.add({ severity: 'success', summary: 'Saved', detail: 'Scheduled job created', life: 2500 });
    loadAll();
}

async function toggleJob(j) {
    const res = await apiFetch(`/jobs/${j.id}/toggle`, { method: 'PATCH' });
    j.enabled = (await res.json()).data.enabled;
}

async function deleteJob(id) {
    await apiFetch(`/jobs/${id}`, { method: 'DELETE' });
    jobs.value = jobs.value.filter(x => x.id !== id);
}

async function addPlaybook() {
    if (!newPlaybook.value.name || !newPlaybook.value.rule_code) return;
    await apiFetch('/playbooks', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(newPlaybook.value) });
    newPlaybook.value = { name: '', rule_code: 'SILO-001', action_command: 'screenshot' };
    toast.add({ severity: 'success', summary: 'Saved', detail: 'SOAR playbook created', life: 2500 });
    loadAll();
}

async function togglePlaybook(p) {
    const res = await apiFetch(`/playbooks/${p.id}/toggle`, { method: 'PATCH' });
    p.enabled = (await res.json()).data.enabled;
}

async function deletePlaybook(id) {
    await apiFetch(`/playbooks/${id}`, { method: 'DELETE' });
    playbooks.value = playbooks.value.filter(x => x.id !== id);
}

async function addHash() {
    if (!newHash.value.name || !newHash.value.sha256) return;
    await apiFetch('/malware-hashes', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(newHash.value) });
    newHash.value = { name: '', sha256: '', severity: 'critical' };
    loadAll();
}

async function deleteHash(id) {
    await apiFetch(`/malware-hashes/${id}`, { method: 'DELETE' });
    hashes.value = hashes.value.filter(x => x.id !== id);
}

async function addUSB() {
    if (!newUSB.value.device_name) return;
    await apiFetch('/usb-allowlist', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(newUSB.value) });
    newUSB.value = { agent_id: '*', device_name: '' };
    loadAll();
}

async function deleteUSB(id) {
    await apiFetch(`/usb-allowlist/${id}`, { method: 'DELETE' });
    usbs.value = usbs.value.filter(x => x.id !== id);
}

onMounted(loadAll);
</script>

<template>
    <div class="p-6 space-y-6">
        <div class="flex flex-wrap items-center justify-between gap-4">
            <div>
                <h1 class="text-2xl font-semibold" style="color: #2F2026;">Automation & Policies</h1>
                <p class="text-sm mt-1" style="color: #6E565F;">Scheduled jobs, SOAR auto-response playbooks, malware blocklist, and USB allowlist</p>
            </div>
            <div class="flex flex-wrap gap-2">
                <Button label="Scheduled Jobs" size="small" :outlined="activeTab !== 'jobs'" @click="activeTab = 'jobs'" />
                <Button label="SOAR Playbooks" size="small" :outlined="activeTab !== 'playbooks'" @click="activeTab = 'playbooks'" />
                <Button label="Malware Hashes" size="small" :outlined="activeTab !== 'hashes'" @click="activeTab = 'hashes'" />
                <Button label="USB Allowlist" size="small" :outlined="activeTab !== 'usb'" @click="activeTab = 'usb'" />
            </div>
        </div>

        <!-- Scheduled Jobs -->
        <div v-if="activeTab === 'jobs'" class="space-y-4">
            <div class="p-4 rounded-xl flex flex-wrap gap-2 items-end" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                <InputText v-model="newJob.name" placeholder="Job name" class="w-44" />
                <InputText v-model="newJob.target_group" placeholder="Group (blank = agent ID)" class="w-44" />
                <InputText v-model.number="newJob.target_agent_id" type="number" placeholder="Agent ID (0=all)" class="w-32" />
                <InputText v-model="newJob.command" placeholder="Command (e.g. check-compliance)" class="flex-1" />
                <InputText v-model.number="newJob.interval_minutes" type="number" placeholder="Mins" class="w-24" />
                <Button label="Add Job" size="small" @click="addJob" />
            </div>
            <div class="rounded-xl overflow-hidden" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                <DataTable :value="jobs" size="small">
                    <Column field="name" header="Name" />
                    <Column header="Target">
                        <template #body="sp">{{ sp.data.target_group ? `Group: ${sp.data.target_group}` : (sp.data.target_agent_id === 0 ? 'All Agents' : `Agent #${sp.data.target_agent_id}`) }}</template>
                    </Column>
                    <Column field="command" header="Command" />
                    <Column header="Every">
                        <template #body="sp">{{ sp.data.interval_minutes }}m</template>
                    </Column>
                    <Column header="Actions" style="width: 10rem">
                        <template #body="sp">
                            <Button :label="sp.data.enabled ? 'On' : 'Off'" size="small" outlined @click="toggleJob(sp.data)" />
                            <Button icon="pi pi-trash" text size="small" @click="deleteJob(sp.data.id)" />
                        </template>
                    </Column>
                </DataTable>
            </div>
        </div>

        <!-- SOAR Playbooks -->
        <div v-else-if="activeTab === 'playbooks'" class="space-y-4">
            <div class="p-4 rounded-xl flex flex-wrap gap-2 items-end" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                <InputText v-model="newPlaybook.name" placeholder="Playbook name" class="w-48" />
                <InputText v-model="newPlaybook.rule_code" placeholder="Rule Code (e.g. SILO-001)" class="w-40" />
                <InputText v-model="newPlaybook.action_command" placeholder="Auto Command (e.g. screenshot, isolate-host)" class="flex-1" />
                <Button label="Add Playbook" size="small" @click="addPlaybook" />
            </div>
            <div class="rounded-xl overflow-hidden" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                <DataTable :value="playbooks" size="small">
                    <Column field="name" header="Playbook" />
                    <Column field="rule_code" header="Trigger Rule" />
                    <Column field="action_command" header="Auto Action" />
                    <Column header="Actions" style="width: 10rem">
                        <template #body="sp">
                            <Button :label="sp.data.enabled ? 'On' : 'Off'" size="small" outlined @click="togglePlaybook(sp.data)" />
                            <Button icon="pi pi-trash" text size="small" @click="deletePlaybook(sp.data.id)" />
                        </template>
                    </Column>
                </DataTable>
            </div>
        </div>

        <!-- Malware Hashes -->
        <div v-else-if="activeTab === 'hashes'" class="space-y-4">
            <div class="p-4 rounded-xl flex flex-wrap gap-2 items-end" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                <InputText v-model="newHash.name" placeholder="Threat name" class="w-48" />
                <InputText v-model="newHash.sha256" placeholder="SHA-256 hash" class="flex-1 font-mono text-xs" />
                <Button label="Block Hash" size="small" @click="addHash" />
            </div>
            <div class="rounded-xl overflow-hidden" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                <DataTable :value="hashes" size="small">
                    <Column field="name" header="Threat Name" />
                    <Column field="sha256" header="SHA-256" />
                    <Column header="Remove" style="width: 6rem">
                        <template #body="sp"><Button icon="pi pi-trash" text size="small" @click="deleteHash(sp.data.id)" /></template>
                    </Column>
                </DataTable>
            </div>
        </div>

        <!-- USB Allowlist -->
        <div v-else class="space-y-4">
            <div class="p-4 rounded-xl flex flex-wrap gap-2 items-end" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                <InputText v-model="newUSB.agent_id" placeholder="Agent ID (* for all)" class="w-36" />
                <InputText v-model="newUSB.device_name" placeholder="Device substring (e.g. sdb or Kingston)" class="flex-1" />
                <Button label="Allow USB" size="small" @click="addUSB" />
            </div>
            <div class="rounded-xl overflow-hidden" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                <DataTable :value="usbs" size="small">
                    <Column field="agent_id" header="Agent Scope" style="width: 8rem" />
                    <Column field="device_name" header="Allowed Device Pattern" />
                    <Column header="Remove" style="width: 6rem">
                        <template #body="sp"><Button icon="pi pi-trash" text size="small" @click="deleteUSB(sp.data.id)" /></template>
                    </Column>
                </DataTable>
            </div>
        </div>
    </div>
</template>
