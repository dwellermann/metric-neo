import { createApp } from 'vue';
import App from './App.vue';
import '@mdi/font/css/materialdesignicons.css';
import '@fontsource-variable/inter';
import '@fontsource-variable/jetbrains-mono';
import './styles/wellermann.css';
import i18n from './i18n';
import router from './router';

const app = createApp(App);

app.use(i18n);
app.use(router);

app.mount('#app');
