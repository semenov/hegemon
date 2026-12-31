package ai.semenov.hegemon

import androidx.compose.animation.animateContentSize
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.State
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.onClick
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.repeatOnLifecycle
import kotlin.math.roundToInt
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.first

// Installing an agent on the computer and signing in to it from here, without a terminal (AgentSetup.swift; docs/agent-setup.md).

/**
 * What a page with a button for it has open: an agent's tag, "" the list of subscriptions, null nothing. It hangs on the page, not on the card with
 * the button: the card goes once the agent is ready.
 */
@Composable fun Door(store: Store, open: String?, anew: Boolean = false, set: (String?) -> Unit) {
    var fromList by rememberSaveable { mutableStateOf(false) }; val e = Engine.of(open)
    if (e != null) key(e) { ConnectAgent(store, e, anew) { set(if (fromList && !store.anyAgentReady) "" else null); fromList = false } }
    else if (open != null) PickSubscription(store, { set(null) }) { fromList = true; set(it.tag) }
}

@Composable private fun ConnectAgent(store: Store, e: Engine, anew: Boolean, close: () -> Unit) {
    val c = remember(store, e) { Connecting(store, e, anew) }; val life = LocalLifecycleOwner.current.lifecycle; val context = LocalContext.current
    LaunchedEffect(c, life) { life.repeatOnLifecycle(Lifecycle.State.STARTED) { c.follow() } }
    val mac = store.computer.name; val linux = Computer.linux; val now = c.now; val setup = c.setup; var copied by remember(setup?.code) { mutableStateOf(false) }
    fun copy() { setup?.code?.let { context.copy(it); copied = true } }
    @Composable fun Title(title: String, text: String?) = Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(title, Modifier.semantics { heading() }, style = ui(26, FontWeight.Bold)); if (text != null) Text(text, style = quiet(15.5))
    }
    @Composable fun Box(title: String, text: String? = null, more: @Composable () -> Unit = {}) = Column(Modifier.fillMaxWidth().clip(RoundedCornerShape(16.dp)).background(Theme.raised).padding(15.dp), Arrangement.spacedBy(6.dp)) {
        Text(title, style = ui(15, FontWeight.SemiBold)); if (text != null) Text(text, style = quiet(13.5)); more()
    }
    val signing = tr("Signing in to ${e.account}", "Вход в ${e.account}")
    val by = store.agent(e)?.signIn ?: Agent(e, "unknown", false, emptyList(), signInEnds = null).signIn

    Panel(close) { leave -> Column(Modifier.padding(horizontal = 22.dp).padding(top = 6.dp).animateContentSize(), Arrangement.spacedBy(18.dp)) {
        fun shut() = leave {}
        @Composable fun Later(cancels: Boolean, words: String = tr("Later", "Позже")) = QuietButton(words) { if (cancels) c.cancel(); shut() }
        when (now) {
            Connecting.Now.Looking -> { Title(tr("Connecting ${e.program}", "Подключаю ${e.program}"), null); Goes(tr("Looking what's there", "Смотрю, что уже есть")); Later(false) }
            Connecting.Now.Installing -> {
                Title(tr("Installing ${e.program}", "Ставлю ${e.program}"), tr("On $mac, by its own installer. It usually takes less than a minute.", "На $mac, его собственным установщиком. Обычно это меньше минуты."))
                Goes(tr("Downloading and installing", "Скачиваю и устанавливаю")); Later(true, tr("Cancel", "Отмена"))
            }
            Connecting.Now.Signing -> { Title(signing, null); Goes(tr("Asking for a link", "Получаю ссылку")); Later(true, tr("Cancel", "Отмена")) }
            Connecting.Now.Code -> {
                Title(signing, tr("Open the page, sign in, and enter this code there.", "Откройте страницу, войдите и введите там этот код."))
                setup?.code?.let { code ->
                    val words = tr("Copy the code $code", "Скопировать код $code")
                    Text(code, Modifier.fillMaxWidth().clip(RoundedCornerShape(16.dp)).background(Theme.codeBg).clickable(role = Role.Button, onClick = ::copy).semantics { contentDescription = words }.padding(horizontal = 10.dp, vertical = 18.dp),
                        style = code(26, FontWeight.SemiBold), textAlign = TextAlign.Center, maxLines = 1)
                    val left = setup.until?.let { ((it - now(20_000)) / 60_000).roundToInt() }?.takeIf { it > 0 }
                    Text(listOfNotNull(if (copied) tr("Copied", "Код скопирован") else null, left?.let { tr("good for $it min", "действует ещё $it мин") }).joinToString(" · "), Modifier.fillMaxWidth(), style = quiet(13.5), textAlign = TextAlign.Center)
                }
                if (e == Engine.Codex) Box(tr("The page doesn't take the code?", "Страница не принимает код?"),
                    tr("Allow signing in with a code in ChatGPT's security settings and begin again.", "Разрешите вход по коду в настройках безопасности ChatGPT и начните заново."))
                Goes(tr("Waiting for the sign-in", "Жду, пока вы войдёте"))
                MainButton(tr("Copy the code and open the page", "Скопировать код и открыть страницу")) { copy(); setup?.url?.let(context::web) }
                Later(true, tr("Cancel", "Отмена"))
            }
            Connecting.Now.Browser -> {
                Title(signing, tr("Sign in on the page that has opened in the browser.", "Войдите на странице, которая открылась в браузере."))
                Goes(tr("Waiting for the sign-in", "Жду вход в браузере"))
                QuietButton(tr("Open the page again", "Открыть страницу ещё раз")) { c.again() }; Later(true, tr("Cancel", "Отмена"))
            }
            Connecting.Now.Elsewhere -> {
                Title(signing, tr("${e.program} is installed. This sign-in works only on the computer itself: from here its code would have to go through Hegemon, and we don't take part in signing in to ${e.account}.",
                    "${e.program} установлен. Этот вход работает только на самом компьютере: отсюда код пришлось бы передавать через Hegemon, а мы во вход в ${e.account} не вмешиваемся."))
                if (!linux) Box(tr("On $mac", "На $mac"), if (c.renewing) tr("Open Hegemon there, this same line in its inbox, and press Sign in. The browser opens.", "Откройте там Hegemon, во входящих эту же запись, и нажмите «Войти». Откроется браузер.")
                    else tr("Open Hegemon there and press Sign in. The browser opens.", "Откройте там Hegemon и нажмите «Войти». Откроется браузер."))
                Box(if (linux) tr("In its terminal, over ssh too", "В терминале на нём, можно по ssh") else tr("Or in its terminal, over ssh too", "Или в терминале на нём, можно по ssh")) {
                    Command(by)
                    Text(tr("It shows a link: open it on any device, and paste the code from the page back into the terminal.", "Команда покажет ссылку: откройте её на любом устройстве и вставьте код со страницы обратно в терминал."), style = quiet(13.5))
                }
                Goes(tr("I'll notice when you're signed in", "Замечу сам, когда вы войдёте")); Later(false)
            }
            Connecting.Now.Ready -> {
                Title(tr("${e.program} is connected", "${e.program} подключён"), tr("It's ready to work on $mac.", "Готов работать на $mac.")); Sign(Glyph.Check, 40, Theme.accent)
                MainButton(tr("Done", "Готово")) { shut() }
            }
            Connecting.Now.NoPlan -> {
                Title(tr("No OpenCode Go", "Нет OpenCode Go"), tr("You're signed in, but this account has no OpenCode Go subscription, which Hegemon works through. Nothing is lost: the chats and tasks can go on with another agent.",
                    "Вход есть, но у этой учётной записи нет подписки OpenCode Go, через которую работает Hegemon. Ничего не потеряно: чаты и задачи можно продолжить с другим агентом."))
                MainButton(tr("Check again", "Проверить ещё раз")) { c.recheck() }; Later(false)
            }
            Connecting.Now.Closed -> { Title(tr("Access is closed", "Доступ закрыт"), tr("Google has closed Antigravity to this account.", "Google закрыл этому аккаунту доступ к Antigravity.")); Later(false) }
            Connecting.Now.Failed -> {
                // The computer's "The sign-in didn't work" is the title itself
                Title(if (setup?.kind == "signin") tr("The sign-in didn't work", "Войти не получилось") else if (setup?.kind == "install") tr("The installation didn't work", "Установить не получилось") else tr("It didn't work", "Не получилось"),
                    c.trouble ?: setup?.error?.takeIf { it != "The sign-in didn't work" && it != "The installation didn't work" }?.let(ServerText::show))
                if (c.trouble == null) setup?.detail?.ifEmpty { null }?.let { Box(tr("In the program's words", "Что сказала программа")) { SelectionContainer { Text(it, style = code(12.5, color = Theme.muted), maxLines = 8, overflow = TextOverflow.Ellipsis) } } }
                Box(tr("By hand, in a terminal there", "Вручную, в терминале на нём")) { Command(if (c.state == "absent") e.install.first else by) }
                MainButton(tr("Try again", "Попробовать снова")) { c.again() }; Later(true)
            }
        }
    } }
}

@Composable private fun Goes(words: String) = Row(horizontalArrangement = Arrangement.spacedBy(11.dp), verticalAlignment = Alignment.CenterVertically) { Beacon(Beacon.Working, 8.dp); Text(words, style = ui(15.5)) }

/** "Which subscription do you have?": people know that, and not the agents' names. A tap installs the agent and goes on to the sign-in. */
@Composable private fun PickSubscription(store: Store, close: () -> Unit, pick: (Engine) -> Unit) = Panel(close) { _ ->
    var asked by remember { mutableStateOf(false) }; val life = LocalLifecycleOwner.current.lifecycle; val mac = store.computer.name; val all = store.list?.agents.orEmpty()
    LaunchedEffect(life) { life.repeatOnLifecycle(Lifecycle.State.STARTED) { store.lookForAgents(); asked = true } }
    LaunchedEffect(store.anyAgentReady) { if (store.anyAgentReady) close() }
    Column(Modifier.padding(horizontal = 22.dp).padding(top = 6.dp), Arrangement.spacedBy(12.dp)) {
        Text(tr("Which subscription do you have?", "Какая подписка у вас есть?"), Modifier.semantics { heading() }, style = ui(26, FontWeight.Bold))
        Text(tr("The agent works on it. I'll install it on $mac and help you sign in. One is enough.", "По ней и будет работать агент. Поставлю его на $mac и помогу войти. Хватит одной."), Modifier.padding(bottom = 6.dp), style = quiet(15.5))
        if (!asked && (all.isEmpty() || all.any { it.state == "unknown" })) Goes(tr("Looking what's there", "Смотрю, что уже есть"))
        else for (e in Engine.entries) Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(Theme.raised).clickable(role = Role.Button) { pick(e) }.padding(16.dp), Arrangement.spacedBy(12.dp), Alignment.CenterVertically) {
            Column(Modifier.weight(1f), Arrangement.spacedBy(3.dp)) {
                Text(e.subscription, style = ui(17, FontWeight.SemiBold)); Text(e.maker, style = ui(14, color = Theme.muted))
                val (words, color) = when (store.agent(e)?.state) {
                    "signed_out" -> tr("Installed, it's left to sign in", "Уже установлен, осталось войти") to Theme.accent
                    "no_plan" -> tr("Signed in, this account has no subscription", "Вход есть, у этой учётной записи нет подписки") to Theme.attention
                    "closed" -> tr("Google has closed it to this account", "Google закрыл доступ этому аккаунту") to Theme.red
                    else -> when (e) {
                        Engine.Claude -> tr("Pro, Max or Ultra", "Pro, Max или Ultra"); Engine.Codex -> tr("A ChatGPT plan that has Codex", "Тариф ChatGPT, в котором есть Codex")
                        Engine.OpenCode -> tr("The OpenCode Go subscription", "Подписка OpenCode Go"); Engine.Antigravity -> tr("Google keeps the conversations and may read them", "Google хранит разговоры и может их читать")
                    } to if (e == Engine.Antigravity) Theme.attention else Theme.faint
                }
                Text(words, style = ui(13.5, color = color))
            }
            Sign(Glyph.Right, 13, Theme.faint)
        }
    }
}

/** In place of the message field while the chat's agent can't work: what's wrong and the button for it. `resumes`: the chat goes on by itself after the sign-in. */
@Composable fun NoAgentCard(store: Store, e: Engine, resumes: Boolean, open: (String) -> Unit, agents: () -> Unit, others: @Composable () -> Unit) {
    val state = store.agent(e)?.state; val none = !store.anyAgentReady && state == "absent"; val mac = store.computer.name; val keyboard = LocalSoftwareKeyboardController.current
    LaunchedEffect(Unit) { keyboard?.hide() }
    val (title, why, button) = when {
        none -> Triple(tr("Connect an agent first", "Сначала подключите агента"), tr("It does the work on $mac, and none there is ready yet.", "Он и работает на $mac, а там пока ни один не готов."), tr("Connect", "Подключить"))
        state == "absent" -> Triple(tr("${e.program} isn't installed", "${e.program} не установлен"), tr("This chat works on it, and it isn't on $mac.", "Этот чат работает на нём, а на $mac его нет."), tr("Install", "Установить"))
        state == "no_plan" -> Triple(tr("No OpenCode Go subscription", "Нет подписки OpenCode Go"), tr("You're signed in, but there's no subscription this chat could work on.", "Вход есть, но нет подписки, по которой мог бы работать этот чат."), tr("What to do", "Что сделать"))
        state == "closed" -> Triple(tr("Google has closed Antigravity", "Google закрыл доступ к Antigravity"), tr("It can't work with this account. Google's words are in the chat where it happened.", "С этим аккаунтом он работать не может. Слова Google есть в том чате, где это случилось."), null)
        else -> Triple(tr("Sign in to ${e.account}", "Войдите в ${e.account}"), tr("${e.title} is signed out on $mac.", "${e.title} на $mac вышел из аккаунта.") +
            if (resumes) tr(" Once you're in, it takes up your last message.", " После входа он возьмётся за ваше последнее сообщение.") else "", tr("Sign in", "Войти"))
    }
    Bounded { Box(Modifier.fillMaxWidth().background(Brush.verticalGradient(0f to Color.Transparent, 0.3f to Theme.ground)).navigationBarsPadding().padding(horizontal = 12.dp, vertical = 8.dp), Alignment.Center) {
        Column(readable.fillMaxWidth().clip(RoundedCornerShape(26.dp)).background(Theme.surface).border(1.dp, Theme.line, RoundedCornerShape(26.dp)).padding(18.dp), Arrangement.spacedBy(14.dp)) {
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) { Text(title, Modifier.semantics { heading() }, style = ui(17, FontWeight.SemiBold)); Text(why, style = quiet(14.5)) }
            if (button != null) MainButton(button) { open(if (none) "" else e.tag) }
            others()
            if (!none) Row(Modifier.clip(CircleShape).clickable(role = Role.Button, onClick = agents).heightIn(min = 44.dp).padding(end = 12.dp), Arrangement.spacedBy(5.dp), Alignment.CenterVertically) {
                Text(tr("All agents", "Все агенты"), style = ui(14, FontWeight.Medium, Theme.muted)); Sign(Glyph.Right, 10, Theme.muted)
            }
        }
    } }
}

/** "Go on with": a limit ran out, and the others that can go on from the same place, one tap each. Nothing goes over by itself. It asks only what `question` finds has to be asked. */
@OptIn(ExperimentalLayoutApi::class)
@Composable fun ContinueOn(moves: List<Taker>, title: String = tr("Go on from here with", "Продолжить отсюда на"), question: (Taker) -> SwitchAsk? = { null }, go: (Taker) -> Unit) {
    var asking by remember { mutableStateOf<Pair<Taker, SwitchAsk>?>(null) }
    if (moves.isNotEmpty()) Column(verticalArrangement = Arrangement.spacedBy(5.dp)) {
        Text(title, style = quiet(13.5))
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) { for (m in moves) Box(Modifier.clip(CircleShape).clickable(role = Role.Button) { question(m)?.let { asking = m to it } ?: go(m) }.heightIn(min = 48.dp), Alignment.Center) {
            Row(Modifier.clip(CircleShape).background(Theme.raised).border(1.dp, Theme.accent.copy(alpha = 0.45f), CircleShape).padding(horizontal = 14.dp, vertical = 9.dp), Arrangement.spacedBy(6.dp), Alignment.CenterVertically) {
                Text(m.on.title, style = ui(15, FontWeight.SemiBold), maxLines = 1); if (m.name != m.on.title) Text(m.name, style = ui(13.5, color = Theme.muted), maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
        } }
    }
    asking?.let { (m, q) -> Panel({ asking = null }) { leave -> SwitchQuestion(q, tr("Go on with ${m.on.title}?", "Продолжить на ${m.on.title}?"), tr("Go on", "Продолжить"), { leave {} }) { leave { go(m) } } } }
}
