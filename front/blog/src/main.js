import { createApp, createVNode, render } from 'vue'
import { createPinia } from 'pinia'
import router from './router'
import App from './App.vue'
import Toast from '@/components/ui/Toast.vue'
import reveal from '@/directives/reveal'
import magnetic from '@/directives/magnetic'

import './styles/index.css'
import 'highlight.js/styles/atom-one-dark.css'

const app = createApp(App)

app.use(createPinia())
app.use(router)
app.directive('reveal', reveal)
app.directive('magnetic', magnetic)

const toastContainer = document.createElement('div')
document.body.appendChild(toastContainer)
const toastVNode = createVNode(Toast)
render(toastVNode, toastContainer)

const toast = toastVNode.component.exposed
app.config.globalProperties.$toast = toast
export const $toast = toast

router.isReady().then(() => {
  app.mount('#app')
  const loader = document.getElementById('tide-loading')
  if (loader) {
    requestAnimationFrame(() => {
      loader.classList.add('is-done')
    })
    loader.addEventListener(
      'transitionend',
      () => {
        loader.remove()
        document.documentElement.classList.add('is-loaded')
      },
      { once: true },
    )
    // Fallback removal if reduced-motion skips transitionend
    window.setTimeout(() => {
      if (document.body.contains(loader)) {
        loader.remove()
      }
      document.documentElement.classList.add('is-loaded')
    }, 1000)
  } else {
    document.documentElement.classList.add('is-loaded')
  }
})
