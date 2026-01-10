<template>
    <div class="layout-footer">
        <div class="footer-left">
            <span class="footer-brand">SILO EDR</span>
            <span class="footer-version">v1.0.0</span>
        </div>
        <div class="footer-center">
            <span>Endpoint Detection & Response Platform</span>
        </div>
        <div class="footer-right">
            <span class="footer-status">
                <span class="status-dot"></span>
                System Operational
            </span>
        </div>
    </div>
</template>

<style scoped>
.layout-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1rem 1.5rem;
    font-size: 0.75rem;
    color: var(--text-color-secondary);
    border-top: 1px solid var(--surface-border);
    margin-top: 2rem;
}

.footer-left {
    display: flex;
    align-items: center;
    gap: 0.75rem;
}

.footer-brand {
    font-weight: 600;
    color: var(--text-color);
}

.footer-version {
    background: var(--surface-ground);
    padding: 0.125rem 0.5rem;
    border-radius: 0.25rem;
    font-family: 'JetBrains Mono', monospace;
}

.footer-status {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    color: rgb(34, 197, 94);
}

.status-dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: rgb(34, 197, 94);
}

@media screen and (max-width: 768px) {
    .footer-center {
        display: none;
    }
}
</style>
