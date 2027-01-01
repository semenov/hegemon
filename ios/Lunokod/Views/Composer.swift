import PhotosUI
import SwiftUI
import UniformTypeIdentifiers

// The box itself, its keyboard and sending. The rest of it is in ComposerAttachments, ComposerModels and
// ComposerDictation: what they use here isn't private.

struct Composer: View {
    @Environment(AppStore.self) var store
    let project: String
    /// Whom the words go to: nothing is sent before the user has agreed to that (Consent).
    let agent: Engine
    /// The open chat (none in a draft): dictation takes its words as a hint.
    var chatID: String? = nil
    let busy: Bool
    var autofocus = false
    let onSend: (String, [Attachment], [FileAttachment], [SecretAttachment]) -> Void
    var onStop: () -> Void = {}
    /// Stop is on its way to the computer.
    var stopping = false
    /// A sheet of the chat with a field of its own is up.
    var covered = false
    /// The same for a page beside the list.
    @Environment(\.coveredByPage) private var under
    @Environment(\.isBesideList) private var beside
    @Environment(\.horizontalSizeClass) private var sizeClass
    /// The chat's tasks, a capsule over the box.
    var tasksLine: TasksLine? = nil
    /// Where the unsent text is kept, when it isn't the chat's own (a task's page).
    var draftID: String? = nil
    var placeholderText: String? = nil
    /// What one could write, over the empty box: a tap puts it in, sending is up to them.
    var examples: [String] = []
    /// The last quote was taken away and there's nothing else in the box.
    var onEmpty: (() -> Void)? = nil
    /// Nothing can be attached here: no plus, and pictures aren't pasted.
    var attaches = true
    /// Grows with each wish from outside to dictate (`DictateAsk`): the microphone goes on, and with it on already, what's said is sent.
    var voice = 0

    @State var text = ""
    /// The places it answers, over the text (Quotes.swift). In the draft and in the message they're a part of the text.
    @State var quotes: [Quote] = []
    func whole(_ words: String) -> String { Quote.join(quotes, words) }
    private func fill(_ draft: String) { (quotes, text) = Quote.split(draft) }
    /// Where the unsent text is kept (`Drafts`).
    var draftKey: String { Self.draftKey(computer, draftID ?? chatID ?? "new:" + project) }
    static func draftKey(_ computer: String?, _ id: String) -> String { (computer ?? "") + "|" + id }
    /// Whose chat it is. Kept: the box is still there for a moment once another computer is on the screen.
    @State private var computer = Computers.shared.current.mac?.id ?? ""
    /// For UI tests: a task's boxes apart from the chat's (".task", ".session").
    var idSuffix: String { draftID.map { "." + $0.prefix { $0 != ":" } } ?? "" }
    @State var dictation = Dictation()
    /// The model isn't on the device yet: the question whether to load it, and the screen of its loading.
    @State var speechAsk: SpeechAsk?
    @State var showsModel = false
    /// Where the dictated words go: the cursor when the microphone was tapped.
    @State var splice = Splice("")
    /// Send pressed while dictating: send once the final text is in.
    @State var sendAfterDictation = false
    /// The field had the focus when dictation began: it gets it back after, unless the words were sent.
    @State var refocus = false
    @Environment(\.scenePhase) private var scenePhase
    @State var images: [Attachment] = []
    @State var files: [FileAttachment] = []
    @State var secrets: [SecretAttachment] = []
    @State var addingSecret = false
    @State var importing = false
    @State var fileError: String?
    /// The panel of models is up.
    @State var choosing = false
    @State var picks: [PhotosPickerItem] = []
    @FocusState var focused: Bool
    /// Among the commands after "/", by the Mac's arrows.
    @State private var chosenCommand: String?
    /// `focused` for the Send button: goes off together with the keyboard, on its curve.
    @State private var focusShown = false
    /// The microphone was alone at the right edge when something was attached: it stays there (`micLast`).
    /// Held while anything is attached, so that Claude starting or ending a turn doesn't swap the buttons under a finger.
    @State var micAlone = true
    /// When the microphone was tapped: Send comes to its place then (`justBegan`).
    @State var dictationBegan = Date.distantPast
    @Namespace private var ns
    /// The model button in the button row.
    var model: ComposerModel? = nil
    /// The width inside the box: how much of the model's name stands beside the words at rest (`modelAtRest`).
    @State private var inside: CGFloat = 0
    /// The names are measured, so that they're measured again when the text size changes.
    @Environment(\.dynamicTypeSize) private var typeSize

    /// The keyboard is up for this field. Changed in the same animation as `keyboard`, so the
    /// box's height and position move as one.
    @State private var typing = false
    /// What's in the field was dictated: the box stays open to read it, keyboard or not, until
    /// it's sent or the field is empty (the user asked).
    @State var spoken = false
    /// Two rows, as high as the text.
    private var expanded: Bool { typing || spoken || long }
    /// More than a line written with a real keyboard, on the Mac and the iPad: open, as with the one on the screen, else the text had three
    /// lines beside the model's name. So does an unsent one found on coming back to the chat. Until it's sent or the field is empty, so that it doesn't go to and fro at the limit.
    @State private var long = false
    private var isLong: Bool { !typing && UIDevice.current.userInterfaceIdiom == .pad && (text.count > 60 || text.contains("\n")) }
    /// How far the keyboard reaches above the home indicator. The composer lifts itself by
    /// this (its screen ignores the keyboard), so it and the chat above move on our curves:
    /// the keyboard's own ease-out going up, the same curve reversed coming down.
    @State private var keyboard: CGFloat = 0

    /// The photo picker hangs off the whole composer, not the plus button: the button moves
    /// between the two rows when the keyboard goes down, which happens as the picker opens,
    /// and a picker owned by it would be torn away mid-presentation.
    @State private var picking = false
    @State var attaching = false
    @State private var shooting = false
    /// What the attach panel asked for, done once it has gone (one sheet at a time).
    @State private var afterAttach: AttachSheet.Action?

    private var ground: some View {
        VStack(spacing: 0) {
            LinearGradient(colors: [Theme.ground.opacity(0), Theme.ground], startPoint: .top, endPoint: .bottom)
            Theme.ground
        }
        // Over the whole of an unfolded iPhone the column is narrower than the page, which is lighter: its edges were seen.
        .padding(.horizontal, sizeClass == .regular && !beside ? -400 : 0)
        .ignoresSafeArea()
    }

    /// In a row that scrolls: as high with three as with one, so the keyboard leaves room for the rest.
    private var exampleCards: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(tr("For example", "Например")).font(.ui(14)).foregroundStyle(Theme.muted).padding(.horizontal, 6)
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: 8) {
                    ForEach(examples, id: \.self) { example in
                        Button { Haptics.tap(); text = example; focused = true } label: {
                            Text(example).font(.ui(15)).foregroundStyle(Theme.text).multilineTextAlignment(.leading)
                                .frame(width: 216, alignment: .leading)
                                .frame(maxHeight: .infinity, alignment: .topLeading)
                                .padding(.horizontal, 14).padding(.vertical, 11)
                                .background(Theme.surface, in: .rect(cornerRadius: 18, style: .continuous))
                                .overlay(RoundedRectangle(cornerRadius: 18, style: .continuous).strokeBorder(Theme.line))
                                .contentShape(.rect(cornerRadius: 18, style: .continuous))
                        }
                        .buttonStyle(.plain)
                        .accessibilityHint(tr("Puts it into the box", "Вставит в поле ввода"))
                        .accessibilityIdentifier("composer.example")
                    }
                }
                .fixedSize(horizontal: false, vertical: true)
            }
            .scrollClipDisabled()
        }
    }

    var body: some View {
        VStack(spacing: 8) {
            if !suggestions.isEmpty {
                ScrollViewReader { list in
                ScrollView {
                    VStack(alignment: .leading, spacing: 0) {
                        ForEach(suggestions) { c in
                            Button {
                                Haptics.tap()
                                text = "/" + c.name + " "
                            } label: {
                                VStack(alignment: .leading, spacing: 2) {
                                    Text("/" + c.name).font(.code(15, .semibold)).foregroundStyle(Theme.accent)
                                    if let d = c.description, !d.isEmpty {
                                        Text(d).font(.ui(13)).foregroundStyle(Theme.muted).lineLimit(1)
                                    }
                                }
                                .padding(.horizontal, 14).padding(.vertical, 8)
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .background(c.name == litCommand ? Theme.raised : .clear)
                                .contentShape(Rectangle())
                            }
                            .buttonStyle(.plain)
                            .accessibilityAddTraits(c.name == litCommand ? .isSelected : [])
                        }
                    }
                }
                .onChange(of: litCommand) { if let litCommand { list.scrollTo(litCommand) } }
                }
                .frame(maxHeight: 220)
                .background(Theme.surface, in: .rect(cornerRadius: 16, style: .continuous))
                .overlay(RoundedRectangle(cornerRadius: 16, style: .continuous).strokeBorder(Theme.line))
                .transition(.move(edge: .bottom).combined(with: .opacity))
            }
            if !examples.isEmpty, noText, enclosed.isEmpty, quotes.isEmpty, !dictation.active {
                exampleCards
                .transition(.opacity)
            }
            VStack(spacing: 0) {
            tasksLine
            // One text field in a fixed place, so focus survives the switch: with the keyboard
            // up the buttons move to a row of their own under the text.
            VStack(alignment: .leading, spacing: 0) {
                if !quotes.isEmpty {
                    QuotesOver(quotes: quotes, remove: unquote).transition(.opacity)
                }
                // Attached pictures and files sit in the box, above the text.
                if !enclosed.isEmpty {
                    ScrollView(.horizontal, showsIndicators: false) {
                        HStack(spacing: 6) {
                            ForEach(secrets) { s in
                                secretChip(s)
                                    .overlay(alignment: .topTrailing) {
                                        Button { withAnimation(.snappy) { secrets.removeAll { $0.id == s.id } } } label: {
                                            Image(systemName: "xmark.circle.fill")
                                                .font(.ui(17))
                                                .symbolRenderingMode(.palette)
                                                .foregroundStyle(.white, .black.opacity(0.6))
                                                .padding(4)
                                        }
                                        .accessibilityLabel(tr("Remove the secret", "Убрать секрет"))
                                    }
                                    .transition(.scale(scale: 0.8).combined(with: .opacity))
                            }
                            ForEach(files) { f in
                                fileChip(f)
                                    .overlay(alignment: .topTrailing) {
                                        Button { withAnimation(.snappy) { files.removeAll { $0.id == f.id } } } label: {
                                            Image(systemName: "xmark.circle.fill")
                                                .font(.ui(17))
                                                .symbolRenderingMode(.palette)
                                                .foregroundStyle(.white, .black.opacity(0.6))
                                                .padding(4)
                                        }
                                        .accessibilityLabel(tr("Remove the file", "Убрать файл"))
                                    }
                                    .transition(.scale(scale: 0.8).combined(with: .opacity))
                            }
                            ForEach(images) { a in
                                Image(uiImage: a.preview).resizable().scaledToFill()
                                    .frame(width: thumbSize(a.preview).width, height: thumbSize(a.preview).height)
                                    // Concentric with the box: its radius less the 6 pt margin.
                                    .clipShape(RoundedRectangle(cornerRadius: 18, style: .continuous))
                                    .accessibilityIdentifier("composer.image")
                                    .overlay(alignment: .topTrailing) {
                                        Button { withAnimation(.snappy) { images.removeAll { $0.id == a.id } } } label: {
                                            Image(systemName: "xmark.circle.fill")
                                                .font(.ui(17))
                                                .symbolRenderingMode(.palette)
                                                .foregroundStyle(.white, .black.opacity(0.6))
                                                .padding(4)
                                        }
                                        .accessibilityLabel(tr("Remove the picture", "Убрать картинку"))
                                    }
                                    .transition(.scale(scale: 0.8).combined(with: .opacity))
                            }
                        }
                    }
                    .scrollClipDisabled()
                    .padding(.bottom, 6)
                    .transition(.opacity)
                }
                // Dictating, the box shows the words being heard instead of the field.
                if dictation.active {
                    DictationText(dictation: dictation, splice: splice)
                        .padding(.horizontal, 10).padding(.top, 6)
                        // One text goes before the other comes: together they were a tangle.
                        .transition(.asymmetric(insertion: .opacity.animation(.easeOut(duration: 0.2).delay(0.1)),
                                                removal: .opacity.animation(.easeOut(duration: 0.1))))
                }
                HStack(alignment: .bottom, spacing: 8) {
                    if !rows, attaches {
                        plusButton.matchedGeometryEffect(id: "plus", in: ns)
                    }
                    TextField(placeholder, text: $text, axis: .vertical)
                        .font(.ui(17))
                        .foregroundStyle(Theme.text)
                        .lineLimit(expanded ? 1...10 : 1...3)
                        .focused($focused)
                        .frame(minWidth: Self.leastField)
                        // Collapsed, one line is exactly as tall as the buttons beside it, so
                        // the box's margin is the same above, below and around them.
                        .padding(.vertical, expanded ? 8 : max(2, (side - Fonts.control(17).lineHeight) / 2))
                        .padding(.leading, expanded ? 8 : 0)
                        .tint(Theme.accent)
                        .disabled(dictation.active) // what's dictated goes into its text (`splice`)
                        // Folded, not removed: it's the same field after.
                        .opacity(dictation.active ? 0 : 1)
                        .animation(dictation.active ? .easeOut(duration: 0.1) : .easeOut(duration: 0.2).delay(0.12), value: dictation.active)
                        .frame(height: dictation.active ? 0 : nil, alignment: .top)
                        .clipped()
                        .accessibilityHidden(dictation.active)
                        .accessibilityIdentifier("composer.field" + idSuffix)
                        .taskKeysColored(text) // after the identifier, which would go to its view as well
                        .id(typeSize) // it keeps the height it had with the other letters
                    if !rows, let model {
                        Color.clear.frame(width: modelAtRest(model).width, height: side)
                            .padding(.trailing, 4) // with the row's own gap: a finger for the microphone doesn't get here
                    }
                    if !rows {
                        if micLast { sendButton.matchedGeometryEffect(id: "send", in: ns) }
                        micButton.matchedGeometryEffect(id: "mic", in: ns)
                        if showSend, !micLast { sendButton.matchedGeometryEffect(id: "send", in: ns) }
                    }
                }
                // Always in the box, folded to nothing when collapsed: a view that is removed
                // fades where it was, while one that stays moves with the box.
                HStack(spacing: 8) {
                    if dictation.active {
                        discardButton
                        DictationStatus(dictation: dictation).padding(.leading, 4)
                    } else if expanded, attaches {
                        plusButton.matchedGeometryEffect(id: "plus", in: ns)
                    }
                    if let model, !dictation.active {
                        Color.clear.frame(maxWidth: ModelFace.open(model.label, level(model))).frame(height: 36)
                            .layoutPriority(1)
                    }
                    Spacer(minLength: 0)
                    if rows {
                        micButton.matchedGeometryEffect(id: "mic", in: ns)
                        sendButton.matchedGeometryEffect(id: "send", in: ns)
                    }
                }
                .frame(height: rows ? nil : 0, alignment: .top)
                .padding(.top, rows ? 8 : 0)
            }
            .onGeometryChange(for: CGFloat.self) { $0.size.width } action: { inside = $0 }
            // One button for both its places, over the empty ones left for it there: it goes from one to the other with the box.
            // Where they are is counted (`modelPlace`), never asked for: with anchors and a GeometryReader here each second of a counter
            // in the chat took 0.75 s (hgm-sewyq8, docs/chat-ui.md; tools/inset-check.py).
            .overlay(alignment: .bottom) {
                if let model, !dictation.active {
                    modelButton(model)
                        // A strip at the box's lower edge, as wide and always as high, that moves as one: in the corner of the box itself the name was
                        // at its new place at once, out of the box that still moved there, and unseen for 0.4 s.
                        .frame(maxWidth: .infinity, alignment: rows ? .leading : .trailing)
                        .frame(height: 44, alignment: .bottom)
                        .geometryGroup()
                        .transition(.asymmetric(insertion: .opacity.animation(.easeOut(duration: 0.2).delay(0.12)),
                                                removal: .opacity.animation(.easeOut(duration: 0.1))))
                }
            }
            .padding(6)
            .background(Theme.surface, in: .rect(cornerRadius: small ? 26 : 28, style: .continuous))
            .clipShape(.rect(cornerRadius: small ? 26 : 28, style: .continuous))
            .overlay { outline }
            .shadow(color: dictation.active ? Theme.violet.opacity(0.18) : .clear, radius: 18, y: 4)
            }
        }
        .dynamicTypeSize(...Fonts.largestControls)
        .padding(.horizontal, 12)
        .padding(.top, 8)
        .padding(.bottom, 8)
        .padding(.bottom, keyboard)
        .background(ground)
        .animation(.snappy(duration: 0.25), value: suggestions.map(\.name))
        .animation(.snappy(duration: 0.25), value: canSend)
        // Not on `showSend`: it changes with the keyboard too, and an animation on it took the whole
        // composer off the keyboard's curve (it fell at once, the Tasks line above it hung behind).
        .animation(.snappy(duration: 0.25), value: busy)
        .animation(.smooth(duration: 0.35), value: dictation.active)
        .panel(isPresented: $attaching, width: 580, onDismiss: {
            switch afterAttach {
            case .library: picking = true
            case .files: importing = true
            case .camera: shooting = true
            case .secret: addingSecret = true
            case .add, nil: break
            }
            afterAttach = nil
        }) {
            AttachSheet(room: room) { a in
                if case .add(let imgs) = a {
                    let added = imgs.compactMap { Attachment(image: $0) }
                    withAnimation(.snappy) { images += added.prefix(room) }
                } else {
                    afterAttach = a
                }
                attaching = false
            }
        }
        .panel(isPresented: $addingSecret, width: 580) {
            SecretSheet(everywhere: project.isEmpty) { v, shared in
                addingSecret = false
                withAnimation(.snappy) { secrets.append(SecretAttachment(value: v, shared: shared)) }
            }
            .environment(store)
        }
        .fullScreenCover(isPresented: $shooting) {
            CameraPicker { img in
                shooting = false
                if let img, let a = Attachment(image: img), room > 0 { withAnimation(.snappy) { images.append(a) } }
            }
            .ignoresSafeArea()
        }
        .photosPicker(isPresented: $picking, selection: $picks, maxSelectionCount: max(1, room), matching: .images)
        .fileImporter(isPresented: $importing, allowedContentTypes: [.item], allowsMultipleSelection: true) { result in
            guard case .success(let urls) = result else { return }
            addFiles(urls)
        }
        .alert(tr("Can't attach", "Нельзя прикрепить"), isPresented: Binding(get: { fileError != nil }, set: { if !$0 { fileError = nil } })) {
            Button("OK", role: .cancel) {}
        } message: { Text(fileError ?? "") }
        .panel(isPresented: $choosing, width: 580, closes: false) {
            if let model {
                if let chatID { store.chat(chatID).modelSheet(store) }
                else { ModelSheet(store: store, now: model.pick) { if let p = $0 { model.set(p) } } }
            }
        }
        .onChange(of: picks) { load() }
        .onChange(of: dictation.phase) {
            if dictation.phase == .idle, sendAfterDictation {
                sendAfterDictation = false
                if dictation.error == nil { send() } // cut short by an error: look at it first
            }
            if dictation.phase == .idle, refocus {
                refocus = false
                if !covered, !under { focused = true }
            }
        }
        .onChange(of: scenePhase) { if scenePhase == .background { dictation.finish() } }
        // What's heard is kept with the unsent text, in case the app goes before Stop.
        .onChange(of: dictation.heard) { if dictation.active { Drafts.keep(whole(with(dictation.heard)), for: draftKey) } }
        .onDisappear {
            guard dictation.active else { return }
            refocus = false
            text = with(dictation.heard)
            dictation.cancel()
            Drafts.keep(whole(text), for: draftKey)
        }
        .alert(tr("Dictation", "Диктовка"), isPresented: Binding(get: { dictation.error != nil }, set: { if !$0 { dictation.error = nil } })) {
            Button("OK", role: .cancel) { sendAfterDictation = false }
        } message: { Text(dictation.error ?? "") }
        .alert(tr("Dictation", "Диктовка"), isPresented: Binding(get: { dictation.stuck }, set: { _ in })) {
            Button(tr("Try again", "Попробовать снова")) { dictation.again() }
            Button(tr("Leave it so", "Оставить как есть"), role: .cancel) { sendAfterDictation = false; dictation.leave() }
        } message: { Text((dictation.stuckWhy.map { $0.hasSuffix(fullStop) ? $0 + " " : $0 + fullStop + " " } ?? "") + tr("The recognition stopped. What you said is still here and can be recognized once more.", "Распознавание остановилось. Сказанное сохранилось, его можно распознать ещё раз.")) }
        .speechModel(asks: $speechAsk, shows: $showsModel, store) { micTapped() }
        .onAppear {
            fromDraft()
            if enclosed.isEmpty { enclosed = Drafts.enclosed(draftKey) }
            if autofocus { focused = true }
        }
        .task(id: voice) {
            guard voice > 0 else { return }
            if dictation.phase == .recording { sendTapped() } else if dictation.phase == .idle { micTapped() }
        }
        #if targetEnvironment(macCatalyst)
        .modifier(BoxOnMac(box: draftKey, chat: draftID == nil ? dropKey : nil, away: covered || under || dictation.active, focused: $focused,
                           picking: !suggestions.isEmpty, press: pressed))
        #endif
        .onChange(of: Push.shared.mention?.key, initial: true) { mention() }
        .onChange(of: covered, uncovered)
        .onChange(of: quotes, keepDraft)
        .onChange(of: text, keepDraft)
        .onChange(of: enclosedIDs) { Drafts.keep(enclosed, for: draftKey) }
        .onChange(of: [enclosed.isEmpty, busy, focusShown, expanded], initial: true) {
            if enclosed.isEmpty { micAlone = !(busy || focusShown || expanded) }
        }
        .onReceive(NotificationCenter.default.publisher(for: Drafts.changed)) { n in
            draftChanged(n)
        }
        .onReceive(NotificationCenter.default.publisher(for: Drops.note)) { n in
            guard draftID == nil, n.object as? String == dropKey, let urls = n.userInfo?["urls"] as? [URL] else { return }
            addFiles(urls)
            focused = true
        }
        .onReceive(NotificationCenter.default.publisher(for: PasteImages.note)) { n in
            // Pictures pasted into this composer's field (the focused one: a draft and a chat
            // can both be alive in the stack).
            guard focused, attaches else { return }
            if let urls = n.userInfo?["files"] as? [URL] { return addFiles(urls) }
            guard let imgs = n.userInfo?["images"] as? [UIImage] else { return }
            guard room > 0 else { fileError = tr("Up to 4 pictures in a message.", "В сообщении до 4 картинок."); return }
            let added = imgs.prefix(room).compactMap { Attachment(image: $0) }
            Haptics.tap()
            withAnimation(.snappy) { images += added }
            if imgs.count > added.count { fileError = Self.someAdded(added.count, imgs.count) }
        }
        #if DEBUG
        .task {
            // -demoDictate <seconds>: tap the mic after 3 s, stop after that many seconds.
            let secs = UserDefaults.standard.double(forKey: "demoDictate")
            guard secs > 0 else { return }
            try? await Task.sleep(for: .seconds(3))
            if dictation.phase == .idle { micTapped() }
            try? await Task.sleep(for: .seconds(secs))
            dictation.finish()
        }
        .task {
            // -demoKeyboard: open the keyboard, then close it, to check the motion on video.
            guard UserDefaults.standard.bool(forKey: "demoKeyboard") else { return }
            try? await Task.sleep(for: .seconds(2.5)); focused = true
            try? await Task.sleep(for: .seconds(2.5)); hideKeyboard()
        }
        .task {
            // -demoPicker: open the keyboard, tap the plus, then close the panel, for video.
            guard UserDefaults.standard.bool(forKey: "demoPicker") else { return }
            try? await Task.sleep(for: .seconds(2)); focused = true
            try? await Task.sleep(for: .seconds(2)); attaching = true
            try? await Task.sleep(for: .seconds(3)); attaching = false
        }
        .task {
            // -demoAttach: two generated pictures in the composer, to check the layout.
            guard UserDefaults.standard.bool(forKey: "demoAttach") else { return }
            try? await Task.sleep(for: .seconds(1))
            let colors: [(UIColor, UIColor)] = [(.systemPink, .systemPurple), (.systemTeal, .systemBlue)]
            images = colors.compactMap { c in
                let img = UIGraphicsImageRenderer(size: CGSize(width: 400, height: 300)).image { ctx in
                    c.0.setFill(); ctx.fill(CGRect(x: 0, y: 0, width: 400, height: 300))
                    c.1.setFill(); ctx.cgContext.fillEllipse(in: CGRect(x: 120, y: 60, width: 180, height: 180))
                }
                return Attachment(image: img)
            }
            // -demoSend: and send them, with no text.
            // -demoFile: and a text file.
            if UserDefaults.standard.bool(forKey: "demoFile") {
                let note = "Notes from the simulator.\nThe secret word is: harbour-7\n"
                files = [FileAttachment(name: "simulator notes.txt", data: Data(note.utf8))]
            }
            if UserDefaults.standard.bool(forKey: "demoSend") {
                try? await Task.sleep(for: .seconds(1.5))
                onSend(UserDefaults.standard.string(forKey: "demoText") ?? "", images, files, secrets)
                images = []
                files = []
            }
        }
        #endif
        .onReceive(NotificationCenter.default.publisher(for: UIResponder.keyboardWillChangeFrameNotification)) { n in
            guard let end = n.userInfo?[UIResponder.keyboardFrameEndUserInfoKey] as? CGRect else { return }
            let window = UIApplication.shared.connectedScenes.compactMap { ($0 as? UIWindowScene)?.keyWindow }.first
            let screen = window?.bounds.height ?? end.maxY
            // The secret sheet's keyboard, or the task editor's, isn't ours to rise with.
            // One of no height is none, wherever it is: an iPhone Duo being unfolded says -24, and the box flew to the top.
            let h = addingSecret || covered || under || end.height < 1 ? 0 : max(0, screen - end.minY - (window?.safeAreaInsets.bottom ?? 0))
            // Next turn of the run loop: inside the keyboard's animation block UIKit would take
            // the change over and move it on the keyboard's curve instead of ours.
            DispatchQueue.main.async {
                #if DEBUG
                Log.probe("composer keyboard \(Int(keyboard)) → \(Int(h)) (frame \(Int(end.minY))..\(Int(end.maxY)), screen \(Int(screen)))")
                #endif
                guard abs(h - keyboard) > 0.5 else { return }
                withAnimation(h > keyboard ? .keyboardOpen : .keyboardClose) {
                    keyboard = h
                    typing = h > 0 && focused
                    focusShown = focused
                }
            }
        }
        .onChange(of: focused) { _, f in
            #if DEBUG
            Log.probe("composer focused \(f)")
            #endif
            // Focus moving while the keyboard stays up (the keyboard's own changes are above).
            DispatchQueue.main.async {
                if f || keyboard == 0 { withAnimation(.snappy(duration: 0.25)) { focusShown = f } }
                guard keyboard > 0, typing != f else { return }
                withAnimation(.keyboardOpen) { typing = f }
            }
        }
    }

    /// The round buttons: larger while the keyboard is down (the user asked).
    var side: CGFloat { small ? 36 : 44 }
    var small: Bool { typing && !dictation.active }

    /// The buttons in a row of their own: typing, or dictating.
    private var rows: Bool { expanded || dictation.active }

    /// Resting with nothing to send, the composer has the mic alone at its right edge, easier to
    /// hit (the user asked); Send (or Stop, while Claude works) comes in and moves it left.
    private var showSend: Bool { expanded || focusShown || busy || canSend || dictation.active }

    /// Only a picture or a file so far, at rest: the mic stays at the right edge, where it was, and Send comes in
    /// on its left. Send used to take the mic's place, and the picture went without the words meant for it.
    private var micLast: Bool { !rows && micAlone && noText && !enclosed.isEmpty }

    /// At rest the mic is the main button and has its colors (the user asked); with something to
    /// send, Send has them, unless the mic kept its place.
    var micBright: Bool { !expanded && (!canSend || micLast) }

    private var noText: Bool { text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty }

    private var canSend: Bool { dictation.phase == .recording || !noText || !enclosed.isEmpty }

    /// Dictation has just begun and put Send where the microphone was tapped: a second quick tap there is meant
    /// for neither, whichever of the two moving buttons it lands on.
    var justBegan: Bool { dictation.active && Date.now.timeIntervalSince(dictationBegan) < 0.7 }

    private func sendTapped() {
        guard !justBegan else { return }
        send()
    }

    private func send() {
        if dictation.active {
            sendAfterDictation = true
            dictation.finish()
            return
        }
        let t = text.trimmingCharacters(in: .whitespacesAndNewlines)
        guard canSend else { return }
        guard Consent.shared.has(agent) else { // what's typed and attached stays in the box meanwhile
            Task { if await Consent.shared.ask(agent) { send() } }
            return
        }
        onSend(whole(t), images, files, secrets)
        clear()
    }

    private var placeholder: String {
        if let placeholderText { return placeholderText }
        // The agent isn't named: its model stands in the same row.
        guard let model else { return wordings[0] }
        return modelAtRest(model).words
    }

    /// The field is never narrower: what's left of it opens the keyboard.
    private static let leastField: CGFloat = 72

    /// The words of the empty box, the short ones for where the model's name leaves no room.
    private var wordings: [String] {
        busy ? [tr("Queue a message", "Сообщение в очередь"), tr("Queue", "В очередь")] : [tr("Message", "Сообщение")]
    }

    private func level(_ m: ComposerModel) -> String? { store.models.level(m.pick).map(ModelInfo.effortName) }

    /// What of the model's name and of the box's words fits into the row at rest. The words give way first, then the name
    /// ("DeepSeek Flash" → "Flash"); the button always stays.
    private func modelAtRest(_ m: ComposerModel) -> (name: String, words: String, width: CGFloat) {
        _ = typeSize
        let short = Models.short(m.label)
        // Not for the focus alone: with the keyboard the button leaves this row at once, and its name would blink.
        let second = busy || canSend
        let room = (inside > 0 ? inside : 360) - (side + 8) * (second ? 3 : 2) - 12
        let texts = noText ? wordings : [text]
        for name in [m.label, short] {
            for words in texts where max(Self.leastField, ModelFace.width(words, 17, .regular)) + 8 + ModelFace.closed(name) <= room {
                return (name, noText ? words : wordings[0], ModelFace.closed(name))
            }
        }
        return (short, wordings.last!, max(ModelFace.closed(""), min(ModelFace.closed(short), room - 8 - Self.leastField)))
    }

    /// The model's button in its place: how large it is, and how far from the box's edges the row's other buttons put it.
    private func modelPlace(_ m: ComposerModel) -> (size: CGSize, edges: EdgeInsets) {
        let step = side + 8 // a round button and the row's gap
        if rows {
            let room = (inside > 0 ? inside : 360) - 3 * step - 8
            return (CGSize(width: max(0, min(ModelFace.open(m.label, level(m)), room)), height: 36),
                    EdgeInsets(top: 0, leading: step, bottom: (side - 36) / 2, trailing: 0))
        }
        return (CGSize(width: modelAtRest(m).width, height: side), EdgeInsets(top: 0, leading: 0, bottom: 0, trailing: step * (showSend || micLast ? 2 : 1) + 4))
    }

    private func modelButton(_ m: ComposerModel) -> some View {
        let place = modelPlace(m)
        return Button {
            Haptics.tap()
            choosing = true
        } label: {
            ModelFace(name: rows ? m.label : modelAtRest(m).name, level: level(m), open: rows, size: place.size)
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .ignore)
        .accessibilityAddTraits(.isButton)
        .accessibilityLabel(m.label + (level(m).map { " · " + $0 } ?? ""))
        .opacity(m.coming ? 0.45 : 1)
        .accessibilityIdentifier("composer.model")
        .geometryGroup() // moves as one: without it the name left its plate on the way
        .padding(place.edges)
    }

    /// The box's edge, the same everywhere, on the tasks' screen too.
    private var takesDrop: Bool { draftID == nil && Drops.shared.over == dropKey }
    private var dropKey: String { chatID ?? "new:" + project }

    private var outline: some View {
        RoundedRectangle(cornerRadius: small ? 26 : 28, style: .continuous)
            .strokeBorder(dictation.active ? AnyShapeStyle(Theme.aurora.opacity(0.5)) : takesDrop ? AnyShapeStyle(Theme.accent) : AnyShapeStyle(Theme.line))
            .allowsHitTesting(false)
    }

    /// Change on a task's page brought the user here: its number goes into the box, after what's typed there
    /// already, and they say what to change.
    private func mention() {
        guard draftID == nil, let m = Push.shared.mention, m.chat == chatID else { return }
        // Not in the middle of the screens' update; a page over the chat has to go first, or the field gets no focus.
        Task {
            guard Push.shared.mention?.key == m.key else { return }
            Push.shared.mention = nil
            if text.isEmpty, quotes.isEmpty { fill(Drafts.text(draftKey) ?? "") }
            let was = text
            if !was.contains(m.key) {
                let typed = was.trimmingCharacters(in: .whitespacesAndNewlines)
                text = (typed.isEmpty ? "" : typed + "\n\n") + m.key + ": "
            }
            for _ in 0..<20 where UIApplication.shared.connectedScenes.contains(where: { ($0 as? UIWindowScene)?.keyWindow?.rootViewController?.presentedViewController != nil }) {
                try? await Task.sleep(for: .milliseconds(100))
            }
            focused = true
        }
    }

    // These are what the body calls: written out there, it was more than the compiler takes.

    private func keepDraft() {
        Drafts.keep(whole(dictation.active ? with(dictation.heard) : text), for: draftKey)
        if text.isEmpty { spoken = false }
        if !text.hasPrefix("/") { chosenCommand = nil }
        if text.isEmpty { long = false } else if !long, isLong { withAnimation(.snappy(duration: 0.25)) { long = true } }
    }

    private func unquote(_ i: Int) {
        withAnimation(.snappy) { _ = quotes.remove(at: i) }
        if quotes.isEmpty, noText, enclosed.isEmpty, !dictation.active { onEmpty?() }
    }

    /// What was typed before leaving, and a quote that came meanwhile. The screen is still on its way.
    private func fromDraft() {
        if !dictation.active, let d = Drafts.text(draftKey), d != whole(text) { fill(d) }
        takeFocus(after: .milliseconds(450))
    }

    private func uncovered() { takeFocus(after: .milliseconds(450)) }

    private func draftChanged(_ n: Notification) {
        guard n.object as? String == draftKey else { return }
        let d = Drafts.text(draftKey) ?? ""
        withAnimation(.snappy) {
            if dictation.active { // the words are still being heard: what came back stands before them
                quotes = Quote.split(d).quotes
                if let back = n.userInfo?["back"] as? String, !back.isEmpty {
                    splice.precede(back)
                    text = Quote.together(back, text)
                }
            } else { fill(d) }
            enclosed = Drafts.enclosed(draftKey)
        }
        takeFocus(after: .milliseconds(50))
    }

    /// A quote was put here (`Drafts.quote`): one goes on by writing.
    private func takeFocus(after wait: Duration) {
        guard Drafts.wanted == draftKey, !covered, !under else { return }
        Task {
            try? await Task.sleep(for: wait)
            guard Drafts.wanted == draftKey else { return }
            Drafts.wanted = nil
            if !dictation.active { focused = true }
        }
    }

    private func clear() {
        #if !targetEnvironment(macCatalyst)
        focused = false // on the Mac the field stays ready for the next message
        refocus = false
        #endif
        text = ""
        quotes = []
        spoken = false // here, not left to the text's onChange: one motion with the text going
        withAnimation(.snappy) { enclosed = Enclosed() }
        picks = []
        // At once: if it can't be sent, it's put back there.
        Drafts.keep("", for: draftKey)
        Drafts.keep(Enclosed(), for: draftKey)
    }

    @ViewBuilder private var sendButton: some View {
        if busy && !canSend {
            Button(action: onStop) {
                Group {
                    if stopping { ProgressView().controlSize(.small).tint(Theme.muted) } else {
                        Image(systemName: "stop.fill").font(.ui(small ? 13 : 15, .bold)).foregroundStyle(Theme.text)
                    }
                }
                    .frame(width: side, height: side)
                    .background(Theme.raised, in: Circle())
                    .overlay(Circle().strokeBorder(Theme.accent.opacity(0.5)))
            }
            .transition(.scale.combined(with: .opacity))
        } else {
            Button(action: sendTapped) { sendFace }
            .disabled(!canSend)
            .accessibilityLabel(tr("Send", "Отправить"))
            .accessibilityIdentifier("composer.send" + idSuffix)
            .transition(.scale.combined(with: .opacity))
        }
    }

    private var sendFace: some View {
        Image(systemName: "arrow.up").font(.ui(small ? 16 : 19, .bold))
            .foregroundStyle(micLast ? Theme.accent : canSend ? Theme.ground : Theme.faint)
            .frame(width: side, height: side)
            .background {
                Circle().fill(canSend && !micLast ? AnyShapeStyle(Theme.aurora) : AnyShapeStyle(Theme.raised))
            }
            .overlay { if micLast { Circle().strokeBorder(Theme.accent.opacity(0.5)) } } // one bright button, the mic
            .shadow(color: canSend && !micLast ? Theme.violet.opacity(0.45) : .clear, radius: 10, y: 2)
    }

    /// The command the keyboard would take; only on the Mac.
    private var litCommand: String? {
        #if targetEnvironment(macCatalyst)
        slash.lit
        #else
        nil
        #endif
    }

    #if targetEnvironment(macCatalyst)
    private var slash: SlashPick { SlashPick(names: suggestions.map(\.name), chosen: chosenCommand) }

    /// Return sends; Shift- or Option-Return comes to the field itself and makes a new line. Among the commands after "/" Tab and Return
    /// take the one that's lit.
    private func pressed(_ key: BoxKeys.Key) {
        switch key {
        case .up: chosenCommand = slash.moved(-1)
        case .down: chosenCommand = slash.moved(1)
        case .tab: if let lit = slash.lit { text = "/" + lit + " " }
        case .enter: if let name = slash.onReturn(typed: text) { text = "/" + name + " " } else { send() }
        }
    }
    #endif

    private var suggestions: [SlashCommand] {
        guard !dictation.active, text.hasPrefix("/"), !text.contains(" ") else { return [] }
        let q = text.dropFirst().lowercased()
        let all = store.commands[project] ?? store.commands.values.first ?? []
        return Array(all.filter { q.isEmpty || $0.name.lowercased().contains(q) }
            .sorted { ($0.name.lowercased().hasPrefix(q) ? 0 : 1, $0.name) < ($1.name.lowercased().hasPrefix(q) ? 0 : 1, $1.name) }
            .prefix(30))
    }
}
