import Foundation

/// The folder the app shares with its extensions. Not on the Mac: the app there has no extensions, and macOS asks the user before it lets one in.
enum AppGroup {
    static let id = "group.ai.semenov.hegemon"

    static var folder: URL? {
        #if targetEnvironment(macCatalyst)
        nil
        #else
        FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: id)
        #endif
    }
}
