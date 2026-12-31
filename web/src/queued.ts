import type { App, OpenChat } from "./app.ts"
import { bytesOf, download } from "./net/files.ts"
import { CallError } from "./net/link.ts"
import { type Enclosed, pictureOf } from "./model/enclosed.ts"
import { engineTitle, type Item } from "./model/items.ts"
import { said, tr } from "./model/language.ts"
import { filePath, imagePath } from "./model/paths.ts"

// A message its agent hasn't read yet comes back: into the box, to be changed, or not at all (docs/chat-ui.md, Take back).

/** The computer says of which it can be done. A secret can't be had back, so such a message can only be dropped. */
export const canTakeBack = (it: Item) => !!it.takeable && it.state === "queued"
export const canChange = (it: Item) => canTakeBack(it) && !it.secrets?.length

const going = new Set<string>()
export const comesBack = (it: Item) => going.has(it.id)

export async function takeBack(app: App, open: OpenChat, it: Item, change: boolean) {
  const m = open.model
  if (!(change ? canChange(it) : canTakeBack(it)) || going.has(it.id)) return
  going.add(it.id); m.changed()
  try {
    // What's attached comes first: once the message is gone nothing of it may be missing
    const with_ = change ? await enclosedOf(app, m.id, it) : []
    // Until the computer says yes or no: with the connection gone in between it may have done it, and the words would be nowhere. Asked again it says the same
    for (;;) try { await open.post("takeback", { item: it.id }); break } catch (e) { if (!(e instanceof CallError && e.lost)) throw e; await new Promise(r => setTimeout(r, 2000)) }
    if (change) { app.enclosed.putBack(m.id, with_); app.drafts.putBack(m.id, it.text ?? "") }
    m.remove(it.id)
  } catch (e) {
    const agent = engineTitle(m.meta.engine)
    app.tell(e instanceof CallError && e.code === "already_read" ? tr(`${agent} has read it already, it can't be taken back`, `${agent} уже видит это сообщение, забрать нельзя`)
      : e instanceof CallError && !e.lost ? said(e.message) : tr("What's attached couldn't be fetched. The message stays in the queue", "Не удалось получить вложения. Сообщение осталось в очереди"))
  } finally { going.delete(it.id); m.changed() }
}

async function enclosedOf(app: App, chat: string, it: Item): Promise<Enclosed[]> {
  const out: Enclosed[] = []
  for (let n = 0; n < (it.images?.length ?? 0); n++) {
    const b = await app.link.call("GET", imagePath(chat, it.id, n)), type = b.media_type ?? "image/jpeg"
    out.push(await pictureOf(new File([bytesOf(b.data) as BlobPart], n + (type === "image/png" ? ".png" : ".jpg"), { type })))
  }
  for (const f of it.files ?? []) { const got = await download(app.link, filePath(chat, it.id, f.name)); out.push({ id: "back " + it.id + f.name, is: "file", name: f.name, file: new File([got.bytes as BlobPart], f.name) }) }
  return out
}
