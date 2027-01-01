const q = encodeURIComponent

/** The requests for what an item of a chat has or links to. */
export const itemPath = (chat: string, what: string, item: string) => `/api/chats/${q(chat)}/${what}?item=${q(item)}`
export const imagePath = (chat: string, item: string, n: number) => `${itemPath(chat, "image", item)}&n=${n}`
/** As the chat shows it, sharp on any screen; the whole one is for when it's opened. */
export const smallImagePath = (chat: string, item: string, n: number) => imagePath(chat, item, n) + "&small=1"
export const filePath = (chat: string, item: string, src: string) => `${itemPath(chat, "file", item)}&src=${q(src)}`
