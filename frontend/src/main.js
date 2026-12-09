import { createApp } from 'vue';
import App from './App.vue';
import router from './router';

import Aura from '@primeuix/themes/aura';
import { definePreset } from '@primeuix/themes';
import PrimeVue from 'primevue/config';
import ConfirmationService from 'primevue/confirmationservice';
import ToastService from 'primevue/toastservice';

import '@/assets/styles.scss';

const SiloRoseTheme = definePreset(Aura, {
    semantic: {
        primary: {
            50: '#FFF1E4',
            100: '#FFD6DC',
            200: '#EDBECA',
            300: '#DF9CAE',
            400: '#D4869A',
            500: '#CB7087',
            600: '#B55B72',
            700: '#9A485E',
            800: '#7D394B',
            900: '#5E2A38',
            950: '#3D1A24'
        }
    }
});

const app = createApp(App);

app.use(router);
app.use(PrimeVue, {
    theme: {
        preset: SiloRoseTheme,
        options: {
            darkModeSelector: '.app-dark-disabled'
        }
    }
});
app.use(ToastService);
app.use(ConfirmationService);

app.mount('#app');
