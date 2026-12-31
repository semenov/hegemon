import { createRoot } from "react-dom/client"
import { App } from "./app.ts"
import { startLanguage, tongue } from "./model/language.ts"
import { door, takeTicket } from "./net/door.ts"
import "./style.css"
import "./files.css"
import { Root } from "./views/root.tsx"

// The way to the computer is chosen here and nowhere else (net/wire.ts)
takeTicket()
await startLanguage()
document.documentElement.lang = tongue
const app = new App(door)
app.start()
createRoot(document.getElementById("root")!).render(<Root app={app} />)
