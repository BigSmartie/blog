<template>
  <div class="site-shell">
    <AmbientBackdrop />
    <SiteHeader @open-search="showSearch = true" />

    <main class="site-main">
      <router-view v-slot="{ Component, route: childRoute }">
        <Transition v-if="childRoute.name !== 'Editor'" name="page" mode="out-in">
          <component :is="Component" :key="childRoute.path" />
        </Transition>
        <component v-else :is="Component" />
      </router-view>
    </main>

    <SiteFooter />
    <RightSideTools />
    <CommandPalette v-if="showSearch" :visible="showSearch" @close="showSearch = false" />
  </div>
</template>

<script setup>
import { onMounted, onUnmounted, provide, ref } from 'vue'
import AmbientBackdrop from '@/components/layout/AmbientBackdrop.vue'
import SiteHeader from '@/components/layout/SiteHeader.vue'
import SiteFooter from '@/components/layout/SiteFooter.vue'
import RightSideTools from '@/components/layout/RightSideTools.vue'
import CommandPalette from '@/components/CommandPalette.vue'
import { usePosts } from '@/composables/usePosts'

const { navTree, loadNavTree } = usePosts()
const showSearch = ref(false)

provide('navTree', navTree)

function onKeydown(event) {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
    event.preventDefault()
    showSearch.value = !showSearch.value
  }
}

onMounted(() => {
  loadNavTree()
  window.addEventListener('keydown', onKeydown)
})

onUnmounted(() => {
  window.removeEventListener('keydown', onKeydown)
})
</script>
