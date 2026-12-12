<template>
  <div class="ambient-stage" aria-hidden="true">
    <canvas ref="canvasRef" class="ambient-canvas"></canvas>
    <div v-if="fallbackCss" class="ambient-fallback"></div>
  </div>
</template>

<script setup>
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { useTheme } from '@/composables/useTheme'

const { currentPalette, theme } = useTheme()

const canvasRef = ref(null)
const fallbackCss = ref(false)

function hexToRgb01(hex) {
  const clean = hex.replace('#', '')
  const n = Number.parseInt(clean, 16)
  return [((n >> 16) & 255) / 255, ((n >> 8) & 255) / 255, (n & 255) / 255]
}

function getTargetStops() {
  const stops = currentPalette.value.stops.map(hexToRgb01)
  return {
    c1: stops[0],
    c2: stops[1],
    c3: stops[2],
    c4: stops[3],
    dark: theme.value === 'dark' ? 1.0 : 0.0,
  }
}

const VERT_SRC = `
attribute vec2 aPos;
varying vec2 vUv;
void main() {
  vUv = aPos * 0.5 + 0.5;
  gl_Position = vec4(aPos, 0.0, 1.0);
}
`

const FRAG_SRC = `
precision highp float;

varying vec2 vUv;
uniform vec2 uResolution;
uniform float uTime;
uniform float uDark;
uniform vec3 uC1;
uniform vec3 uC2;
uniform vec3 uC3;
uniform vec3 uC4;

// Smooth 2D value noise for organic liquid wave warping
float hash(vec2 p) {
  p = fract(p * vec2(123.34, 456.21));
  p += dot(p, p + 45.32);
  return fract(p.x * p.y);
}

float noise(vec2 p) {
  vec2 i = floor(p);
  vec2 f = fract(p);
  vec2 u = f * f * (3.0 - 2.0 * f);
  float a = hash(i);
  float b = hash(i + vec2(1.0, 0.0));
  float c = hash(i + vec2(0.0, 1.0));
  float d = hash(i + vec2(1.0, 1.0));
  return mix(mix(a, b, u.x), mix(c, d, u.x), u.y);
}

float fbm(vec2 p) {
  float v = 0.0;
  float amp = 0.52;
  mat2 rot = mat2(0.80, -0.60, 0.60, 0.80);
  for (int i = 0; i < 4; i++) {
    v += amp * noise(p);
    p = rot * p * 1.92 + vec2(1.7, 9.2);
    amp *= 0.48;
  }
  return v;
}

void main() {
  vec2 aspect = vec2(uResolution.x / max(uResolution.y, 1.0), 1.0);
  vec2 p = (vUv - 0.5) * aspect;
  float t = uTime * 0.22;

  // Domain-warped organic liquid flow field
  vec2 q = vec2(
    fbm(p * 1.35 + vec2(t * 0.45, -t * 0.28)),
    fbm(p * 1.35 + vec2(-t * 0.32 + 4.2, t * 0.42 + 1.8))
  );

  vec2 r = vec2(
    fbm(p * 1.65 + 1.75 * q + vec2(1.4 + t * 0.25, 6.1 - t * 0.2)),
    fbm(p * 1.65 + 1.75 * q + vec2(7.3 - t * 0.22, 2.5 + t * 0.3))
  );

  // Flowing water-ripple wave trains (radial + diagonal silk swells)
  vec2 wPos = p + (r - 0.5) * 0.52;
  float radialDist = length(wPos - vec2(-0.32 * aspect.x, 0.16));
  float ripple1 = sin(radialDist * 5.8 - t * 2.1 + q.x * 2.4) * 0.5 + 0.5;

  float diagCoord = dot(wPos, normalize(vec2(0.82, -0.58)));
  float ripple2 = sin(diagCoord * 4.6 + t * 1.65 + r.y * 2.8) * 0.5 + 0.5;

  float ripple3 = sin(length(wPos - vec2(0.45 * aspect.x, -0.28)) * 4.2 - t * 1.45) * 0.5 + 0.5;

  // Combine directional Quiet Luxury diagonal wash with flowing silk ripples
  float diagGrad = clamp(vUv.x * 0.62 + (1.0 - vUv.y) * 0.38, 0.0, 1.0);
  float swell = ripple1 * 0.40 + ripple2 * 0.38 + ripple3 * 0.22;
  float field = clamp(diagGrad * 0.52 + swell * 0.48 + (r.x - 0.5) * 0.22, 0.0, 1.0);

  // Light Mode: luminous silk ripples across uC1 -> uC2 -> soft uC3 (keeps vellum contrast airy & rich)
  vec3 lightCrest = mix(uC1, vec3(1.0), 0.14);
  vec3 lightMid   = uC2;
  vec3 lightTrough = mix(uC2, uC3, 0.68);
  vec3 lightDeep   = mix(uC3, uC4, 0.26);

  vec3 colLight = mix(lightCrest, lightMid, smoothstep(0.08, 0.46, field));
  colLight = mix(colLight, lightTrough, smoothstep(0.42, 0.78, field));
  colLight = mix(colLight, lightDeep, smoothstep(0.74, 1.0, field));
  // Subtle iridescent crest shimmer along wave ridges
  float ridge = smoothstep(0.66, 0.96, ripple1 * 0.55 + ripple2 * 0.45);
  colLight = mix(colLight, lightCrest, ridge * 0.32);

  // Dark Mode: nocturnal velvety liquid ripples across uC4 -> uC3 -> subtle uC2 moonlight crests
  vec3 darkDeep   = mix(uC4, vec3(0.02), 0.35);
  vec3 darkMid    = uC4;
  vec3 darkSwell  = mix(uC4, uC3, 0.82);
  vec3 darkCrest  = mix(uC3, uC2, 0.42);

  vec3 colDark = mix(darkCrest, darkSwell, smoothstep(0.08, 0.45, field));
  colDark = mix(colDark, darkMid, smoothstep(0.42, 0.78, field));
  colDark = mix(colDark, darkDeep, smoothstep(0.76, 1.0, field));
  colDark = mix(colDark, mix(uC2, uC1, 0.22), ridge * 0.18);

  vec3 color = mix(colLight, colDark, uDark);

  // Ultra-fine analog film grain to eliminate 8-bit gradient banding
  float grain = (hash(gl_FragCoord.xy + fract(uTime * 0.3)) - 0.5) * 0.026;
  color = clamp(color + grain, 0.0, 1.0);

  gl_FragColor = vec4(color, 1.0);
}
`

let gl = null
let program = null
let rafId = null
let resizeObserver = null
let startTime = 0
let reducedMotion = false

const current = getTargetStops()
let target = getTargetStops()

function compileShader(context, type, source) {
  const shader = context.createShader(type)
  if (!shader) return null
  context.shaderSource(shader, source)
  context.compileShader(shader)
  if (!context.getShaderParameter(shader, context.COMPILE_STATUS)) {
    context.deleteShader(shader)
    return null
  }
  return shader
}

function lerpVec3(a, b, f) {
  a[0] += (b[0] - a[0]) * f
  a[1] += (b[1] - a[1]) * f
  a[2] += (b[2] - a[2]) * f
}

function initWebGL() {
  const canvas = canvasRef.value
  if (!canvas) return false

  gl = canvas.getContext('webgl', {
    alpha: false,
    antialias: false,
    depth: false,
    stencil: false,
    powerPreference: 'low-power',
  })

  if (!gl) return false

  const vs = compileShader(gl, gl.VERTEX_SHADER, VERT_SRC)
  const fs = compileShader(gl, gl.FRAGMENT_SHADER, FRAG_SRC)
  if (!vs || !fs) return false

  program = gl.createProgram()
  gl.attachShader(program, vs)
  gl.attachShader(program, fs)
  gl.linkProgram(program)
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
    return false
  }

  gl.useProgram(program)

  const buffer = gl.createBuffer()
  gl.bindBuffer(gl.ARRAY_BUFFER, buffer)
  gl.bufferData(
    gl.ARRAY_BUFFER,
    new Float32Array([-1, -1, 1, -1, -1, 1, -1, 1, 1, -1, 1, 1]),
    gl.STATIC_DRAW,
  )

  const aPos = gl.getAttribLocation(program, 'aPos')
  gl.enableVertexAttribArray(aPos)
  gl.vertexAttribPointer(aPos, 2, gl.FLOAT, false, 0, 0)

  const uRes = gl.getUniformLocation(program, 'uResolution')
  const uTime = gl.getUniformLocation(program, 'uTime')
  const uDark = gl.getUniformLocation(program, 'uDark')
  const uC1 = gl.getUniformLocation(program, 'uC1')
  const uC2 = gl.getUniformLocation(program, 'uC2')
  const uC3 = gl.getUniformLocation(program, 'uC3')
  const uC4 = gl.getUniformLocation(program, 'uC4')

  const resize = () => {
    if (!canvas || !gl) return
    // Smooth fluid gradients need only 0.65x resolution for silky zero-jank 60fps
    const scale = Math.min(window.devicePixelRatio || 1, 1.5) * 0.55
    const w = Math.max(1, Math.floor(window.innerWidth * scale))
    const h = Math.max(1, Math.floor(window.innerHeight * scale))
    if (canvas.width !== w || canvas.height !== h) {
      canvas.width = w
      canvas.height = h
      gl.viewport(0, 0, w, h)
    }
  }

  resize()
  window.addEventListener('resize', resize, { passive: true })
  resizeObserver = () => window.removeEventListener('resize', resize)

  startTime = performance.now()
  let lastFrame = startTime

  const render = (now) => {
    if (!gl || !program) return
    if (document.hidden) {
      rafId = requestAnimationFrame(render)
      return
    }

    const dt = Math.min(0.05, (now - lastFrame) / 1000)
    lastFrame = now

    // Silky ~1.1s crossfade when palette or light/dark theme changes
    const smooth = 1 - Math.exp(-dt * 3.8)
    lerpVec3(current.c1, target.c1, smooth)
    lerpVec3(current.c2, target.c2, smooth)
    lerpVec3(current.c3, target.c3, smooth)
    lerpVec3(current.c4, target.c4, smooth)
    current.dark += (target.dark - current.dark) * smooth

    const elapsed = reducedMotion ? 1.5 : (now - startTime) / 1000

    gl.uniform2f(uRes, canvas.width, canvas.height)
    gl.uniform1f(uTime, elapsed)
    gl.uniform1f(uDark, current.dark)
    gl.uniform3fv(uC1, current.c1)
    gl.uniform3fv(uC2, current.c2)
    gl.uniform3fv(uC3, current.c3)
    gl.uniform3fv(uC4, current.c4)

    gl.drawArrays(gl.TRIANGLES, 0, 6)
    rafId = requestAnimationFrame(render)
  }

  rafId = requestAnimationFrame(render)
  return true
}

watch([currentPalette, theme], () => {
  target = getTargetStops()
})

onMounted(() => {
  reducedMotion = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches || false
  const ok = initWebGL()
  if (!ok) {
    fallbackCss.value = true
  }
})

onUnmounted(() => {
  if (rafId) cancelAnimationFrame(rafId)
  if (resizeObserver) resizeObserver()
  if (gl && program) {
    gl.deleteProgram(program)
  }
  gl = null
  program = null
})
</script>

<style scoped>
.ambient-stage {
  position: fixed;
  inset: 0;
  z-index: 0;
  overflow: hidden;
  pointer-events: none;
  background-color: var(--c-bg);
}

.ambient-canvas {
  width: 100%;
  height: 100%;
  display: block;
}

.ambient-fallback {
  position: absolute;
  inset: 0;
  background: linear-gradient(132deg, var(--p-1) 0%, var(--p-2) 52%, var(--p-3) 100%);
}
</style>
