import { createApp, createVNode, render } from 'vue'
import { createPinia } from 'pinia'
import router from './router'
import App from './App.vue'
import Toast from '@/components/ui/Toast.vue'

import './styles/index.css'
import 'highlight.js/styles/atom-one-dark.css'

const app = createApp(App)

app.use(createPinia())
app.use(router)

const toastContainer = document.createElement('div')
document.body.appendChild(toastContainer)
const toastVNode = createVNode(Toast)
render(toastVNode, toastContainer)

const toast = toastVNode.component.exposed
app.config.globalProperties.$toast = toast
export const $toast = toast

router.isReady().then(() => {
  app.mount('#app')
})
