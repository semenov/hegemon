package ai.semenov.hegemon

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.MotionDurationScale
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.rotate
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.delay
import java.text.Collator
import kotlin.math.PI
import kotlin.math.cos
import kotlin.math.exp
import kotlin.math.sin

/** The settings' page: which model turns the voice into text (SpeechModels.swift; docs/dictation.md, Models to choose from). */
@Composable fun SpeechPage(store: Store, back: () -> Unit) = Page(tr("Dictation", "Диктовка"), back) { SpeechModels(store) }

/** The speech models, this phone's own and the computer's, each with what it's good for, its languages and its size. On the settings' page and in a panel over a chat. */
@Composable fun SpeechModels(store: Store) {
    val speech = store.speech; val own = speech.own; val online = store.connection == Connection.Online; val can = store.server?.can("hearing") != false
    // Without a computer's word there's still the one here
    val all = speech.models(store).let { l -> if (l.any { it.id == Speech.OWN }) l else listOf(own.model) + l }.filter { it.id != Speech.OWN || speech.phones || speech.state(store, it.id) != null }
    var loading by remember { mutableStateOf<SpeechModel?>(null) }; var removing by remember { mutableStateOf<SpeechModel?>(null) }
    LaunchedEffect(store, online) { if (online && can) speech.watch(store) }
    Text(tr("Choose what turns your voice into text. It runs on your own device or computer, the sound goes nowhere else and isn't kept.",
        "Выберите, что будет превращать голос в текст. Всё работает на ваших устройствах: звук никуда больше не уходит и не сохраняется."), style = quiet(14.5))
    for (m in all) ModelCard(store, m, online, { loading = m }) { removing = m }
    if (!can) Text(Update.cannot(store.server), style = quiet(14))
    else if (!online) Text(tr("What the models are doing shows once there's a connection to the computer.", "Что с моделями, будет видно, когда появится связь с компьютером."), style = quiet(13))
    fun here(m: SpeechModel) = m.id == Speech.OWN && speech.ownPlace == Speech.Place.Phone
    val mb = own.model.mb
    loading?.let { m -> val here = here(m); Ask(tr("Download the model?", "Скачать модель?"), if (here) tr("$mb MB to this device, once.", "$mb МБ на это устройство, один раз.") else tr("${m.name}: ${m.mb} MB to the computer, once. ", "${m.name}: ${m.mb} МБ на компьютер, один раз. ") + Speech.goes, tr("Download", "Скачать"), false) { yes ->
        loading = null; if (yes) { speech.pick(m.id); if (here) own.load(store) else { speech.agree(); speech.load(store, m.id) } } } }
    removing?.let { m -> val here = here(m); Ask(tr("Remove the model?", "Удалить модель?"), if (here) tr("$mb MB come free on this device.", "На этом устройстве освободится $mb МБ.") else tr("It's deleted from the computer, for all your devices.", "Она удалится с компьютера, для всех ваших устройств."), tr("Remove", "Удалить"), true) { yes ->
        removing = null; if (yes) if (here) own.remove() else speech.remove(store, m.id) } }
}

@Composable private fun ModelCard(store: Store, its: SpeechModel, online: Boolean, load: () -> Unit, remove: () -> Unit) {
    val speech = store.speech; val both = its.id == Speech.OWN && speech.phones; val here = both && speech.ownPlace == Speech.Place.Phone; val m = if (here) speech.own.model else its; val on = speech.model == m.id; val shape = RoundedCornerShape(18.dp); var full by rememberSaveable(m.id) { mutableStateOf(false) }; var speaking by rememberSaveable { mutableStateOf(false) }; var moving by remember { mutableStateOf(false) }
    Column(Modifier.fillMaxWidth().clip(shape).background(Theme.raised).then(if (on) Modifier.border(1.5.dp, Theme.accent.copy(alpha = 0.55f), shape) else Modifier)
        .clickable(m.state != "cannot", role = Role.RadioButton) { if (m.ready || m.going) speech.pick(m.id) else if (online) load() }.semantics { selected = on }.padding(16.dp), Arrangement.spacedBy(9.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.CenterVertically) {
            Text(m.name, Modifier.weight(1f), style = ui(16.5, FontWeight.SemiBold))
            if (on) Box(Modifier.size(24.dp).clip(CircleShape).background(Theme.accent), Alignment.Center) { Sign(Glyph.Check, 12, Theme.ground) } else Sign(Glyph.Circle, 19, Theme.faint)
        }
        Text(m.goodFor, style = ui(14.5).airy())
        // The first few, the rest by a tap
        val some = 6; val rest = m.languages.size - some; val whole = full || rest <= 1
        Text(buildAnnotatedString {
            append((if (whole) m.languages else m.languages.take(some)).joinToString { Speech.language(it, false) }.replaceFirstChar { it.uppercase() })
            if (!whole) withStyle(SpanStyle(Theme.accent)) { append(tr(" and\u00A0$rest\u00A0more", " и\u00A0ещё\u00A0$rest")) }
        }, if (whole) Modifier else Modifier.clickable { full = true }, style = quiet(13))
        if (both) Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(Theme.surface).padding(3.dp)) {
            for ((words, p) in listOf(Speech.here to Speech.Place.Phone, Speech.there to Speech.Place.Computer)) (speech.ownPlace == p).let { now ->
                Text(words, Modifier.weight(1f).clip(RoundedCornerShape(10.dp)).then(if (now) Modifier.background(Theme.raised) else Modifier).clickable(role = Role.Tab) { if (p == Speech.Place.Computer && !speech.agreed) moving = true else speech.choose(p) }.semantics { selected = now }.padding(horizontal = 6.dp, vertical = 11.dp),
                    style = ui(13.5, FontWeight.Medium, if (now) Theme.accent else Theme.muted), textAlign = TextAlign.Center)
            }
        }
        if (both && speech.own.trouble != null) Text(speech.own.troubleText, style = ui(13, color = Theme.attention).airy())
        Text((if (both) "" else Speech.there + fullStop + " ") + if (m.ready) tr("Downloaded, ${m.mb} MB.", "Скачана, ${m.mb} МБ.") else if (m.state == "preparing") tr("Getting it ready.", "Готовится к работе.") else tr("${m.mb} MB.", "${m.mb} МБ."), style = quiet(13))
        if (!m.why.isNullOrEmpty()) Text(ServerText.show(m.why), style = ui(13, color = Theme.attention).airy())
        if (m.going) Bar(m.progress, 5)
        FlowRow(Modifier.fillMaxWidth(), Arrangement.SpaceBetween) {
            if (m.ready) Small(tr("Remove", "Удалить"), Theme.red, remove)
            else if (m.state == "loading") (m.progress * 100).toInt().let { n -> Small(tr("Stop, $n %", "Остановить, $n %"), Theme.accent) { if (here) speech.own.remove() else speech.remove(store, m.id) } }
            else if (online && (m.state == "absent" || m.state == "failed")) Small(if (m.state == "failed") tr("Try again", "Попробовать снова") else tr("Download", "Скачать"), Theme.accent, load)
            if (on && m.id != Speech.OWN && m.languages.size > 1) speech.languages(m.id).let { l -> Small(if (l.isEmpty()) tr("Any language", "Любой язык") else l.joinToString { Speech.language(it) }, Theme.accent, Glyph.UpDown) { speaking = true } }
        }
    }
    if (moving) Ask(tr("Recognize speech on the computer?", "Распознавать речь на компьютере?"), Speech.goes, Speech.there, false) { yes -> moving = false; if (yes) speech.choose(Speech.Place.Computer) }
    if (speaking) Panel({ speaking = false }) { leave ->
        val now = speech.languages(m.id); val own = Language.spoken.filter { it in m.languages }
        @Composable fun One(words: String, yes: Boolean, does: () -> Unit) = Choice(if (yes) Glyph.Check else Glyph.Circle, words, if (yes) Theme.accent else Theme.text, press = does)
        One(tr("Finds the language itself", "Язык определяет сама"), now.isEmpty()) { leave { speech.speak(emptyList(), m.id) } }
        Text(if (m.several) tr("Or one, or several", "Или один, или несколько") else tr("Or one", "Или один"), Modifier.padding(horizontal = 22.dp, vertical = 8.dp), style = ui(13.5, FontWeight.Medium, Theme.muted))
        for (l in own + (m.languages - own.toSet()).sortedWith(compareBy(Collator.getInstance(Language.locale)) { Speech.language(it) })) One(Speech.language(l), l in now) {
            if (m.several) speech.speak(if (l in now) now - l else now + l, m.id) else leave { speech.speak(if (l in now) emptyList() else listOf(l), m.id) }
        }
    }
}

@Composable private fun Small(words: String, color: Color, glyph: Glyph? = null, press: () -> Unit) = Row(Modifier.clip(RoundedCornerShape(10.dp)).clickable(role = Role.Button, onClick = press).heightIn(min = 44.dp).padding(horizontal = 4.dp), Arrangement.spacedBy(5.dp), Alignment.CenterVertically) {
    Text(words, Modifier.weight(1f, false), style = ui(14.5, FontWeight.Medium, color).figures); if (glyph != null) Sign(glyph, 12, color)
}
@Composable private fun Small(words: String, color: Color, press: () -> Unit) = Small(words, color, null, press)

@Composable private fun Bar(progress: Float, high: Int) = Box(Modifier.fillMaxWidth().height(high.dp).clip(CircleShape).background(Theme.surface)) { Box(Modifier.fillMaxWidth(progress.coerceAtLeast(0.02f)).height(high.dp).clip(CircleShape).background(Theme.aurora)) }

/** The model on its way to this phone or to the computer, over the whole screen (VoiceModelScreen.swift). It can be left: the loading goes on there, and a tap on the microphone brings it back. */
@Composable fun SpeechLoading(store: Store, to: Speech.Place, close: () -> Unit, speak: () -> Unit) = Dialog(close, DialogProperties(usePlatformDefaultWidth = false, decorFitsSystemWindows = false)) {
    val speech = store.speech; val own = speech.own; val here = to == Speech.Place.Phone; val coming = if (here) own.coming else speech.coming; val m = if (here) own.model else speech.state(store); val ready = m?.ready == true; val state = m?.state ?: "absent"; val failed = state == "failed" || state == "cannot"
    LaunchedEffect(store) { if (!here) speech.watch(store) }
    Box(Modifier.fillMaxSize().background(Theme.ground).background(Brush.radialGradient(listOf(Theme.violet.copy(alpha = 0.2f), Color.Transparent), radius = 1200f)).safeDrawingPadding()) {
        Column(Modifier.align(Alignment.Center).verticalScroll(rememberScrollState()).widthIn(max = 560.dp).padding(horizontal = 24.dp, vertical = 56.dp), Arrangement.spacedBy(20.dp), Alignment.CenterHorizontally) {
            VoiceOrb(if (ready) 1f else m?.progress ?: 0f, ready, ready || m?.going == true)
            Text(when {
                state == "loading" -> tr("Downloading speech recognition", "Скачиваю распознавание речи")
                state == "preparing" -> tr("Getting it ready", "Готовлю к работе")
                ready -> tr("Ready", "Всё готово")
                failed -> tr("It didn't work out", "Не получилось")
                else -> tr("Speech recognition", "Распознавание речи")
            }, style = ui(25, FontWeight.Bold), textAlign = TextAlign.Center)
            Text(when {
                state == "loading" && here -> tr("You can close this screen or go to another app, the download goes on.", "Можно закрыть этот экран или уйти в другое приложение, загрузка продолжится.")
                ready && here -> if (own.trouble != null && speech.ownPlace != to) own.troubleText else tr("Your voice turns into text on this device, without the network.", "Голос превращается в текст прямо на устройстве, без сети.")
                state == "loading" -> tr("The computer downloads it. You can close this screen, it goes on there.", "Скачивает компьютер. Этот экран можно закрыть, загрузка там продолжится.")
                state == "preparing" -> tr("A few seconds more.", "Ещё несколько секунд.")
                ready -> tr("Your voice turns into text on your computer. The sound isn't kept.", "Голос превращается в текст на вашем компьютере. Звук не сохраняется.")
                failed -> ServerText.show(m?.why.orEmpty())
                else -> ""
            }, style = quiet(15.5), textAlign = TextAlign.Center)
            if (m?.going == true) Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Bar(m.progress, 8)
                var now by remember { mutableLongStateOf(store.clock) }
                LaunchedEffect(Unit) { while (true) { now = store.clock; delay(1_000) } }
                val done = if (state == "preparing") m.mb else m.done / 1_000_000; val left = if (coming.speed > 20_000) (m.size - m.done) / coming.speed else null
                FlowRow(Modifier.fillMaxWidth(), Arrangement.SpaceBetween) {
                    val small = ui(13.5, FontWeight.Medium, Theme.muted).figures
                    Text(tr("$done of ${m.mb} MB", "$done из ${m.mb} МБ"), style = small)
                    Text(if (state != "loading") "" else if (now - coming.lastByte > 8_000) tr("Waiting for the network", "Жду сеть") else if (left == null) "" else if (left < 60) tr("less than a minute", "меньше минуты")
                        else (left / 60).toInt().plus(1).let { tr("about $it min", "около $it мин") }, style = small)
                }
            }
            if (ready) MainButton(tr("Dictate", "Диктовать"), press = speak)
            else if (state == "loading") QuietButton(tr("Stop the download", "Остановить загрузку")) { if (here) own.remove() else speech.remove(store); close() }
            else if (state == "failed" || state == "absent") MainButton(tr("Try again", "Попробовать снова")) { if (here) own.load(store) else speech.load(store) }
        }
        Box(Modifier.align(Alignment.TopEnd).padding(8.dp).clip(CircleShape).background(Theme.raised)) { IconPress(Glyph.Cross, tr("Close", "Закрыть"), size = 16, press = close) }
    }
}

/** A voice in a ring: the ring fills as the model comes, three arcs go round it and sparks fly in. All drawn, by the clock. */
@Composable private fun VoiceOrb(progress: Float, ready: Boolean, moving: Boolean) {
    var t by remember { mutableFloatStateOf(0f) }
    LaunchedEffect(moving) { if (!moving || currentCoroutineContext()[MotionDurationScale]?.scaleFactor == 0f) return@LaunchedEffect; var before = withFrameNanos { it }; while (true) withFrameNanos { t += (it - before) / 1e9f; before = it } }
    Box(Modifier.widthIn(max = 300.dp).fillMaxWidth().aspectRatio(1f), Alignment.Center) {
        Canvas(Modifier.fillMaxSize()) { orb(progress, ready, t) }
        if (ready) Sign(Glyph.Check, 64, Theme.accent)
    }
}

private fun DrawScope.orb(progress: Float, ready: Boolean, t: Float) {
    val r = size.minDimension / 2 - 34.dp.toPx(); val one = 1.dp.toPx(); val box = Size(2 * r, 2 * r); val corner = Offset(center.x - r, center.y - r)
    drawCircle(Brush.radialGradient(listOf(Theme.violet.copy(alpha = 0.27f + 0.05f * sin(t * 1.6f)), Color.Transparent), center, r), r)
    drawCircle(Theme.raised, r, style = Stroke(7 * one))
    // Arcs round the ring, each at its own pace
    for ((i, a) in listOf(Triple(16, 0.5f, 0.42f), Triple(24, -0.33f, 0.28f), Triple(31, 0.21f, 0.18f)).withIndex()) for (half in 0..1) {
        val out = r + a.first * one; val from = Math.toDegrees(t * a.second * 2.0 + half * PI + i).toFloat()
        drawArc((if (i == 1) Theme.accent else Theme.violet).copy(alpha = a.third), from, Math.toDegrees(1.1 - i * 0.2).toFloat(), false, Offset(center.x - out, center.y - out), Size(2 * out, 2 * out), style = Stroke(2 * one, cap = StrokeCap.Round))
    }
    rotate(-90f) { drawArc(Brush.sweepGradient(listOf(Theme.accent, Theme.violet, Theme.accent), center), 0f, 360 * progress.coerceAtLeast(0.004f), false, corner, box, style = Stroke(7 * one, cap = StrokeCap.Round)) }
    if (ready) return
    // Sparks from the arcs into the middle: what's being loaded
    for (i in 0 until 22) {
        val life = (t * 0.34f + i * 0.6180339f) % 1f; val far = (r - 8 * one) * (1 - life * life * 0.72f); val angle = i * 2.399963f + life * 1.4f
        drawCircle((if (i % 3 == 0) Theme.violet else Theme.accent).copy(alpha = (sin(life * PI.toFloat()) * 0.75f).coerceIn(0f, 1f)), (1.3f + 1.7f * (1 - life)) * one, Offset(center.x + cos(angle) * far, center.y + sin(angle) * far))
    }
    // The voice: bars in a wave, higher the more of it is here
    val n = 15; val step = r * 1.02f / n
    for (i in 0 until n) {
        val x = i - (n - 1) / 2f; val wave = 0.55f + 0.45f * sin(t * 3.1f + i * 0.75f) * cos(t * 1.3f - i * 0.4f)
        val h = 5 * one + r * (0.3f + 0.5f * progress) * exp(-x * x / 22) * wave
        drawRoundRect(Theme.aurora, Offset(center.x + x * step - 2.5f * one, center.y - h / 2), Size(5 * one, h), CornerRadius(2.5f * one))
    }
}
