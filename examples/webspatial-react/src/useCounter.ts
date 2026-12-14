import { useCallback, useEffect, useRef, useState } from 'react'

type Counter = { name: string; count: number; revision: number }
type Change = (previous: Counter) => Counter
const key = 'spacepro.webspatial.counter'
const noticeKey = key + '.changed'
const empty: Counter = { name: '', count: 0, revision: 0 }

function legacyCounter(): Counter {
  try {
    const data = JSON.parse(localStorage.getItem(key) || 'null')
    if (data && typeof data.name === 'string' && Number.isSafeInteger(data.count) && data.count >= 0) {
      return { name: data.name, count: data.count, revision: 0 }
    }
  } catch {
    // Older releases used localStorage, which embedded browsers may disable.
  }
  return empty
}

function openCounter(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(key, 1)
    request.onupgradeneeded = () => request.result.createObjectStore('counter')
    request.onsuccess = () => resolve(request.result)
    request.onerror = () => reject(request.error)
  })
}

// IndexedDB serializes read/write transactions across windows. Read the record and
// apply the action inside the same transaction, including on the first legacy edit.
function transact(db: IDBDatabase, change?: Change): Promise<Counter> {
  return new Promise((resolve, reject) => {
    const transaction = db.transaction('counter', change ? 'readwrite' : 'readonly')
    const store = transaction.objectStore('counter')
    const get = store.get('current')
    let value: Counter
    get.onsuccess = () => {
      value = get.result ?? legacyCounter()
      if (change) {
        value = { ...change(value), revision: value.revision + 1 }
        try {
          store.put(value, 'current')
        } catch {
          transaction.abort()
        }
      }
    }
    transaction.oncomplete = () => resolve(value)
    transaction.onabort = () => reject(transaction.error || Error('Counter transaction aborted'))
  })
}

export function useCounter() {
  const [counter, setCounter] = useState(legacyCounter)
  const [mode, setMode] = useState<'loading' | 'shared' | 'local'>('loading')
  const [writeFailed, setWriteFailed] = useState(false)
  const latest = useRef(counter)
  const database = useRef<IDBDatabase>()
  const channel = useRef<BroadcastChannel>()

  const receive = useCallback((next: Counter) => {
    if (next.revision < latest.current.revision) return
    latest.current = next
    setCounter(next)
  }, [])

  useEffect(() => {
    let closed = false
    let db: IDBDatabase | undefined
    let notices: BroadcastChannel | undefined
    let timer: number | undefined

    async function refresh() {
      if (!db || closed) return
      try {
        const current = await transact(db)
        if (!closed && db) receive(current)
      } catch {
        // Another window may be closing or replacing the database.
      }
    }
    function storageNotice(event: StorageEvent) {
      if (event.key === noticeKey) void refresh()
    }

    async function connect() {
      try {
        db = await openCounter()
        if (closed) { db.close(); return }
        // Subscribe before reading so a commit during initialization is observed.
        try {
          notices = new BroadcastChannel(key)
          notices.onmessage = refresh
          channel.current = notices
        } catch {
          // Some WebViews have IndexedDB but no cross-window notification API.
          timer = window.setInterval(() => { if (!document.hidden) void refresh() }, 1000)
        }
        const current = await transact(db)
        if (closed) return
        database.current = db
        receive(current)
        setMode('shared')
      } catch {
        if (closed) return
        db?.close()
        db = undefined
        notices?.close()
        channel.current = undefined
        clearInterval(timer)
        setMode('local')
      }
    }
    void connect()
    window.addEventListener('focus', refresh)
    window.addEventListener('storage', storageNotice)
    document.addEventListener('visibilitychange', refresh)
    return () => {
      closed = true
      database.current = undefined
      channel.current = undefined
      db?.close()
      notices?.close()
      clearInterval(timer)
      window.removeEventListener('focus', refresh)
      window.removeEventListener('storage', storageNotice)
      document.removeEventListener('visibilitychange', refresh)
    }
  }, [receive])

  async function changeCounter(change: Change): Promise<boolean> {
    if (mode === 'loading') return false
    const db = database.current
    if (db) {
      let next: Counter
      try {
        next = await transact(db, change)
      } catch {
        setWriteFailed(true)
        return false
      }
      receive(next)
      try {
        if (channel.current) channel.current.postMessage('changed')
        else localStorage.setItem(noticeKey, String(next.revision))
      } catch {
        // The write already committed. Readers also refresh when returning to a window.
      }
    } else {
      receive({ ...change(latest.current), revision: latest.current.revision + 1 })
    }
    setWriteFailed(false)
    return true
  }

  return { counter, mode, writeFailed, changeCounter }
}
