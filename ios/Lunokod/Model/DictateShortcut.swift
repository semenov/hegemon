#if !targetEnvironment(macCatalyst)
import AppIntents

/// What Siri, Shortcuts and the Action button find without any setting up. The phrases in Russian: ru.lproj/AppShortcuts.strings.
struct LunokodShortcuts: AppShortcutsProvider {
    static var appShortcuts: [AppShortcut] {
        AppShortcut(intent: DictateIntent(),
                    phrases: ["Dictate in \(.applicationName)", "Dictate to \(.applicationName)", "Message in \(.applicationName)"],
                    shortTitle: "Dictate", systemImageName: "mic.fill")
    }
}
#endif
