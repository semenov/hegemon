const q = encodeURIComponent

/** The requests for what an item of a chat has or links to. */
export const itemPath = (chat: string, what: string, item: string) => `/api/chats/${q(chat)}/${what}?item=${q(item)}`
export const imagePath = (chat: string, item: string, n: number) => `${itemPath(chat, "image", item)}&n=${n}`
export const filePath = (chat: string, item: string, src: string) => `${itemPath(chat, "file", item)}&src=${q(src)}`
