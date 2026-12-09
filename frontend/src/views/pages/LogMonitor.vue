<script setup>
import { ref, onMounted, onBeforeUnmount, computed } from 'vue';
import { API_URL, apiFetch, getToken } from '@/service/api';

const logs = ref([]);
const isConnected = ref(false);
const connectionStatus = ref('Disconnected');
const autoScroll = ref(true);
const maxLogs = ref(150);
const pollingInterval = ref(2000);
const eventFilter = ref('');
const agentFilter = ref('');
const isPaused = ref(false);

let pollingTimer = null;
let eventSource = null;

const logStats = computed(() => ({
    total: logs.value.length,
    errors: logs.value.filter(l => l.severity === 'critical' || l.severity === 'high' || l.event === 'suspicious_process').length,
    warnings: logs.value.filter(l => l.severity === 'medium' || l.event === 'suspicious_dns_query' || l.event === 'persistence_change').length,
    bash: logs.value.filter(l => l.event === 'process_created' || l.event === 'BASH').length
}));

async function fetchLatestLogs() {
    if (isPaused.value) return;
    try {
        const lastLogId = logs.value.length > 0 ? logs.value[0].id : 0;
        let queryParams = `?since_id=${lastLogId}`;
        if (eventFilter.value) queryParams += `&event=${eventFilter.value}`;
        if (agentFilter.value) queryParams += `&agent_id=${agentFilter.value}`;
        
        const response = await apiFetch(`/logs/latest${queryParams}`);
        const data = await response.json();
        
        if (data.data && data.data.length > 0) {
            logs.value = [...data.data, ...logs.value].slice(0, maxLogs.value);
            if (autoScroll.value) scrollToLatest();
        }
        
        if (!isConnected.value) {
            isConnected.value = true;
            connectionStatus.value = 'Connected';
        }
    } catch (error) {
        console.error('Error fetching logs:', error);
        isConnected.value = false;
        connectionStatus.value = 'Connection Error';
    }
}

function startPolling() {
    isConnected.value = true;
    connectionStatus.value = 'Connecting (SSE)...';
    isPaused.value = false;
    fetchLatestLogs();

    if (eventSource) {
        eventSource.close();
        eventSource = null;
    }
    const token = encodeURIComponent(getToken());
    eventSource = new EventSource(`${API_URL}/events/logs?token=${token}`);
    eventSource.onopen = () => {
        isConnected.value = true;
        connectionStatus.value = 'Live (SSE)';
    };
    eventSource.onmessage = (ev) => {
        if (isPaused.value) return;
        try {
            const parsed = JSON.parse(ev.data);
            if (parsed.type === 'log' && parsed.data) {
                const l = parsed.data;
                if (eventFilter.value && l.event !== eventFilter.value) return;
                if (agentFilter.value && String(l.agent_id) !== String(agentFilter.value)) return;
                if (!logs.value.some(existing => existing.id === l.id)) {
                    logs.value = [l, ...logs.value].slice(0, maxLogs.value);
                    if (autoScroll.value) scrollToLatest();
                }
            }
        } catch (e) {}
    };
    eventSource.onerror = () => {
        connectionStatus.value = 'Polling Fallback';
        if (!pollingTimer) {
            pollingTimer = setInterval(fetchLatestLogs, pollingInterval.value);
        }
    };
}

function stopPolling() {
    if (eventSource) {
        eventSource.close();
        eventSource = null;
    }
    if (pollingTimer) {
        clearInterval(pollingTimer);
        pollingTimer = null;
    }
    isConnected.value = false;
    connectionStatus.value = 'Disconnected';
}

function toggleConnection() {
    if (isConnected.value) {
        stopPolling();
    } else {
        startPolling();
    }
}

function togglePause() {
    isPaused.value = !isPaused.value;
}

function clearLogs() {
    logs.value = [];
}

function scrollToLatest() {
    setTimeout(() => {
        const container = document.querySelector('.log-stream');
        if (container) container.scrollTop = 0;
    }, 100);
}

function applyFilters() {
    logs.value = [];
    fetchLatestLogs();
}

function getEventConfig(event) {
    const configs = {
        'ERROR': { 
            bg: 'rgba(239, 68, 68, 0.15)', 
            border: 'rgba(239, 68, 68, 0.4)',
            text: 'rgb(248, 113, 113)',
            glow: 'rgba(239, 68, 68, 0.3)',
            icon: 'pi-exclamation-circle'
        },
        'WARNING': { 
            bg: 'rgba(234, 179, 8, 0.15)', 
            border: 'rgba(234, 179, 8, 0.4)',
            text: 'rgb(250, 204, 21)',
            glow: 'rgba(234, 179, 8, 0.3)',
            icon: 'pi-exclamation-triangle'
        },
        'INFO': { 
            bg: 'rgba(203, 112, 135, 0.15)', 
            border: 'rgba(203, 112, 135, 0.4)',
            text: 'rgb(34, 211, 238)',
            glow: 'rgba(203, 112, 135, 0.3)',
            icon: 'pi-info-circle'
        },
        'BASH': { 
            bg: 'rgba(168, 85, 247, 0.15)', 
            border: 'rgba(168, 85, 247, 0.4)',
            text: 'rgb(192, 132, 252)',
            glow: 'rgba(168, 85, 247, 0.3)',
            icon: 'pi-hashtag'
        },
        'CONNECTION': { 
            bg: 'rgba(34, 197, 94, 0.15)', 
            border: 'rgba(34, 197, 94, 0.4)',
            text: 'rgb(74, 222, 128)',
            glow: 'rgba(34, 197, 94, 0.3)',
            icon: 'pi-link'
        }
    };
    return configs[event] || { 
        bg: 'rgba(156, 163, 175, 0.15)', 
        border: 'rgba(156, 163, 175, 0.4)',
        text: 'rgb(209, 213, 219)',
        glow: 'rgba(156, 163, 175, 0.3)',
        icon: 'pi-circle'
    };
}

function formatTimestamp(timestamp) {
    if (!timestamp) return '';
    const date = new Date(timestamp);
    return date.toLocaleTimeString('en-US', {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
        hour12: false
    }) + '.' + String(date.getMilliseconds()).padStart(3, '0');
}

function formatDate(timestamp) {
    if (!timestamp) return '';
    return new Date(timestamp).toLocaleDateString('en-US', {
        month: 'short',
        day: 'numeric'
    });
}

onMounted(() => {
    startPolling();
});

onBeforeUnmount(() => {
    stopPolling();
});
</script>

<template>
    <div class="monitor-page">
        <div class="monitor-header">
            <div class="header-left">
                <div class="header-title">
                    <div class="live-badge" :class="{ active: isConnected && !isPaused }">
                        <span class="pulse-ring"></span>
                        <span class="pulse-dot"></span>
                    </div>
                    <div>
                        <h1>Live Event Monitor</h1>
                        <p>Real-time security event stream</p>
                    </div>
                </div>
            </div>
            <div class="header-center">
                <div class="stat-pills">
                    <div class="stat-pill">
                        <span class="pill-value">{{ logStats.total }}</span>
                        <span class="pill-label">Events</span>
                    </div>
                    <div class="stat-pill error">
                        <span class="pill-value">{{ logStats.errors }}</span>
                        <span class="pill-label">Errors</span>
                    </div>
                    <div class="stat-pill warning">
                        <span class="pill-value">{{ logStats.warnings }}</span>
                        <span class="pill-label">Warnings</span>
                    </div>
                    <div class="stat-pill bash">
                        <span class="pill-value">{{ logStats.bash }}</span>
                        <span class="pill-label">Commands</span>
                    </div>
                </div>
            </div>
            <div class="header-right">
                <div class="connection-status" :class="{ connected: isConnected }">
                    <i :class="isConnected ? 'pi pi-wifi' : 'pi pi-wifi-off'"></i>
                    <span>{{ connectionStatus }}</span>
                </div>
            </div>
        </div>

        <div class="controls-bar">
            <div class="controls-left">
                <div class="filter-group">
                    <InputText
                        v-model="eventFilter"
                        placeholder="Filter by event type..."
                        class="filter-input"
                    />
                </div>
                <div class="filter-group">
                    <InputText
                        v-model="agentFilter"
                        placeholder="Filter by agent..."
                        class="filter-input"
                    />
                </div>
                <Button 
                    icon="pi pi-filter" 
                    label="Apply" 
                    @click="applyFilters" 
                    class="apply-btn"
                    size="small"
                />
            </div>
            <div class="controls-right">
                <div class="control-group">
                    <label>Max Events</label>
                    <InputNumber 
                        v-model="maxLogs" 
                        :min="10" 
                        :max="500" 
                        :step="10"
                        class="num-input"
                    />
                </div>
                <div class="control-group">
                    <label>Interval (ms)</label>
                    <InputNumber 
                        v-model="pollingInterval" 
                        :min="500" 
                        :max="10000" 
                        :step="500"
                        class="num-input"
                    />
                </div>
                <div class="control-toggle">
                    <Checkbox v-model="autoScroll" :binary="true" id="auto-scroll" />
                    <label for="auto-scroll">Auto-scroll</label>
                </div>
            </div>
        </div>

        <div class="action-bar">
            <div class="action-buttons">
                <Button 
                    :label="isConnected ? 'Disconnect' : 'Connect'" 
                    :icon="isConnected ? 'pi pi-stop-circle' : 'pi pi-play-circle'"
                    :class="isConnected ? 'disconnect-btn' : 'connect-btn'" 
                    @click="toggleConnection" 
                />
                <Button 
                    :label="isPaused ? 'Resume' : 'Pause'" 
                    :icon="isPaused ? 'pi pi-play' : 'pi pi-pause'"
                    severity="secondary"
                    outlined
                    @click="togglePause"
                    :disabled="!isConnected"
                />
                <Button 
                    label="Clear" 
                    icon="pi pi-trash" 
                    severity="secondary" 
                    outlined
                    @click="clearLogs" 
                />
            </div>
            <div class="stream-info">
                <span class="info-text">
                    Showing {{ logs.length }} of {{ maxLogs }} max events
                </span>
            </div>
        </div>

        <div class="monitor-container">
            <div class="log-stream" v-if="logs.length > 0">
                <div 
                    v-for="log in logs" 
                    :key="log.id"
                    class="log-entry"
                    :style="{
                        '--event-bg': getEventConfig(log.event).bg,
                        '--event-border': getEventConfig(log.event).border,
                        '--event-text': getEventConfig(log.event).text,
                        '--event-glow': getEventConfig(log.event).glow
                    }"
                >
                    <div class="entry-indicator"></div>
                    <div class="entry-timestamp">
                        <span class="time">{{ formatTimestamp(log.created_at) }}</span>
                        <span class="date">{{ formatDate(log.created_at) }}</span>
                    </div>
                    <div class="entry-badge">
                        <i :class="['pi', getEventConfig(log.event).icon]"></i>
                        <span>{{ log.event }}</span>
                    </div>
                    <div class="entry-agent">
                        <i class="pi pi-server"></i>
                        <span>{{ log.agent_id || 'System' }}</span>
                    </div>
                    <div class="entry-details">
                        {{ log.details }}
                    </div>
                </div>
            </div>
            <div v-else class="empty-stream">
                <div class="empty-content">
                    <div class="empty-icon">
                        <i class="pi pi-wave-pulse"></i>
                    </div>
                    <h3>Waiting for Events</h3>
                    <p>New security events will appear here in real-time</p>
                    <div class="connection-hint" v-if="!isConnected">
                        <Button 
                            label="Start Monitoring" 
                            icon="pi pi-play-circle" 
                            @click="startPolling" 
                            class="connect-btn"
                        />
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>

<style scoped>
.monitor-page {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    height: calc(100vh - 180px);
}

.monitor-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1.25rem 1.5rem;
    background: var(--surface-card);
    border: 1px solid var(--surface-border);
    border-radius: 1rem;
}

.header-title {
    display: flex;
    align-items: center;
    gap: 1rem;
}

.live-badge {
    position: relative;
    width: 3rem;
    height: 3rem;
    display: flex;
    align-items: center;
    justify-content: center;
}

.pulse-ring {
    position: absolute;
    width: 100%;
    height: 100%;
    border-radius: 50%;
    border: 2px solid rgba(239, 68, 68, 0.3);
}

.live-badge.active .pulse-ring {
    animation: pulse-ring 2s infinite;
}

.pulse-dot {
    width: 1rem;
    height: 1rem;
    border-radius: 50%;
    background: rgb(107, 114, 128);
}

.live-badge.active .pulse-dot {
    background: rgb(239, 68, 68);
    animation: pulse-dot 2s infinite;
}

@keyframes pulse-ring {
    0% { transform: scale(0.8); opacity: 1; }
    100% { transform: scale(1.5); opacity: 0; }
}

@keyframes pulse-dot {
    0%, 100% { transform: scale(1); }
    50% { transform: scale(1.1); }
}

.header-title h1 {
    margin: 0;
    font-size: 1.25rem;
    font-weight: 700;
    color: var(--text-color);
}

.header-title p {
    margin: 0.25rem 0 0 0;
    font-size: 0.75rem;
    color: var(--text-color-secondary);
}

.stat-pills {
    display: flex;
    gap: 0.75rem;
}

.stat-pill {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding: 0.5rem 1rem;
    background: var(--surface-ground);
    border-radius: 0.5rem;
    min-width: 70px;
}

.stat-pill.error { background: rgba(239, 68, 68, 0.1); }
.stat-pill.warning { background: rgba(234, 179, 8, 0.1); }
.stat-pill.bash { background: rgba(168, 85, 247, 0.1); }

.pill-value {
    font-size: 1.25rem;
    font-weight: 700;
    color: var(--text-color);
    line-height: 1;
}

.stat-pill.error .pill-value { color: rgb(248, 113, 113); }
.stat-pill.warning .pill-value { color: rgb(250, 204, 21); }
.stat-pill.bash .pill-value { color: rgb(192, 132, 252); }

.pill-label {
    font-size: 0.625rem;
    color: var(--text-color-secondary);
    text-transform: uppercase;
    letter-spacing: 0.05em;
    margin-top: 0.25rem;
}

.connection-status {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem 1rem;
    border-radius: 0.5rem;
    font-size: 0.75rem;
    font-weight: 500;
    background: rgba(107, 114, 128, 0.1);
    color: rgb(156, 163, 175);
}

.connection-status.connected {
    background: rgba(34, 197, 94, 0.1);
    color: rgb(74, 222, 128);
}

.controls-bar {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem 1.5rem;
    background: var(--surface-card);
    border: 1px solid var(--surface-border);
    border-radius: 1rem;
}

.controls-left {
    display: flex;
    align-items: center;
    gap: 0.75rem;
}

.filter-input {
    width: 180px;
    font-size: 0.875rem;
}

.apply-btn {
    background: rgb(6, 182, 212) !important;
    border-color: rgb(6, 182, 212) !important;
}

.controls-right {
    display: flex;
    align-items: center;
    gap: 1.5rem;
}

.control-group {
    display: flex;
    align-items: center;
    gap: 0.5rem;
}

.control-group label {
    font-size: 0.75rem;
    color: var(--text-color-secondary);
}

.num-input {
    width: 100px;
}

.control-toggle {
    display: flex;
    align-items: center;
    gap: 0.5rem;
}

.control-toggle label {
    font-size: 0.75rem;
    color: var(--text-color-secondary);
    cursor: pointer;
}

.action-bar {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0.75rem 1.5rem;
    background: var(--surface-card);
    border: 1px solid var(--surface-border);
    border-radius: 1rem;
}

.action-buttons {
    display: flex;
    gap: 0.5rem;
}

.connect-btn {
    background: rgb(34, 197, 94) !important;
    border-color: rgb(34, 197, 94) !important;
}

.connect-btn:hover {
    background: rgb(22, 163, 74) !important;
    border-color: rgb(22, 163, 74) !important;
}

.disconnect-btn {
    background: rgb(239, 68, 68) !important;
    border-color: rgb(239, 68, 68) !important;
}

.disconnect-btn:hover {
    background: rgb(220, 38, 38) !important;
    border-color: rgb(220, 38, 38) !important;
}

.info-text {
    font-size: 0.75rem;
    color: var(--text-color-secondary);
}

.monitor-container {
    flex: 1;
    background: var(--surface-card);
    border: 1px solid var(--surface-border);
    border-radius: 1rem;
    overflow: hidden;
    position: relative;
}

.log-stream {
    height: 100%;
    overflow-y: auto;
    padding: 1rem;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
}

.log-entry {
    display: grid;
    grid-template-columns: 4px 100px 90px 100px 1fr;
    gap: 1rem;
    align-items: center;
    padding: 0.75rem 1rem;
    background: var(--event-bg);
    border: 1px solid var(--event-border);
    border-radius: 0.5rem;
    transition: all 0.2s;
}

.log-entry:hover {
    box-shadow: 0 0 20px var(--event-glow);
}

.entry-indicator {
    width: 4px;
    height: 100%;
    min-height: 2rem;
    background: var(--event-text);
    border-radius: 2px;
}

.entry-timestamp {
    display: flex;
    flex-direction: column;
    font-family: 'JetBrains Mono', monospace;
}

.entry-timestamp .time {
    font-size: 0.75rem;
    color: var(--text-color);
}

.entry-timestamp .date {
    font-size: 0.625rem;
    color: var(--text-color-secondary);
}

.entry-badge {
    display: flex;
    align-items: center;
    gap: 0.375rem;
    font-size: 0.625rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--event-text);
}

.entry-agent {
    display: flex;
    align-items: center;
    gap: 0.375rem;
    font-size: 0.75rem;
    color: var(--text-color-secondary);
}

.entry-details {
    font-size: 0.875rem;
    color: var(--text-color);
    line-height: 1.4;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
}

.empty-stream {
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
}

.empty-content {
    text-align: center;
    padding: 3rem;
}

.empty-icon {
    width: 5rem;
    height: 5rem;
    margin: 0 auto 1.5rem;
    border-radius: 50%;
    background: rgba(203, 112, 135, 0.1);
    display: flex;
    align-items: center;
    justify-content: center;
}

.empty-icon i {
    font-size: 2rem;
    color: rgb(6, 182, 212);
}

.empty-content h3 {
    margin: 0 0 0.5rem 0;
    font-size: 1.25rem;
    font-weight: 600;
    color: var(--text-color);
}

.empty-content p {
    margin: 0 0 1.5rem 0;
    color: var(--text-color-secondary);
}

@media screen and (max-width: 1200px) {
    .stat-pills {
        display: none;
    }
    
    .log-entry {
        grid-template-columns: 4px 80px 80px 1fr;
    }
    
    .entry-agent {
        display: none;
    }
}

@media screen and (max-width: 768px) {
    .monitor-header {
        flex-direction: column;
        gap: 1rem;
    }
    
    .controls-bar {
        flex-direction: column;
        gap: 1rem;
    }
    
    .controls-left, .controls-right {
        width: 100%;
        flex-wrap: wrap;
    }
    
    .log-entry {
        grid-template-columns: 4px 1fr;
        grid-template-rows: auto auto;
    }
    
    .entry-timestamp, .entry-badge {
        display: none;
    }
}
</style>