import Foundation

// A message the agent hasn't read yet goes back into the box, with what was attached (hgm-x3bx4b). Whether it can, the computer says with the
// message (`takeable`, backend/take_back.go): not every agent gives one back. docs/chat-ui.md, Take back.
extension ChatModel {
    /// A secret's value is on this device only for as long as it was sent from here and not read; without it the message would come back poorer.
    func canTakeBack(_ it: Item) -> Bool {
        guard it.takeable == true, it.state == "queued", task == nil, !borrowed else { return false }
        return (it.secrets ?? []).count == (sentLately(it)?.with.secrets.count ?? 0)
    }

    private func sentLately(_ it: Item) -> Outbox.Message? { Outbox.shared.recent.first { "u-" + $0.id == it.id } }

    func takeBack(_ it: Item) {
        guard canTakeBack(it), taking.insert(it.id).inserted else { return }
        notTaken[it.id] = nil
        Task {
            defer { taking.remove(it.id) }
            do {
                // What was attached first: once the message is gone, nothing of it may be missing.
                let with = try await enclosed(it, sentLately(it)?.with ?? Enclosed())
                try await askBack(it)
                Drafts.putBack(it.text ?? "", with, in: Composer.draftKey(store?.mac?.id, id))
                Outbox.shared.read(String(it.id.dropFirst(2)))
                remove(it.id)
                tick += 1
            } catch AppStore.StoreError.coded("already_read", _) {
                notTaken[it.id] = tr("\(meta.agent) has read it already, it can't be taken back", "\(meta.agent) уже видит это сообщение, забрать нельзя")
            } catch {
                notTaken[it.id] = error.localizedDescription
            }
        }
    }

    /// Till the computer says yes or no: with the connection gone in between it may have done it, and the words would be nowhere. Asked again it
    /// says the same.
    private func askBack(_ it: Item) async throws {
        while true {
            guard let store else { throw RelayConnection.RelayError.notPaired }
            do {
                _ = try await Behind.finish("take back") { try await store.call("POST", "/api/chats/\(id)/takeback", body: ["item": it.id]) }
                return
            } catch let e as AppStore.StoreError { throw e } catch RelayConnection.RelayError.notPaired { throw RelayConnection.RelayError.notPaired } catch {
                try await Task.sleep(for: .seconds(2))
            }
        }
    }

    /// All that was attached: from here if it's still here, else from the computer.
    private func enclosed(_ it: Item, _ here: Enclosed) async throws -> Enclosed {
        var all = here
        let lost = AppStore.StoreError.server(tr("What's attached couldn't be fetched. The message stays in the queue", "Не удалось получить вложения. Сообщение осталось в очереди"))
        let thumbs = it.images ?? [], files = it.files ?? []
        guard let store else { throw lost }
        if all.images.count != thumbs.count {
            all.images = []
            for (n, t) in thumbs.enumerated() {
                guard let d = try? await store.call("GET", "/api/chats/\(id)/image?item=\(it.id)&n=\(n)", timeout: 40),
                      let json = try? JSONSerialization.jsonObject(with: d) as? [String: Any],
                      let data = (json["data"] as? String).flatMap({ Data(base64Encoded: $0) }), let thumb = Data(base64Encoded: t),
                      let a = Attachment(data: data, thumb: thumb) else { throw lost }
                all.images.append(a)
            }
        }
        if all.files.count != files.count {
            all.files = []
            for f in files {
                guard let url = try? await macFile(item: it.id, src: f.name), let data = try? Data(contentsOf: url) else { throw lost }
                try? FileManager.default.removeItem(at: url.deletingLastPathComponent())
                all.files.append(FileAttachment(name: f.name, data: data))
            }
        }
        return all
    }
}
