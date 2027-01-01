package app.lunokod

import java.io.File
import java.io.IOException
import java.io.OutputStream
import java.util.UUID
import kotlinx.serialization.Serializable
import kotlinx.serialization.builtins.MapSerializer
import kotlinx.serialization.builtins.SetSerializer
import kotlinx.serialization.builtins.serializer
import kotlinx.serialization.json.JsonObject

/** What's kept on the phone: the computers, and the last list of each for a start without a connection. In a folder that no backup takes (Keys.kt). */
class Disk(private val dir: File) {
    @Serializable data class Computers(val all: List<Paired> = emptyList(), val current: String? = null)

    private val computersFile = File(dir, "computers.json")
    private fun listFile(id: String) = File(dir, "lists/$id.json")

    @Synchronized fun computers(): Computers {
        val o = computersFile.takeIf { it.exists() }?.readBytes()?.json() ?: return Computers()
        return Computers(o["all"].readRows(Paired.serializer()).map { it.copy(relay = Relay.now(it.relay)) }, o.text("current"))
    }

    /** Throws if it can't be written: a computer that's tied but forgotten at the next start is worse than an error now. */
    @Synchronized fun save(c: Computers) = computersFile.writeAside(wire.encodeToString(Computers.serializer(), c).toByteArray())

    @Synchronized fun list(id: String): JsonObject? = try { listFile(id).takeIf { it.exists() }?.readBytes()?.json() } catch (_: IOException) { null }
    /** Not of a computer forgotten meanwhile. */
    @Synchronized fun saveList(id: String, m: JsonObject) {
        try { if (computers().all.any { it.id == id }) listFile(id).writeAside(m.toString().toByteArray()) } catch (e: IOException) { Log.add("couldn't keep the list: ${e.brief}") }
    }
    @Synchronized fun forget(id: String) { listFile(id).delete(); wayFile(id).delete(); foldersFile(id).delete(); triedFile(id).delete(); File(dir, "drafts/$id").deleteRecursively(); File(dir, "pictures/$id").deleteRecursively() }

    /** The folders open in each project's files, by its name. */
    private fun foldersFile(id: String) = File(dir, "folders/$id.json")
    @Synchronized fun folders(id: String): Map<String, Set<String>> = try { foldersFile(id).takeIf { it.exists() }?.readBytes()?.json()?.read(openFolders) } catch (_: IOException) { null }.orEmpty()
    @Synchronized fun saveFolders(id: String, all: Map<String, Set<String>>) = written("the open folders") { if (computers().all.any { it.id == id }) foldersFile(id).writeAside(wire.encodeToString(openFolders, all).toByteArray()) }
    private val openFolders = MapSerializer(String.serializer(), SetSerializer(String.serializer()))

    // The direct way (net/Direct.kt)

    private fun wayFile(id: String) = File(dir, "ways/$id.json")
    @Synchronized fun way(id: String): Whereabouts.Kept? = try { wayFile(id).takeIf { it.exists() }?.readBytes()?.json()?.read(Whereabouts.Kept.serializer()) } catch (_: IOException) { null }
    @Synchronized fun saveWay(id: String, k: Whereabouts.Kept) {
        try { if (computers().all.any { it.id == id }) wayFile(id).writeAside(wire.encodeToString(Whereabouts.Kept.serializer(), k).toByteArray()) } catch (e: IOException) { Log.add("couldn't keep the way: ${e.brief}") }
    }
    private val askedFile = File(dir, "ways/asked")
    /** We've said why, and the system has asked about the local network. */
    var askedNear: Boolean
        get() = askedFile.exists()
        set(yes) { try { if (yes) askedFile.writeAside(ByteArray(0)) else askedFile.delete() } catch (e: IOException) { Log.add("couldn't keep that it was asked: ${e.brief}") } }

    /** This phone's own speech model (OwnSpeech.kt), and beside it one that's coming. */
    val speechModels = File(dir, "speech")
    private val speechFile = File(dir, "speech.json")
    @Synchronized fun speech(): Speech.Kept? = try { speechFile.takeIf { it.exists() }?.readBytes()?.json()?.read(Speech.Kept.serializer()) } catch (_: IOException) { null }
    @Synchronized fun saveSpeech(k: Speech.Kept) = written("the speech model's choice") { speechFile.writeAside(wire.encodeToString(Speech.Kept.serializer(), k).toByteArray()) }

    /** A newer version of the app, whole or on its way here (AppUpdate.kt). */
    val updates = File(dir, "update")

    private val consentFile = File(dir, "consent.json")
    @Synchronized fun consent(): Consent.Kept? = try { consentFile.takeIf { it.exists() }?.readBytes()?.json()?.read(Consent.Kept.serializer()) } catch (_: IOException) { null }
    @Synchronized fun saveConsent(k: Consent.Kept) = written("the consent") { consentFile.writeAside(wire.encodeToString(Consent.Kept.serializer(), k).toByteArray()) }

    // What's written and not sent (Outbox.kt)

    private fun unsentFile(id: String) = File(dir, "outbox/$id.json")
    @Synchronized fun unsent(): List<Unsent> = File(dir, "outbox").listFiles { f -> f.extension == "json" }.orEmpty().mapNotNull { f -> try { f.readBytes().json()?.read(Unsent.serializer()) } catch (_: IOException) { null } }
    /** False: it couldn't be written. */
    @Synchronized fun keep(m: Unsent) = written("a message") { unsentFile(m.id).writeAside(wire.encodeToString(Unsent.serializer(), m).toByteArray()) }
    @Synchronized fun dropUnsent(id: String) { unsentFile(id).delete() }

    /** Named by its hash: a box's name has a project's in it. */
    private fun draftFile(computer: String, box: String) = File(dir, "drafts/$computer/${Crypto.sha(box.toByteArray()).take(16).joinToString("") { "%02x".format(it) }}.json")
    @Synchronized fun draft(computer: String, box: String): Draft? = try { draftFile(computer, box).takeIf { it.exists() }?.readBytes()?.json()?.read(Draft.serializer()) } catch (_: IOException) { null }
    @Synchronized fun keepDraft(computer: String, box: String, d: Draft) = draftFile(computer, box).let { f ->
        if (d.copy(tried = null) == Draft()) f.delete() else written("a draft") { if (computers().all.any { it.id == computer }) f.writeAside(wire.encodeToString(Draft.serializer(), d).toByteArray()) }
    }

    /** The numbers of answers that may have arrived (SameAgain), by their place. */
    private fun triedFile(id: String) = File(dir, "tried/$id.json")
    private val triedAnswers = MapSerializer(String.serializer(), SameAgain.Tried.serializer())
    @Synchronized fun tried(id: String): Map<String, SameAgain.Tried> = try { triedFile(id).takeIf { it.exists() }?.readBytes()?.json()?.read(triedAnswers) } catch (_: IOException) { null }.orEmpty()
    @Synchronized fun saveTried(id: String, all: Map<String, SameAgain.Tried>) {
        if (all.isEmpty()) triedFile(id).delete() else written("an answer's number") { if (computers().all.any { it.id == id }) triedFile(id).writeAside(wire.encodeToString(triedAnswers, all).toByteArray()) }
    }

    // Messages' pictures as the chat shows them (OpenChat.sent): over the limit those put there first go, and come from the computer again

    private fun pictureFile(computer: String, key: String) = File(dir, "pictures/$computer/${Crypto.sha(key.toByteArray()).take(16).joinToString("") { "%02x".format(it) }}")
    fun picture(computer: String, key: String): ByteArray? = try { pictureFile(computer, key).takeIf { it.exists() }?.readBytes() } catch (_: IOException) { null }
    @Synchronized fun keepPicture(computer: String, key: String, bytes: ByteArray, most: Long = 60L shl 20) {
        if (computers().all.none { it.id == computer }) return
        val new = pictureFile(computer, key); written("a picture") { new.writeAside(bytes) }
        val all = File(dir, "pictures/$computer").listFiles().orEmpty(); var sum = all.sumOf { it.length() }
        // Never the one just put there: two of the same millisecond, or a clock set back, and it would be taken for the oldest
        if (sum > most) for (f in all.filter { it != new }.sortedBy { it.lastModified() }) { if (sum <= most) break; sum -= f.length(); f.delete() }
    }

    // What goes with them: pictures and files, each by its number (Enclosure.kt)

    fun enclosed(id: String) = File(dir, "enclosed/$id")
    /** Puts one there; what couldn't be written whole doesn't stay. Not under the lock: it may be large, and take long to come. */
    fun enclose(write: (OutputStream) -> Unit): String {
        val id = UUID.randomUUID().toString(); val f = enclosed(id)
        try { f.parentFile!!.mkdirs(); f.outputStream().use(write); return id } catch (e: Exception) { f.delete(); throw e }
    }
    fun dropEnclosed(all: List<Enclosure>) = all.forEach { enclosed(it.id).delete() }
    /** At the start: what no draft and no message has, since the app was ended in between. The last hour's may be of a page that Android is just building anew. */
    @Synchronized fun sweepEnclosed(now: Long) {
        val old = File(dir, "enclosed").listFiles().orEmpty().filter { now - it.lastModified() > 3_600_000 }.ifEmpty { return }
        // One that can't be read now may be readable later: then nothing is thrown away
        val kept = listOf("outbox", "drafts").flatMap { File(dir, it).walkTopDown().filter { f -> f.extension == "json" } }.map { f -> try { f.readBytes().json() } catch (_: IOException) { null } ?: return }
        val wanted = kept.flatMapTo(HashSet()) { it["enclosed"].readRows(Enclosure.serializer()).map { e -> e.id } }
        old.filter { it.name !in wanted }.forEach { it.delete() }
    }
    private fun written(what: String, write: () -> Unit) = try { write(); true } catch (e: IOException) { Log.add("couldn't keep $what: ${e.brief}"); false }
}
