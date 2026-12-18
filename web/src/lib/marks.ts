// The red-pen marks a Japanese teacher draws: a maru (circle) for a correct
// answer and a hanamaru (flower circle) for work without a mistake.

/** A circle drawn in one stroke, overlapping a little where it closes. 120×120. */
export const maru = 'M66 7 C30 4 8 29 8 61 C8 93 33 113 62 112 C94 111 113 88 112 58 C111 27 87 6 53 10'

export const batsu = 'M10 11 L50 49 M49 10 L12 50'

/** A spiral inside a ring of petals, as a single path. 200×200. */
export const hanamaru = (() => {
  const point = (angle: number, radius: number) => `${(100 + Math.cos(angle) * radius).toFixed(1)} ${(100 + Math.sin(angle) * radius).toFixed(1)}`
  const turn = Math.PI * 2
  let d = ''
  const steps = 90
  for (let i = 0; i <= steps; i++) {
    const t = i / steps
    d += `${i ? 'L' : 'M'}${point(-0.6 + t * turn * 2.6, 6 + t * 50)} `
  }
  const petals = 9
  const from = -0.6 + turn * 2.6
  d += `L${point(from, 64)} `
  for (let i = 1; i <= petals; i++) {
    const a = from + (i / petals) * turn
    const mid = a - turn / petals / 2
    d += `C${point(mid - 0.34, 104)} ${point(mid + 0.34, 104)} ${point(a, 64)} `
  }
  return d
})()
