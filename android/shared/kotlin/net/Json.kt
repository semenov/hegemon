package ai.semenov.hegemon

import kotlinx.serialization.DeserializationStrategy
import kotlinx.serialization.ExperimentalSerializationApi
import kotlinx.serialization.MissingFieldException
import kotlinx.serialization.SerializationException
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.intOrNull
import kotlinx.serialization.json.longOrNull

/** How everything from the computer is read: a field that isn't known is passed over, a null is as if it weren't there. */
val wire = Json { ignoreUnknownKeys = true; explicitNulls = false; coerceInputValues = true }

/** Null if it isn't a JSON object. */
fun ByteArray.json(): JsonObject? = try { wire.parseToJsonElement(decodeToString()) as? JsonObject } catch (_: SerializationException) { null }

fun JsonObject.text(key: String) = (this[key] as? JsonPrimitive)?.takeIf { it.isString }?.content
fun JsonObject.int(key: String) = (this[key] as? JsonPrimitive)?.intOrNull
fun JsonObject.long(key: String) = (this[key] as? JsonPrimitive)?.longOrNull
fun JsonObject.obj(key: String) = this[key] as? JsonObject
fun JsonObject.list(key: String) = this[key] as? JsonArray
fun JsonObject.bytes(key: String) = try { text(key)?.base64() } catch (_: IllegalArgumentException) { null }
/** The other end's no. */
fun JsonObject.refusal() = (this["error"] as? JsonPrimitive)?.contentOrNull?.let { RelayError.refusal(it, text("code")) }

/** What came as this type; null if it can't be read as that, and the log says which field it was, never what's in it. */
fun <T> JsonElement.read(type: DeserializationStrategy<T>): T? = try { wire.decodeFromJsonElement(type, this) } catch (e: IllegalArgumentException) {
    Log.add("can't read ${type.descriptor.serialName.substringAfterLast('.')}: ${wrong(e)}")
    null
}

/** Row by row: one that can't be read is left out alone, not the list with it. */
fun <T> JsonElement?.readRows(type: DeserializationStrategy<T>): List<T> = (this as? JsonArray)?.mapNotNull { it.read(type) }.orEmpty()

@OptIn(ExperimentalSerializationApi::class)
private fun wrong(e: IllegalArgumentException) = when (e) {
    is MissingFieldException -> e.missingFields.joinToString() + " missing"
    // The rest of the message quotes what was read
    else -> Regex("""(?:path|element):? (\$[\w.\[\]]*)""").find(e.message.orEmpty())?.groupValues?.get(1)?.let { "$it is of another type" } ?: "unreadable"
}
