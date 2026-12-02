// v-magnetic directive: subtle cursor pull on desktop buttons
export default {
  mounted(el, binding) {
    if (typeof window === 'undefined' || window.matchMedia('(pointer: coarse)').matches) return
    const strength = typeof binding.value === 'number' ? binding.value : 0.26
    el.setAttribute('data-magnetic', '')

    const onMove = (e) => {
      const r = el.getBoundingClientRect()
      const dx = e.clientX - (r.left + r.width / 2)
      const dy = e.clientY - (r.top + r.height / 2)
      el.style.translate = `${(dx * strength).toFixed(1)}px ${(dy * strength).toFixed(1)}px`
    }
    const onLeave = () => {
      el.style.translate = '0 0'
    }

    el.__magMove = onMove
    el.__magLeave = onLeave
    el.addEventListener('pointermove', onMove)
    el.addEventListener('pointerleave', onLeave)
  },
  unmounted(el) {
    if (el.__magMove) el.removeEventListener('pointermove', el.__magMove)
    if (el.__magLeave) el.removeEventListener('pointerleave', el.__magLeave)
  },
}
