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
uniform vec2 uMouse;
uniform float uTime;
uniform float uDark;
uniform vec3 uC1;
uniform vec3 uC2;
uniform vec3 uC3;
uniform vec3 uC4;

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
    p = rot * p * 1.94 + vec2(1.7, 9.2);
    amp *= 0.49;
  }
  return v;
}

void main() {
  vec2 aspect = vec2(uResolution.x / max(uResolution.y, 1.0), 1.0);
  vec2 p = (vUv - 0.5) * aspect;

  // Subtle silk parallax bend following cursor smoothly
  vec2 mouseShift = (uMouse - 0.5) * 0.14;
  p += mouseShift * (0.6 - length(p) * 0.3);

  float t = uTime * 0.42;

  // 2-stage fluid domain warp for organic silk-curtain flow
  vec2 q = vec2(
    fbm(p * 1.25 + vec2(t * 0.48, -t * 0.30)),
    fbm(p * 1.25 + vec2(-t * 0.34 + 3.8, t * 0.44 + 1.4))
  );

  vec2 r = vec2(
    fbm(p * 1.55 + 2.15 * q + vec2(1.6 + t * 0.32, 5.4 - t * 0.24)),
    fbm(p * 1.55 + 2.15 * q + vec2(6.8 - t * 0.28, 2.2 + t * 0.36))
  );

  vec2 flow = p + (r - 0.5) * 0.68;

  // Cinematic Curtain-of-Light Folds (pleated flowing silk ribbons)
  float axisA = dot(flow, normalize(vec2(0.86, -0.50)));
  float axisB = dot(flow, normalize(vec2(0.42, 0.90)));

  // Soft undulating silk waves
  float waveA = sin(axisA * 5.2 - t * 1.55 + q.x * 3.4) * 0.5 + 0.5;
  float waveB = sin(axisB * 4.1 + t * 1.20 + r.y * 3.6) * 0.5 + 0.5;
  float ripple = sin(length(flow - vec2(-0.28 * aspect.x, 0.18)) * 6.0 - t * 1.85) * 0.5 + 0.5;

  // Focused luminous curtain ribbons (caustic-like silk creases)
  float curtain1 = pow(clamp(1.0 - abs(sin(axisA * 2.85 - t * 0.85 + r.x * 2.9)), 0.0, 1.0), 2.3);
  float curtain2 = pow(clamp(1.0 - abs(sin(axisA * 4.40 + t * 0.62 - q.y * 3.1 + 1.3)), 0.0, 1.0), 2.8);
  float lightVeil = clamp(curtain1 * 0.68 + curtain2 * 0.46, 0.0, 1.0);

  // Sculptural diagonal gradient backbone (faithful to Quiet Luxury card depth)
  float diag = clamp(vUv.x * 0.56 + (1.0 - vUv.y) * 0.44, 0.0, 1.0);
  float silkField = clamp(
    diag * 0.42 +
    (waveA * 0.42 + waveB * 0.34 + ripple * 0.24) * 0.58 +
    (r.x - 0.5) * 0.28,
    0.0,
    1.0
  );

  // LIGHT MODE: Dramatic sunlit silk curtains sweeping across full 4-stop range
  vec3 lGlow   = mix(uC1, vec3(1.0), 0.26);
  vec3 lLight  = uC1;
  vec3 lMist   = uC2;
  vec3 lCore   = uC3;
  vec3 lShadow = mix(uC3, uC4, 0.58);

  vec3 colLight = mix(lLight, lMist, smoothstep(0.06, 0.42, silkField));
  colLight = mix(colLight, lCore, smoothstep(0.36, 0.72, silkField));
  colLight = mix(colLight, lShadow, smoothstep(0.68, 1.0, silkField));

  // Add flowing cinematic curtain sheen & soft specular highlights
  colLight = mix(colLight, lGlow, lightVeil * 0.54);
  colLight = mix(colLight, lShadow, pow(1.0 - waveA, 3.0) * 0.18);

  // DARK MODE: Deep cinema aurora-velvet curtains glowing in the dark
  vec3 dAbyss  = mix(uC4, vec3(0.01), 0.46);
  vec3 dDeep   = uC4;
  vec3 dCore   = uC3;
  vec3 dMist   = mix(uC3, uC2, 0.62);
  vec3 dBeam   = mix(uC2, uC1, 0.45);

  vec3 colDark = mix(dMist, dCore, smoothstep(0.08, 0.42, silkField));
  colDark = mix(colDark, dDeep, smoothstep(0.38, 0.74, silkField));
  colDark = mix(colDark, dAbyss, smoothstep(0.72, 1.0, silkField));

  // Luminous flowing light curtains cutting through the nocturnal velvet
  colDark = mix(colDark, dBeam, lightVeil * 0.48);
  colDark += dBeam * pow(lightVeil, 3.2) * 0.16;

  vec3 color = mix(colLight, colDark, uDark);

  // Cinematic subtle vignette to frame the light curtains
  float vig = smoothstep(1.32, 0.28, length((vUv - 0.5) * vec2(1.15, 1.0)));
  color *= mix(0.93, 1.02, vig);

  // Fine analog film grain (prevents banding, adds cinema texture)
  float grain = (hash(gl_FragCoord.xy + fract(uTime * 0.4)) - 0.5) * 0.028;
  color = clamp(color + grain, 0.0, 1.0);

  gl_FragColor = vec4(color, 1.0);
}
`

let gl = null
let program = null
let rafId = null
let cleanupListeners = null
let startTime = 0
let reducedMotion = false

const current = getTargetStops()
let target = getTargetStops()
const mouse = { x: 0.5, y: 0.5, tx: 0.5, ty: 0.5 }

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
  const uMouse = gl.getUniformLocation(program, 'uMouse')
  const uTime = gl.getUniformLocation(program, 'uTime')
  const uDark = gl.getUniformLocation(program, 'uDark')
  const uC1 = gl.getUniformLocation(program, 'uC1')
  const uC2 = gl.getUniformLocation(program, 'uC2')
  const uC3 = gl.getUniformLocation(program, 'uC3')
  const uC4 = gl.getUniformLocation(program, 'uC4')

  const resize = () => {
    if (!canvas || !gl) return
    const scale = Math.min(window.devicePixelRatio || 1, 1.5) * 0.6
    const w = Math.max(1, Math.floor(window.innerWidth * scale))
    const h = Math.max(1, Math.floor(window.innerHeight * scale))
    if (canvas.width !== w || canvas.height !== h) {
      canvas.width = w
      canvas.height = h
      gl.viewport(0, 0, w, h)
    }
  }

  const onPointerMove = (e) => {
    mouse.tx = e.clientX / Math.max(window.innerWidth, 1)
    mouse.ty = 1 - e.clientY / Math.max(window.innerHeight, 1)
  }

  resize()
  window.addEventListener('resize', resize, { passive: true })
  window.addEventListener('pointermove', onPointerMove, { passive: true })
  cleanupListeners = () => {
    window.removeEventListener('resize', resize)
    window.removeEventListener('pointermove', onPointerMove)
  }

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

    const smooth = 1 - Math.exp(-dt * 3.8)
    lerpVec3(current.c1, target.c1, smooth)
    lerpVec3(current.c2, target.c2, smooth)
    lerpVec3(current.c3, target.c3, smooth)
    lerpVec3(current.c4, target.c4, smooth)
    current.dark += (target.dark - current.dark) * smooth

    const mSmooth = 1 - Math.exp(-dt * 2.2)
    mouse.x += (mouse.tx - mouse.x) * mSmooth
    mouse.y += (mouse.ty - mouse.y) * mSmooth

    const elapsed = reducedMotion ? 1.8 : (now - startTime) / 1000

    gl.uniform2f(uRes, canvas.width, canvas.height)
    gl.uniform2f(uMouse, mouse.x, mouse.y)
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
  if (cleanupListeners) cleanupListeners()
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
