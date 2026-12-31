package ai.semenov.hegemon

import android.app.LocaleManager
import android.content.Context
import android.content.res.Configuration
import android.content.res.Resources
import android.os.Build
import android.os.LocaleList
import android.text.format.DateFormat
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale
import kotlin.math.abs

/**
 * The interface's language, as on the iPhone (Language.swift, docs/language.md): the system's unless another is picked in the app.
 * From Android 13 the choice is kept where the system has its own for each app (Settings, App languages), so the two never disagree; before, by us.
 *
 * Every text is `tr("Tasks", "Задачи")`, both languages side by side: read in a composable it's observed, so a switch redraws at once.
 * Don't keep one in a `val` that outlives the drawing.
 */
object Language {
    enum class Choice(val code: String) { System(""), English("en"), Russian("ru") }

    var russian by mutableStateOf(false); private set
    var choice by mutableStateOf(Choice.System); private set
    /** What the system's own language comes to here. */
    var systemRussian by mutableStateOf(false); private set

    /** The languages one has picked for the phone, by their codes: what one speaks, as far as is known. */
    var spoken by mutableStateOf(emptyList<String>()); internal set

    private val own = Build.VERSION.SDK_INT >= 33

    fun start(context: Context) = look(context)

    /** Reads anew what's chosen, and the system's languages. */
    fun look(context: Context) {
        val code = if (own) context.getSystemService(LocaleManager::class.java).applicationLocales.languages().firstOrNull().orEmpty() else kept(context)
        val system = if (own) context.getSystemService(LocaleManager::class.java).systemLocales else Resources.getSystem().configuration.locales
        spoken = system.languages().distinct()
        set(Choice.entries.firstOrNull { it.code == code } ?: Choice.System, isRussian(system.languages()))
    }

    fun pick(context: Context, c: Choice) {
        if (own) context.getSystemService(LocaleManager::class.java).applicationLocales = LocaleList.forLanguageTags(c.code)
        else prefs(context).edit().putString("language", c.code).apply()
        set(c, systemRussian)
    }

    internal fun set(c: Choice, system: Boolean) {
        systemRussian = system
        choice = c
        russian = if (c == Choice.System) system else c == Choice.Russian
    }

    /** Before Android 13 the system doesn't know of our choice: its own words in the app follow from the next start on. */
    fun dress(base: Context): Context {
        val code = if (own) "" else kept(base)
        if (code.isEmpty()) return base
        return base.createConfigurationContext(Configuration().apply { setLocales(LocaleList(regional(code))) })
    }

    /** Of the languages one has picked, in their order, the first that we speak. */
    fun isRussian(languages: List<String>) = languages.firstOrNull { it == "en" || it == "ru" } == "ru"

    private fun prefs(context: Context) = context.getSharedPreferences("settings", Context.MODE_PRIVATE)
    private fun kept(context: Context) = prefs(context).getString("language", "").orEmpty()
    private fun LocaleList.languages() = List(size()) { get(it).language }

    // Dates

    private fun regional(code: String) = Locale.Builder().setLanguage(code).setRegion(Resources.getSystem().configuration.locales[0].country.takeIf { it.length == 2 }.orEmpty()).build()

    /** The user's region, in the interface's language. */
    val locale: Locale get() = regional(if (russian) "ru" else "en")

    /** A date by a template: "EEE", "dMMM". */
    /** Android's own; a test has another. */
    var write: (template: String, at: Date) -> String = { template, at -> locale.let { SimpleDateFormat(DateFormat.getBestDateTimePattern(it, template), it).format(at) } }
    fun date(template: String, at: Date): String = write(template, at)
}

/** A text of the interface, in its language now. */
fun tr(english: String, russian: String) = if (Language.russian) russian else english

/** "3 задачи": the number with the noun in its form. */
fun many(n: Int, one: String, few: String, many: String): String {
    val d = abs(n) % 10
    val h = abs(n) % 100
    return "$n " + if (h in 11..19) many else if (d == 1) one else if (d in 2..4) few else many
}

/** The kind of computer the app is tied to: tied to a Linux machine, `trc` says "computer" where the text has "Mac". */
object Computer {
    var linux by mutableStateOf(false)

    private val words = listOf("Маке" to "компьютере", "Мака" to "компьютера", "Маку" to "компьютеру", "Мак" to "компьютер", "Mac" to "computer")
        .map { (mac, any) -> Triple(mac, Regex("(?<![\\p{L}\\p{N}_])$mac(?![\\p{L}\\p{N}_])"), any) }

    fun word(s: String) = words.fold(s) { t, (mac, whole, any) ->
        val r = whole.replace(t, any)
        if (t.startsWith(mac)) r.replaceFirstChar { it.uppercase() } else r
    }
}

/** `tr` for a text that names the Mac. */
fun trc(english: String, russian: String) = tr(english, russian).let { if (Computer.linux) Computer.word(it) else it }
