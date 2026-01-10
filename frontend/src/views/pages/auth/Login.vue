<script setup>
import { ref } from 'vue';
import { useRouter } from 'vue-router';

const router = useRouter();
const email = ref('');
const password = ref('');
const rememberMe = ref(false);
const loading = ref(false);

function handleLogin() {
    loading.value = true;
    setTimeout(() => {
        router.push('/');
    }, 1000);
}
</script>

<template>
    <div class="login-page">
        <div class="login-background">
            <div class="grid-pattern"></div>
            <div class="gradient-overlay"></div>
        </div>
        
        <div class="login-container">
            <div class="login-card">
                <div class="card-header">
                    <div class="logo">
                        <div class="logo-icon">
                            <svg viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                                <path d="M12 2L3 7V17L12 22L21 17V7L12 2Z" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
                                <path d="M12 22V12" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
                                <path d="M21 7L12 12L3 7" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
                                <circle cx="12" cy="12" r="3" fill="currentColor"/>
                            </svg>
                        </div>
                        <div class="logo-text">
                            <span class="logo-name">SILO</span>
                            <span class="logo-tag">EDR</span>
                        </div>
                    </div>
                    <h1>Security Console</h1>
                    <p>Sign in to access the security operations center</p>
                </div>

                <form @submit.prevent="handleLogin" class="login-form">
                    <div class="form-group">
                        <label for="email">
                            <i class="pi pi-user"></i>
                            Username / Email
                        </label>
                        <InputText 
                            id="email" 
                            v-model="email" 
                            placeholder="Enter your email"
                            class="login-input"
                        />
                    </div>

                    <div class="form-group">
                        <label for="password">
                            <i class="pi pi-lock"></i>
                            Password
                        </label>
                        <Password 
                            id="password" 
                            v-model="password" 
                            placeholder="Enter your password"
                            :toggleMask="true"
                            :feedback="false"
                            class="login-input"
                        />
                    </div>

                    <div class="form-options">
                        <div class="remember-me">
                            <Checkbox v-model="rememberMe" :binary="true" id="remember" />
                            <label for="remember">Remember this device</label>
                        </div>
                        <a href="#" class="forgot-link">Forgot password?</a>
                    </div>

                    <Button 
                        type="submit"
                        label="Sign In"
                        icon="pi pi-sign-in"
                        :loading="loading"
                        class="login-btn"
                    />
                </form>

                <div class="card-footer">
                    <div class="security-notice">
                        <i class="pi pi-shield"></i>
                        <span>Protected by enterprise-grade security</span>
                    </div>
                </div>
            </div>

            <div class="login-info">
                <div class="info-content">
                    <h2>Endpoint Detection & Response</h2>
                    <p>Real-time threat monitoring and security analytics for your infrastructure</p>
                    
                    <div class="features">
                        <div class="feature">
                            <div class="feature-icon">
                                <i class="pi pi-eye"></i>
                            </div>
                            <div class="feature-text">
                                <h4>Real-time Monitoring</h4>
                                <p>24/7 threat detection and response</p>
                            </div>
                        </div>
                        <div class="feature">
                            <div class="feature-icon">
                                <i class="pi pi-server"></i>
                            </div>
                            <div class="feature-text">
                                <h4>Agent Management</h4>
                                <p>Deploy and manage endpoint agents</p>
                            </div>
                        </div>
                        <div class="feature">
                            <div class="feature-icon">
                                <i class="pi pi-chart-line"></i>
                            </div>
                            <div class="feature-text">
                                <h4>Security Analytics</h4>
                                <p>Advanced threat intelligence</p>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>
</template>

<style scoped>
.login-page {
    min-height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
    background: #0a0a0f;
    position: relative;
    overflow: hidden;
}

.login-background {
    position: absolute;
    inset: 0;
    z-index: 0;
}

.grid-pattern {
    position: absolute;
    inset: 0;
    background-image: 
        linear-gradient(rgba(6, 182, 212, 0.03) 1px, transparent 1px),
        linear-gradient(90deg, rgba(6, 182, 212, 0.03) 1px, transparent 1px);
    background-size: 50px 50px;
}

.gradient-overlay {
    position: absolute;
    inset: 0;
    background: radial-gradient(ellipse at 50% 0%, rgba(6, 182, 212, 0.15) 0%, transparent 60%);
}

.login-container {
    position: relative;
    z-index: 1;
    display: grid;
    grid-template-columns: 1fr 1fr;
    max-width: 1000px;
    width: 90%;
    background: rgba(13, 17, 23, 0.8);
    border: 1px solid rgba(6, 182, 212, 0.2);
    border-radius: 1.5rem;
    overflow: hidden;
    backdrop-filter: blur(20px);
}

.login-card {
    padding: 3rem;
    display: flex;
    flex-direction: column;
}

.card-header {
    text-align: center;
    margin-bottom: 2rem;
}

.logo {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.75rem;
    margin-bottom: 1.5rem;
}

.logo-icon {
    width: 3rem;
    height: 3rem;
    color: rgb(6, 182, 212);
}

.logo-icon svg {
    width: 100%;
    height: 100%;
}

.logo-text {
    display: flex;
    flex-direction: column;
    line-height: 1;
    text-align: left;
}

.logo-name {
    font-size: 1.5rem;
    font-weight: 800;
    color: white;
    letter-spacing: 0.05em;
}

.logo-tag {
    font-size: 0.625rem;
    font-weight: 600;
    color: rgb(6, 182, 212);
    letter-spacing: 0.2em;
    text-transform: uppercase;
}

.card-header h1 {
    font-size: 1.5rem;
    font-weight: 700;
    color: white;
    margin: 0 0 0.5rem 0;
}

.card-header p {
    color: rgb(139, 148, 158);
    font-size: 0.875rem;
    margin: 0;
}

.login-form {
    flex: 1;
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
}

.form-group {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
}

.form-group label {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.875rem;
    font-weight: 500;
    color: rgb(139, 148, 158);
}

.form-group label i {
    font-size: 0.875rem;
    color: rgb(6, 182, 212);
}

:deep(.login-input) {
    width: 100%;
}

:deep(.login-input input),
:deep(.login-input .p-inputtext) {
    background: rgba(255, 255, 255, 0.05) !important;
    border: 1px solid rgba(139, 148, 158, 0.2) !important;
    color: white !important;
    padding: 0.75rem 1rem !important;
    border-radius: 0.5rem !important;
    font-size: 0.875rem !important;
}

:deep(.login-input input:focus),
:deep(.login-input .p-inputtext:focus) {
    border-color: rgb(6, 182, 212) !important;
    box-shadow: 0 0 0 3px rgba(6, 182, 212, 0.1) !important;
}

:deep(.login-input input::placeholder) {
    color: rgba(139, 148, 158, 0.5) !important;
}

.form-options {
    display: flex;
    justify-content: space-between;
    align-items: center;
}

.remember-me {
    display: flex;
    align-items: center;
    gap: 0.5rem;
}

.remember-me label {
    font-size: 0.875rem;
    color: rgb(139, 148, 158);
    cursor: pointer;
}

.forgot-link {
    font-size: 0.875rem;
    color: rgb(6, 182, 212);
    text-decoration: none;
    transition: color 0.2s;
}

.forgot-link:hover {
    color: rgb(34, 211, 238);
}

.login-btn {
    margin-top: 1rem;
    width: 100%;
    padding: 0.875rem 1.5rem !important;
    background: rgb(6, 182, 212) !important;
    border-color: rgb(6, 182, 212) !important;
    font-weight: 600 !important;
}

.login-btn:hover {
    background: rgb(8, 145, 178) !important;
    border-color: rgb(8, 145, 178) !important;
}

.card-footer {
    margin-top: 2rem;
    padding-top: 1.5rem;
    border-top: 1px solid rgba(139, 148, 158, 0.1);
}

.security-notice {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    font-size: 0.75rem;
    color: rgb(139, 148, 158);
}

.security-notice i {
    color: rgb(34, 197, 94);
}

.login-info {
    background: linear-gradient(135deg, rgba(6, 182, 212, 0.1) 0%, rgba(6, 182, 212, 0.05) 100%);
    padding: 3rem;
    display: flex;
    align-items: center;
    border-left: 1px solid rgba(6, 182, 212, 0.2);
}

.info-content h2 {
    font-size: 1.75rem;
    font-weight: 700;
    color: white;
    margin: 0 0 0.75rem 0;
}

.info-content > p {
    color: rgb(139, 148, 158);
    font-size: 0.875rem;
    margin: 0 0 2rem 0;
    line-height: 1.6;
}

.features {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
}

.feature {
    display: flex;
    gap: 1rem;
}

.feature-icon {
    width: 2.5rem;
    height: 2.5rem;
    border-radius: 0.5rem;
    background: rgba(6, 182, 212, 0.1);
    border: 1px solid rgba(6, 182, 212, 0.2);
    display: flex;
    align-items: center;
    justify-content: center;
    color: rgb(6, 182, 212);
    flex-shrink: 0;
}

.feature-text h4 {
    margin: 0 0 0.25rem 0;
    font-size: 0.875rem;
    font-weight: 600;
    color: white;
}

.feature-text p {
    margin: 0;
    font-size: 0.75rem;
    color: rgb(139, 148, 158);
}

@media screen and (max-width: 768px) {
    .login-container {
        grid-template-columns: 1fr;
    }
    
    .login-info {
        display: none;
    }
    
    .login-card {
        padding: 2rem;
    }
}
</style>
