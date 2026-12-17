import './styles/app.css';
import { mount } from 'svelte';
import App from './App.svelte';

if ('serviceWorker' in navigator && window.location.protocol.startsWith('http')) {
  navigator.serviceWorker.register('./sw.js').catch(() => {});
}

mount(App, { target: document.getElementById('app') });
