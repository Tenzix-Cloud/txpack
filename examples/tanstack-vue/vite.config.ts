import { defineConfig } from 'vite'
import { tanstackStart } from '@tanstack/vue-start/plugin/vite'
import vueJsx from '@vitejs/plugin-vue-jsx'
export default defineConfig({ plugins: [tanstackStart(), vueJsx()] })
