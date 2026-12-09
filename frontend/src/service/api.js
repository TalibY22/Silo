export const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

export function getToken() {
    return localStorage.getItem('silo_token') || '';
}

export function setToken(token, user = 'admin') {
    localStorage.setItem('silo_token', token);
    localStorage.setItem('silo_user', user);
}

export function clearToken() {
    localStorage.removeItem('silo_token');
    localStorage.removeItem('silo_user');
}

export async function apiFetch(path, options = {}) {
    const token = getToken();
    const headers = { ...(options.headers || {}) };
    if (token) {
        headers['Authorization'] = `Bearer ${token}`;
    }

    const res = await fetch(`${API_URL}${path}`, {
        ...options,
        headers
    });

    if (res.status === 401) {
        clearToken();
        if (window.location.pathname !== '/auth/login') {
            window.location.href = '/auth/login';
        }
        throw new Error('Unauthorized');
    }

    return res;
}
