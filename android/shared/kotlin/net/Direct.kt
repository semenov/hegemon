package app.lunokod

import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.serialization.Serializable
import java.io.IOException

// The direct way to a computer in the same network, past the relay (docs/devices.md, Directly; Direct.swift).

/** Where a computer listens for devices in its own network (backend/direct.go): in GET /api/version and in the code's link. */
@Serializable data class DirectInfo(val port: Int, /** Its addresses, and its name there, for when they've changed. */ val at: List<String> = emptyList()) {
    /** Only what lies in a network at hand: anybody can write a link, and it must not lead the app elsewhere. Null if nothing is left. */
    val fit get() = copy(at = at.filter(::isNear).take(6)).takeIf { port in 1..65535 && it.at.isNotEmpty() }

    companion object {
        /** "47433,192.168.1.5,studio.local", as the link has it. */
        fun of(link: String) = link.split(',').let { p -> p[0].toIntOrNull()?.let { DirectInfo(it, p.drop(1)).fit } }

        fun isNear(s: String): Boolean {
            val b = s.split('.').map { p -> p.takeIf { it.length in 1..3 && it.all { c -> c in '0'..'9' } }?.toInt() ?: -1 }
            if (b.size == 4 && b.all { it in 0..255 }) return b[0] == 10 || b[0] == 172 && b[1] in 16..31 || b[0] == 192 && b[1] == 168
            return s.endsWith(".local") && s.length in 7..79 && s.all { it in 'a'..'z' || it in 'A'..'Z' || it in '0'..'9' || it == '-' || it == '.' }
        }
    }
}

/** The way to a computer that's the very one the app runs on (`portHere`): its own address, whatever network there is, and without any. */
object Here { const val ADDRESS = "127.0.0.1" }

/** Where one computer is in its network, and whether going there worked the last time. On the disk, for a start at home without the internet. */
class Whereabouts(private val id: String, private val disk: Disk) {
    @Serializable data class Kept(val direct: DirectInfo? = null, val worked: Boolean = false)

    private val lock = Any()
    private var read: Kept? = null
    private var kept: Kept
        get() = read ?: (disk.way(id) ?: Kept()).also { read = it }
        set(k) { if (k != kept) { read = k; disk.saveWay(id, k) } }

    val direct get() = synchronized(lock) { kept.direct?.fit }
    val worked get() = synchronized(lock) { kept.worked }
    /** True if it's news. None said is no news: the server may be between two networks. */
    fun learn(d: DirectInfo?) = synchronized(lock) { val fit = d?.fit; (fit != null && fit != kept.direct).also { if (it) kept = kept.copy(direct = fit) } }
    fun went(direct: Boolean) = synchronized(lock) { kept = kept.copy(worked = direct) }
}

/**
 * Opens a connection straight to the computer, at the first of its addresses where it really is: one may be another device's by now, and in somebody
 * else's network anybody may answer there. So it counts only once the computer has said something sealed (`Handshake.shake`, `direct`).
 * Who refuses there is asked again for so long (`again`, ms), and the first refusal is told (`refused`): a server going over to a new version is there within a second.
 * Whoever calls it closes what's in `made` but the one it takes (`closeBut`): a result may be lost on its way back if the caller is cancelled.
 */
suspend fun Net.directly(near: Any, info: DirectInfo, computer: Paired, own: ByteArray, made: MutableCollection<RelaySocket>, pairing: Handshake.Pairing? = null, again: Long = 0, refused: () -> Unit = {}): Opened = coroutineScope {
    val came = Channel<Result<Opened>>(Channel.UNLIMITED)
    val turn = Mutex() // one handshake after another: a code is good for one
    val tries = info.at.map { host ->
        launch {
            came.send(attempt {
                var left = again / AGAIN
                var open: RelaySocket? = null
                while (open == null) {
                    val s = connect(host, info.port, near).also { made += it }
                    attempt { within(4_000) { s.ready() } }.onSuccess { open = s }.onFailure { e ->
                        made -= s; s.close()
                        if (!e.isRefusal) throw e
                        refused()
                        if (left-- <= 0) throw e
                        delay(AGAIN)
                    }
                }
                val socket = open
                turn.withLock { Handshake.shake(socket, computer.key.base64(), own, pairing, 3_000, direct = computer.id) }
            })
        }
    }
    try {
        var why: Throwable = RelayError.Lost()
        for (n in tries) {
            val r = came.receive()
            r.getOrNull()?.let { return@coroutineScope it }
            // What the computer said is worth more than that nobody was at another of its addresses
            r.exceptionOrNull()?.let { if (why !is RelayError || why is RelayError.Lost || why is RelayError.Timeout) why = it }
        }
        throw why
    } finally { tries.forEach { it.cancel() } }
}

private const val AGAIN = 200L

/** The address is right as far as it goes, but nobody listens there. Android's word for it, and Java's on a computer. */
private val Throwable.isRefusal get() = generateSequence(this) { it.cause }.take(5).any { e -> e is IOException && e.message.orEmpty().let { "ECONNREFUSED" in it || "Connection refused" in it } }

fun MutableCollection<RelaySocket>.closeBut(taken: RelaySocket?) { forEach { if (it !== taken) it.close() }; clear() }

/** `runCatching` that lets a cancellation through. */
suspend fun <T> attempt(block: suspend () -> T): Result<T> = try { Result.success(block()) } catch (e: CancellationException) { throw e } catch (e: Exception) { Result.failure(e) }

/** Whether the relay led nowhere at all, so that nobody there could say anything of the computer. */
val Throwable.nowhere get() = this is RelayError.NoRelay || this is RelayError.NoInternet || this is RelayError.Lost || this is RelayError.Timeout || this is IOException && this !is RelayError
