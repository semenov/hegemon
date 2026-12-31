#!/usr/bin/env python3
"""The app as TestFlight takes it: archives the Release build for iPhone and iPad and looks whether all that App Store Connect asks for is in it.
Sends nothing and changes nothing at Apple; sending is a step of its own, with the user's yes (docs/release.md, For TestFlight).

    tools/archive.py                    builds ios/build/archive/Hegemon.xcarchive (the one before goes), then checks it
    tools/archive.py --check <archive>  only checks one that's there

A check for each thing that fails an upload: the build's number, the same in the app and its extensions; the privacy manifests against what each program
really calls; the answer on encryption; the icon without transparency; the devices, texts and symbols. Exit code 1 if anything is wrong.
"""
import datetime, json, os, plistlib, re, subprocess, sys
from pathlib import Path

IOS = Path(__file__).resolve().parent.parent / "ios"
ARCHIVE = IOS / "build/archive/Hegemon.xcarchive"
EXTENSIONS = {"HegemonNotify", "HegemonShare", "HegemonWidget"}

# Apple's "required reason API": the category, and by what a program that uses it is known: a symbol it takes from the system, or the name of a method it calls.
SYMBOLS = {
    "UserDefaults": r"_OBJC_CLASS_\$_NSUserDefaults$|^_\$s7SwiftUI10AppStorage",
    "SystemBootTime": r"^_mach_absolute_time$",
    "DiskSpace": r"^_NSURLVolume(Available|Total)Capacity|^_NSFileSystem(Free)?Size$|^_f?statv?fs(\$|$)|URLResourceValuesV\d+volume(Available|Total)Capacity",
    "FileTimestamp": r"^_NSURL(Creation|ContentModification)DateKey$|^_NSFile(Creation|Modification)Date$|^_[fl]?stat(at)?(\$|$)|^_f?getattrlist(at|bulk)?$"
                     r"|URLResourceValuesV\d+(creation|contentModification)Date",
}
METHODS = {
    "UserDefaults": r"^standardUserDefaults$",
    "SystemBootTime": r"^systemUptime$",
    "DiskSpace": r"^NSURLVolume(Available|Total)Capacity",
    "FileTimestamp": r"^(fileCreationDate|fileModificationDate)$",
    "ActiveKeyboards": r"^activeInputModes$",
}
TEXTS = ["NSCameraUsageDescription", "NSMicrophoneUsageDescription", "NSPhotoLibraryUsageDescription", "NSPhotoLibraryAddUsageDescription", "NSLocalNetworkUsageDescription"]

wrong = 0


def ok(what, good, more=""):
    global wrong
    wrong += not good
    print(("ok    " if good else "WRONG ") + what + (f": {more}" if more else ""), flush=True)


def out(*cmd):
    return subprocess.run([str(c) for c in cmd], capture_output=True, text=True, check=True).stdout


def plist(path):
    return plistlib.loads(path.read_bytes()) if path.exists() else {}


def calls(program):
    """The categories a program uses."""
    symbols = [l.split()[-1] for l in out("nm", "-u", program).splitlines() if l.strip()]
    methods = out("strings", "-a", program).splitlines()
    return {c for c, r in SYMBOLS.items() if any(re.search(r, s) for s in symbols)} | {c for c, r in METHODS.items() if any(re.search(r, m) for m in methods)}


def number():
    """Of the time, UTC, so it grows by itself, from whatever copy or branch it's built: 20261231.1405."""
    now = datetime.datetime.now(datetime.timezone.utc)
    return f"{now:%Y%m%d}.{now.hour * 100 + now.minute}"


def build():
    n = number()
    ARCHIVE.parent.mkdir(parents=True, exist_ok=True)
    subprocess.run(["rm", "-rf", str(ARCHIVE)], check=True)
    subprocess.run(["xcodegen", "generate", "--quiet"], cwd=IOS, check=True)
    cmd = ["xcodebuild", "archive", "-jobs", "6", "-scheme", "Hegemon", "-configuration", "Release", "-destination", "generic/platform=iOS",
           "-derivedDataPath", "build/release", "-archivePath", str(ARCHIVE), f"CURRENT_PROJECT_VERSION={n}"]
    if os.environ.get("HEGEMON_CHAT") and not os.environ.get("HEGEMON_HEAVY"):
        cmd = ["hegemon", "heavy", "--memory", "3G", "--disk", "5G", "--"] + cmd
    log = ARCHIVE.parent / "archive.log"
    print(f"building {n}, some minutes; what it says: {log}", flush=True)
    with open(log, "w") as f:
        code = subprocess.run(cmd, cwd=IOS, stdin=subprocess.DEVNULL, stdout=f, stderr=subprocess.STDOUT).returncode
    if code:
        lines = log.read_text(errors="replace").splitlines()
        sys.exit("the build failed:\n" + "\n".join(([l for l in lines if "error:" in l] or lines)[-10:]))
    return n


def check(archive, n=None):
    app = archive / "Products/Applications/Hegemon.app"
    if not app.is_dir():
        sys.exit(f"no app in {archive}")
    info = plist(app / "Info.plist")
    extensions = sorted((app / "PlugIns").glob("*.appex"))
    ok("the extensions are in it", {e.stem for e in extensions} == EXTENSIONS, ", ".join(e.stem for e in extensions))

    version, own = info.get("CFBundleShortVersionString", ""), info.get("CFBundleVersion", "")
    ok("the version and the build's number", bool(re.fullmatch(r"\d+(\.\d+){1,2}", version)) and bool(re.fullmatch(r"\d{8}\.\d{1,4}", own)) and own == (n or own), f"{version} ({own})")
    for b in [app, *extensions]:
        i = plist(b / "Info.plist")
        if b != app:
            ok(f"{b.stem}: the same numbers", (i.get("CFBundleShortVersionString"), i.get("CFBundleVersion")) == (version, own))
        program = b / i["CFBundleExecutable"]
        ok(f"{b.stem}: for the devices' processor", out("lipo", "-archs", program).split() == ["arm64"])
        manifest, used = plist(b / "PrivacyInfo.xcprivacy"), calls(program)
        said = {a["NSPrivacyAccessedAPIType"].removeprefix("NSPrivacyAccessedAPICategory"): a["NSPrivacyAccessedAPITypeReasons"] for a in manifest.get("NSPrivacyAccessedAPITypes", [])}
        ok(f"{b.stem}: the privacy manifest says what it calls", set(said) == used and all(said.values()),
           (", ".join(f"{c} {' '.join(r)}" for c, r in sorted(said.items())) or "nothing") + ("" if set(said) == used else f"; it calls: {', '.join(sorted(used)) or 'nothing'}"))
        # What isn't Apple's own would need an answer on encryption and a manifest of its own.
        others = [l.split()[0] for l in out("otool", "-L", program).splitlines()[1:] if not l.strip().startswith(("/System/Library/", "/usr/lib/"))]
        ok(f"{b.stem}: only the system's libraries", not others and not (b / "Frameworks").exists(), ", ".join(others))

    m = plist(app / "PrivacyInfo.xcprivacy")
    data = [d["NSPrivacyCollectedDataType"].removeprefix("NSPrivacyCollectedDataType") for d in m.get("NSPrivacyCollectedDataTypes", [])]
    ok("no tracking, and what is collected is said", m.get("NSPrivacyTracking") is False and "EmailAddress" in data and "DeviceID" in data, ", ".join(data))
    ok("the answer on encryption", info.get("ITSAppUsesNonExemptEncryption") is False)
    ok("iPhone and iPad", sorted(info.get("UIDeviceFamily", [])) == [1, 2])
    ok("the iPad turns every way", len(info.get("UISupportedInterfaceOrientations~ipad", [])) == 4)
    ok("why it asks for the camera and the rest", all(info.get(t) for t in TEXTS), ", ".join(t for t in TEXTS if not info.get(t)))
    ok("built for iOS 26 or newer", int(re.sub(r"\D", "", info.get("DTPlatformVersion", "0").split(".")[0]) or 0) >= 26, info.get("DTSDKName", "?"))

    source = out("sips", "-g", "hasAlpha", "-g", "pixelWidth", "-g", "pixelHeight", IOS / "Hegemon/Assets.xcassets/AppIcon.appiconset/icon.png")
    ok("the icon's file has no alpha channel, 1024 by 1024", "hasAlpha: no" in source and source.count(": 1024") == 2)
    icons = [a for a in json.loads(out("xcrun", "assetutil", "--info", app / "Assets.car")) if a.get("AssetType") == "Icon Image"]
    big = [a for a in icons if a.get("PixelWidth") == 1024]
    ok("the icon in the archive, the store's among them, is opaque", bool(big) and all(a.get("Opaque") for a in icons) and bool(info.get("CFBundleIcons")), f"{len(icons)} sizes")

    signed = subprocess.run(["codesign", "--verify", "--deep", "--strict", str(app)], capture_output=True, text=True)
    ok("signed", signed.returncode == 0, signed.stderr.strip()[-200:])
    symbols = {d.name.split(".")[0] for d in (archive / "dSYMs").glob("*.dSYM")}
    ok("the symbols for reports of crashes", {"Hegemon", *EXTENSIONS} <= symbols, ", ".join(sorted(symbols)))


if __name__ == "__main__":
    args = sys.argv[1:]
    if args and (args[0] != "--check" or len(args) != 2):
        sys.exit(__doc__)
    archive = Path(args[1]).resolve() if args else ARCHIVE
    check(archive, None if args else build())
    print(f"{archive}: " + (f"{wrong} wrong" if wrong else "ready to be sent, with the user's yes"))
    sys.exit(1 if wrong else 0)
