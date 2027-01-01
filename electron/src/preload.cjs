// All that the page gets beyond a browser's own (web/src/shell.ts). It has neither Node nor Electron: only these two words go out, and three come in.
const { contextBridge, ipcRenderer } = require("electron")

contextBridge.exposeInMainWorld("lunokodShell", { menu: words => ipcRenderer.send("menu", words), front: () => ipcRenderer.send("front") })

ipcRenderer.on("go", (_, to) => { location.hash = to })
// A press in the menu is the same key for the page (web/src/views/keys.tsx)
ipcRenderer.on("press", (_, code) => document.dispatchEvent(new KeyboardEvent("keydown", { code, key: "", metaKey: process.platform === "darwin", ctrlKey: process.platform !== "darwin", bubbles: true, cancelable: true })))
ipcRenderer.on("awake", () => dispatchEvent(new Event("online")))
