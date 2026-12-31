import AppIntents
import SwiftUI
import WidgetKit

/// The microphone among the system's controls: the Action button, the Control Center, the lock screen.
struct DictateControl: ControlWidget {
    var body: some ControlWidgetConfiguration {
        StaticControlConfiguration(kind: "ai.semenov.hegemon.dictate") {
            ControlWidgetButton(action: DictateIntent()) { Label(tr("Dictate", "Диктовать"), systemImage: "mic.fill") }
                .tint(Look.mint)
        }
        .displayName("Dictate")
        .description("Opens Hegemon with the microphone on.")
    }
}
