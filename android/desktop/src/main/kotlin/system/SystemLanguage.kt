package ai.semenov.hegemon

import java.time.chrono.IsoChronology
import java.time.format.DateTimeFormatterBuilder
import java.time.format.FormatStyle
import java.util.Locale

// The system's language and ours in it (Language.kt), as in app/src/main/kotlin/system/SystemLanguage.kt.

private val ours: Locale = Locale.getDefault()

fun Language.start() {
    Wordbook.source = { name -> resource("words/$name")?.decodeToString() }
    Times.is24 = { 'H' in DateTimeFormatterBuilder.getLocalizedDateTimePattern(null, FormatStyle.SHORT, IsoChronology.INSTANCE, ours) }
    spoken = listOf(ours.language)
    set(ThisComputer["language"]?.let { Tongue.first(listOf(it)) }, Tongue.first(listOf(ours.language)))
}
@Suppress("UnusedReceiverParameter") fun Language.pick(shell: Shell, c: Tongue?) { ThisComputer["language"] = c?.code; set(c, system) }

internal fun systemCountry(): String = ours.country

/** "d MMM" for "dMMM", as this language writes it. Java wants the letters in an order of its own, and doesn't know every set of them: then the day and the month come as they do elsewhere. */
internal fun datePattern(l: Locale, template: String): String {
    val wanted = template.replace("EEEE", "eeee").groupBy { it }.mapValues { (c, n) -> c.toString().repeat(n.size) }
    val asked = "yMeEdhHms".mapNotNull { wanted[it] }.joinToString("").replace("eeee", "EEEE")
    fun of(t: String) = try { DateTimeFormatterBuilder.getLocalizedDateTimePattern(t, IsoChronology.INSTANCE, l).let(::old) } catch (_: java.time.DateTimeException) { null } catch (_: IllegalArgumentException) { null }
    of(asked)?.let { return it }
    val date = asked.filter { it in "yMEd" }; val time = asked.filter { it in "hHms" }
    val day = date.filter { it != 'E' }
    return listOfNotNull(if ('E' in date) date.filter { it == 'E' } else null, if (day.isEmpty()) null else of(day) ?: "d MMMM", if (time.isEmpty()) null else of(time) ?: "H:mm").joinToString(", ")
}

/** A weekday that stands alone is "ccc" in Java's newer patterns; `SimpleDateFormat` has only "EEE" and throws at a "c". What's in quotes stays. */
private fun old(p: String) = p.split("'").mapIndexed { i, s -> if (i % 2 == 0) s.replace('c', 'E') else s }.joinToString("'")

internal fun resource(name: String): ByteArray? = ThisComputer::class.java.classLoader.getResourceAsStream(name)?.use { it.readBytes() }
