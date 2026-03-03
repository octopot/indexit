// The sky behind the page: drifting clouds with light inside them, and bolts
// that carry a record down to earth. Raw WebGL2, no dependencies.
//
// Two passes keep it cheap. The first draws the density of the clouds into a
// small texture. The second walks from every pixel towards each light through
// that texture, so thick parts of a cloud shade the ones behind them. Bolts are
// drawn on a 2D canvas above, because they have to be sharp.

const LIGHTS = 8

const vertex = `#version 300 es
in vec2 p; out vec2 uv;
void main() { uv = p * .5 + .5; gl_Position = vec4(p, 0., 1.); }`

const density = `#version 300 es
precision highp float;
in vec2 uv; out vec4 o;
uniform float t, aspect;
float hash(vec3 p) { p = fract(p * .3183099 + vec3(.1, .37, .71)); p *= 17.; return fract(p.x * p.y * p.z * (p.x + p.y + p.z)); }
float noise(vec3 x) {
  vec3 i = floor(x), f = fract(x); f = f * f * f * (f * (f * 6. - 15.) + 10.);
  return mix(mix(mix(hash(i), hash(i + vec3(1,0,0)), f.x), mix(hash(i + vec3(0,1,0)), hash(i + vec3(1,1,0)), f.x), f.y),
             mix(mix(hash(i + vec3(0,0,1)), hash(i + vec3(1,0,1)), f.x), mix(hash(i + vec3(0,1,1)), hash(i + vec3(1,1,1)), f.x), f.y), f.z);
}
float fbm(vec3 p) {
  float v = 0., a = .5;
  for (int i = 0; i < 6; i++) { v += a * noise(p); p.xy = mat2(.8, .6, -.6, .8) * p.xy * 2.03 + 7.3; p.z *= 1.3; a *= .5; }
  return v;
}
void main() {
  vec2 q = vec2(uv.x * aspect, uv.y) * 2.1;
  float z = t * .035;
  q.x += t * .012;
  vec2 w = vec2(fbm(vec3(q, z)), fbm(vec3(q + 5.2, z + 3.)));
  float d = fbm(vec3(q + 1.7 * w, z * 1.4));
  o = vec4(smoothstep(.30, .74, d), w, 1.);
}`

const composite = `#version 300 es
precision highp float;
in vec2 uv; out vec4 o;
uniform sampler2D clouds;
uniform float aspect, floorAt, ambient;
uniform vec3 tint;
uniform vec2 px;
uniform vec4 lights[${LIGHTS}];
uniform vec3 colors[${LIGHTS}];
float grain(vec2 p) { return fract(52.9829189 * fract(dot(p, vec2(.06711056, .00583715)))); }
void main() {
  float d = texture(clouds, uv).r;
  // Relief of the cloud under a faint light from above.
  float above = texture(clouds, uv + vec2(.006, .028)).r;
  float rim = clamp(d - above + .12, 0., 1.);
  vec3 c = ambient * tint * (d * .42 + rim * d * .85);
  float jitter = grain(gl_FragCoord.xy);
  for (int i = 0; i < ${LIGHTS}; i++) {
    vec4 l = lights[i];
    if (l.z <= .002) continue;
    vec2 v = (l.xy - uv) * vec2(aspect, 1.);
    float r = length(v) / l.w;
    if (r > 3.2) continue;
    float shade = 0.;
    for (int s = 0; s < 8; s++) shade += texture(clouds, mix(uv, l.xy, (float(s) + jitter) / 8.)).r;
    float through = exp(-shade * .125 * (1.2 + 3.4 * r));
    float fall = exp(-r * r * 1.15) + .10 * exp(-r * 1.6);
    float body = .10 + 1.5 * d * d;
    c += colors[i] * l.z * fall * through * body * 1.9;
    c += mix(colors[i], vec3(1.), .55) * l.z * exp(-r * r * 8.) * (.06 + 1.1 * d * d) * .62;
  }
  c *= smoothstep(floorAt - .02, floorAt + .34, uv.y);
  c = 1. - exp(-c * 1.35);
  o = vec4(vec3(.031, .035, .043) + c + (jitter - .5) / 255., 1.);
}`

function program(gl, fragment) {
  const it = gl.createProgram()
  for (const [type, source] of [[gl.VERTEX_SHADER, vertex], [gl.FRAGMENT_SHADER, fragment]]) {
    const shader = gl.createShader(type)
    gl.shaderSource(shader, source); gl.compileShader(shader); gl.attachShader(it, shader)
  }
  gl.bindAttribLocation(it, 0, 'p'); gl.linkProgram(it)
  if (!gl.getProgramParameter(it, gl.LINK_STATUS)) throw new Error(gl.getProgramInfoLog(it) || 'storm: cannot link')
  return new Proxy({ it }, { get: (all, name) => all[name] ??= gl.getUniformLocation(it, name) })
}

// A jagged path from a to b: split the longest piece and push the middle aside.
function crooked(a, b, sway, random) {
  let path = [a, b]
  for (let step = 0, reach = sway; step < 7; step++, reach *= .54) {
    path = path.flatMap((from, i) => {
      const to = path[i + 1]
      if (!to) return [from]
      const dx = to[0] - from[0], dy = to[1] - from[1], size = Math.hypot(dx, dy) || 1, push = (random() - .5) * reach
      return [from, [(from[0] + to[0]) / 2 - dy / size * push, (from[1] + to[1]) / 2 + dx / size * push]]
    })
  }
  return path
}

export function createStorm(sky, sheet, { floorAt = 0, ambient = 1, warm = false } = {}) {
  const gl = sky.getContext('webgl2', { alpha: false, antialias: false, powerPreference: 'low-power' })
  if (!gl) return null
  const pen = sheet.getContext('2d')
  const first = program(gl, density), second = program(gl, composite)
  gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer())
  gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), gl.STATIC_DRAW)
  gl.enableVertexAttribArray(0); gl.vertexAttribPointer(0, 2, gl.FLOAT, false, 0, 0)
  const texture = gl.createTexture(), target = gl.createFramebuffer()

  // Cold light out there, warm light at home.
  const palette = warm ? [[1, .62, .30], [1, .42, .24], [.95, .36, .52]] : [[.36, .50, 1], [.50, .38, 1], [1, .46, .30]]
  let width = 0, height = 0, small = [0, 0], frame = 0, last = 0, clock = 40, bolts = []
  const eye = { x: .72, y: .72, tx: .72, ty: .72, glow: .5, seen: -1e9 }
  const tail = Array.from({ length: 3 }, () => ({ x: .5, y: .7 }))

  function resize() {
    width = sky.clientWidth; height = sky.clientHeight
    if (!width || !height) return
    const scale = Math.min(1, 900 / width)
    sky.width = Math.round(width * scale); sky.height = Math.round(height * scale)
    const dpr = Math.min(2, devicePixelRatio || 1)
    sheet.width = width * dpr; sheet.height = height * dpr
    pen.setTransform(dpr, 0, 0, dpr, 0, 0)
    small = [Math.round(sky.width * .62), Math.round(sky.height * .62)]
    gl.bindTexture(gl.TEXTURE_2D, texture)
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA8, small[0], small[1], 0, gl.RGBA, gl.UNSIGNED_BYTE, null)
    for (const [key, value] of [[gl.TEXTURE_MIN_FILTER, gl.LINEAR], [gl.TEXTURE_MAG_FILTER, gl.LINEAR], [gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE], [gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE]]) gl.texParameteri(gl.TEXTURE_2D, key, value)
    gl.bindFramebuffer(gl.FRAMEBUFFER, target)
    gl.framebufferTexture2D(gl.FRAMEBUFFER, gl.COLOR_ATTACHMENT0, gl.TEXTURE_2D, texture, 0)
  }

  function trace(path, until) {
    const count = Math.max(2, Math.ceil(path.length * until))
    pen.beginPath(); pen.moveTo(...path[0])
    for (let i = 1; i < Math.min(count, path.length); i++) pen.lineTo(...path[i])
    pen.stroke()
  }

  function drawBolts(now) {
    pen.clearRect(0, 0, width, height)
    pen.globalCompositeOperation = 'lighter'; pen.lineJoin = 'round'; pen.lineCap = 'round'
    for (const bolt of bolts) {
      const age = (now - bolt.at) / 1000
      if (age > .85) continue
      const grown = Math.min(1, age / .13), fade = age < .16 ? 1 : Math.max(0, 1 - (age - .16) / .6) ** 2
      const [r, g, b] = bolt.color.map(v => Math.round(v * 255))
      for (const [path, weight] of [[bolt.path, 1], ...bolt.twigs.map(twig => [twig, .4])]) {
        for (const [size, alpha] of [[15, .055], [6, .15], [2.2, .55]]) {
          pen.strokeStyle = `rgba(${r},${g},${b},${alpha * fade * weight})`; pen.lineWidth = size * (.5 + weight / 2); trace(path, grown)
        }
        pen.strokeStyle = `rgba(255,255,255,${.92 * fade * weight})`; pen.lineWidth = 1.15 * (.5 + weight / 2); trace(path, grown)
      }
    }
  }

  function draw(now) {
    const step = Math.min(.05, (now - last) / 1000); last = now; clock += step
    // Without a pointer the light wanders by itself.
    const idle = now - eye.seen > 2600
    if (idle) { eye.tx = .68 + .24 * Math.sin(clock * .23); eye.ty = .72 + .15 * Math.sin(clock * .37 + 1) }
    const speed = Math.hypot(eye.tx - eye.x, eye.ty - eye.y)
    const pull = 1 - Math.exp(-step * (idle ? 1.1 : 6))
    eye.x += (eye.tx - eye.x) * pull; eye.y += (eye.ty - eye.y) * pull
    eye.glow += ((idle ? .5 : Math.min(.95, .42 + speed * 3.2)) - eye.glow) * (1 - Math.exp(-step * 3))
    let lead = eye
    for (const dot of tail) { const k = 1 - Math.exp(-step * 3.2); dot.x += (lead.x - dot.x) * k; dot.y += (lead.y - dot.y) * k; lead = dot }

    const lights = new Float32Array(LIGHTS * 4), colors = new Float32Array(LIGHTS * 3)
    let used = 0
    // A narrow screen gets smaller and softer lights, or they would fill it.
    const fit = Math.min(1, (width / height + .5) / 1.4)
    const add = (x, y, power, radius, color) => { if (used < LIGHTS) { lights.set([x, y, power * fit, radius * fit], used * 4); colors.set(color, used * 3); used++ } }
    add(eye.x, eye.y, eye.glow, .30, palette[0])
    add(tail[0].x, tail[0].y, eye.glow * .6, .26, palette[1])
    add(tail[2].x, tail[2].y, eye.glow * .45, .24, palette[2])
    // At home the sun comes up from below the page.
    if (warm) { add(.5, -.05, 1.3 + .1 * Math.sin(clock * .5), .36, [1, .50, .20]); add(.74, 0, .5, .3, [1, .30, .34]); add(.24, -.02, .4, .28, [1, .36, .28]) }
    bolts = bolts.filter(bolt => now - bolt.at < 1900)
    for (const bolt of bolts.slice(-2)) {
      const age = (now - bolt.at) / 1000
      const power = age < .1 ? age / .1 : Math.exp(-(age - .1) * 2.6)
      add(bolt.from[0], bolt.from[1], power * 1.9, .34, bolt.color)
      add(bolt.mid[0], bolt.mid[1], power * .75, .26, bolt.color)
    }

    gl.bindFramebuffer(gl.FRAMEBUFFER, target); gl.viewport(0, 0, ...small); gl.useProgram(first.it)
    gl.uniform1f(first.t, clock); gl.uniform1f(first.aspect, width / height); gl.drawArrays(gl.TRIANGLES, 0, 3)
    gl.bindFramebuffer(gl.FRAMEBUFFER, null); gl.viewport(0, 0, sky.width, sky.height); gl.useProgram(second.it)
    gl.uniform1f(second.aspect, width / height); gl.uniform1f(second.floorAt, floorAt); gl.uniform1f(second.ambient, ambient); gl.uniform3fv(second.tint, warm ? [.20, .125, .10] : [.10, .13, .22])
    gl.uniform4fv(second.lights, lights); gl.uniform3fv(second.colors, colors); gl.drawArrays(gl.TRIANGLES, 0, 3)
    drawBolts(now)
  }

  const loop = now => { draw(now); frame = requestAnimationFrame(loop) }
  return {
    resize,
    still() { resize(); last = performance.now(); draw(last) },
    start() { if (!frame) { last = performance.now(); frame = requestAnimationFrame(loop) } },
    stop() { cancelAnimationFrame(frame); frame = 0 },
    // Pixels from the top left corner of the sky.
    look(x, y) { eye.tx = x / width; eye.ty = 1 - y / height; eye.seen = performance.now() },
    strike(x, y, color, seed = Math.random()) {
      let state = Math.floor(seed * 1e9) + 1
      const random = () => (state = state * 48271 % 2147483647) / 2147483647
      const start = [Math.min(width * .94, Math.max(width * .06, x + (random() - .5) * width * .42)), height * (.06 + random() * .16)]
      const path = crooked(start, [x, y], Math.hypot(x - start[0], y - start[1]) * .24, random)
      const twigs = [.25, .42, .6].map(at => {
        const root = path[Math.floor(path.length * (at + random() * .1))], side = random() < .5 ? -1 : 1
        return crooked(root, [root[0] + side * (50 + random() * 130), root[1] + 60 + random() * 110], 40, random)
      })
      const middle = path[Math.floor(path.length * .4)]
      bolts.push({ at: performance.now(), color, path, twigs, from: [start[0] / width, 1 - start[1] / height], mid: [middle[0] / width, 1 - middle[1] / height] })
    },
    destroy() { this.stop(); gl.getExtension('WEBGL_lose_context')?.loseContext() },
  }
}
