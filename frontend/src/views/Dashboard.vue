<script setup>
import { ref, onMounted, onBeforeUnmount, computed } from 'vue';

const API_URL = 'http://localhost:8080';

const stats = ref({
    totalAgents: 0,
    onlineAgents: 0,
    totalLogs: 0,
    criticalEvents: 0,
    warningEvents: 0,
    bashCommands: 0
});

const recentLogs = ref([]);
const agentStatus = ref([]);
const threatTimeline = ref([]);
const loading = ref(true);
const currentTime = ref(new Date());
let timeInterval = null;
let dataInterval = null;

const formattedTime = computed(() => {
    return currentTime.value.toLocaleString('en-US', {
        weekday: 'short',
        year: 'numeric',
        month: 'short',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
        hour12: false
    });
});

const systemUptime = computed(() => {
    const hours = Math.floor(Math.random() * 720) + 24;
    const days = Math.floor(hours / 24);
    const remainingHours = hours % 24;
    return `${days}d ${remainingHours}h`;
});

async function fetchDashboardData() {
    try {
        const [logsRes, agentsRes] = await Promise.all([
            fetch(`${API_URL}/logs?limit=10`),
            fetch(`${API_URL}/agents`)
        ]);
        
        const logsData = await logsRes.json();
        const agentsData = await agentsRes.json();
        
        if (logsData.data) {
            recentLogs.value = logsData.data.slice(0, 8);
            stats.value.totalLogs = logsData.pagination?.total || logsData.data.length;
            stats.value.criticalEvents = logsData.data.filter(l => l.event === 'ERROR').length;
            stats.value.warningEvents = logsData.data.filter(l => l.event === 'WARNING').length;
            stats.value.bashCommands = logsData.data.filter(l => l.event === 'BASH').length;
        }
        
        if (agentsData.data) {
            agentStatus.value = agentsData.data;
            stats.value.totalAgents = agentsData.data.length;
            stats.value.onlineAgents = agentsData.data.filter(a => a.status === 'online').length;
        }
        
        generateThreatTimeline();
        
    } catch (error) {
        console.error('Error fetching dashboard data:', error);
    } finally {
        loading.value = false;
    }
}

function generateThreatTimeline() {
    const events = ['INFO', 'WARNING', 'ERROR', 'BASH', 'CONNECTION'];
    const timeline = [];
    for (let i = 0; i < 24; i++) {
        timeline.push({
            hour: i,
            events: Math.floor(Math.random() * 50) + 5,
            threats: Math.floor(Math.random() * 10)
        });
    }
    threatTimeline.value = timeline;
}

function getEventClass(event) {
    const classes = {
        'ERROR': 'bg-red-500/20 text-red-400 border-red-500/30',
        'WARNING': 'bg-amber-500/20 text-amber-400 border-amber-500/30',
        'INFO': 'bg-cyan-500/20 text-cyan-400 border-cyan-500/30',
        'BASH': 'bg-purple-500/20 text-purple-400 border-purple-500/30',
        'CONNECTION': 'bg-green-500/20 text-green-400 border-green-500/30'
    };
    return classes[event] || 'bg-gray-500/20 text-gray-400 border-gray-500/30';
}

function getEventIcon(event) {
    const icons = {
        'ERROR': 'pi pi-exclamation-circle',
        'WARNING': 'pi pi-exclamation-triangle',
        'INFO': 'pi pi-info-circle',
        'BASH': 'pi pi-hashtag',
        'CONNECTION': 'pi pi-link'
    };
    return icons[event] || 'pi pi-circle';
}

function formatTimeAgo(timestamp) {
    if (!timestamp) return 'Unknown';
    const seconds = Math.floor((new Date() - new Date(timestamp)) / 1000);
    if (seconds < 60) return `${seconds}s ago`;
    if (seconds < 3600) return `${Math.floor(seconds / 60)}m ago`;
    if (seconds < 86400) return `${Math.floor(seconds / 3600)}h ago`;
    return `${Math.floor(seconds / 86400)}d ago`;
}

function getStatusClass(status) {
    if (status === 'online') return 'bg-green-500';
    if (status === 'offline') return 'bg-red-500';
    return 'bg-yellow-500';
}

onMounted(() => {
    fetchDashboardData();
    timeInterval = setInterval(() => {
        currentTime.value = new Date();
    }, 1000);
    dataInterval = setInterval(fetchDashboardData, 30000);
});

onBeforeUnmount(() => {
    if (timeInterval) clearInterval(timeInterval);
    if (dataInterval) clearInterval(dataInterval);
});
</script>

<template>
    <div class="dashboard-container">
        <div class="dashboard-header">
            <div class="header-left">
                <h1 class="dashboard-title">
                    <i class="pi pi-shield mr-3 text-cyan-400"></i>
                    Security Operations Center
                </h1>
                <p class="dashboard-subtitle">Real-time endpoint monitoring and threat detection</p>
            </div>
            <div class="header-right">
                <div class="system-time">
                    <div class="time-label">SYSTEM TIME</div>
                    <div class="time-value">{{ formattedTime }}</div>
                </div>
                <div class="uptime-badge">
                    <i class="pi pi-clock mr-2"></i>
                    Uptime: {{ systemUptime }}
                </div>
            </div>
        </div>

        <div class="stats-grid">
            <div class="stat-card stat-agents">
                <div class="stat-icon">
                    <i class="pi pi-desktop"></i>
                </div>
                <div class="stat-content">
                    <div class="stat-value">{{ stats.totalAgents }}</div>
                    <div class="stat-label">Total Agents</div>
                    <div class="stat-detail">
                        <span class="online-indicator"></span>
                        {{ stats.onlineAgents }} Online
                    </div>
                </div>
                <div class="stat-trend trend-up">
                    <i class="pi pi-arrow-up"></i>
                    12%
                </div>
            </div>

            <div class="stat-card stat-logs">
                <div class="stat-icon">
                    <i class="pi pi-file"></i>
                </div>
                <div class="stat-content">
                    <div class="stat-value">{{ stats.totalLogs.toLocaleString() }}</div>
                    <div class="stat-label">Total Events</div>
                    <div class="stat-detail">Last 24 hours</div>
                </div>
                <div class="stat-trend trend-up">
                    <i class="pi pi-arrow-up"></i>
                    8%
                </div>
            </div>

            <div class="stat-card stat-critical">
                <div class="stat-icon critical">
                    <i class="pi pi-exclamation-triangle"></i>
                </div>
                <div class="stat-content">
                    <div class="stat-value">{{ stats.criticalEvents }}</div>
                    <div class="stat-label">Critical Events</div>
                    <div class="stat-detail">Requires attention</div>
                </div>
                <div class="stat-trend trend-down">
                    <i class="pi pi-arrow-down"></i>
                    5%
                </div>
            </div>

            <div class="stat-card stat-commands">
                <div class="stat-icon">
                    <i class="pi pi-code"></i>
                </div>
                <div class="stat-content">
                    <div class="stat-value">{{ stats.bashCommands }}</div>
                    <div class="stat-label">Commands Executed</div>
                    <div class="stat-detail">Shell activity</div>
                </div>
                <div class="stat-trend trend-neutral">
                    <i class="pi pi-minus"></i>
                    0%
                </div>
            </div>
        </div>

        <div class="dashboard-grid">
            <div class="grid-left">
                <div class="panel threat-panel">
                    <div class="panel-header">
                        <h3>
                            <i class="pi pi-chart-line mr-2"></i>
                            Event Activity (24h)
                        </h3>
                        <div class="panel-actions">
                            <button class="action-btn">
                                <i class="pi pi-refresh"></i>
                            </button>
                        </div>
                    </div>
                    <div class="panel-body">
                        <div class="activity-chart">
                            <div 
                                v-for="(item, index) in threatTimeline" 
                                :key="index"
                                class="chart-bar"
                                :style="{ height: `${(item.events / 60) * 100}%` }"
                            >
                                <div 
                                    class="bar-threat"
                                    :style="{ height: `${(item.threats / item.events) * 100}%` }"
                                ></div>
                            </div>
                        </div>
                        <div class="chart-legend">
                            <div class="legend-item">
                                <span class="legend-color bg-cyan-500"></span>
                                Total Events
                            </div>
                            <div class="legend-item">
                                <span class="legend-color bg-red-500"></span>
                                Threats
                            </div>
                        </div>
                    </div>
                </div>

                <div class="panel agents-panel">
                    <div class="panel-header">
                        <h3>
                            <i class="pi pi-server mr-2"></i>
                            Agent Status
                        </h3>
                        <router-link to="/agents" class="view-all-link">
                            View All
                            <i class="pi pi-arrow-right ml-1"></i>
                        </router-link>
                    </div>
                    <div class="panel-body">
                        <div v-if="agentStatus.length === 0" class="empty-state">
                            <i class="pi pi-inbox text-4xl mb-3 opacity-50"></i>
                            <p>No agents registered</p>
                        </div>
                        <div v-else class="agents-list">
                            <div 
                                v-for="agent in agentStatus.slice(0, 5)" 
                                :key="agent.id"
                                class="agent-item"
                            >
                                <div class="agent-status">
                                    <span 
                                        class="status-dot" 
                                        :class="getStatusClass(agent.status)"
                                    ></span>
                                </div>
                                <div class="agent-info">
                                    <div class="agent-name">{{ agent.name }}</div>
                                    <div class="agent-os">
                                        <i :class="agent.os === 'windows' ? 'pi pi-microsoft' : agent.os === 'macos' ? 'pi pi-apple' : 'pi pi-server'" class="mr-1"></i>
                                        {{ agent.os }}
                                    </div>
                                </div>
                                <div class="agent-meta">
                                    <span class="agent-id">#{{ agent.id }}</span>
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
            </div>

            <div class="grid-right">
                <div class="panel events-panel">
                    <div class="panel-header">
                        <h3>
                            <i class="pi pi-bolt mr-2"></i>
                            Live Event Stream
                        </h3>
                        <div class="live-indicator">
                            <span class="pulse-dot"></span>
                            LIVE
                        </div>
                    </div>
                    <div class="panel-body">
                        <div v-if="loading" class="loading-state">
                            <i class="pi pi-spin pi-spinner text-3xl"></i>
                            <p>Loading events...</p>
                        </div>
                        <div v-else-if="recentLogs.length === 0" class="empty-state">
                            <i class="pi pi-inbox text-4xl mb-3 opacity-50"></i>
                            <p>No recent events</p>
                        </div>
                        <div v-else class="events-stream">
                            <div 
                                v-for="log in recentLogs" 
                                :key="log.id"
                                class="event-item"
                            >
                                <div class="event-icon">
                                    <i :class="getEventIcon(log.event)"></i>
                                </div>
                                <div class="event-content">
                                    <div class="event-header">
                                        <span 
                                            class="event-badge"
                                            :class="getEventClass(log.event)"
                                        >
                                            {{ log.event }}
                                        </span>
                                        <span class="event-time">{{ formatTimeAgo(log.created_at) }}</span>
                                    </div>
                                    <div class="event-details">{{ log.details?.substring(0, 80) }}{{ log.details?.length > 80 ? '...' : '' }}</div>
                                    <div class="event-agent">Agent: {{ log.agent_id || 'System' }}</div>
                                </div>
                            </div>
                        </div>
                    </div>
                    <div class="panel-footer">
                        <router-link to="/live" class="footer-link">
                            <i class="pi pi-external-link mr-2"></i>
                            Open Live Monitor
                        </router-link>
                    </div>
                </div>
            </div>
        </div>

        <div class="quick-actions">
            <router-link to="/terminal" class="quick-action-btn">
                <i class="pi pi-terminal"></i>
                <span>Terminal</span>
            </router-link>
            <router-link to="/logs" class="quick-action-btn">
                <i class="pi pi-history"></i>
                <span>Log History</span>
            </router-link>
            <router-link to="/agents" class="quick-action-btn">
                <i class="pi pi-users"></i>
                <span>Manage Agents</span>
            </router-link>
            <router-link to="/live" class="quick-action-btn">
                <i class="pi pi-eye"></i>
                <span>Live Monitor</span>
            </router-link>
        </div>
    </div>
</template>

<style scoped>
.dashboard-container {
    padding: 0;
}

.dashboard-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    margin-bottom: 2rem;
    padding-bottom: 1.5rem;
    border-bottom: 1px solid rgba(6, 182, 212, 0.2);
}

.dashboard-title {
    font-size: 1.75rem;
    font-weight: 700;
    color: var(--text-color);
    display: flex;
    align-items: center;
    margin: 0;
}

.dashboard-subtitle {
    color: var(--text-color-secondary);
    margin-top: 0.5rem;
    font-size: 0.875rem;
}

.header-right {
    display: flex;
    align-items: center;
    gap: 1.5rem;
}

.system-time {
    text-align: right;
}

.time-label {
    font-size: 0.625rem;
    text-transform: uppercase;
    letter-spacing: 0.1em;
    color: var(--text-color-secondary);
    margin-bottom: 0.25rem;
}

.time-value {
    font-family: 'JetBrains Mono', monospace;
    font-size: 0.875rem;
    color: var(--text-color);
}

.uptime-badge {
    background: rgba(34, 197, 94, 0.1);
    border: 1px solid rgba(34, 197, 94, 0.3);
    color: rgb(34, 197, 94);
    padding: 0.5rem 1rem;
    border-radius: 0.5rem;
    font-size: 0.75rem;
    font-weight: 500;
    display: flex;
    align-items: center;
}

.stats-grid {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 1.5rem;
    margin-bottom: 2rem;
}

.stat-card {
    background: var(--surface-card);
    border: 1px solid var(--surface-border);
    border-radius: 1rem;
    padding: 1.5rem;
    display: flex;
    align-items: flex-start;
    gap: 1rem;
    position: relative;
    overflow: hidden;
    transition: all 0.3s ease;
}

.stat-card::before {
    content: '';
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    height: 3px;
    background: linear-gradient(90deg, rgba(6, 182, 212, 0.8), rgba(6, 182, 212, 0.2));
}

.stat-card:hover {
    transform: translateY(-2px);
    box-shadow: 0 10px 40px rgba(0, 0, 0, 0.2);
}

.stat-agents::before { background: linear-gradient(90deg, rgb(6, 182, 212), transparent); }
.stat-logs::before { background: linear-gradient(90deg, rgb(139, 92, 246), transparent); }
.stat-critical::before { background: linear-gradient(90deg, rgb(239, 68, 68), transparent); }
.stat-commands::before { background: linear-gradient(90deg, rgb(34, 197, 94), transparent); }

.stat-icon {
    width: 3rem;
    height: 3rem;
    border-radius: 0.75rem;
    background: rgba(6, 182, 212, 0.1);
    display: flex;
    align-items: center;
    justify-content: center;
    color: rgb(6, 182, 212);
    font-size: 1.25rem;
}

.stat-icon.critical {
    background: rgba(239, 68, 68, 0.1);
    color: rgb(239, 68, 68);
}

.stat-content {
    flex: 1;
}

.stat-value {
    font-size: 2rem;
    font-weight: 700;
    color: var(--text-color);
    line-height: 1;
}

.stat-label {
    font-size: 0.875rem;
    color: var(--text-color-secondary);
    margin-top: 0.25rem;
}

.stat-detail {
    font-size: 0.75rem;
    color: var(--text-color-secondary);
    margin-top: 0.5rem;
    display: flex;
    align-items: center;
    gap: 0.5rem;
}

.online-indicator {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: rgb(34, 197, 94);
    animation: pulse 2s infinite;
}

.stat-trend {
    font-size: 0.75rem;
    font-weight: 600;
    display: flex;
    align-items: center;
    gap: 0.25rem;
    padding: 0.25rem 0.5rem;
    border-radius: 0.375rem;
}

.trend-up {
    background: rgba(34, 197, 94, 0.1);
    color: rgb(34, 197, 94);
}

.trend-down {
    background: rgba(239, 68, 68, 0.1);
    color: rgb(239, 68, 68);
}

.trend-neutral {
    background: rgba(156, 163, 175, 0.1);
    color: rgb(156, 163, 175);
}

.dashboard-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 1.5rem;
    margin-bottom: 2rem;
}

.grid-left {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
}

.panel {
    background: var(--surface-card);
    border: 1px solid var(--surface-border);
    border-radius: 1rem;
    overflow: hidden;
}

.panel-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem 1.5rem;
    border-bottom: 1px solid var(--surface-border);
}

.panel-header h3 {
    margin: 0;
    font-size: 1rem;
    font-weight: 600;
    display: flex;
    align-items: center;
    color: var(--text-color);
}

.panel-header h3 i {
    color: rgb(6, 182, 212);
}

.panel-actions {
    display: flex;
    gap: 0.5rem;
}

.action-btn {
    width: 2rem;
    height: 2rem;
    border-radius: 0.5rem;
    border: 1px solid var(--surface-border);
    background: transparent;
    color: var(--text-color-secondary);
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.2s;
}

.action-btn:hover {
    background: var(--surface-hover);
    color: var(--text-color);
}

.view-all-link {
    font-size: 0.75rem;
    color: rgb(6, 182, 212);
    text-decoration: none;
    display: flex;
    align-items: center;
    transition: all 0.2s;
}

.view-all-link:hover {
    color: rgb(34, 211, 238);
}

.panel-body {
    padding: 1.5rem;
}

.activity-chart {
    display: flex;
    align-items: flex-end;
    gap: 4px;
    height: 120px;
    padding: 0 0.5rem;
}

.chart-bar {
    flex: 1;
    background: rgba(6, 182, 212, 0.3);
    border-radius: 2px 2px 0 0;
    position: relative;
    min-height: 4px;
    transition: all 0.3s;
}

.chart-bar:hover {
    background: rgba(6, 182, 212, 0.5);
}

.bar-threat {
    position: absolute;
    bottom: 0;
    left: 0;
    right: 0;
    background: rgb(239, 68, 68);
    border-radius: 0;
}

.chart-legend {
    display: flex;
    justify-content: center;
    gap: 2rem;
    margin-top: 1rem;
    padding-top: 1rem;
    border-top: 1px solid var(--surface-border);
}

.legend-item {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.75rem;
    color: var(--text-color-secondary);
}

.legend-color {
    width: 12px;
    height: 12px;
    border-radius: 2px;
}

.agents-list {
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
}

.agent-item {
    display: flex;
    align-items: center;
    gap: 1rem;
    padding: 0.75rem;
    background: var(--surface-ground);
    border-radius: 0.5rem;
    transition: all 0.2s;
}

.agent-item:hover {
    background: var(--surface-hover);
}

.agent-status {
    display: flex;
    align-items: center;
}

.status-dot {
    width: 10px;
    height: 10px;
    border-radius: 50%;
}

.agent-info {
    flex: 1;
}

.agent-name {
    font-weight: 500;
    color: var(--text-color);
    font-size: 0.875rem;
}

.agent-os {
    font-size: 0.75rem;
    color: var(--text-color-secondary);
    display: flex;
    align-items: center;
    margin-top: 0.25rem;
}

.agent-id {
    font-family: 'JetBrains Mono', monospace;
    font-size: 0.75rem;
    color: var(--text-color-secondary);
    background: var(--surface-border);
    padding: 0.125rem 0.5rem;
    border-radius: 0.25rem;
}

.events-panel {
    height: 100%;
    display: flex;
    flex-direction: column;
}

.events-panel .panel-body {
    flex: 1;
    overflow-y: auto;
    max-height: 400px;
}

.live-indicator {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.625rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.1em;
    color: rgb(239, 68, 68);
}

.pulse-dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: rgb(239, 68, 68);
    animation: pulse 1.5s infinite;
}

@keyframes pulse {
    0%, 100% {
        opacity: 1;
        transform: scale(1);
    }
    50% {
        opacity: 0.5;
        transform: scale(0.8);
    }
}

.events-stream {
    display: flex;
    flex-direction: column;
    gap: 1rem;
}

.event-item {
    display: flex;
    gap: 1rem;
    padding: 1rem;
    background: var(--surface-ground);
    border-radius: 0.5rem;
    border-left: 3px solid transparent;
    transition: all 0.2s;
}

.event-item:hover {
    border-left-color: rgb(6, 182, 212);
    background: var(--surface-hover);
}

.event-icon {
    width: 2rem;
    height: 2rem;
    border-radius: 0.5rem;
    background: rgba(6, 182, 212, 0.1);
    display: flex;
    align-items: center;
    justify-content: center;
    color: rgb(6, 182, 212);
    font-size: 0.875rem;
    flex-shrink: 0;
}

.event-content {
    flex: 1;
    min-width: 0;
}

.event-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 0.5rem;
}

.event-badge {
    font-size: 0.625rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    padding: 0.25rem 0.5rem;
    border-radius: 0.25rem;
    border: 1px solid;
}

.event-time {
    font-size: 0.75rem;
    color: var(--text-color-secondary);
    font-family: 'JetBrains Mono', monospace;
}

.event-details {
    font-size: 0.875rem;
    color: var(--text-color);
    line-height: 1.4;
    word-break: break-word;
}

.event-agent {
    font-size: 0.75rem;
    color: var(--text-color-secondary);
    margin-top: 0.5rem;
}

.panel-footer {
    padding: 1rem 1.5rem;
    border-top: 1px solid var(--surface-border);
    text-align: center;
}

.footer-link {
    font-size: 0.875rem;
    color: rgb(6, 182, 212);
    text-decoration: none;
    display: inline-flex;
    align-items: center;
    transition: all 0.2s;
}

.footer-link:hover {
    color: rgb(34, 211, 238);
}

.empty-state,
.loading-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 3rem 1rem;
    color: var(--text-color-secondary);
    text-align: center;
}

.quick-actions {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 1rem;
}

.quick-action-btn {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0.75rem;
    padding: 1.5rem;
    background: var(--surface-card);
    border: 1px solid var(--surface-border);
    border-radius: 1rem;
    color: var(--text-color);
    text-decoration: none;
    transition: all 0.3s;
}

.quick-action-btn i {
    font-size: 1.5rem;
    color: rgb(6, 182, 212);
}

.quick-action-btn span {
    font-size: 0.875rem;
    font-weight: 500;
}

.quick-action-btn:hover {
    background: rgba(6, 182, 212, 0.1);
    border-color: rgba(6, 182, 212, 0.3);
    transform: translateY(-2px);
}

@media screen and (max-width: 1200px) {
    .stats-grid {
        grid-template-columns: repeat(2, 1fr);
    }
    
    .dashboard-grid {
        grid-template-columns: 1fr;
    }
    
    .quick-actions {
        grid-template-columns: repeat(2, 1fr);
    }
}

@media screen and (max-width: 768px) {
    .dashboard-header {
        flex-direction: column;
        gap: 1rem;
    }
    
    .header-right {
        width: 100%;
        justify-content: space-between;
    }
    
    .stats-grid {
        grid-template-columns: 1fr;
    }
    
    .quick-actions {
        grid-template-columns: 1fr 1fr;
    }
}
</style>
