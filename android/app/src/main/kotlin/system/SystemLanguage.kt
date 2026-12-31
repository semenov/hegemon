package ai.semenov.hegemon

import android.app.LocaleManager
import android.content.Context
import android.content.res.Configuration
import android.content.res.Resources
import android.os.Build
import android.os.LocaleList
import android.text.format.DateFormat
import java.util.Locale

// The system's language and ours in it (Language.kt). From Android 13 the choice is kept where the system has its own for each app (Settings, App
// languages), so the two never disagree; before, by us.

private val own = Build.VERSION.SDK_INT >= 33

/** Where the words lie comes first: which languages there are is found out by the files, once. */
fun Language.start(context: Context) {
    Wordbook.source = { name -> runCatching { context.assets.open(name).bufferedReader().use { it.readText() } }.getOrNull() }
    look(context)
}

/** Reads anew what's chosen, and the system's languages. */
fun Language.look(context: Context) {
    val code = if (own) context.getSystemService(LocaleManager::class.java).applicationLocales.languages().firstOrNull().orEmpty() else kept(context)
    val system = if (own) context.getSystemService(LocaleManager::class.java).systemLocales else Resources.getSystem().configuration.locales
    spoken = system.languages().distinct()
    set(code.ifEmpty { null }?.let { Tongue.first(listOf(it)) }, Tongue.first(system.languages()))
}

fun Language.pick(context: Context, c: Tongue?) {
    if (own) context.getSystemService(LocaleManager::class.java).applicationLocales = LocaleList.forLanguageTags(c?.code.orEmpty())
    else prefs(context).edit().putString("language", c?.code.orEmpty()).apply()
    set(c, system)
}

/** Before Android 13 the system doesn't know of our choice: its own words in the app follow from the next start on. */
fun Language.dress(base: Context): Context {
    val code = if (own) "" else kept(base)
    if (code.isEmpty()) return base
    return base.createConfigurationContext(Configuration().apply { setLocales(LocaleList(regional(code))) })
}

private fun prefs(context: Context) = context.getSharedPreferences("settings", Context.MODE_PRIVATE)
private fun kept(context: Context) = prefs(context).getString("language", "").orEmpty()
private fun LocaleList.languages() = List(size()) { get(it).language }

internal fun systemCountry(): String = Resources.getSystem().configuration.locales[0].country
/** "d MMM" for "dMMM", as this language writes it. */
internal fun datePattern(l: Locale, template: String): String = DateFormat.getBestDateTimePattern(l, template)
