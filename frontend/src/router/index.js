import AppLayout from '@/layout/AppLayout.vue';
import { createRouter, createWebHistory } from 'vue-router';
import { getToken } from '@/service/api';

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
                    path: '/alerts',
                    name: 'alerts',
                    component: () => import('@/views/pages/Alerts.vue')
                },
                {
                    path: '/terminal',
                    name: 'terminal',
                    component: () => import('@/views/pages/terminal.vue')
                },
                {
                    path: '/automation',
                    name: 'automation',
                    component: () => import('@/views/pages/Automation.vue')
                },
                {
                    path: '/admin',
                    name: 'admin',
                    component: () => import('@/views/pages/Admin.vue')
                },
                {
                    path: '/agents',
                    name: 'agents',
                    component: () => import('@/views/pages/agents.vue')
                },
                {
                    path: '/agents/:id',
                    name: 'agent-detail',
                    component: () => import('@/views/pages/AgentDetail.vue')
                },
                {
                    path: '/files',
                    name: 'files',
                    component: () => import('@/views/pages/FileManager.vue')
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

router.beforeEach((to, from, next) => {
    const token = getToken();
    if (to.path !== '/auth/login' && !token) {
        next('/auth/login');
    } else if (to.path === '/auth/login' && token) {
        next('/');
    } else {
        next();
    }
});

export default router;
