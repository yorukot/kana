import { mount } from 'svelte'
import App from './App.svelte'
import './app.css'
import { app } from './lib/app.svelte'
import { pwa } from './lib/pwa.svelte'

mount(App, { target: document.getElementById('app')! })
void app.start()
void pwa.start().catch((error) => console.error('service worker', error))
