<template>
  <router-view />
</template>

<script setup>
import { getCurrentInstance, onMounted, onUnmounted } from 'vue'

const { proxy } = getCurrentInstance()

const handleAppError = (event) => {
  if (proxy?.$toast) {
    proxy.$toast.add(event.detail, 'error')
  }
}

onMounted(() => {
  window.addEventListener('app-error', handleAppError)
})

onUnmounted(() => {
  window.removeEventListener('app-error', handleAppError)
})
</script>
