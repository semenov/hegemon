import SwiftUI

/// A place a message can go to, in the list of them: in "Share" and in the dictation from outside.
struct PlaceRow: View {
    let place: SharePlace
    let on: Bool
    let pick: () -> Void

    var body: some View {
        Button {
            UISelectionFeedbackGenerator().selectionChanged()
            pick()
        } label: {
            HStack(spacing: 12) {
                Image(systemName: place.kind == .newTopic ? "plus.bubble" : place.kind == .topic ? "bubble.left" : place.kind == .general ? "square.grid.2x2" : "folder")
                    .font(.ui(15)).foregroundStyle(place.kind == .newTopic ? Theme.accent : Theme.muted).frame(width: 22)
                Text(place.name).font(.ui(16, on ? .semibold : .regular)).foregroundStyle(place.kind == .project ? Theme.violet : Theme.text).lineLimit(1)
                Spacer(minLength: 8)
                if on { Image(systemName: "checkmark").font(.ui(15, .semibold)).foregroundStyle(Theme.accent) }
            }
            .frame(minHeight: 48).contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(on ? .isSelected : [])
        .accessibilityIdentifier("share.place." + place.id)
    }
}
