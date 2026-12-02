// Lightweight 2-second side-cannon confetti burst for article completion
export function fireReadingConfetti() {
  if (typeof window === 'undefined') return
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return

  const canvas = document.createElement('canvas')
  canvas.style.cssText = 'position:fixed;inset:0;z-index:9995;pointer-events:none;'
  canvas.width = window.innerWidth
  canvas.height = window.innerHeight
  document.body.appendChild(canvas)

  const ctx = canvas.getContext('2d')
  const colors = ['#c86428', '#2f8f9d', '#f5b963', '#f4978e', '#fffdf8']
  const pieces = Array.from({ length: 44 }, (_, i) => {
    const fromLeft = i % 2 === 0
    return {
      x: fromLeft ? 16 : canvas.width - 16,
      y: canvas.height * 0.72,
      vx: (fromLeft ? 1 : -1) * (4 + Math.random() * 7),
      vy: -(6 + Math.random() * 8),
      size: 5 + Math.random() * 5,
      color: colors[i % colors.length],
      rot: Math.random() * Math.PI * 2,
      vrot: (Math.random() - 0.5) * 0.25,
      alpha: 1,
    }
  })

  const start = performance.now()
  function tick(now) {
    const elapsed = now - start
    ctx.clearRect(0, 0, canvas.width, canvas.height)
    let alive = false
    for (const p of pieces) {
      p.x += p.vx
      p.y += p.vy
      p.vy += 0.28 // gravity
      p.vx *= 0.99
      p.rot += p.vrot
      if (elapsed > 1200) p.alpha = Math.max(0, 1 - (elapsed - 1200) / 800)
      if (p.alpha > 0.02 && p.y < canvas.height + 20) alive = true

      ctx.save()
      ctx.globalAlpha = p.alpha
      ctx.translate(p.x, p.y)
      ctx.rotate(p.rot)
      ctx.fillStyle = p.color
      ctx.fillRect(-p.size / 2, -p.size / 4, p.size, p.size * 0.55)
      ctx.restore()
    }
    if (alive && elapsed < 2100) {
      requestAnimationFrame(tick)
    } else {
      canvas.remove()
    }
  }
  requestAnimationFrame(tick)
}
