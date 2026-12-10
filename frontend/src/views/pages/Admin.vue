<script setup>
import { ref, onMounted } from 'vue';
import { useToast } from 'primevue/usetoast';
import { apiFetch } from '@/service/api';

const toast = useToast();
const activeTab = ref('users');
const users = ref([]);
const auditLogs = ref([]);
const newUser = ref({ username: '', password: '', role: 'operator' });

async function loadData() {
    try {
        const [uRes, aRes] = await Promise.all([apiFetch('/users'), apiFetch('/audit-logs')]);
        if (uRes.ok) users.value = (await uRes.json()).data || [];
        if (aRes.ok) auditLogs.value = (await aRes.json()).data || [];
    } catch (e) {
        toast.add({ severity: 'error', summary: 'Access', detail: 'Admin role required to view Users & Audit Log', life: 3000 });
    }
}

async function createUser() {
    if (!newUser.value.username || !newUser.value.password) return;
    const res = await apiFetch('/users', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(newUser.value)
    });
    if (res.ok) {
        toast.add({ severity: 'success', summary: 'Created', detail: `User ${newUser.value.username} added`, life: 2500 });
        newUser.value = { username: '', password: '', role: 'operator' };
        loadData();
    } else {
        const err = await res.json();
        toast.add({ severity: 'error', summary: 'Error', detail: err.error || 'Failed', life: 3000 });
    }
}

async function deleteUser(u) {
    const res = await apiFetch(`/users/${u.id}`, { method: 'DELETE' });
    if (res.ok) {
        users.value = users.value.filter(x => x.id !== u.id);
        toast.add({ severity: 'info', summary: 'Removed', detail: u.username, life: 2000 });
    }
}

onMounted(loadData);
</script>

<template>
    <div class="p-6 space-y-6">
        <div class="flex flex-wrap items-center justify-between gap-4">
            <div>
                <h1 class="text-2xl font-semibold" style="color: #2F2026;">Users & Audit Log</h1>
                <p class="text-sm mt-1" style="color: #6E565F;">Manage operator roles (admin, operator, readonly) and review actions</p>
            </div>
            <div class="flex gap-2">
                <Button label="Users" size="small" :outlined="activeTab !== 'users'" @click="activeTab = 'users'" />
                <Button label="Audit Log" size="small" :outlined="activeTab !== 'audit'" @click="activeTab = 'audit'" />
            </div>
        </div>

        <div v-if="activeTab === 'users'" class="space-y-4">
            <div class="p-4 rounded-xl flex flex-wrap gap-3 items-end" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                <div>
                    <label class="block text-xs mb-1" style="color: #6E565F;">Username</label>
                    <InputText v-model="newUser.username" placeholder="analyst" />
                </div>
                <div>
                    <label class="block text-xs mb-1" style="color: #6E565F;">Password</label>
                    <InputText v-model="newUser.password" type="password" placeholder="••••••" />
                </div>
                <div>
                    <label class="block text-xs mb-1" style="color: #6E565F;">Role</label>
                    <select v-model="newUser.role" class="text-sm rounded px-3 py-2" style="background-color: #FFF1E4; border: 1px solid #EDBECA; color: #2F2026;">
                        <option value="admin">admin</option>
                        <option value="operator">operator</option>
                        <option value="readonly">readonly</option>
                    </select>
                </div>
                <Button label="Add User" size="small" @click="createUser" />
            </div>

            <div class="rounded-xl overflow-hidden" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
                <DataTable :value="users" size="small">
                    <Column field="id" header="ID" style="width: 4rem" />
                    <Column field="username" header="Username" />
                    <Column field="role" header="Role" />
                    <Column header="Created">
                        <template #body="sp">{{ new Date(sp.data.created_at).toLocaleString() }}</template>
                    </Column>
                    <Column header="Action" style="width: 6rem">
                        <template #body="sp">
                            <Button icon="pi pi-trash" text size="small" @click="deleteUser(sp.data)" />
                        </template>
                    </Column>
                </DataTable>
            </div>
        </div>

        <div v-else class="rounded-xl overflow-hidden" style="background-color: #FFFFFF; border: 1px solid #EDBECA;">
            <DataTable :value="auditLogs" :paginator="true" :rows="20" size="small">
                <Column header="Time" style="width: 12rem">
                    <template #body="sp">{{ new Date(sp.data.created_at).toLocaleString() }}</template>
                </Column>
                <Column field="username" header="User" style="width: 8rem" />
                <Column field="role" header="Role" style="width: 7rem" />
                <Column field="action" header="Action" style="width: 10rem" />
                <Column field="target" header="Target" style="width: 12rem" />
                <Column field="details" header="Details" />
            </DataTable>
        </div>
    </div>
</template>
