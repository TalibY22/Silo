<script setup>
import { useRouter } from 'vue-router';

const router = useRouter();

function goHome() {
    router.push('/');
}
</script>

<template>
    <div class="notfound-page">
        <div class="background-grid"></div>
        <div class="content">
            <div class="error-code">
                <span class="digit">4</span>
                <span class="digit zero">0</span>
                <span class="digit">4</span>
            </div>
            <div class="glitch-line"></div>
            <h1>ACCESS DENIED</h1>
            <p>The requested resource could not be located in the system</p>
            <div class="error-details">
                <div class="detail-row">
                    <span class="label">Error Code:</span>
                    <span class="value">PAGE_NOT_FOUND</span>
                </div>
                <div class="detail-row">
                    <span class="label">Status:</span>
                    <span class="value error">404</span>
                </div>
            </div>
            <Button 
                label="Return to Dashboard" 
                icon="pi pi-arrow-left" 
                @click="goHome"
                class="home-btn"
            />
        </div>
    </div>
</template>

<style scoped>
.notfound-page {
    min-height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
    background: #0a0a0f;
    position: relative;
    overflow: hidden;
}

.background-grid {
    position: absolute;
    inset: 0;
    background-image: 
        linear-gradient(rgba(239, 68, 68, 0.03) 1px, transparent 1px),
        linear-gradient(90deg, rgba(239, 68, 68, 0.03) 1px, transparent 1px);
    background-size: 50px 50px;
}

.content {
    position: relative;
    text-align: center;
    z-index: 1;
}

.error-code {
    display: flex;
    justify-content: center;
    gap: 1rem;
    margin-bottom: 2rem;
}

.digit {
    font-size: 8rem;
    font-weight: 800;
    color: rgba(239, 68, 68, 0.8);
    text-shadow: 0 0 50px rgba(239, 68, 68, 0.5);
    line-height: 1;
}

.digit.zero {
    color: rgb(6, 182, 212);
    text-shadow: 0 0 50px rgba(6, 182, 212, 0.5);
    animation: pulse 2s ease-in-out infinite;
}

@keyframes pulse {
    0%, 100% { opacity: 1; }
    50% { opacity: 0.5; }
}

.glitch-line {
    height: 2px;
    background: linear-gradient(90deg, transparent, rgb(239, 68, 68), transparent);
    margin: 0 auto 2rem;
    width: 50%;
    animation: glitch 3s infinite;
}

@keyframes glitch {
    0%, 100% { transform: translateX(0); }
    25% { transform: translateX(-10px); }
    75% { transform: translateX(10px); }
}

h1 {
    font-size: 1.5rem;
    font-weight: 700;
    color: white;
    letter-spacing: 0.2em;
    margin: 0 0 0.75rem 0;
}

p {
    color: rgb(139, 148, 158);
    font-size: 0.875rem;
    margin: 0 0 2rem 0;
}

.error-details {
    background: rgba(239, 68, 68, 0.1);
    border: 1px solid rgba(239, 68, 68, 0.2);
    border-radius: 0.5rem;
    padding: 1rem 2rem;
    display: inline-flex;
    flex-direction: column;
    gap: 0.5rem;
    margin-bottom: 2rem;
    font-family: 'JetBrains Mono', monospace;
    font-size: 0.75rem;
}

.detail-row {
    display: flex;
    justify-content: space-between;
    gap: 2rem;
}

.label {
    color: rgb(139, 148, 158);
}

.value {
    color: white;
}

.value.error {
    color: rgb(248, 113, 113);
}

.home-btn {
    background: rgb(6, 182, 212) !important;
    border-color: rgb(6, 182, 212) !important;
}

.home-btn:hover {
    background: rgb(8, 145, 178) !important;
    border-color: rgb(8, 145, 178) !important;
}
</style>
