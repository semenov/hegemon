package app.lunokod

import kotlinx.serialization.Serializable
import java.net.URI
import java.net.URISyntaxException
import java.net.URLDecoder

/** A computer this device is tied to. Its own key for it lies apart (Keys.kt). */
@Serializable data class Paired(val id: String, val name: String, val relay: String, /** Its X25519 public key, base64. */ val key: String)

/**
 * A `lunokod://pair?...` link, as the computer shows it, or the https form of it, which the QR code holds (`https://<relay>/pair#...`).
 * Anybody can write one, so what's in it is checked (docs/devices.md, Links and errors).
 */
data class PairLink(val computer: Paired, /** base64url, as it came. */ val secret: String, /** Where it is in its own network. */ val direct: DirectInfo? = null) {
    val id get() = computer.id
    val name get() = computer.name
    val secretBytes get() = secret.base64URL()!!

    /** It goes through a server that isn't ours. */
    val elsewhere get() = computer.relay != Relay.default
    val host: String get() = URI(computer.relay).host

    /** It names a computer that's known, but with another key or server: it may be somebody else's. */
    fun differs(known: Paired?) = known != null && (known.key != computer.key || known.relay != computer.relay)

    companion object {
        fun of(text: String): PairLink? {
            val uri = try { URI(text.trim()) } catch (_: URISyntaxException) { return null }
            val scheme = uri.scheme?.lowercase()
            val query = when {
                (scheme == "https" || scheme == "http") && uri.path == "/pair" -> uri.rawFragment // the web page does the same before it opens the app
                (scheme == "lunokod" || scheme == "hegemon") && uri.host == "pair" -> uri.rawQuery
                else -> null
            } ?: return null
            val q = HashMap<String, String>()
            for (part in query.split('&')) {
                val value = try { URLDecoder.decode(part.substringAfter('=', ""), "UTF-8") } catch (_: IllegalArgumentException) { return null }
                q.putIfAbsent(part.substringBefore('='), value) // "+" is a space there, as Go writes it
            }
            val relay = Relay.address(q["relay"].orEmpty()) ?: return null
            val id = q["mac"]?.takeIf(::isID) ?: return null
            val key = q["key"]?.base64URL()?.takeIf { it.size == 32 } ?: return null
            val secret = q["secret"]?.takeIf { it.base64URL()?.isNotEmpty() == true } ?: return null
            val name = q["name"].orEmpty().split(Regex("\\s+")).filter { it.isNotEmpty() }.joinToString(" ").take(60).ifEmpty { "Mac" }
            return PairLink(Paired(id, name, relay, key.base64()), secret, q["at"]?.let(DirectInfo::of))
        }

        /** 32 hex digits. */
        fun isID(s: String) = s.length == 32 && s.all { it in '0'..'9' || it in 'a'..'f' }
    }
}

object Relay {
    const val default = "wss://lunokod.semenov.ai"

    /** Its address until Dec 31, an alias of it: older links and what's kept from before are there (oldRelays in Macs.swift). */
    private const val before = "wss://hegemon.semenov.ai"
    fun now(relay: String) = if (relay == before) default else relay

    /** Where a code that was typed is looked for: a debug build may be started with another (`--es relay ws://127.0.0.1:<port>`). */
    @Volatile var forCodes = default

    /** A relay's address in one form, null if it isn't one: encrypted, a server and nothing more. A debug build takes a scratch one on this very device too. */
    fun address(s: String): String? {
        val u = try { URI(s) } catch (_: URISyntaxException) { return null }
        val scheme = u.scheme?.lowercase()
        val host = u.host?.lowercase()
        if (host.isNullOrEmpty() || u.rawUserInfo != null || u.rawQuery != null || u.rawFragment != null || u.path !in listOf("", "/")) return null
        if (scheme != "wss" && !(BuildConfig.DEBUG && scheme == "ws" && host in listOf("127.0.0.1", "localhost"))) return null
        return now("$scheme://$host" + if (u.port >= 0) ":${u.port}" else "")
    }

    fun socket(relay: String, computer: String) = "$relay/v1/phone?id=$computer"
    /** The same server for the paths by HTTP. */
    fun http(relay: String) = "http" + relay.removePrefix("ws")
}
