export const plural = (n: number, one: string, many = `${one}s`) => `${n} ${n === 1 ? one : many}`

export const percent = (part: number) => `${Math.round(part * 100)}%`

/** "about 6 min", rounded the way a person would say it. */
export function duration(seconds: number): string {
  if (seconds < 60) return 'under a minute'
  const minutes = Math.round(seconds / 60)
  if (minutes < 60) return `about ${plural(minutes, 'minute')}`
  return `about ${plural(Math.round(minutes / 6) / 10, 'hour')}`
}

/** Parses a YYYY-MM-DD calendar date without timezone surprises. */
export function calendarDate(date: string): Date {
  const [y, m, d] = date.split('-').map(Number) as [number, number, number]
  return new Date(y, m - 1, d)
}

export const weekday = (date: string) => calendarDate(date).toLocaleDateString('en', { weekday: 'short' })
export const shortDate = (date: string) => calendarDate(date).toLocaleDateString('en', { month: 'short', day: 'numeric' })

/** "tomorrow", "on Friday" or "on Mar 14", relative to today's date string. */
export function dayPhrase(date: string, today: string): string {
  const days = Math.round((calendarDate(date).getTime() - calendarDate(today).getTime()) / 86_400_000)
  if (days <= 0) return 'today'
  if (days === 1) return 'tomorrow'
  if (days < 7) return `on ${calendarDate(date).toLocaleDateString('en', { weekday: 'long' })}`
  return `on ${shortDate(date)}`
}

const relative = new Intl.RelativeTimeFormat('en', { numeric: 'auto' })

/** "3 days ago" or "in 2 weeks". */
export function ago(iso: string, now = Date.now()): string {
  const minutes = (new Date(iso).getTime() - now) / 60_000
  const size = Math.abs(minutes)
  if (size < 1) return 'just now'
  if (size < 60) return relative.format(Math.round(minutes), 'minute')
  if (size < 60 * 24) return relative.format(Math.round(minutes / 60), 'hour')
  if (size < 60 * 24 * 14) return relative.format(Math.round(minutes / 1440), 'day')
  if (size < 60 * 24 * 60) return relative.format(Math.round(minutes / 10_080), 'week')
  return relative.format(Math.round(minutes / 43_800), 'month')
}

export const fullDate = (iso: string) =>
  new Date(iso).toLocaleString('en', { dateStyle: 'medium', timeStyle: 'short' })

export const seconds = (ms: number) => `${(ms / 1000).toFixed(1)} s`
