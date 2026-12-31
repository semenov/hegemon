package ai.semenov.hegemon

import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonObject
import java.io.File
import java.io.IOException

/** What's kept on the phone: the computers, and the last list of each for a start without a connection. In a folder that no backup takes (Keys.kt). */
class Disk(private val dir: File) {
    @Serializable data class Computers(val all: List<Paired> = emptyList(), val current: String? = null)

    private val computersFile = File(dir, "computers.json")
    private fun listFile(id: String) = File(dir, "lists/$id.json")

    @Synchronized fun computers(): Computers {
        val o = computersFile.takeIf { it.exists() }?.readBytes()?.json() ?: return Computers()
        return Computers(o["all"].readRows(Paired.serializer()), o.text("current"))
    }

    /** Throws if it can't be written: a computer that's tied but forgotten at the next start is worse than an error now. */
    @Synchronized fun save(c: Computers) = computersFile.writeAside(wire.encodeToString(Computers.serializer(), c).toByteArray())

    @Synchronized fun list(id: String): JsonObject? = try { listFile(id).takeIf { it.exists() }?.readBytes()?.json() } catch (_: IOException) { null }
    /** Not of a computer forgotten meanwhile. */
    @Synchronized fun saveList(id: String, m: JsonObject) {
        try { if (computers().all.any { it.id == id }) listFile(id).writeAside(m.toString().toByteArray()) } catch (e: IOException) { Log.add("couldn't keep the list: ${e.brief}") }
    }
    @Synchronized fun forget(id: String) { listFile(id).delete(); wayFile(id).delete(); File(dir, "drafts/$id").deleteRecursively() }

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

    private val speechFile = File(dir, "speech.json")
    @Synchronized fun speech(): Speech.Kept? = try { speechFile.takeIf { it.exists() }?.readBytes()?.json()?.read(Speech.Kept.serializer()) } catch (_: IOException) { null }
    @Synchronized fun saveSpeech(k: Speech.Kept) = written("the speech model's choice") { speechFile.writeAside(wire.encodeToString(Speech.Kept.serializer(), k).toByteArray()) }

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
        if (d.text.isEmpty()) f.delete() else written("a draft") { if (computers().all.any { it.id == computer }) f.writeAside(wire.encodeToString(Draft.serializer(), d).toByteArray()) }
    }
    private fun written(what: String, write: () -> Unit) = try { write(); true } catch (e: IOException) { Log.add("couldn't keep $what: ${e.brief}"); false }
}
