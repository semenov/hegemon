#if targetEnvironment(macCatalyst)
import Foundation

/// Runs a command on this very Mac and gives its output line by line. Catalyst has no Process, but posix_spawn is there, and the app
/// isn't in a sandbox.
enum RunHere {
    struct Result { let code: Int32; let complaint: String } // code -1: it didn't start, or a signal ended it

    /// Stops one from another thread: SIGTERM to it and all it started.
    final class Handle: @unchecked Sendable {
        private let lock = NSLock()
        private var pid: pid_t = 0, stopped = false
        fileprivate func began(_ p: pid_t) { lock.withLock { pid = p; if stopped { kill(-p, SIGTERM) } } }
        fileprivate func ended() { lock.withLock { pid = 0 } }
        func stop() { lock.withLock { stopped = true; if pid > 0 { kill(-pid, SIGTERM) } } }
        var wasStopped: Bool { lock.withLock { stopped } }
    }

    /// Waits for the end: call it off the main thread.
    static func run(_ words: [String], _ handle: Handle? = nil, line: (Data) -> Void) -> Result {
        var out: [Int32] = [0, 0], err: [Int32] = [0, 0]
        guard pipe(&out) == 0 else { return Result(code: -1, complaint: "no pipe") }
        guard pipe(&err) == 0 else { close(out[0]); close(out[1]); return Result(code: -1, complaint: "no pipe") }
        var files: posix_spawn_file_actions_t?, how: posix_spawnattr_t?
        posix_spawn_file_actions_init(&files)
        posix_spawnattr_init(&how)
        defer { posix_spawn_file_actions_destroy(&files); posix_spawnattr_destroy(&how) }
        posix_spawn_file_actions_addopen(&files, 0, "/dev/null", O_RDONLY, 0)
        posix_spawn_file_actions_adddup2(&files, out[1], 1)
        posix_spawn_file_actions_adddup2(&files, err[1], 2)
        posix_spawnattr_setflags(&how, Int16(POSIX_SPAWN_CLOEXEC_DEFAULT | POSIX_SPAWN_SETSID)) // none of the app's own files go along
        var args: [UnsafeMutablePointer<CChar>?] = words.map { strdup($0) } + [nil]
        defer { args.forEach { free($0) } }
        var pid: pid_t = 0
        let failed = posix_spawn(&pid, words[0], &files, &how, &args, environ)
        close(out[1]); close(err[1])
        guard failed == 0 else {
            close(out[0]); close(err[0])
            return Result(code: -1, complaint: String(cString: strerror(failed)))
        }
        handle?.began(pid)
        // Read aside, or a long complaint would fill its pipe and stop the command.
        let complaint = Pieces()
        let reader = Thread { complaint.set((try? FileHandle(fileDescriptor: err[0], closeOnDealloc: true).readToEnd()) ?? Data()) }
        reader.start()
        let lines = fdopen(out[0], "r")
        var buffer: UnsafeMutablePointer<CChar>?, size = 0
        while getline(&buffer, &size, lines) > 0, let buffer { line(Data(bytes: buffer, count: strlen(buffer))) }
        free(buffer)
        fclose(lines)
        var status: Int32 = 0
        // Left as it is until it's forgotten here: its number may go to another process once it's collected.
        var info = siginfo_t()
        while waitid(P_PID, id_t(pid), &info, WEXITED | WNOWAIT) == -1, errno == EINTR {}
        handle?.ended()
        while waitpid(pid, &status, 0) == -1, errno == EINTR {}
        return Result(code: status & 0x7F == 0 ? (status >> 8) & 0xFF : -1, complaint: String(decoding: complaint.get(), as: UTF8.self))
    }

    /// What one thread reads for another.
    private final class Pieces: @unchecked Sendable {
        private let ready = DispatchSemaphore(value: 0)
        private var data = Data()
        func set(_ d: Data) { data = d; ready.signal() }
        func get() -> Data { _ = ready.wait(timeout: .now() + 2); return data }
    }
}
#endif
