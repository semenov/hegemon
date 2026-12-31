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
 * Every text is `tr("Tasks", "Задачи")`, both languages side by side, the others by the English one (Wordbook.kt): read in a composable it's observed, so a switch redraws at once.
 * Don't keep one in a `val` that outlives the drawing.
 */
object Language {
    var tongue by mutableStateOf(Tongue.English); private set
    val russian get() = tongue == Tongue.Russian
    /** What's picked for the app; null: as the system. */
    var choice by mutableStateOf<Tongue?>(null); private set
    /** What the system's own language comes to here. */
    var system by mutableStateOf(Tongue.English); private set

    /** The languages one has picked for the phone, by their codes: what one speaks, as far as is known. */
    var spoken by mutableStateOf(emptyList<String>()); internal set

    private val own = Build.VERSION.SDK_INT >= 33

    /** Where the words lie comes first: which languages there are is found out by the files, once. */
    fun start(context: Context) {
        Wordbook.source = { name -> runCatching { context.assets.open(name).bufferedReader().use { it.readText() } }.getOrNull() }
        look(context)
    }

    /** Reads anew what's chosen, and the system's languages. */
    fun look(context: Context) {
        val code = if (own) context.getSystemService(LocaleManager::class.java).applicationLocales.languages().firstOrNull().orEmpty() else kept(context)
        val system = if (own) context.getSystemService(LocaleManager::class.java).systemLocales else Resources.getSystem().configuration.locales
        spoken = system.languages().distinct()
        set(code.ifEmpty { null }?.let { Tongue.first(listOf(it)) }, Tongue.first(system.languages()))
    }

    fun pick(context: Context, c: Tongue?) {
        if (own) context.getSystemService(LocaleManager::class.java).applicationLocales = LocaleList.forLanguageTags(c?.code.orEmpty())
        else prefs(context).edit().putString("language", c?.code.orEmpty()).apply()
        set(c, system)
    }

    internal fun set(c: Tongue?, system: Tongue) {
        this.system = system
        choice = c
        tongue = c ?: system
    }

    /** Before Android 13 the system doesn't know of our choice: its own words in the app follow from the next start on. */
    fun dress(base: Context): Context {
        val code = if (own) "" else kept(base)
        if (code.isEmpty()) return base
        return base.createConfigurationContext(Configuration().apply { setLocales(LocaleList(regional(code))) })
    }

    private fun prefs(context: Context) = context.getSharedPreferences("settings", Context.MODE_PRIVATE)
    private fun kept(context: Context) = prefs(context).getString("language", "").orEmpty()
    private fun LocaleList.languages() = List(size()) { get(it).language }

    // Dates

    private fun regional(code: String) = Locale.Builder().setLanguage(code.substringBefore('-')).setRegion(Resources.getSystem().configuration.locales[0].country.takeIf { it.length == 2 }.orEmpty()).build()

    /** The user's region, in the interface's language. */
    val locale: Locale get() = regional(tongue.code)

    /** A date by a template: "EEE", "dMMM". */
    /** Android's own; a test has another. */
    var write: (template: String, at: Date) -> String = { template, at -> locale.let { SimpleDateFormat(DateFormat.getBestDateTimePattern(it, template), it).format(at) } }
    fun date(template: String, at: Date): String = write(template, at)

    /** "1.5" as it's written in this language. */
    fun decimal(s: String) = if (tongue.decimalComma) s.replace('.', ',') else s
}

/** The mark after a sentence that is put together of parts. */
val fullStop get() = if (Language.tongue == Tongue.Japanese) "。" else "."

/** A text of the interface, in its language now. */
fun tr(english: String, russian: String) = when (val t = Language.tongue) {
    Tongue.English -> english
    Tongue.Russian -> russian
    else -> Wordbook.of(t).say(english, russian)
}

/** "3 задачи": the number with the noun in its form. */
fun many(n: Int, one: String, few: String, many: String): String {
    val d = abs(n) % 10
    val h = abs(n) % 100
    return "$n " + if (h in 11..19) many else if (d == 1) one else if (d in 2..4) few else many
}

/** The kind of computer the app is tied to: tied to a Linux machine, `trc` says "computer" where the text has "Mac". */
object Computer {
    var linux by mutableStateOf(false)

    /** What stands for "Mac" there, with what goes before or after it and changes with it. As in Language.swift. */
    private val words = mapOf(
        Tongue.English to listOf("Mac" to "computer"),
        Tongue.Russian to listOf("Маке" to "компьютере", "Мака" to "компьютера", "Маку" to "компьютеру", "Мак" to "компьютер"),
        Tongue.German to listOf("Macs" to "Computers", "Mac" to "Computer"),
        Tongue.French to listOf("le Mac" to "l’ordinateur", "Le Mac" to "L’ordinateur", "du Mac" to "de l’ordinateur", "au Mac" to "à l’ordinateur", "ce Mac" to "cet ordinateur", "Ce Mac" to "Cet ordinateur", "Mac" to "ordinateur"),
        Tongue.Spanish to listOf("Mac" to "ordenador"),
        Tongue.Portuguese to listOf("Mac" to "computador"),
        Tongue.Japanese to listOf("Mac" to "コンピュータ"),
        Tongue.Korean to listOf("Mac은" to "컴퓨터는", "Mac이" to "컴퓨터가", "Mac을" to "컴퓨터를", "Mac과" to "컴퓨터와", "Mac으로" to "컴퓨터로", "Mac" to "컴퓨터"),
    ).mapValues { (t, all) ->
        // Japanese and Korean write what follows a word right after it, so there's no end of it to look for.
        all.map { (mac, any) -> Triple(mac, Regex(if (t == Tongue.Japanese || t == Tongue.Korean) mac else "(?<![\\p{L}\\p{N}_])$mac(?![\\p{L}\\p{N}_])"), any) }
    }

    fun word(s: String, t: Tongue = Language.tongue) = words.getValue(t).fold(s) { said, (mac, whole, any) ->
        val r = whole.replace(said, any)
        if (said.startsWith(mac)) r.replaceFirstChar { it.uppercase() } else r
    }
}

/** `tr` for a text that names the Mac. */
fun trc(english: String, russian: String) = tr(english, russian).let { if (Computer.linux) Computer.word(it) else it }
