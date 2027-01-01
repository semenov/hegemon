import { tr } from "./model/language.ts"

// The page inside an app of its own, a window of Electron (electron/, docs/electron-app.md): the same page as at web.lunokod.app, carried by the app itself.
// What a browser gives to no page comes through here, and it's all there is: the window's menu in the page's language, and the window brought to the front.

export type Shell = { menu(words: Record<string, string>): void; front(): void }

/** Undefined in a browser. */
export const shell = (globalThis as { lunokodShell?: Shell }).lunokodShell

/** What electron/src/menu.js puts into the menu, by its names there. Told once the page has its language. */
export const menuWords = (): Record<string, string> => ({
  about: tr("About Lunokod", "О Lunokod"), settings: tr("Settings…", "Настройки…"), hide: tr("Hide Lunokod", "Скрыть Lunokod"), hideOthers: tr("Hide Others", "Скрыть остальные"), unhide: tr("Show all", "Показать все"), quit: tr("Quit Lunokod", "Выйти из Lunokod"),
  file: tr("File", "Файл"), newProject: tr("New project", "Новый проект"), close: tr("Close the window", "Закрыть окно"),
  edit: tr("Edit", "Правка"), undo: tr("Undo typing", "Отменить ввод"), redo: tr("Redo typing", "Повторить ввод"), cut: tr("Cut", "Вырезать"), copy: tr("Copy", "Копировать"), paste: tr("Paste", "Вставить"), selectAll: tr("Select all", "Выделить всё"),
  view: tr("View", "Вид"), find: tr("Find a project or a chat", "Найти проект или чат"), findHere: tr("Search in the chat", "Поиск по чату"), actual: tr("Actual size", "Обычный размер"), larger: tr("Larger", "Крупнее"), smaller: tr("Smaller", "Мельче"), full: tr("Full screen", "Во весь экран"),
  go: tr("Go to", "Переход"), back: tr("Back", "Назад"), forward: tr("Forward", "Вперёд"),
  window: tr("Window", "Окно"), minimize: tr("Minimize", "Свернуть"), help: tr("Help", "Справка"), keys: tr("Keyboard shortcuts", "Сочетания клавиш"),
  copyLink: tr("Copy the link", "Скопировать ссылку"), copyPicture: tr("Copy the picture", "Скопировать картинку"),
})
