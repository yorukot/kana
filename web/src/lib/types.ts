// Mirrors the JSON produced by internal/review and internal/httpserver.

export type Track = 'hiragana' | 'katakana' | 'listening'
export type Mode = 'mixed' | Track
export type CardState = 'new' | 'learning' | 'review' | 'relearning'
export type Status = 'new' | 'fresh' | 'due' | 'strong'
export type Ease = 'hard' | 'good' | 'easy'
export type Outcome = 'applied' | 'rebased' | 'superseded' | 'rejected'

export const TRACKS: readonly Track[] = ['hiragana', 'katakana', 'listening']
export const MODES: readonly Mode[] = ['mixed', ...TRACKS]

export interface Card {
  id: string
  track: Track
  kanaId: string
  status: Status
  slippery: boolean
  state: CardState
  recall: number | null
  stability: number
  difficulty: number
  remainingSteps: number
  reviews: number
  successes: number
  lapses: number
  lastReviewAt: string | null
  dueAt: string | null
  version: number
}

export interface Plan {
  due: number
  new: number
  newHeld: number
  newBeyondLimit: number
  estimateSeconds: number
}

export interface Queue {
  mode: Mode
  generatedAt: string
  cards: Card[]
  plan: Plan
}

export interface DayCount {
  date: string
  count: number
}

export interface Cell {
  kanaId: string
  status: Status
  recall: number | null
}

export interface TrackInfo {
  total: number
  introduced: number
  strong: number
  cells: Cell[]
}

export interface Dashboard {
  generatedAt: string
  date: string
  phase: 'fresh' | 'ready' | 'resting' | 'complete' | 'mastered'
  plans: Record<Mode, Plan>
  tracks: Record<Track, TrackInfo>
  reviewedToday: number
  correctToday: number
  nextDue: DayCount | null
  upcoming: DayCount[]
}

export interface Curve {
  decay: number
  factor: number
  retention: number
}

export interface Reference {
  generatedAt: string
  cards: Card[]
  curve: Curve
}

export interface HistoryEntry {
  cardId: string
  reviewedAt: string
  correct: boolean
  rating: 'again' | Ease
  answer: string
  answeredKana: string | null
  responseMs: number | null
  outcome: Outcome
  scheduledDays: number
}

export interface CharacterDetail {
  cards: Card[]
  history: HistoryEntry[]
  curve: Curve
}

export interface TrackResult {
  reviews: number
  correct: number
}

export interface Stats {
  generatedAt: string
  days: number
  timezone: string
  observed: TrackResult & { medianResponseMs: number | null; tracks: Partial<Record<Track, TrackResult>> }
  activity: (TrackResult & { date: string })[]
  workload: DayCount[]
  confusions: { track: Track; kanaId: string; answeredKanaId: string; count: number }[]
  memory: {
    introduced: number
    total: number
    strong: number
    averageRecall: number | null
    curve: Curve
    cards: Card[]
  }
}

export interface Settings {
  newPerDay: number
  newListeningPerDay: number
  sessionSize: number
  desiredRetention: number
  newOrder: 'hiragana-first' | 'paired'
  defaultMode: Mode
  timezone: string
  autoAdvance: boolean
  autoPlay: boolean
  voice: 'clear' | 'archive'
  kanaFont: 'textbook' | 'gothic' | 'mincho'
  theme: 'system' | 'light' | 'dark'
}

/** One answer, as sent to the server. The server judges and schedules it. */
export interface ReviewEvent {
  id: string
  cardId: string
  baseVersion: number
  answer: string
  ease?: Ease
  responseMs: number | null
  reviewedAt: string
}

export interface ReviewResult {
  id: string
  outcome: Outcome
  duplicate: boolean
  correct: boolean
  reason?: string
  card: Card | null
}
