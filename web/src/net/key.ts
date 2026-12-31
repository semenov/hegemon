// The browser's key. It's made here and can't be taken out: a script could sign with it while the page is open, and never carry it away. The server
// knows the browser by its public half (backend/web.go). Kept by IndexedDB, which can hold a key as it is, unlike localStorage.

const store = "keys", name = "me"

function open(): Promise<IDBDatabase> {
  return new Promise((ok, no) => {
    const r = indexedDB.open("lunokod", 1)
    r.onupgradeneeded = () => r.result.createObjectStore(store)
    r.onsuccess = () => ok(r.result)
    r.onerror = () => no(r.error)
  })
}

function asked<T>(r: IDBRequest<T>): Promise<T> {
  return new Promise((ok, no) => { r.onsuccess = () => ok(r.result); r.onerror = () => no(r.error) })
}

async function find(): Promise<CryptoKeyPair> {
  const db = await open()
  try {
    const had = await asked(db.transaction(store).objectStore(store).get(name))
    if (had) return had
    const made = await crypto.subtle.generateKey({ name: "ECDSA", namedCurve: "P-256" }, false, ["sign", "verify"]) as CryptoKeyPair
    const t = db.transaction(store, "readwrite")
    // Another tab may have made one meanwhile: the first stays
    const now = await asked(t.objectStore(store).get(name))
    if (now) return now
    await asked(t.objectStore(store).put(made, name))
    return made
  } finally { db.close() }
}

let mine: Promise<CryptoKeyPair> | undefined
export function myKey(): Promise<CryptoKeyPair> {
  mine ??= find().catch(e => { mine = undefined; throw e })
  return mine
}

export function base64(bytes: ArrayBuffer | Uint8Array): string {
  let s = ""
  for (const b of new Uint8Array(bytes)) s += String.fromCharCode(b)
  return btoa(s)
}
