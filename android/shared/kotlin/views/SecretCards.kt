package ai.semenov.hegemon

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.selection.DisableSelection
import androidx.compose.material3.Switch
import androidx.compose.material3.SwitchDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import java.io.IOException
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull

// Secrets on cards (SecretCards.swift, backend/secret_cards.go): one the agent gives, seen, copied or passed on once the owner has shown they're here, and
// one it asks for, pasted in a panel of its own. A value is asked for when it's wanted, and is only in the view that shows it. docs/android-secrets.md

/** The computer whose pages these are; null where a chat is only shown. */
val LocalStore = staticCompositionLocalOf<Store?> { null }

/** How long what's copied stays on the clipboard. */
const val COPIED = 60_000L

/** The owner is asked once for a screen that's open, and again once the app was away. */
class SecretLock internal constructor(private val asks: suspend () -> Boolean, private val life: Lifecycle) {
    internal var open = false
    suspend fun opens(): Boolean { if (!open) open = asks(); return open }
    /** Whether the page is before the person: on Android 10 the phone's code is asked for on a page over ours, and the yes comes before ours is back. */
    suspend fun isBefore() = withTimeoutOrNull(2_000) { life.currentStateFlow.first { it.isAtLeast(Lifecycle.State.RESUMED) } } != null
}
/** `hide`: what's shown has to go, the page isn't in front any more. */
@Composable internal fun rememberLock(hide: () -> Unit): SecretLock {
    val life = LocalLifecycleOwner.current.lifecycle; val owner = rememberOwner(); val lock = remember(life, owner) { SecretLock(owner, life) }; val gone by rememberUpdatedState(hide)
    DisposableEffect(lock) {
        val seen = LifecycleEventObserver { _, e -> if (e == Lifecycle.Event.ON_PAUSE) gone() else if (e == Lifecycle.Event.ON_STOP) lock.open = false }
        life.addObserver(seen); onDispose { life.removeObserver(seen) }
    }
    return lock
}

/** A card's head: what it is and its name. */
@Composable private fun Head(glyph: Glyph, title: String, name: String, modifier: Modifier = Modifier, on: Boolean = true) = Row(modifier.semantics(true) {}, Arrangement.spacedBy(11.dp)) {
    val color = if (on) Theme.accent else Theme.muted
    Sign(glyph, 16, color, Modifier.padding(top = 1.dp))
    Column(verticalArrangement = Arrangement.spacedBy(3.dp)) { Text(title, style = ui(13, FontWeight.SemiBold, color)); Text(name, style = code(15, color = Theme.text)) }
}

/** In the chat. */
@Composable internal fun SecretCard(box: ItemBox, card: SecretOnCard, chat: ChatModel) = if (card.asks) AskedKey(box, card, chat)
    else Card(round = 18, edge = Theme.accent.copy(alpha = 0.35f)) { Column(Modifier.padding(14.dp)) { GivenSecret(chat.id, box.id, card) } }

// From the computer

/** A secret or a file the agent gives: dots till it's opened. */
@Composable internal fun GivenSecret(chat: String, item: String, card: SecretOnCard) = Column(verticalArrangement = Arrangement.spacedBy(13.dp)) {
    val store = LocalStore.current; val shell = LocalShell.current; val scope = rememberCoroutineScope()
    var shown by remember(chat, item) { mutableStateOf<String?>(null) }; var copied by remember { mutableStateOf(false) }; var busy by remember { mutableStateOf(false) }; var error by remember { mutableStateOf<String?>(null) }
    val lock = rememberLock { shown = null }
    fun open(then: suspend (Held) -> Unit) {
        if (busy || store == null) return
        busy = true
        scope.launch { try { if (lock.opens()) then(store.given(chat, item)) } catch (e: IOException) { error = e.shown } finally { busy = false } }
    }
    Unseen(shown != null)
    LaunchedEffect(copied) { if (copied) { delay(COPIED); copied = false } }

    Head(if (card.isFile) Glyph.Doc else Glyph.Key, if (card.isFile) tr("A file for you", "Файл для вас") else tr("A secret for you", "Секрет для вас"), card.name)
    if (card.isFile) card.size?.let { Text(shell.size(it), style = ui(14, color = Theme.muted)) }
    else {
        val value = shown; val words = if (value == null) tr("Show the secret", "Показать секрет") else tr("Hide the secret", "Скрыть секрет")
        DisableSelection { Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).background(Theme.raised).clickable(store != null, role = Role.Button) { if (shown != null) shown = null else open { if (it is Held.Words && lock.isBefore()) shown = it.value } }
            .heightIn(min = 48.dp).padding(horizontal = 14.dp, vertical = 12.dp).semantics { contentDescription = words }, Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
            Text(value ?: "••••••••••••", Modifier.weight(1f).clearAndSetSemantics {}, style = code(14, color = if (value == null) Theme.muted else Theme.codeText))
            Sign(Glyph.Eye, 15, if (value == null) Theme.muted else Theme.accent)
        } }
    }
    val on = store != null && !busy
    Grid {
        if (!card.isFile) SignButton(if (copied) Glyph.Check else Glyph.Copy, if (copied) tr("For a minute", "На минуту") else tr("Copy", "Копировать"), on) { open { if (it is Held.Words) { shell.copySecret(it.value); copied = true } } }
        if (card.isFile || SHARES) SignButton(if (SHARES) Glyph.Share else Glyph.Doc, if (SHARES) tr("Share", "Поделиться") else tr("Save", "Сохранить"), on) { open { shell.pass(it) } }
    }
    error?.let { Said(tr("Couldn't do that", "Не получилось"), it) { error = null } }
}

@Composable private fun SignButton(glyph: Glyph, words: String, on: Boolean, press: () -> Unit) = Row(Modifier.clip(RoundedCornerShape(14.dp)).background(Theme.raised).clickable(on, role = Role.Button, onClick = press).heightIn(min = 48.dp).padding(horizontal = 12.dp, vertical = 10.dp),
    Arrangement.spacedBy(8.dp, Alignment.CenterHorizontally), Alignment.CenterVertically) { val color = if (on) Theme.text else Theme.muted; Sign(glyph, 14, color); Text(words, style = ui(15, FontWeight.Medium, color)) }

// To the computer

/** The agent needs a key: a card in the feed, till it's given or put away. */
@Composable private fun AskedKey(box: ItemBox, card: SecretOnCard, chat: ChatModel) {
    val item = box.item; val taps = LocalTaps.current; val store = LocalStore.current; val talk = LocalOpenChat.current
    val entry = InboxEntry.id(chat.id, item); val gift = remember(store, entry) { store?.gift(entry, card.shared) }; val open = chat.open(box) != null
    Card(round = 18, edge = if (open) Theme.attention.copy(alpha = 0.45f) else Theme.line) { Column(Modifier.padding(14.dp), Arrangement.spacedBy(13.dp)) {
        Row {
            Head(Glyph.Key, tr("A key is needed", "Нужен ключ"), card.name, Modifier.weight(1f), open)
            if (open) { val words = tr("Don't give the key", "Не давать ключ")
                Box(Modifier.clip(CircleShape).clickable(role = Role.Button) { taps.drop(box) }.size(40.dp).semantics { contentDescription = words }, Alignment.TopEnd) { Sign(Glyph.Cross, 12.5, Theme.faint) } }
        }
        if (open) {
            item.input.str("happened").let { if (it.isNotEmpty()) Blocks(it) }
            if (store != null && gift != null) KeyForm(gift, card, chat.meta.project.isEmpty(), { talk?.hears ?: store.hears(chat.id) }, { chat.answered(box.id, it) })
            Discuss(item, taps.about(item))
        } else {
            val given = card.state == "given" || gift?.going == true || gift?.done == true
            // Where a message is only found, nobody knows what of the chat is open now
            if (given || talk != null && chat.loaded) Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                Sign(if (given) Glyph.Check else Glyph.Minus, 13, Theme.muted); Text(if (given) tr("Given to the agent", "Передан агенту") else tr("Not needed any more", "Больше не нужно"), style = ui(13.5, color = Theme.muted))
            }
        }
    } }
}

/** Where a key is pasted, whom it's for, and the button that gives it. `everywhere`: asked for over all projects, and kept for all anyway. */
@Composable internal fun KeyForm(gift: KeyGift, card: SecretOnCard, everywhere: Boolean, hears: () -> Engine, began: (Boolean) -> Unit = {}, given: () -> Unit = {}) = Column(verticalArrangement = Arrangement.spacedBy(11.dp)) {
    var typing by remember { mutableStateOf(false) }; val n = gift.value.length; val on = !gift.going; val was = remember(gift) { gift.done }; val then by rememberUpdatedState(given)
    LaunchedEffect(gift.done) { if (gift.done && !was) then() }
    val words = if (n == 0) tr("Paste the key", "Вставить ключ") else tr("The key, $n characters", "Ключ, знаков: $n")
    Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(16.dp)).background(Theme.raised).clickable(on, role = Role.Button) { typing = true }.heightIn(min = 54.dp).padding(start = 16.dp, end = 9.dp).semantics { contentDescription = words }, Arrangement.spacedBy(10.dp), Alignment.CenterVertically) {
        Text(if (n == 0) tr("Token, key or password", "Токен, ключ или пароль") else "•".repeat(n.coerceAtMost(16)), Modifier.weight(1f).clearAndSetSemantics {}, style = ui(15.5, color = if (n == 0) Theme.faint else Theme.text), maxLines = 2, overflow = TextOverflow.Ellipsis)
        Text(tr("Paste", "Вставить"), Modifier.clip(CircleShape).background(Theme.surface).padding(horizontal = 14.dp, vertical = 8.dp).clearAndSetSemantics {}, style = ui(15, FontWeight.Medium, Theme.violet))
    }
    if (!everywhere) SharedSwitch(gift.shared, on) { gift.shared = it }
    MainButton(tr("Give it to the agent", "Передать агенту"), enabled = n > 0 && on) { gift.give(hears(), everywhere, began) }
    if (typing) SecretPanel({ typing = false }, card.name) { v, _ -> gift.value = v }
    gift.error?.let { Said(tr("Couldn't do that", "Не получилось"), it) { gift.error = null } }
}

/** Whether a secret is for every project: agents everywhere can use it then. */
@Composable internal fun SharedSwitch(on: Boolean, can: Boolean = true, set: (Boolean) -> Unit) =
    Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(16.dp)).background(Theme.raised).toggleable(on, can, Role.Switch, onValueChange = set).heightIn(min = 56.dp).padding(horizontal = 16.dp, vertical = 10.dp), Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
        Column(Modifier.weight(1f), Arrangement.spacedBy(3.dp)) {
            Text(tr("For all projects", "Для всех проектов"), style = ui(15.5, FontWeight.SemiBold))
            Text(if (on) tr("Agents in every project can use it.", "Им смогут пользоваться агенты во всех проектах.") else tr("Now only here.", "Сейчас только здесь."), style = quiet(13))
        }
        Switch(on, null, colors = SwitchDefaults.colors(checkedTrackColor = Theme.accent, checkedThumbColor = Theme.ground, uncheckedTrackColor = Theme.surface, uncheckedThumbColor = Theme.muted, uncheckedBorderColor = Theme.faint))
    }
