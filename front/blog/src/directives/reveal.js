// v-reveal directive: IntersectionObserver-based entrance animation
let observer = null

function getObserver() {
  if (observer || typeof IntersectionObserver === 'undefined') return observer
  observer = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (!entry.isIntersecting) continue
        entry.target.classList.add('is-revealed')
        observer.unobserve(entry.target)
      }
    },
    { rootMargin: '0px 0px -8% 0px', threshold: 0.05 },
  )
  return observer
}

export default {
  mounted(el, binding) {
    const delay = typeof binding.value === 'number' ? binding.value : 0
    const dir = binding.arg || 'up'
    el.style.setProperty('--reveal-delay', `${Math.min(delay, 600)}ms`)
    el.classList.add('reveal', `reveal--${dir}`)
    const io = getObserver()
    if (io) {
      io.observe(el)
    } else {
      el.classList.add('is-revealed')
    }
  },
  unmounted(el) {
    observer?.unobserve(el)
  },
}
