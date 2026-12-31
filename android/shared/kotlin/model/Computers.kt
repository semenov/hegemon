package ai.semenov.hegemon

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.IOException

/**
 * The computers this device is tied to, each with a store of its own: what's on the way to one can't land in another, and its list is there again at
 * once. One is on the screen and gets the list; the others are only asked who waits there, while the menu with them is open (Computers.swift).
 */
class Computers(private val world: World, /** What this phone is called, for the computer's list of devices. */ private val device: () -> String) {
    private val kept = world.disk.computers()
    var all by mutableStateOf(kept.all); private set
    private val stores = HashMap<String, Store>()
    var current by mutableStateOf((kept.all.find { it.id == kept.current } ?: kept.all.firstOrNull())?.let(::store)); private set
    val tying = Tying()

    /** A notification that was tapped, until the page it leads to is opened. */
    var arrived by mutableStateOf<Place?>(null)

    private var active = false
    private var watching: Job? = null

    fun store(c: Paired) = stores.getOrPut(c.id) { Store(c, world) }
    private val others get() = all.filter { it.id != current?.computer?.id }.map(::store)

    /** What was shared and still waits goes, to whichever computer: when the app opens, and when the system wakes it for that. False: some of it still waits. */
    suspend fun sendShared(): Boolean { for (c in all) if (world.outbox.all.any { it.computer == c.id }) world.outbox.resume(store(c)); return !world.outbox.waiting }

    fun start() { active = true; world.scope.launch { sendShared() }; current?.start(); others.forEach { it.askAttention() } }
    fun pause() { active = false; watching?.cancel(); current?.pause() }
    /** The others are told as they're asked how they are. */
    fun addressChanged() { if (active) { current?.addressChanged(); others.forEach { it.askAttention() } } }
    /** The computer on the screen and the page on top, while the app is in front. */
    val onScreen get() = current?.takeIf { active }?.let { it.computer.id to it.page }
    /** Over to the computer that a notification came from; from one this phone isn't tied to any more a tap only opens the app. */
    fun arrive(computer: String, place: Place) { if (show(computer)) arrived = place }
    fun networkChanged() { stores.values.toList().forEach { it.networkChanged() } }
    /** The network at home, and the leave to go into it. */
    val local get() = world.local
    fun nearChanged() { stores.values.toList().forEach { it.nearChanged() } }

    /** Goes over to another computer; false if this device isn't tied to it. */
    fun show(id: String): Boolean {
        if (id == current?.computer?.id) return true
        val c = all.find { it.id == id } ?: return false
        world.disk.save(Disk.Computers(all, id))
        val was = current
        current = store(c)
        was?.stepAside()
        if (active) start()
        return true
    }

    /** Takes one away; the one on the screen gives way to the first of the rest. */
    fun forget(id: String) {
        val c = all.find { it.id == id } ?: return
        val left = all - c
        val next = if (current?.computer?.id == id) left.firstOrNull()?.id else current?.computer?.id
        store(c).leave()
        world.told.forget(id)
        stores.remove(id)
        world.disk.save(Disk.Computers(left, next))
        world.keys.delete(id)
        world.disk.forget(id)
        world.outbox.forget(id)
        all = left
        if (next != current?.computer?.id) { current = left.firstOrNull()?.let(::store); if (active) start() }
    }

    /** The menu with the computers opened or closed: the others are asked again and again while it's open. */
    fun watch(on: Boolean) {
        watching?.cancel()
        if (on) watching = world.scope.launch { while (true) { others.forEach { it.askAttention() }; delay(5_000) } }
    }

    private fun paired(c: Paired, direct: DirectInfo?) {
        val list = all.map { if (it.id == c.id) c else it }.let { if (c in it) it else it + c }
        world.disk.save(Disk.Computers(list, c.id))
        Whereabouts(c.id, world.disk).learn(direct) // at home it's there without the relay from the first moment
        all = list
        stores.remove(c.id)?.end() // tied again: another key or server perhaps, so another connection and everything anew
        val was = current?.takeIf { it.computer.id != c.id }
        current = store(c)
        was?.stepAside()
        if (active) start()
    }

    /** A yes or a no before a computer is tied by a link that anybody may have written. */
    class Question(val title: String, val text: String, val dangerous: Boolean, internal val answer: CompletableDeferred<Boolean> = CompletableDeferred()) { fun say(yes: Boolean) { answer.complete(yes) } }

    /** Tying a computer. It goes on whatever becomes of the screen: turned, its page is built anew. */
    inner class Tying {
        /** Those tied already. */
        val tied get() = all
        /** The computer's name while it's being connected, "" while that isn't known. */
        var going by mutableStateOf<String?>(null); private set
        var error by mutableStateOf<String?>(null)
        var question by mutableStateOf<Question?>(null); private set
        /** Before the system asks about the local network: a page of ours says why. It's answered once the system's question is. */
        var telling by mutableStateOf<Question?>(null); private set
        /** How many were tied since the app started: the page that did it can go. */
        var done by mutableStateOf(0); private set

        /** The digits, or the link itself, as they were typed or scanned. */
        fun typed(text: String) {
            val link = PairLink.of(text)
            val code = PairCode.of(text)
            if (link != null) typed(link)
            else if (code != null) run("") { val l = withContext(world.io) { code.link(world.net) }; going = l.name; tie(l) }
            else error = tr("That isn't a code: it has nine digits.", "Это не код: в нём девять цифр.")
        }

        fun typed(link: PairLink) = run(link.name) { tie(link) }

        /** A `hegemon://` link that the phone opened. Any page or message can hold one, so it's asked about, unless there's nothing to lose. */
        fun opened(l: PairLink) {
            val now = current
            val known = all.find { it.id == l.id }
            run(l.name) {
                val about = when {
                    now == null -> null
                    now.computer.id == l.id -> tr("This device is connected to it already.", "Это устройство уже к нему подключено.")
                    else -> tr("The app will go over to its chats. ${now.computer.name} stays connected: tap the computer's name on the main screen to go back.",
                        "Приложение перейдёт к его чатам. ${now.computer.name} останется подключён: чтобы вернуться, нажмите на имя компьютера на главном экране.")
                }
                val again = known != null && store(known).connection == Connection.Offline(Trouble.Removed)
                if (l.differs(known) || l.elsewhere || now != null && !again) sure(l, known, about)
                tie(l, asked = true)
            }
        }

        private fun run(name: String, work: suspend () -> Unit) {
            if (going != null) return
            going = name
            error = null
            world.scope.launch {
                try { work(); done++ } catch (e: CancellationException) { if (e !is SaidNo) throw e } catch (e: Exception) { Log.add("couldn't tie: ${e.brief}"); error = world.net.plain(e).shown } finally { going = null }
            }
        }

        private inner class SaidNo : CancellationException("said no")

        private suspend fun sure(l: PairLink, known: Paired?, about: String? = null) {
            val different = l.differs(known)
            val text = if (different && known != null) listOf(
                if (known.key != l.computer.key) tr("This link has another key than ${known.name} had when you connected it. It may lead to somebody else's computer.",
                    "Ключ в этой ссылке не тот, что был у ${known.name} при подключении. Она может вести на чужой компьютер.")
                else tr("${known.name} was reached through another server until now.", "Раньше связь с ${known.name} шла через другой сервер.")) else listOfNotNull(about)
            val q = Question(tr("Connect to ${l.name}?", "Подключиться к ${l.name}?"), (text +
                listOfNotNull(if (l.elsewhere) tr("The link goes through the server ${l.host}, not Lunokod's own.", "Ссылка ведёт через сервер ${l.host}, а не через сервер Lunokod.") else null,
                    if (different || l.elsewhere) tr("Connect only if you made this link yourself just now.", "Подключайтесь, только если вы сами только что получили эту ссылку.") else null)).joinToString("\n\n"), different)
            question = q
            try { if (!q.answer.await()) throw SaidNo() } finally { question = null }
        }

        /** `asked`: the person has said yes to this very link, with another key or server and all. */
        private suspend fun tie(l: PairLink, asked: Boolean = false) {
            val known = all.find { it.id == l.id }
            if (!asked && l.differs(known)) sure(l, known)
            if (world.local.offers(l.direct)) {
                val q = Question("", "", false)
                telling = q
                try { if (!q.answer.await()) throw SaidNo() } finally { telling = null }
            }
            withContext(world.io) {
                // Tied to it before: with the same key, so that it's the same device there. Kept before it's told, so that a phone which can't keep it isn't on the computer's list.
                val own = world.keys.get(l.id) ?: Crypto.bytes(32).also { key ->
                    try { world.keys.set(l.id, key) } catch (e: Exception) {
                        Log.add("couldn't keep the key: ${e.brief}")
                        throw RelayError.Refused(tr("Couldn't save this phone's key in its secure storage.", "Не удалось сохранить ключ телефона в его защищённом хранилище."))
                    }
                }
                suspend fun shake(p: Handshake.Pairing?) = Handshake.shake(world.net.connect(Relay.socket(l.computer.relay, l.id)), l.computer.key.base64(), own, p, world.timing.handshake).socket.close()
                val pairing = Handshake.Pairing(l.secretBytes, device())
                // In the same network without the relay, so without the internet too
                val port = portHere(l.id); val near = if (port != null) Here else world.net.near; val at = if (port != null) DirectInfo(port, listOf(Here.ADDRESS)) else l.direct
                val word = if (near == null || at == null) null else {
                    val made = ArrayList<RelaySocket>()
                    try { attempt { world.net.directly(near, at, l.computer, own, made, pairing) }.exceptionOrNull() ?: return@withContext Log.add("tied directly") } finally { made.closeBut(null) }
                }
                try { shake(pairing) } catch (e: IOException) {
                    if (word is RelayError.Refused && e.nowhere) throw word
                    if (e !is RelayError.Lost && e !is RelayError.Timeout && (word == null || e !is RelayError.Refused)) throw e
                    try { shake(null) } catch (no: RelayError) { throw e } // only the answer may have been lost, and the code is used up: if the computer knows us now, all is well
                }
                Log.add("tied")
            }
            paired(l.computer, l.direct)
        }
    }
}
