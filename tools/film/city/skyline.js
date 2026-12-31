// The city stands up: towers with lit windows, a moon over them. A captured block grows and takes its owner's color.
for (const b of blocks) {
  const middle = 1 - Math.hypot(b.x + .5 - N / 2, b.y + .5 - N / 2) / N, two = chance() < .72
  b.towers = b.park ? [] : (two ? [[0, 0], [1, 0], [0, 1], [1, 1]] : [[0, 0]]).map(([i, j]) => {
    const s = two ? .5 : 1, inset = chance(.03, .08), from = ROAD * .9, all = 1 - from * 2
    return { x: b.x + from + i * s * all + inset, y: b.y + from + j * s * all + inset, w: s * all - inset * 2, high: chance(.25, .7) + middle * middle * chance(.3, 1.9), lit: chance() }
  })
}
const grow = t => t >= 1 ? 1 : 1 + 2.4 * Math.pow(t - 1, 3) + 1.4 * Math.pow(t - 1, 2)

parts.building = b => {
  const own = !!b.owner, t = taken(b), c = paint(b)
  for (const w of [...b.towers].sort((p, q) => to(q.x, q.y)[2] - to(p.x, p.y)[2])) {
    const z = w.high * (own ? .42 + .75 * grow(clamp((now - b.at) / .7)) : .42), x = w.x, y = w.y, s = w.w
    const low = [to(x, y), to(x + s, y), to(x + s, y + s), to(x, y + s)]
    if (low.some(p => p[2] < 1.6)) continue
    const up = [to(x, y, z), to(x + s, y, z), to(x + s, y + s, z), to(x, y + s, z)], f = fog(low[0][2])
    for (const [i, j, shade] of [[1, 2, .30], [2, 3, .48], [3, 0, .30], [0, 1, .2]]) {
      if ((low[j][0] - low[i][0]) * (up[i][1] - low[i][1]) - (low[j][1] - low[i][1]) * (up[i][0] - low[i][0]) >= 0) continue // it's turned away
      shape([low[i], low[j], up[j], up[i]], rgb(mix(own ? mix(DARK, c, shade) : mix(DARK, [70, 72, 120], shade * .55), FOG, f)))
      const floors = Math.min(9, Math.round(z * 6)), rows = 3
      for (let n = 1; n < floors; n++) for (let m = 0; m < rows; m++) {
        const spark = Math.sin((w.lit * 97 + n * 7.3 + m * 13.7 + i * 5.1) * 12.9898); if (spark < (own ? -.35 : .35)) continue
        const at = (u, v) => { const k = v / floors; return [low[i][0] + (low[j][0] - low[i][0]) * u + (up[i][0] - low[i][0]) * k, low[i][1] + (low[j][1] - low[i][1]) * u + (up[i][1] - low[i][1]) * k] }
        const u = (m + .25) / rows, e = u + .5 / rows
        shape([at(u, n), at(e, n), at(e, n + .42), at(u, n + .42)], rgb(mix(own ? mix(c, [255, 255, 255], .45) : [255, 214, 140], FOG, f), own ? .85 : .5))
      }
    }
    shape(up, rgb(mix(own ? mix(DARK, c, .72) : [44, 46, 74], FOG, f)))
    g.strokeStyle = rgb(mix(own ? mix(c, [255, 255, 255], .35) : [84, 88, 140], FOG, f), own ? 1 : .6); g.lineWidth = own ? 1.8 : 1; g.stroke()
  }
}

const stars = []
for (let i = 0; i < 90; i++) stars.push([chance(), chance(0, .3), chance(.5, 1.5), chance(0, 6)])
sky = () => {
  const s = g.createLinearGradient(0, 0, 0, H * .4), size = Math.min(W, H) * .13, x = W * .76, y = H * .15
  s.addColorStop(0, '#07071a'); s.addColorStop(.6, '#2a1c5c'); s.addColorStop(.82, '#6a2f7a'); s.addColorStop(1, '#07070d'); g.fillStyle = s; g.fillRect(0, 0, W, H * .4)
  g.fillStyle = '#07070d'; g.fillRect(0, H * .4, W, H)
  for (const [a, b, r, k] of stars) { g.fillStyle = `rgba(255,255,255,${.5 + .4 * Math.sin(now * 1.5 + k)})`; g.beginPath(); g.arc(a * W, b * H, r, 0, 7); g.fill() }
  const glow = g.createRadialGradient(x, y, size * .8, x, y, size * 3); glow.addColorStop(0, 'rgba(255,246,224,.35)'); glow.addColorStop(1, 'rgba(255,246,224,0)'); g.fillStyle = glow; g.fillRect(0, 0, W, H * .5)
  g.fillStyle = '#FFF6E0'; g.beginPath(); g.arc(x, y, size, 0, 7); g.fill()
  g.fillStyle = 'rgba(190,170,150,.35)'; for (const [a, b, r] of [[-.35, -.2, .22], [.3, .25, .28], [.1, -.5, .13], [-.25, .45, .16]]) { g.beginPath(); g.arc(x + a * size, y + b * size, r * size, 0, 7); g.fill() }
}
