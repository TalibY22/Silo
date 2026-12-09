<template>
    <div class="terminal-page">
        <div class="terminal-header">
            <div class="header-left">
                <div class="header-title">
                    <i class="pi pi-code text-[#CB7087]"></i>
                    <div>
                        <h1>Remote Terminal</h1>
                        <p>Execute commands on connected agents</p>
                    </div>
                </div>
            </div>
            <div class="header-right">
                <select v-model.number="selectedAgentId" class="bg-[#FFFFFF] border border-[#EDBECA] text-[#CB7087] text-xs rounded px-2.5 py-1.5 font-mono">
                    <option :value="0">All Agents (Broadcast)</option>
                    <option v-for="ag in agents" :key="ag.id" :value="ag.id">
                        #{{ ag.id }} {{ ag.name }} ({{ ag.status }})
                    </option>
                </select>
                <div class="session-info">
                    <span class="session-label">SESSION</span>
                    <span class="session-id">{{ sessionId }}</span>
                </div>
                <div class="connection-badge" :class="{ connected: isConnected }">
                    <span class="status-indicator"></span>
                    <span>{{ connectionStatus }}</span>
                </div>
            </div>
        </div>

        <div class="terminal-container">
            <div class="terminal-window">
                <div class="window-header">
                    <div class="window-controls">
                        <span class="control close"></span>
                        <span class="control minimize"></span>
                        <span class="control maximize"></span>
                    </div>
                    <div class="window-title">
                        <i class="pi pi-desktop"></i>
                        <span>root@silo-edr ~ </span>
                    </div>
                    <div class="window-actions">
                        <button class="action-btn" @click="clearTerminal" title="Clear Terminal">
                            <i class="pi pi-trash"></i>
                        </button>
                        <button class="action-btn" @click="disconnect" title="Disconnect">
                            <i class="pi pi-power-off"></i>
                        </button>
                    </div>
                </div>

                <div class="terminal-body" ref="output" @click="focusInput">
                    <div class="mb-4 text-xs text-[#6E565F] border-b border-slate-800 pb-2">
                        Connected to Silo EDR. Type <span class="text-slate-200 font-mono">help</span> for built-in commands (`ps`, `sockets`, `screenshot`, `record-screen 10`, `isolate-host`, `browse /tmp`).
                    </div>

                    <div v-for="(cmd, index) in commands" :key="index" class="command-block">
                        <div class="command-line">
                            <span class="prompt">
                                <span class="user">root</span>@<span class="host">silo</span>:<span class="path">~</span>$
                            </span>
                            <span class="command-text">{{ cmd.command }}</span>
                        </div>
                        
                        <div v-if="cmd.status === 'pending'" class="response pending">
                            <div class="spinner-container">
                                <span class="spinner"></span>
                                <span>Executing command...</span>
                            </div>
                        </div>
                        
                        <div v-else-if="cmd.status === 'interactive'" class="response interactive">
                            <pre v-if="cmd.partialResponse" class="response-output">{{ cmd.partialResponse }}</pre>
                            <div class="interactive-prompt">
                                <span class="prompt-text">{{ cmd.inputPrompt || 'Input required:' }}</span>
                                <div class="interactive-input-wrapper">
                                    <input 
                                        :type="cmd.inputType || 'text'"
                                        v-model="cmd.interactiveInput" 
                                        @keydown.enter="sendInteractiveInput(cmd)"
                                        class="interactive-field"
                                        :placeholder="cmd.inputType === 'password' ? '••••••••' : 'Enter value...'"
                                    >
                                    <button class="send-btn" @click="sendInteractiveInput(cmd)">
                                        <i class="pi pi-send"></i>
                                    </button>
                                </div>
                            </div>
                        </div>
                        
                        <div v-else class="response" :class="cmd.class">
                            <pre class="response-output">{{ cmd.response }}</pre>
                        </div>
                    </div>

                    <div class="input-line-container">
                        <div class="input-line">
                            <span class="prompt">
                                <span class="user">root</span>@<span class="host">silo</span>:<span class="path">~</span>$
                            </span>
                            <input 
                                type="text" 
                                v-model="commandInput" 
                                @keydown.enter="executeCommand"
                                @keydown.up="navigateHistory(-1)"
                                @keydown.down="navigateHistory(1)"
                                ref="terminalInput"
                                :disabled="!isConnected || loading || hasInteractiveCommand"
                                class="command-input"
                                placeholder="Enter command..."
                                autocomplete="off"
                                spellcheck="false"
                            >
                        </div>
                        <span class="cursor" :class="{ blink: isConnected }"></span>
                    </div>
                </div>
            </div>

            <div class="terminal-sidebar">
                <div class="sidebar-section">
                    <h3>Quick Commands</h3>
                    <div class="quick-commands">
                        <button v-for="qc in quickCommands" :key="qc.cmd" @click="runQuickCommand(qc.cmd)" class="quick-cmd">
                            <i :class="qc.icon"></i>
                            <span>{{ qc.label }}</span>
                        </button>
                    </div>
                </div>

                <div class="sidebar-section">
                    <h3>Command History</h3>
                    <div class="history-list">
                        <div v-if="commandHistory.length === 0" class="empty-history">
                            No commands yet
                        </div>
                        <div 
                            v-for="(hist, idx) in commandHistory.slice(-10).reverse()" 
                            :key="idx" 
                            class="history-item"
                            @click="runQuickCommand(hist)"
                        >
                            <i class="pi pi-angle-right"></i>
                            <span>{{ hist }}</span>
                        </div>
                    </div>
                </div>

                <div class="sidebar-section">
                    <h3>Session Info</h3>
                    <div class="session-details">
                        <div class="detail-row">
                            <span class="label">Status</span>
                            <span class="value" :class="{ online: isConnected }">
                                {{ isConnected ? 'Connected' : 'Disconnected' }}
                            </span>
                        </div>
                        <div class="detail-row">
                            <span class="label">Duration</span>
                            <span class="value">{{ sessionDuration }}</span>
                        </div>
                        <div class="detail-row">
                            <span class="label">Commands</span>
                            <span class="value">{{ commands.length }}</span>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>

<script>
import { apiFetch } from '@/service/api';
import { subscribeRealtime } from '@/service/realtime';

export default {
    data() {
        return {
            selectedAgentId: 0,
            agents: [],
            commandInput: '',
            commands: [],
            commandHistory: [],
            historyIndex: -1,
            isConnected: true,
            connectionStatus: 'CONNECTED',
            currentDateTime: '',
            dateTimeInterval: null,
            loading: false,
            activeCommand: null,
            pollingInterval: null,
            startTime: new Date(),
            sessionId: this.generateSessionId(),
            quickCommands: [
                { cmd: 'ls -la', label: 'List Files', icon: 'pi pi-folder' },
                { cmd: 'ps', label: 'Processes', icon: 'pi pi-list' },
                { cmd: 'sockets', label: 'Sockets', icon: 'pi pi-globe' },
                { cmd: 'screenshot', label: 'Screenshot', icon: 'pi pi-camera' },
                { cmd: 'record-screen 10', label: 'Record 10s', icon: 'pi pi-video' },
                { cmd: 'isolate-host', label: 'Isolate Host', icon: 'pi pi-lock' }
            ]
        };
    },
    computed: {
        hasInteractiveCommand() {
            return this.commands.some(cmd => cmd.status === 'interactive');
        },
        sessionDuration() {
            const now = new Date();
            const diff = Math.floor((now - this.startTime) / 1000);
            const hours = Math.floor(diff / 3600);
            const minutes = Math.floor((diff % 3600) / 60);
            const seconds = diff % 60;
            return `${hours.toString().padStart(2, '0')}:${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`;
        }
    },
    mounted() {
        this.updateDateTime();
        this.dateTimeInterval = setInterval(this.updateDateTime, 1000);
        this.$refs.terminalInput.focus();
        this.$refs.output.parentNode.addEventListener('click', this.focusInput);
        this.loadAgents();
        this.fetchCurrentCommand();
        this.fetchCommandOutput();
        this.stopRealtime = subscribeRealtime((ev) => {
            if (ev.type === 'output' && ev.data) {
                const output = ev.data;
                if (this.selectedAgentId && String(output.agent_id) !== String(this.selectedAgentId)) return;
                const pendingCommand = this.commands.find(cmd =>
                    cmd.command === output.given_command &&
                    (cmd.status === 'pending' || cmd.status === 'interactive')
                );
                if (pendingCommand) {
                    pendingCommand.response = output.output;
                    pendingCommand.status = 'complete';
                    pendingCommand.class = 'success';
                    this.scrollToBottom();
                }
            }
        });
        this.pollingInterval = setInterval(() => {
            this.fetchCommandOutput();
        }, 5000);
    },
    beforeDestroy() {
        clearInterval(this.dateTimeInterval);
        clearInterval(this.pollingInterval);
        if (this.stopRealtime) this.stopRealtime();
        this.$refs.output.parentNode.removeEventListener('click', this.focusInput);
    },
    methods: {
        generateSessionId() {
            return Math.random().toString(36).substring(2, 10).toUpperCase();
        },
        formatTime(date) {
            return date.toLocaleTimeString('en-US', { hour12: false });
        },
        updateDateTime() {
            const now = new Date();
            this.currentDateTime = now.toLocaleString('en-US', {
                hour: '2-digit',
                minute: '2-digit',
                second: '2-digit',
                year: 'numeric',
                month: '2-digit',
                day: '2-digit'
            });
        },
        async executeCommand() {
            const command = this.commandInput.trim();
            if (!command || !this.isConnected || this.loading || this.hasInteractiveCommand) return;
            
            this.commandInput = '';
            this.commandHistory.push(command);
            this.historyIndex = this.commandHistory.length;
            this.loading = true;
            
            try {
                const isSudoCommand = command.startsWith('sudo ');
                const newCmd = { 
                    command: command, 
                    response: "",
                    status: isSudoCommand ? "interactive" : "pending",
                    class: '',
                    interactiveInput: "",
                    inputPrompt: isSudoCommand ? "[sudo] password:" : "",
                    inputType: isSudoCommand ? "password" : "text",
                    partialResponse: ""
                };
                
                this.commands.push(newCmd);
                this.scrollToBottom();
                
                if (!isSudoCommand) {
                    await this.sendCommandToAgent(command);
                    await this.fetchCurrentCommand();
                }
            } catch (error) {
                console.error("Error executing command:", error);
                const pendingCommand = this.commands.find(cmd => cmd.command === command && cmd.status === "pending");
                if (pendingCommand) {
                    pendingCommand.status = "complete";
                    pendingCommand.response = "Error: Failed to send command to server";
                    pendingCommand.class = "error";
                }
            } finally {
                this.loading = false;
            }
        },
        navigateHistory(direction) {
            if (this.commandHistory.length === 0) return;
            this.historyIndex += direction;
            if (this.historyIndex < 0) this.historyIndex = 0;
            if (this.historyIndex >= this.commandHistory.length) {
                this.historyIndex = this.commandHistory.length;
                this.commandInput = '';
            } else {
                this.commandInput = this.commandHistory[this.historyIndex];
            }
        },
        runQuickCommand(cmd) {
            this.commandInput = cmd;
            this.executeCommand();
        },
        async sendInteractiveInput(cmd) {
            if (!cmd.interactiveInput) return;
            const input = cmd.interactiveInput;
            cmd.interactiveInput = "";
            
            try {
                if (cmd.command.startsWith('sudo ') && cmd.inputPrompt === "[sudo] password:") {
                    const password = input;
                    cmd.status = "pending";
                    await this.sendCommandToAgent(cmd.command, password);
                    await this.fetchCurrentCommand();
                } else {
                    if (cmd.inputType !== 'password') {
                        cmd.partialResponse += `\n${input}`;
                    }
                    await this.sendInteractiveInputToAgent(cmd.command, input);
                }
            } catch (error) {
                console.error("Error sending interactive input:", error);
                cmd.status = "complete";
                cmd.response = "Error: Failed to send input to server";
                cmd.class = "error";
            }
        },
        async loadAgents() {
            try {
                const res = await apiFetch('/agents');
                const data = await res.json();
                this.agents = data.data || [];
                if (this.agents.length > 0 && this.selectedAgentId === 0) {
                    const online = this.agents.find(a => a.status === 'online');
                    if (online) this.selectedAgentId = online.id;
                }
            } catch (e) {}
        },
        async sendCommandToAgent(command, password = "") {
            const response = await apiFetch('/command', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', 'Accept': 'application/json' },
                body: JSON.stringify({ agent_id: this.selectedAgentId, command: command, arguments: password ? password : "" })
            });
            if (!response.ok) throw new Error(`HTTP error! Status: ${response.status}`);
            return await response.json();
        },
        async sendInteractiveInputToAgent(command, input) {
            const response = await apiFetch('/interactive-input', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', 'Accept': 'application/json' },
                body: JSON.stringify({ command: command, input: input })
            });
            if (!response.ok) throw new Error(`HTTP error! Status: ${response.status}`);
            return await response.json();
        },
        async fetchCurrentCommand() {
            try {
                const response = await apiFetch('/command');
                if (!response.ok) throw new Error(`HTTP error! Status: ${response.status}`);
                const data = await response.json();
                if (data.data && data.data.length > 0) {
                    this.activeCommand = data.data[0];
                }
            } catch (error) {
                console.error("Error fetching current command:", error);
            }
        },
        async fetchCommandOutput() {
            try {
                const q = this.selectedAgentId ? `?agent_id=${this.selectedAgentId}` : '';
                const response = await apiFetch(`/output${q}`);
                if (!response.ok) throw new Error(`HTTP error! Status: ${response.status}`);
                const data = await response.json();
                if (data.data && data.data.length > 0) {
                    const output = data.data[0];
                    const pendingCommand = this.commands.find(cmd => 
                        cmd.command === output.given_command && 
                        (cmd.status === "pending" || cmd.status === "interactive"));
                    if (pendingCommand) {
                        pendingCommand.response = output.output;
                        pendingCommand.status = "complete";
                        pendingCommand.class = "success";
                    }
                    this.scrollToBottom();
                }
            } catch (error) {
                console.error("Error fetching command output:", error);
            }
        },
        clearTerminal() {
            this.commands = [];
        },
        disconnect() {
            this.isConnected = false;
            this.connectionStatus = 'DISCONNECTED';
            this.commands.push({
                command: 'disconnect',
                response: 'Session terminated by user.',
                status: 'complete',
                class: 'error'
            });
            this.scrollToBottom();
        },
        focusInput() {
            if (this.isConnected && !this.hasInteractiveCommand) {
                this.$refs.terminalInput.focus();
            }
        },
        scrollToBottom() {
            this.$nextTick(() => {
                this.$refs.output.scrollTop = this.$refs.output.scrollHeight;
            });
        }
    }
};
</script>

<style scoped>
.terminal-page {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    height: calc(100vh - 180px);
}

.terminal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem 1.5rem;
    background: var(--surface-card);
    border: 1px solid var(--surface-border);
    border-radius: 1rem;
}

.header-title {
    display: flex;
    align-items: center;
    gap: 1rem;
}

.header-title i {
    font-size: 1.75rem;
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

.header-right {
    display: flex;
    align-items: center;
    gap: 1.5rem;
}

.session-info {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
}

.session-label {
    font-size: 0.625rem;
    color: var(--text-color-secondary);
    text-transform: uppercase;
    letter-spacing: 0.1em;
}

.session-id {
    font-family: 'JetBrains Mono', monospace;
    font-size: 0.875rem;
    color: rgb(6, 182, 212);
    font-weight: 600;
}

.connection-badge {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem 1rem;
    border-radius: 0.5rem;
    font-size: 0.75rem;
    font-weight: 600;
    background: rgba(239, 68, 68, 0.1);
    color: rgb(248, 113, 113);
}

.connection-badge.connected {
    background: rgba(34, 197, 94, 0.1);
    color: rgb(74, 222, 128);
}

.status-indicator {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: currentColor;
}

.terminal-container {
    flex: 1;
    display: grid;
    grid-template-columns: 1fr 280px;
    gap: 1rem;
    min-height: 0;
}

.terminal-window {
    display: flex;
    flex-direction: column;
    background: #0d1117;
    border: 1px solid rgba(203, 112, 135, 0.2);
    border-radius: 1rem;
    overflow: hidden;
}

.window-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0.75rem 1rem;
    background: #161b22;
    border-bottom: 1px solid rgba(203, 112, 135, 0.1);
}

.window-controls {
    display: flex;
    gap: 0.5rem;
}

.control {
    width: 12px;
    height: 12px;
    border-radius: 50%;
}

.control.close { background: #ff5f56; }
.control.minimize { background: #ffbd2e; }
.control.maximize { background: #27ca40; }

.window-title {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-family: 'JetBrains Mono', monospace;
    font-size: 0.75rem;
    color: rgb(139, 148, 158);
}

.window-actions {
    display: flex;
    gap: 0.25rem;
}

.action-btn {
    width: 1.75rem;
    height: 1.75rem;
    border-radius: 0.375rem;
    border: none;
    background: transparent;
    color: rgb(139, 148, 158);
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.2s;
}

.action-btn:hover {
    background: rgba(255, 255, 255, 0.1);
    color: white;
}

.terminal-body {
    flex: 1;
    padding: 1rem;
    overflow-y: auto;
    font-family: 'JetBrains Mono', monospace;
    font-size: 0.8125rem;
    line-height: 1.6;
    color: #c9d1d9;
}

.welcome-message {
    margin-bottom: 1.5rem;
}

.ascii-art {
    color: rgb(6, 182, 212);
    font-size: 0.5rem;
    line-height: 1.2;
    margin: 0;
}

.welcome-text {
    margin-top: 1rem;
}

.welcome-text p {
    margin: 0.25rem 0;
}

.welcome-text .dim {
    color: rgb(139, 148, 158);
}

.init-messages {
    margin-bottom: 1.5rem;
    padding-bottom: 1rem;
    border-bottom: 1px dashed rgba(139, 148, 158, 0.2);
}

.init-line {
    display: flex;
    gap: 0.75rem;
    margin: 0.25rem 0;
}

.timestamp {
    color: rgb(139, 148, 158);
}

.success {
    color: rgb(74, 222, 128);
}

.command-block {
    margin-bottom: 1rem;
}

.command-line {
    display: flex;
    gap: 0.5rem;
}

.prompt {
    display: flex;
    gap: 0;
}

.prompt .user { color: rgb(74, 222, 128); }
.prompt .host { color: rgb(6, 182, 212); }
.prompt .path { color: rgb(139, 92, 246); }

.command-text {
    color: #fff;
}

.response {
    margin-top: 0.5rem;
    padding-left: 1rem;
    border-left: 2px solid rgba(139, 148, 158, 0.2);
}

.response.pending {
    border-left-color: rgb(234, 179, 8);
}

.response.success {
    border-left-color: rgb(74, 222, 128);
}

.response.error {
    border-left-color: rgb(248, 113, 113);
    color: rgb(248, 113, 113);
}

.response.interactive {
    border-left-color: rgb(6, 182, 212);
}

.response-output {
    margin: 0;
    white-space: pre-wrap;
    word-break: break-word;
    color: #c9d1d9;
}

.spinner-container {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    color: rgb(234, 179, 8);
}

.spinner {
    width: 12px;
    height: 12px;
    border: 2px solid transparent;
    border-top-color: currentColor;
    border-radius: 50%;
    animation: spin 1s linear infinite;
}

@keyframes spin {
    to { transform: rotate(360deg); }
}

.interactive-prompt {
    margin-top: 0.5rem;
}

.prompt-text {
    color: rgb(6, 182, 212);
    font-size: 0.75rem;
    margin-bottom: 0.25rem;
    display: block;
}

.interactive-input-wrapper {
    display: flex;
    gap: 0.5rem;
}

.interactive-field {
    flex: 1;
    background: rgba(255, 255, 255, 0.05);
    border: 1px solid rgba(203, 112, 135, 0.3);
    border-radius: 0.375rem;
    padding: 0.5rem 0.75rem;
    font-family: 'JetBrains Mono', monospace;
    font-size: 0.8125rem;
    color: white;
}

.interactive-field:focus {
    outline: none;
    border-color: rgb(6, 182, 212);
}

.send-btn {
    padding: 0.5rem 1rem;
    background: rgb(6, 182, 212);
    border: none;
    border-radius: 0.375rem;
    color: white;
    cursor: pointer;
    transition: all 0.2s;
}

.send-btn:hover {
    background: rgb(8, 145, 178);
}

.input-line-container {
    display: flex;
    align-items: center;
    margin-top: 0.5rem;
}

.input-line {
    display: flex;
    gap: 0.5rem;
    flex: 1;
}

.command-input {
    flex: 1;
    background: transparent;
    border: none;
    font-family: 'JetBrains Mono', monospace;
    font-size: 0.8125rem;
    color: white;
    outline: none;
}

.command-input::placeholder {
    color: rgba(139, 148, 158, 0.5);
}

.cursor {
    width: 8px;
    height: 1.2em;
    background: rgb(6, 182, 212);
    margin-left: -4px;
}

.cursor.blink {
    animation: blink 1s step-end infinite;
}

@keyframes blink {
    0%, 50% { opacity: 1; }
    51%, 100% { opacity: 0; }
}

.terminal-sidebar {
    display: flex;
    flex-direction: column;
    gap: 1rem;
}

.sidebar-section {
    background: var(--surface-card);
    border: 1px solid var(--surface-border);
    border-radius: 0.75rem;
    padding: 1rem;
}

.sidebar-section h3 {
    margin: 0 0 0.75rem 0;
    font-size: 0.75rem;
    font-weight: 600;
    color: var(--text-color-secondary);
    text-transform: uppercase;
    letter-spacing: 0.05em;
}

.quick-commands {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
}

.quick-cmd {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.625rem 0.75rem;
    background: var(--surface-ground);
    border: 1px solid transparent;
    border-radius: 0.5rem;
    cursor: pointer;
    transition: all 0.2s;
    text-align: left;
    font-size: 0.8125rem;
    color: var(--text-color);
}

.quick-cmd i {
    color: rgb(6, 182, 212);
    font-size: 0.875rem;
}

.quick-cmd:hover {
    background: rgba(203, 112, 135, 0.1);
    border-color: rgba(203, 112, 135, 0.3);
}

.history-list {
    max-height: 200px;
    overflow-y: auto;
}

.empty-history {
    color: var(--text-color-secondary);
    font-size: 0.75rem;
    text-align: center;
    padding: 1rem;
}

.history-item {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem;
    font-family: 'JetBrains Mono', monospace;
    font-size: 0.75rem;
    color: var(--text-color);
    cursor: pointer;
    border-radius: 0.375rem;
    transition: all 0.2s;
}

.history-item i {
    color: var(--text-color-secondary);
    font-size: 0.625rem;
}

.history-item:hover {
    background: var(--surface-hover);
}

.session-details {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
}

.detail-row {
    display: flex;
    justify-content: space-between;
    font-size: 0.8125rem;
}

.detail-row .label {
    color: var(--text-color-secondary);
}

.detail-row .value {
    color: var(--text-color);
    font-weight: 500;
}

.detail-row .value.online {
    color: rgb(74, 222, 128);
}

@media screen and (max-width: 1200px) {
    .terminal-container {
        grid-template-columns: 1fr;
    }
    
    .terminal-sidebar {
        display: none;
    }
}
</style>