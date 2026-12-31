// Two more runners. They go in loops around what's theirs, and gladly over what's yours.
function think(r) {
  const own = blocks.filter(b => b.owner === r), b = own[Math.floor(chance(0, own.length))] || blocks[Math.floor(chance(0, blocks.length))]
  const w = Math.round(chance(1.6, 3.4)) * (chance() < .5 ? -1 : 1), h = Math.round(chance(1.6, 3.4)) * (chance() < .5 ? -1 : 1), [x, y] = [b.x, b.y]
  go(r, x, y); go(r, x + w, y); go(r, x + w, y + h); go(r, x, y + h); go(r, x, y)
}
for (const [name, color, x, y] of [['Кира', [255, 84, 160], 4, 5], ['Макс', [255, 176, 60], 12, 5]]) Object.assign(runner(name, color, x, y), { think, speed: 2.7 })
