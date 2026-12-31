package ai.semenov.hegemon

import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.time.temporal.ChronoUnit
import java.util.Date
import java.util.Locale
import kotlin.math.roundToInt

/** Times in words, as on the iPhone (TimeStamp, TaskSpan, formatDuration). All of them unix ms. */
object Times {
    /** The phone's own setting, which goes before the language's habit. */
    var is24: () -> Boolean = { true }

    private fun day(at: Long): LocalDate = Instant.ofEpochMilli(at).atZone(ZoneId.systemDefault()).toLocalDate()
    fun sameDay(a: Long, b: Long) = day(a) == day(b)
    fun isToday(at: Long) = sameDay(at, System.currentTimeMillis())

    fun clock(at: Long) = Language.date(if (is24()) "Hmm" else "hmm", Date(at))

    /** "Yesterday", "Wednesday", "Wed, 3 December": a label of its own, so with a capital in Russian too. */
    fun label(at: Long, now: Long = System.currentTimeMillis()): String {
        val days = ChronoUnit.DAYS.between(day(at), day(now))
        if (days == 0L) return tr("Today", "Сегодня")
        if (days == 1L) return tr("Yesterday", "Вчера")
        val template = if (days in 0..6) "EEEE" else if (day(at).year == day(now).year) "EEEdMMMM" else "dMMMMy"
        return Language.date(template, Date(at)).replaceFirstChar { it.uppercase() }
    }

    /** "Yesterday", "Friday, 26 December": the date always there, for what's looked at days later. */
    fun dated(at: Long, now: Long = System.currentTimeMillis()): String {
        if (ChronoUnit.DAYS.between(day(at), day(now)) in 0..1) return label(at, now)
        return Language.date(if (day(at).year == day(now).year) "EEEEdMMMM" else "dMMMMy", Date(at)).replaceFirstChar { it.uppercase() }
    }

    /** "now", "5m", "3h", then the day. */
    fun ago(at: Long, now: Long = System.currentTimeMillis()): String {
        val s = (now - at) / 1000
        if (s < 60) return tr("now", "сейчас")
        if (s < 3600) return tr("${s / 60}m", "${s / 60} мин")
        if (s < 86400) return tr("${s / 3600}h", "${s / 3600} ч")
        return Language.date(if (s < 6 * 86400) "EEE" else "dMMM", Date(at))
    }

    /** How long an answer or a step took: "3.4s", "2m 5s". */
    fun duration(ms: Long): String {
        val s = ms / 1000
        if (ms < 10_000) { val t = String.format(Locale.ROOT, "%.1f", ms / 1000.0); return tr("${t}s", "${t.replace('.', ',')} с") }
        if (s < 60) return tr("${s}s", "$s с")
        return tr("${s / 60}m ${s % 60}s", "${s / 60} мин ${s % 60} с")
    }

    /** Of what goes on now, in whole seconds: "45s", "12m 3s", "3h 12m". */
    fun running(ms: Long): String {
        val s = ms / 1000
        if (s >= 3600) return tr("${s / 3600}h ${s / 60 % 60}m", "${s / 3600} ч ${s / 60 % 60} мин")
        return if (s < 60) tr("${s}s", "$s с") else duration(ms)
    }

    /** "38m", "1.4h": a time as long as a task. */
    fun span(ms: Long): String {
        val m = ms / 60000.0
        if (m < 1) return tr("<1m", "<1 мин")
        return if (m < 99.5) tr("${m.roundToInt()}m", "${m.roundToInt()} мин") else hours(m / 60)
    }
    private fun count(h: Double) = if (h < 9.95) String.format(Locale.ROOT, "%.1f", h).removeSuffix(".0") else "${h.roundToInt()}"
    private fun hours(h: Double) = count(h).let { tr("${it}h", "${it.replace('.', ',')} ч") }

    private const val DASH = "\u2060–\u2060" // no line ends at it
    /** "5–20m", "30m–2h", of minutes. */
    fun range(low: Int, high: Int): String {
        if (high < 90) return tr("$low$DASH${high}m", "$low$DASH$high мин")
        val from = if (low < 60) tr("${low}m", "$low мин") else count(low / 60.0).let { if (Language.russian) it.replace('.', ',') else it }
        return from + DASH + hours(high / 60.0)
    }

    /** When a used-up limit is back. */
    fun back(at: Long, now: Long): String {
        if (at <= now) return tr("It has reset: send the message again", "Лимит уже обновился: отправьте сообщение ещё раз")
        return if (at - now >= 86400_000) tr("Resets ", "Обновится: ") + far(at, now) else tr("Resets at ", "Обновится в ") + clock(at) + inTime(at, now)
    }
    private fun far(at: Long, now: Long) = Language.date((if (at - now < 6 * 86400_000) "EEEE" else "dMMMM") + if (is24()) "Hmm" else "hmm", Date(at))
    private fun inTime(at: Long, now: Long): String { val m = (at - now) / 60000; return if (m < 1) "" else if (m < 60) tr(" · in $m min", " · через $m мин") else tr(" · in ${m / 60} h ${m % 60} min", " · через ${m / 60} ч ${m % 60} мин") }

    /** Under an answer that a limit broke off: when the chat goes on by itself. `known`: when the limit resets; else the computer only looks again then. */
    fun goesOn(at: Long, known: Boolean, now: Long): String {
        if (at <= now) return tr("Goes on by itself any moment now", "Сейчас продолжу сам")
        val days = at - now >= 86400_000; val time = if (days) far(at, now) else clock(at) + inTime(at, now)
        return (if (!known) tr("When the limit resets isn't known. It tries again by itself at ", "Когда обновится лимит, неизвестно. Попробую сам в ")
            else if (days) tr("Goes on by itself: ", "Продолжу сам: ") else tr("Goes on by itself at ", "Продолжу сам в ")) + time
    }
}
