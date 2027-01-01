// Lunokod's window on Electron (docs/electron-app.md): node electron/build.mjs [--trial ws://127.0.0.1:<port>] [folder]
// Builds the browser's page out of web/, puts it into Electron, closes what isn't needed there and signs. Prints where the app is.
// A trial goes to a scratch relay, keeps its things in LUNOKOD_ELECTRON and can be looked into (--remote-debugging-port the page, --inspect the main process).
import { flipFuses, FuseV1Options, FuseVersion } from "@electron/fuses"
import { sign } from "@electron/osx-sign"
import { packager } from "@electron/packager"
import { execFileSync } from "node:child_process"
import { cpSync, existsSync, mkdirSync, mkdtempSync, readdirSync, readFileSync, renameSync, rmSync, writeFileSync } from "node:fs"
import { createRequire } from "node:module"
import path from "node:path"

const here = import.meta.dirname, root = path.dirname(here), args = process.argv.slice(2), trial = args[0] === "--trial" ? args.splice(0, 2)[1] : undefined
if (trial && !/^ws:\/\/127\.0\.0\.1:\d+$/.test(trial)) throw new Error("a trial's relay is ws://127.0.0.1:<port>")
const out = path.resolve(args[0] ?? path.join(here, "build")), relay = trial ?? "wss://lunokod.semenov.ai"
const own = JSON.parse(readFileSync(path.join(here, "package.json"), "utf8")), electron = own.devDependencies.electron
const sh = (what, a, env) => execFileSync(what, a, { cwd: root, stdio: ["ignore", "pipe", "inherit"], env: { ...process.env, ...env }, encoding: "utf8" })
const step = s => console.error(s)

mkdirSync(out, { recursive: true })
const work = mkdtempSync(path.join(out, ".work-"))
process.on("exit", () => rmSync(work, { recursive: true, force: true }))

step("1/4 the page, out of web/")
const inside = path.join(work, "app")
sh("tools/web-host.sh", [path.join(work, "host")], { VITE_RELAY: relay, VITE_VERSION: own.version })
mkdirSync(inside)
cpSync(path.join(work, "host/site"), path.join(inside, "page"), { recursive: true })
cpSync(path.join(here, "src"), path.join(inside, "src"), { recursive: true })
// The very headers the page has at its address
const headers = Object.fromEntries([...readFileSync(path.join(root, "web/host/nginx.conf"), "utf8").matchAll(/^ {4}add_header (\S+) "(.*)" always;$/gm)].map(m => [m[1], m[2]]))
delete headers["Strict-Transport-Security"]
const real = "wss://lunokod.semenov.ai https://lunokod.semenov.ai"
if (!headers["Content-Security-Policy"]?.includes(real)) throw new Error("the policy in web/host/nginx.conf reads otherwise now")
headers["Content-Security-Policy"] = headers["Content-Security-Policy"].replace(real, `${relay} ${relay.replace(/^ws/, "http")}`)
writeFileSync(path.join(inside, "headers.json"), JSON.stringify(headers))
writeFileSync(path.join(inside, "made.json"), JSON.stringify({ relay, trial: !!trial }))
writeFileSync(path.join(inside, "package.json"), JSON.stringify({ name: own.name, productName: own.productName, version: own.version, main: own.main, type: "module" }))

step("2/4 Electron " + electron)
const icon = path.join(work, "icon.icns")
sh("swift", ["tools/marked-icon.swift", "android/desktop/package/icon.png", "E", icon])
const sums = JSON.parse(readFileSync(path.join(path.dirname(createRequire(import.meta.url).resolve("electron/package.json")), "checksums.json"), "utf8"))
const [made] = await packager({
  dir: inside, out: work, name: own.productName, electronVersion: electron, platform: "darwin", arch: "arm64", asar: true, prune: false, quiet: true, overwrite: true, icon,
  download: { checksums: sums },
  appBundleId: "app.lunokod.electron", appCategoryType: "public.app-category.developer-tools", appCopyright: "",
  extendInfo: { NSMicrophoneUsageDescription: "Dictate messages. Your voice turns into text." },
})
const app = path.join(made, own.productName + ".app"), resources = path.join(app, "Contents/Resources")

step("3/4 what isn't needed goes")
const TONGUES = ["en", "ru", "de", "fr", "es", "pt_BR", "ja", "ko"]
for (const d of [resources, path.join(app, "Contents/Frameworks/Electron Framework.framework/Versions/A/Resources")]) for (const f of readdirSync(d)) if (f.endsWith(".lproj") && !TONGUES.includes(f.slice(0, -6))) rmSync(path.join(d, f), { recursive: true })
// Why it wants the microphone, in every language: the iPhone's own words
for (const t of TONGUES) {
  const words = readFileSync(path.join(root, `ios/Lunokod/${t.replace("_", "-")}.lproj/InfoPlist.strings`), "utf8").split("\n").find(l => l.startsWith('"NSMicrophoneUsageDescription"'))
  if (!words) throw new Error(`no words about the microphone in ${t}`)
  mkdirSync(path.join(resources, t + ".lproj"), { recursive: true }); writeFileSync(path.join(resources, t + ".lproj/InfoPlist.strings"), words + "\n")
}
for (const k of ["NSCameraUsageDescription", "NSBluetoothAlwaysUsageDescription", "NSBluetoothPeripheralUsageDescription", "NSAudioCaptureUsageDescription"]) try { execFileSync("plutil", ["-remove", k, path.join(app, "Contents/Info.plist")], { stdio: "ignore" }) } catch { /* it isn't there */ }
// Electron's license and those of all Chromium carries go with it
for (const f of ["LICENSE", "LICENSES.chromium.html"]) if (existsSync(path.join(made, f))) cpSync(path.join(made, f), path.join(resources, f === "LICENSE" ? "LICENSE.electron.txt" : f)); else throw new Error("Electron came without " + f)
cpSync(path.join(root, "LICENSE"), path.join(resources, "LICENSE.txt")); cpSync(path.join(root, "NOTICE"), path.join(resources, "NOTICE.txt"))
// Without these the program would be a Node for anybody: run with a variable it would do what it's told, in our name and with our leave for the microphone
await flipFuses(app, {
  version: FuseVersion.V1, strictlyRequireAllFuses: true,
  [FuseV1Options.RunAsNode]: false, [FuseV1Options.EnableCookieEncryption]: false /* there are no cookies, and the keychain would ask */, [FuseV1Options.EnableNodeOptionsEnvironmentVariable]: false, [FuseV1Options.EnableNodeCliInspectArguments]: !!trial,
  [FuseV1Options.EnableEmbeddedAsarIntegrityValidation]: true, [FuseV1Options.OnlyLoadAppFromAsar]: true, [FuseV1Options.LoadBrowserProcessSpecificV8Snapshot]: false, [FuseV1Options.GrantFileProtocolExtraPrivileges]: false, [FuseV1Options.WasmTrapHandlers]: true,
})

step("4/4 signing")
// For this Mac alone, as the lunokod command (tools/sign.sh); what others get needs Developer ID and notarizing (docs/electron-app.md, For others)
const identity = /^\s*\d+\) ([0-9A-F]{40}) "Apple Development/m.exec(execFileSync("security", ["find-identity", "-v", "-p", "codesigning"], { encoding: "utf8" }))?.[1]
if (!identity) throw new Error("no Apple Development certificate in the keychain")
await sign({ app, identity, identityValidation: false, platform: "darwin", type: "development", preAutoEntitlements: false, provisioningProfile: undefined, preEmbedProvisioningProfile: false, optionsForFile: () => ({ hardenedRuntime: true, entitlements: path.join(here, "package/entitlements.plist"), timestamp: "none" }) })
execFileSync("codesign", ["--verify", "--deep", "--strict", app], { stdio: "inherit" })
const end = path.join(out, own.productName + ".app")
rmSync(end, { recursive: true, force: true }); renameSync(app, end)
console.log(end)
