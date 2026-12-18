import type { SessionData } from './session'
import { MODES, type Mode, type Queue, type ReviewEvent } from './types'

// Two IndexedDB stores:
//   outbox  answers not yet confirmed by the server, in the order given
//   kv      downloaded data, so the app works offline
// Everything here is private and is removed by clear() on logout.

export interface OutboxEntry {
  seq?: number
  event: ReviewEvent
  /** Set when the server refused the event, so it is not retried forever. */
  rejected?: string
}

let connection: Promise<IDBDatabase> | undefined

function open(): Promise<IDBDatabase> {
  connection ??= new Promise<IDBDatabase>((resolve, reject) => {
    const req = indexedDB.open('kana', 1)
    req.onupgradeneeded = () => {
      req.result.createObjectStore('outbox', { keyPath: 'seq', autoIncrement: true }).createIndex('id', 'event.id', { unique: true })
      req.result.createObjectStore('kv')
    }
    req.onsuccess = () => {
      // Let other tabs upgrade or delete the database, and recover if the
      // browser closes it.
      req.result.onversionchange = () => req.result.close()
      req.result.onclose = () => (connection = undefined)
      resolve(req.result)
    }
    req.onerror = () => reject(req.error)
  })
  connection.catch(() => (connection = undefined))
  return connection
}

/** Runs one transaction and resolves once it is safely committed. */
async function run<T>(store: 'outbox' | 'kv', mode: IDBTransactionMode, fn: (s: IDBObjectStore) => IDBRequest<T> | void): Promise<T> {
  const db = await open()
  return new Promise((resolve, reject) => {
    const tx = db.transaction(store, mode, { durability: 'strict' })
    const req = fn(tx.objectStore(store))
    tx.oncomplete = () => resolve(req?.result as T)
    tx.onerror = tx.onabort = () => reject(tx.error)
  })
}

// Some privacy modes forbid IndexedDB. Practice then still works from memory,
// and the interface says that answers do not survive closing the page.
const memory = { outbox: new Map<number, OutboxEntry>(), kv: new Map<string, unknown>(), seq: 0 }
let persistent: Promise<boolean> | undefined
export const isPersistent = () => (persistent ??= open().then(() => true, () => false))

export const outbox = {
  async put(entry: OutboxEntry): Promise<void> {
    if (await isPersistent()) await run('outbox', 'readwrite', (s) => s.put(entry))
    else memory.outbox.set(entry.seq!, entry)
  },
  async all(): Promise<OutboxEntry[]> {
    if (await isPersistent()) return run<OutboxEntry[]>('outbox', 'readonly', (s) => s.getAll())
    return [...memory.outbox.values()]
  },
  async remove(seqs: number[]): Promise<void> {
    for (const seq of seqs) memory.outbox.delete(seq)
    if (!(await isPersistent())) return
    await run<void>('outbox', 'readwrite', (s) => {
      for (const seq of seqs) s.delete(seq)
    })
  },
}

export const kv = {
  async get<T>(key: string): Promise<T | undefined> {
    if (await isPersistent()) return run<T | undefined>('kv', 'readonly', (s) => s.get(key))
    return memory.kv.get(key) as T | undefined
  },
  async set(key: string, value: unknown): Promise<void> {
    if (await isPersistent()) await run('kv', 'readwrite', (s) => s.put(value, key))
    else memory.kv.set(key, value)
  },
  async delete(key: string): Promise<void> {
    if (await isPersistent()) await run<undefined>('kv', 'readwrite', (s) => s.delete(key))
    else memory.kv.delete(key)
  },
}

export const SESSION = 'session'
export const packKey = (mode: Mode) => `pack:${mode}`

/**
 * Stores an answer together with the session as it stands after it, and takes
 * the card out of the downloaded sessions. It is one transaction: if the page
 * closes halfway, nothing is stored and the question is simply asked again.
 */
export async function storeAnswer(event: ReviewEvent, session?: SessionData): Promise<void> {
  const without = (pack: Queue): Queue => ({ ...pack, cards: pack.cards.filter((c) => c.id !== event.cardId) })
  if (!(await isPersistent())) {
    memory.outbox.set(++memory.seq, { seq: memory.seq, event })
    if (session) memory.kv.set(SESSION, session)
    for (const key of MODES.map(packKey)) if (memory.kv.has(key)) memory.kv.set(key, without(memory.kv.get(key) as Queue))
    return
  }
  const db = await open()
  await new Promise<void>((resolve, reject) => {
    const tx = db.transaction(['outbox', 'kv'], 'readwrite', { durability: 'strict' })
    tx.oncomplete = () => resolve()
    tx.onerror = tx.onabort = () => reject(tx.error)
    tx.objectStore('outbox').add({ event } satisfies OutboxEntry)
    const kv = tx.objectStore('kv')
    if (session) kv.put(session, SESSION)
    for (const key of MODES.map(packKey)) {
      const read: IDBRequest<Queue | undefined> = kv.get(key)
      read.onsuccess = () => read.result && kv.put(without(read.result), key)
    }
  })
}

/** Deletes all private data on this device. */
export async function clear(): Promise<void> {
  memory.outbox.clear()
  memory.kv.clear()
  if (!(await isPersistent())) return
  await run<undefined>('outbox', 'readwrite', (s) => s.clear())
  await run<undefined>('kv', 'readwrite', (s) => s.clear())
}
