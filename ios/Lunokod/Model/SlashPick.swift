/// Choosing among the commands after "/" with the keyboard: which one is lit, and what Return means there.
struct SlashPick: Equatable {
    /// As the list has them, the best first.
    let names: [String]
    /// Lit by the arrows; none yet, or gone from the list with the next letter: the first one is.
    var chosen: String?

    var lit: String? { chosen.flatMap { names.contains($0) ? $0 : nil } ?? names.first }

    /// By an arrow; past an end it goes on from the other.
    func moved(_ by: Int) -> String? {
        guard let lit, let i = names.firstIndex(of: lit) else { return nil }
        return names[((i + by) % names.count + names.count) % names.count]
    }

    /// What Return puts into the box; nil: the command is typed in full already, and Return sends it.
    func onReturn(typed text: String) -> String? { lit.flatMap { "/" + $0 == text ? nil : $0 } }
}
