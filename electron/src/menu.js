import { app, Menu } from "electron"

// The menus. Their words are the page's, in its language (web/src/shell.ts, menuWords), kept for the next start; English until it has told them once.

const ENGLISH = { about: "About Lunokod", settings: "Settings…", hide: "Hide Lunokod", hideOthers: "Hide Others", unhide: "Show all", quit: "Quit Lunokod", file: "File", newProject: "New project", close: "Close the window", edit: "Edit", undo: "Undo typing", redo: "Redo typing",
  cut: "Cut", copy: "Copy", paste: "Paste", selectAll: "Select all", view: "View", find: "Find a project or a chat", findHere: "Search in the chat", actual: "Actual size", larger: "Larger", smaller: "Smaller", full: "Full screen", go: "Go to", back: "Back", forward: "Forward",
  window: "Window", minimize: "Minimize", help: "Help", keys: "Keyboard shortcuts", copyLink: "Copy the link", copyPicture: "Copy the picture" }

export function menu(words, { go, press, trial }) {
  const w = { ...ENGLISH, ...words }, mac = process.platform === "darwin", line = { type: "separator" }
  const settings = { label: w.settings, accelerator: "CmdOrCtrl+,", click: () => go("#/settings") }, quit = { role: "quit", label: w.quit }
  // The page hears a key before the menu does, and what it takes never gets here: a click is then all that's left for `press`
  const key = (label, code, accelerator) => ({ label, accelerator, click: () => press(code) })
  const history = (label, by, accelerator) => ({ label, accelerator, click: (_, win) => { const h = win?.webContents?.navigationHistory; by < 0 ? h?.goBack() : h?.goForward() } })
  return Menu.buildFromTemplate([
    ...(mac ? [{ label: app.name, submenu: [{ role: "about", label: w.about }, line, settings, line, { role: "hide", label: w.hide }, { role: "hideOthers", label: w.hideOthers }, { role: "unhide", label: w.unhide }, line, quit] }] : []),
    { label: w.file, submenu: [{ label: w.newProject, accelerator: "CmdOrCtrl+N", click: () => go("#/new") }, line, { role: "close", label: w.close, accelerator: "CmdOrCtrl+W" }, ...(mac ? [] : [line, settings, quit])] },
    { label: w.edit, submenu: [{ role: "undo", label: w.undo }, { role: "redo", label: w.redo }, line, { role: "cut", label: w.cut }, { role: "copy", label: w.copy }, { role: "paste", label: w.paste }, { role: "selectAll", label: w.selectAll }, line, key(w.find, "KeyK", "CmdOrCtrl+K"), key(w.findHere, "KeyF", "CmdOrCtrl+F")] },
    { label: w.view, submenu: [{ role: "resetZoom", label: w.actual }, { role: "zoomIn", label: w.larger }, { role: "zoomIn", accelerator: "CmdOrCtrl+=", visible: false, acceleratorWorksWhenHidden: true }, { role: "zoomOut", label: w.smaller }, line, { role: "togglefullscreen", label: w.full }, ...(trial ? [line, { role: "reload" }, { role: "toggleDevTools" }] : [])] },
    { label: w.go, submenu: [history(w.back, -1, mac ? "Cmd+[" : "Alt+Left"), history(w.forward, 1, mac ? "Cmd+]" : "Alt+Right")] },
    { role: "windowMenu", label: w.window, submenu: [{ role: "minimize", label: w.minimize }] },
    { role: "help", label: w.help, submenu: [key(w.keys, "Slash", "CmdOrCtrl+/")] },
  ])
}

/** The right button, where the page has no menu of its own; none where there's nothing to do. */
export function pageMenu(p, words, win, clipboard) {
  const w = { ...ENGLISH, ...words }, c = win.webContents, all = []
  for (const s of p.dictionarySuggestions ?? []) all.push({ label: s, click: () => c.replaceMisspelling(s) })
  if (all.length) all.push({ type: "separator" })
  if (p.isEditable) all.push({ role: "cut", label: w.cut, enabled: p.editFlags.canCut }, { role: "copy", label: w.copy, enabled: p.editFlags.canCopy }, { role: "paste", label: w.paste, enabled: p.editFlags.canPaste }, { role: "selectAll", label: w.selectAll })
  else if (p.selectionText.trim()) all.push({ role: "copy", label: w.copy })
  if (/^(https?|mailto):/.test(p.linkURL)) all.push({ label: w.copyLink, click: () => clipboard.writeText(p.linkURL) })
  if (p.mediaType === "image" && p.hasImageContents) all.push({ label: w.copyPicture, click: () => c.copyImageAt(p.x, p.y) })
  return all.length ? Menu.buildFromTemplate(all) : undefined
}
