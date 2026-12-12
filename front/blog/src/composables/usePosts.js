import { computed, ref } from 'vue'
import { getNavTree } from '@/api/node'

const SPECIAL_SLUGS = new Set(['home', 'friends', 'about', 'shelf'])

const navTree = ref([])
const loading = ref(false)
const loadedOnce = ref(false)
const recentPickedSlugs = []

function walkPosts(nodes = [], trail = []) {
  const list = []
  for (const node of nodes) {
    const nextTrail =
      node.type === 2 ? [...trail, { id: node.id, title: node.title, slug: node.slug }] : trail

    if (node.type === 1 && !SPECIAL_SLUGS.has(node.slug)) {
      const topCat = nextTrail[0] || null
      const leafCat = nextTrail[nextTrail.length - 1] || null
      list.push({
        ...node,
        breadcrumbs: nextTrail,
        category_title: leafCat?.title || '未分类',
        category_slug: leafCat?.slug || '',
        top_category_title: topCat?.title || '',
        top_category_slug: topCat?.slug || '',
      })
    }

    if (Array.isArray(node.children) && node.children.length > 0) {
      list.push(...walkPosts(node.children, nextTrail))
    }
  }
  return list
}

function collectCategories(nodes = [], parentTitle = '') {
  const result = []
  for (const node of nodes) {
    if (node.type === 2) {
      const postsInCat = walkPosts([node], parentTitle ? [{ title: parentTitle }] : [])
      const subCategories = (node.children || []).filter((c) => c.type === 2)
      result.push({
        ...node,
        parentTitle,
        articleCount: postsInCat.length,
        recentPosts: postsInCat
          .slice()
          .sort((a, b) => new Date(b.created_at) - new Date(a.created_at))
          .slice(0, 3),
        subCategories,
      })
      if (subCategories.length) {
        result.push(...collectCategories(subCategories, node.title))
      }
    }
  }
  return result
}

function findNodeAndTrail(nodes = [], slug = '', trail = []) {
  for (const node of nodes) {
    if (node.slug === slug) {
      return { node, trail }
    }
    if (Array.isArray(node.children) && node.children.length > 0) {
      const found = findNodeAndTrail(node.children, slug, [
        ...trail,
        { id: node.id, title: node.title, slug: node.slug, type: node.type },
      ])
      if (found) return found
    }
  }
  return null
}

export function usePosts() {
  async function loadNavTree(force = false) {
    if (loading.value) return navTree.value
    if (loadedOnce.value && !force) return navTree.value
    loading.value = true
    try {
      const data = await getNavTree()
      navTree.value = Array.isArray(data) ? data : []
      loadedOnce.value = true
    } catch (err) {
      console.error('Failed to load nav tree:', err)
    } finally {
      loading.value = false
    }
    return navTree.value
  }

  const allPosts = computed(() => {
    return walkPosts(navTree.value).sort((a, b) => {
      if (Boolean(b.is_pinned) !== Boolean(a.is_pinned)) {
        return b.is_pinned ? 1 : -1
      }
      return new Date(b.created_at) - new Date(a.created_at)
    })
  })

  const chronologicalPosts = computed(() => {
    return walkPosts(navTree.value).sort(
      (a, b) => new Date(b.created_at) - new Date(a.created_at),
    )
  })

  const pinnedPosts = computed(() => allPosts.value.filter((p) => p.is_pinned))
  const regularPosts = computed(() => allPosts.value.filter((p) => !p.is_pinned))

  const topCategories = computed(() => {
    return collectCategories(navTree.value).filter((c) => !c.parentTitle)
  })

  const allCategories = computed(() => collectCategories(navTree.value))

  const homeAnnouncementNode = computed(() => {
    const found = findNodeAndTrail(navTree.value, 'home')
    return found?.node || null
  })

  const stats = computed(() => {
    const posts = chronologicalPosts.value
    const totalViews = posts.reduce((acc, p) => acc + (p.view_count || 0), 0)
    const totalWords = posts.reduce((acc, p) => acc + (p.word_count || 0), 0)
    return {
      postCount: posts.length,
      categoryCount: allCategories.value.length,
      totalViews,
      totalWords,
    }
  })

  function getBreadcrumbs(slug) {
    const found = findNodeAndTrail(navTree.value, slug)
    return found ? found.trail : []
  }

  function getSeriesContext(slug) {
    const found = findNodeAndTrail(navTree.value, slug)
    if (!found || !found.trail.length) return null

    const parentRef = found.trail[found.trail.length - 1]
    const parentFound = findNodeAndTrail(navTree.value, parentRef.slug)
    if (!parentFound?.node) return null

    const siblings = walkPosts([parentFound.node], found.trail)
    if (!siblings.length) return null

    const idx = siblings.findIndex((item) => item.slug === slug)
    if (idx === -1) return null

    return {
      categoryTitle: parentFound.node.title,
      categorySlug: parentFound.node.slug,
      items: siblings,
      currentIndex: idx,
      prev: idx > 0 ? siblings[idx - 1] : null,
      next: idx < siblings.length - 1 ? siblings[idx + 1] : null,
    }
  }

  function getAdjacentPosts(slug) {
    const list = chronologicalPosts.value
    const idx = list.findIndex((p) => p.slug === slug)
    if (idx === -1) return { prev: null, next: null }
    return {
      prev: idx > 0 ? list[idx - 1] : null, // Newer post
      next: idx < list.length - 1 ? list[idx + 1] : null, // Older post
    }
  }

  function pickRandomPost(excludeSlug = '') {
    const pool = chronologicalPosts.value.filter((p) => p.slug !== excludeSlug)
    if (!pool.length) return chronologicalPosts.value[0] || null

    const unvisited = pool.filter((p) => !recentPickedSlugs.includes(p.slug))
    const candidates = unvisited.length ? unvisited : pool
    const picked = candidates[Math.floor(Math.random() * candidates.length)]
    if (picked) {
      recentPickedSlugs.push(picked.slug)
      if (recentPickedSlugs.length > 4) recentPickedSlugs.shift()
    }
    return picked
  }

  function getSampledPosts(count = 10, excludeSlug = '') {
    const pool = chronologicalPosts.value.filter((p) => p.slug !== excludeSlug)
    const copy = [...pool]
    // Deterministic-friendly shuffle per session
    for (let i = copy.length - 1; i > 0; i--) {
      const j = Math.floor(Math.random() * (i + 1))
      ;[copy[i], copy[j]] = [copy[j], copy[i]]
    }
    return copy.slice(0, count)
  }

  return {
    navTree,
    loading,
    allPosts,
    chronologicalPosts,
    pinnedPosts,
    regularPosts,
    topCategories,
    allCategories,
    homeAnnouncementNode,
    stats,
    loadNavTree,
    getBreadcrumbs,
    getSeriesContext,
    getAdjacentPosts,
    pickRandomPost,
    getSampledPosts,
  }
}
