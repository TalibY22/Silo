import AppLayout from '@/layout/AppLayout.vue';
import { createRouter, createWebHistory } from 'vue-router';

const router = createRouter({
    history: createWebHistory(),
    routes: [
        {
            path: '/',
            component: AppLayout,
            children: [
                {
                    path: '/',
                    name: 'dashboard',
                    component: () => import('@/views/Dashboard.vue')
                },
                {
                    path: '/terminal',
                    name: 'terminal',
                    component: () => import('@/views/pages/terminal.vue')
                },
                {
                    path: '/agents',
                    name: 'agents',
                    component: () => import('@/views/pages/agents.vue')
                },
                {
                    path: '/logs',
                    name: 'logs',
                    component: () => import('@/views/pages/LogHistory.vue')
                },
                {
                    path: '/live',
                    name: 'live',
                    component: () => import('@/views/pages/LogMonitor.vue')
                }
            ]
        },
        {
            path: '/auth/login',
            name: 'login',
            component: () => import('@/views/pages/auth/Login.vue')
        },
        {
            path: '/:pathMatch(.*)*',
            name: 'notfound',
            component: () => import('@/views/pages/NotFound.vue')
        }
    ]
});

export default router;
