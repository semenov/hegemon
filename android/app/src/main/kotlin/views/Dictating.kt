package ai.semenov.hegemon

import android.Manifest
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.provider.Settings
import androidx.activity.compose.LocalActivity
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.animation.animateContentSize
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.DragInteraction
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.withFrameNanos
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.MotionDurationScale
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.coerceIn
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlin.math.sin

// Dictation in the composer (ComposerDictation.swift, DictationPanel.swift): the microphone, the questions before the first one, and what the box shows
// while one speaks.

/** What a tap on the microphone does: asks what has to be asked, then `begin`. The questions, and what went wrong with a dictation, are shown here. */
@Composable fun rememberSpeaker(field: Field, begin: () -> Unit): () -> Unit {
    val store = field.store; val speech = store.speech; val said = field.dictation; val context = LocalContext.current; val activity = LocalActivity.current; val scope = rememberCoroutineScope()
    val begins by rememberUpdatedState(begin)
    var ask by remember { mutableStateOf<SpeechAsk?>(null) }; var asking by remember { mutableStateOf(false) }
    /* where to, while its screen is open */ var loading by rememberSaveable { mutableStateOf<Speech.Place?>(null) }; var models by rememberSaveable { mutableStateOf(false) }; var refused by rememberSaveable { mutableStateOf(false) }

    val leave = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { yes ->
        // A plain no needs no word from us; after the second one Android doesn't ask any more, and only the settings help
        if (yes) begins() else refused = activity?.shouldShowRequestPermissionRationale(Manifest.permission.RECORD_AUDIO) != true
    }
    fun allowed() { if (context.checkSelfPermission(Manifest.permission.RECORD_AUDIO) == PackageManager.PERMISSION_GRANTED) begins() else leave.launch(Manifest.permission.RECORD_AUDIO) }
    fun tap() { if (asking) return; asking = true; scope.launch { try { when (val a = speech.before(store)) { SpeechAsk.Go -> allowed(); SpeechAsk.Loading -> loading = if (speech.own.model.going) Speech.Place.Phone else Speech.Place.Computer; else -> ask = a } } finally { asking = false } } }

    // Whether it's on the computer already: the microphone looks otherwise if not
    val online = store.connection == Connection.Online && store.server != null
    LaunchedEffect(store, online) { if (online) speech.look(store) }
    // Another page, not a phone that's turned: what was said is heard to the end and waits in the field
    DisposableEffect(said) { onDispose { if (activity?.isChangingConfigurations != true) said.finish() } }
    val view = LocalView.current; val touch = LocalHapticFeedback.current
    DisposableEffect(said.active) { view.keepScreenOn = said.active; onDispose { view.keepScreenOn = false } } // talking isn't touching
    LaunchedEffect(said.cut) { if (said.cut) touch.performHapticFeedback(HapticFeedbackType.Reject) } // they may be talking on without looking

    val title = tr("Dictation", "Диктовка"); val no = tr("No", "Нет"); val close = { ask = null }
    val load = tr("Download speech recognition to the computer?", "Скачать распознавание речи на компьютер?")
    fun download(m: SpeechModel) { ask = null; speech.agree(); speech.load(store, m.id); loading = Speech.Place.Computer }
    /** The computer is to do it, and they've read where the sound goes. */
    fun there() { ask = null; speech.choose(Speech.Place.Computer); tap() }
    fun fetch() { ask = null; if (speech.own.trouble != null) speech.choose(Speech.Place.Phone); speech.own.load(store); loading = Speech.Place.Phone }
    when (val a = ask) {
        null, SpeechAsk.Go, SpeechAsk.Loading -> {}
        SpeechAsk.Fetch -> {
            val mb = speech.own.model.mb; val other = store.server?.can("hearing") == true
            val one = tr("To dictate, the app needs a speech model for Russian: $mb MB, once. Then it works on this device, without the network.", "Для диктовки нужна модель русской речи: $mb МБ, один раз. Дальше всё работает на самом устройстве, без сети.")
            Asked(tr("Download speech recognition?", "Скачать распознавание речи?"), if (other) one + "\n\n" + tr("Or your computer can do it: nothing to download here. ", "Или это может делать компьютер: сюда ничего скачивать не нужно. ") + Speech.goes else one, close,
                *listOfNotNull(tr("Download", "Скачать") to ::fetch, if (other) Speech.there to ::there else null, if (other) tr("Other models", "Другие модели") to { ask = null; models = true } else null, no to close).toTypedArray())
        }
        SpeechAsk.Weak -> Asked(tr("Recognize speech on the computer?", "Распознавать речь на компьютере?"), speech.own.troubleText + " " + Speech.goes, close,
            Speech.there to ::there, Speech.here to { ask = null; speech.choose(Speech.Place.Phone); if (speech.own.model.ready) tap() else fetch() }, tr("Cancel", "Отмена") to close)
        SpeechAsk.Consent -> Ask(tr("Recognize speech on the computer?", "Распознавать речь на компьютере?"), Speech.goes, tr("Dictate", "Диктовать"), false) { yes -> ask = null; if (yes) { speech.agree(); allowed() } }
        is SpeechAsk.Download -> Asked(load, tr("${a.model.mb} MB, once. Then your devices can dictate through it.", "${a.model.mb} МБ, один раз. После этого ваши устройства смогут диктовать через него.") + " " + Speech.goes, close,
            tr("Download", "Скачать") to { download(a.model) }, tr("Other models", "Другие модели") to { ask = null; models = true }, no to close)
        is SpeechAsk.Suited -> Speech.language(a.language, false).let { l -> Asked(load, tr("The model ${a.model.name} knows your language ($l). It runs on the computer: ${a.model.mb} MB, once. ", "Ваш язык ($l) знает модель ${a.model.name}. Она работает на компьютере: ${a.model.mb} МБ, один раз. ") + Speech.goes, close,
            tr("Download", "Скачать") to { speech.pick(a.model.id); download(a.model) }, tr("Other models", "Другие модели") to { ask = null; models = true }, no to close) }
        SpeechAsk.Away -> Said(title, tr("Speech is recognized on the computer, and there's no connection to it now.", "Речь распознаётся на компьютере, а связи с ним сейчас нет."), close)
        is SpeechAsk.Say -> Said(title, a.text, close)
    }
    if (refused) Asked(title, tr("Hegemon can't use the microphone. Allow it in the app's settings.", "У Hegemon нет доступа к микрофону. Разрешите его в настройках приложения."), { refused = false },
        tr("Open the settings", "Открыть настройки") to { refused = false; context.startActivity(Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.fromParts("package", context.packageName, null))) }, tr("Cancel", "Отмена") to { refused = false })
    loading?.let { to -> SpeechLoading(store, to, { loading = null }) { loading = null; if (to == Speech.Place.Computer) speech.agree(); tap() } }
    if (models) Panel({ models = false }) { Column(Modifier.padding(horizontal = 16.dp), Arrangement.spacedBy(14.dp)) { SpeechModels(store) } }
    said.error?.let { Said(title, it) { said.error = null } }
    if (said.stuck) Asked(title, said.stuckWhy?.let { if (it.endsWith(".")) "$it " else "$it. " }.orEmpty() + tr("The recognition stopped. What you said is still here and can be recognized once more.", "Распознавание остановилось. Сказанное сохранилось, его можно распознать ещё раз."), {},
        tr("Try again", "Попробовать снова") to said::again, tr("Leave it so", "Оставить как есть") to said::leave)
    return ::tap
}

/** A question with more answers than yes and no, the first the main one; under each other, for large letters. */
@Composable private fun Asked(title: String, text: String, close: () -> Unit, vararg answers: Pair<String, () -> Unit>) = AlertDialog(close, {
    Column(horizontalAlignment = Alignment.End) { answers.forEachIndexed { i, (words, does) -> TextButton(does) { Text(words, style = ui(15.5, if (i == 0) FontWeight.SemiBold else FontWeight.Medium, if (i == 0) Theme.accent else Theme.text)) } } }
}, containerColor = Theme.raised, title = { Text(title, style = ui(19, FontWeight.SemiBold)) }, text = { Text(text, Modifier.verticalScroll(rememberScrollState()), style = ui(15, color = Theme.muted)) })

/** `bright`: it's the main button here. Without a model it's violet with a small arrow, the loading round its edge: not the mint of the one that listens, nor the pink of what's wrong. */
@Composable fun MicButton(field: Field, bright: Boolean, tap: () -> Unit) {
    val touch = LocalHapticFeedback.current; val model = field.store.speech.shown(field.store); val lacks = model != null && !model.ready
    val name = if (lacks) tr("Dictate, needs a download", "Диктовать, нужна загрузка") else tr("Dictate", "Диктовать")
    Box(Modifier.size(48.dp).clip(CircleShape).then(if (lacks) Modifier.background(Theme.raised).background(Theme.violet.copy(alpha = 0.2f)).border(1.5.dp, Theme.violet.copy(alpha = 0.55f), CircleShape) else if (bright) Modifier.background(Theme.aurora) else Modifier.background(Theme.raised))
        .clickable(role = Role.Button) { touch.performHapticFeedback(HapticFeedbackType.ContextClick); tap() }.semantics { contentDescription = name }, Alignment.Center) {
        Sign(Glyph.Mic, 19, if (lacks) Theme.violet else if (bright) Theme.ground else Theme.muted)
        if (model?.going == true) CircularProgressIndicator({ model.progress.coerceAtLeast(0.02f) }, Modifier.size(46.dp), Theme.accent, 2.5.dp, Color.Transparent)
        if (lacks) Box(Modifier.offset(12.dp, 12.dp).size(15.dp).clip(CircleShape).background(Theme.violet), Alignment.Center) { Sign(Glyph.ArrowDown, 7.5, Theme.ground) }
    }
}

/** The composer's box while one dictates: the text as it's heard, and under it what can be done. */
@Composable fun Dictating(said: Dictation, high: Dp, modifier: Modifier, send: () -> Unit) = Column(modifier.padding(8.dp), Arrangement.spacedBy(6.dp)) {
    val touch = LocalHapticFeedback.current; val finishing = said.phase == Dictation.Phase.Finishing
    Words(said, Modifier.padding(horizontal = 10.dp).padding(top = 6.dp).heightIn(min = 40.dp, max = high.coerceIn(72.dp, 260.dp)).alpha(if (finishing) 0.6f else 1f))
    Row(Modifier.fillMaxWidth(), Arrangement.spacedBy(8.dp), Alignment.CenterVertically) {
        Box(Modifier.clip(CircleShape).background(Theme.raised)) { IconPress(Glyph.Cross, tr("Discard dictation", "Отменить диктовку"), size = 17) { touch.performHapticFeedback(HapticFeedbackType.ContextClick); said.cancel() } }
        Status(said, Modifier.weight(1f))
        val stop = tr("Stop dictation", "Закончить диктовку")
        if (said.phase == Dictation.Phase.Recording) Box(Modifier.size(48.dp).drawBehind { drawCircle(Theme.accent.copy(alpha = 0.28f), size.minDimension / 2 * (1 + 0.28f * said.level)) }.clip(CircleShape).background(Theme.accent)
            .clickable(role = Role.Button) { if (!said.fresh) { touch.performHapticFeedback(HapticFeedbackType.ContextClick); said.finish() } }.semantics { contentDescription = stop }, Alignment.Center) {
            Box(Modifier.size(15.dp).clip(RoundedCornerShape(3.dp)).background(Theme.ground))
        } else Box(Modifier.size(48.dp).clip(CircleShape).background(Theme.raised), Alignment.Center) { CircularProgressIndicator(Modifier.size(20.dp), Theme.accent, 2.dp) }
        val on = said.phase == Dictation.Phase.Recording; val name = tr("Send", "Отправить")
        Box(Modifier.size(48.dp).clip(CircleShape).then(if (on) Modifier.background(Theme.aurora) else Modifier.background(Theme.raised)).clickable(on, role = Role.Button) { if (!said.fresh) { touch.performHapticFeedback(HapticFeedbackType.Confirm); send() } }
            .semantics { contentDescription = name }, Alignment.Center) { Sign(Glyph.ArrowUp, 18, if (on) Theme.ground else Theme.faint) }
    }
}

/** The voice, and for how long, or what's in the way. */
@Composable private fun Status(said: Dictation, modifier: Modifier) = Row(modifier, Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
    VoiceBars(said)
    val finishing = said.phase == Dictation.Phase.Finishing
    var seconds by remember { mutableLongStateOf(said.seconds()) }
    LaunchedEffect(said) { while (true) { seconds = said.seconds(); delay(250) } }
    Bounded { when {
        said.cut && !finishing -> Text(tr("Not recording", "Запись прервана"), style = ui(14, FontWeight.Medium, Theme.attention))
        said.waiting -> Text(tr("No connection", "Нет связи"), style = ui(14, FontWeight.Medium, Theme.attention))
        finishing -> Text(tr("Finishing", "Заканчиваю"), Modifier.shimmer(), style = ui(14, FontWeight.Medium, Theme.muted))
        else -> tr("Listening", "Слушаю").let { l -> Text("%d:%02d".format(seconds / 60, seconds % 60), Modifier.clearAndSetSemantics { contentDescription = l }, style = ui(15, FontWeight.Medium, Theme.muted).figures) }
    } }
}

private val heights = listOf(0.55f, 0.85f, 1f, 0.8f, 0.5f)
/** Five bars that move with the voice. Only drawn anew, twenty times a second and more: nothing is laid out for it. */
@Composable private fun VoiceBars(said: Dictation) {
    var t by remember { mutableFloatStateOf(0f) }
    LaunchedEffect(said) { if (currentCoroutineContext()[MotionDurationScale]?.scaleFactor == 0f) return@LaunchedEffect; val from = withFrameNanos { it }; while (true) withFrameNanos { t = (it - from) / 1e9f } }
    Canvas(Modifier.size(27.dp, 20.dp)) {
        for (i in 0..4) {
            val h = 4.dp.toPx() + 16.dp.toPx() * said.level * heights[i] * (0.6f + 0.4f * sin(t * (6 + i * 1.3f) + i * 1.7f))
            drawRoundRect(Theme.aurora, Offset(i * 6.dp.toPx(), (size.height - h) / 2), Size(3.dp.toPx(), h), CornerRadius(1.5.dp.toPx()))
        }
    }
}

/** The newest letters come up softly, over this many. */
private const val EDGE = 4f
/** The words as they're heard, typed out letter by letter: they come in bunches, and one takes about the time until the next. Around them, dimmer, what the field had. */
@Composable private fun Words(said: Dictation, modifier: Modifier) {
    val words = said.splice.fit(said.heard); val now by rememberUpdatedState(words); val scroll = rememberScrollState()
    var typed by remember(said) { mutableFloatStateOf(words.length + EDGE) } // turned in the middle, all of it is there
    LaunchedEffect(said) {
        val still = currentCoroutineContext()[MotionDurationScale]?.scaleFactor == 0f; var before = withFrameNanos { it }; var length = now.length; var rate = 24f
        while (true) withFrameNanos { t ->
            val dt = ((t - before) / 1e9f).coerceAtMost(0.1f); before = t; val end = now.length + EDGE
            if (now.length != length) { typed = typed.coerceAtMost(minOf(length, now.length).toFloat()); length = now.length; rate = maxOf(24f, (end - typed) / 0.35f) }
            if (typed < end) typed = if (still) end else minOf(end, typed + rate * dt)
        }
    }
    // The newest line is seen, unless one reads above. By the finger, not by how far it is from the end: a line that comes in the middle of the gliding would stop it
    var follows by remember { mutableStateOf(true) }
    LaunchedEffect(scroll) { scroll.interactionSource.interactions.collect { if (it is DragInteraction.Start) follows = false } }
    LaunchedEffect(scroll.isScrollInProgress) { if (!scroll.isScrollInProgress && scroll.value >= scroll.maxValue - 4) follows = true }
    LaunchedEffect(scroll.maxValue) { if (follows) scroll.animateScrollTo(scroll.maxValue) }
    val hint = when {
        said.phase == Dictation.Phase.Starting -> "" // nothing until the microphone hears: a word said before that is lost
        said.cut -> tr("Goes on by itself once the microphone is free", "Продолжится сама, когда микрофон освободится")
        said.waiting -> tr("Speak, the text comes once the computer answers…", "Говорите, текст появится, когда компьютер ответит…")
        said.preparing -> tr("Speak, the text comes in a moment…", "Говорите, текст появится через пару секунд…")
        else -> tr("Speak…", "Говорите…")
    }
    val at = said.splice; val lead = (at.before + at.gapBefore).takeIf { it.isNotBlank() }.orEmpty().let { if (it.length > 300) "…" + it.takeLast(300) else it }
    val tail = (at.gapAfter + at.after).takeIf { it.isNotBlank() }.orEmpty().let { if (it.length > 90) it.take(90) + "…" else it }
    Text(buildAnnotatedString {
        withStyle(SpanStyle(Theme.muted)) { append(lead) }
        if (words.isEmpty()) withStyle(SpanStyle(Theme.faint)) { append(hint) } else {
            val solid = (typed - EDGE).toInt().coerceIn(0, words.length)
            append(words, 0, solid)
            // To the end of the word being typed, its letters still unseen: so a word begins on the line where it will end up
            var i = solid
            while (i < words.length && (i < typed || !words[i].isWhitespace())) { withStyle(SpanStyle(Theme.text.copy(alpha = ((typed - i) / EDGE).coerceIn(0f, 1f)))) { append(words[i]) }; i++ }
        }
        withStyle(SpanStyle(Theme.muted)) { append(tail) }
    }, modifier.fillMaxWidth().verticalScroll(scroll).animateContentSize().semantics { if (words.isNotEmpty()) contentDescription = words }, style = ui(19, color = Theme.text).airy(1.3f))
}
