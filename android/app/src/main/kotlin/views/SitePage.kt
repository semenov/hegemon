package ai.semenov.hegemon

import android.annotation.SuppressLint
import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.content.MutableContextWrapper
import android.graphics.Bitmap
import android.net.Uri
import android.net.http.SslError
import android.os.Handler
import android.os.Looper
import android.view.ViewGroup
import android.webkit.CookieManager
import android.webkit.HttpAuthHandler
import android.webkit.JsPromptResult
import android.webkit.JsResult
import android.webkit.RenderProcessGoneDetail
import android.webkit.SslErrorHandler
import android.webkit.ValueCallback
import android.webkit.WebChromeClient
import android.webkit.WebResourceError
import android.webkit.WebResourceRequest
import android.webkit.WebResourceResponse
import android.webkit.WebStorage
import android.webkit.WebView
import android.webkit.WebViewClient
import androidx.activity.compose.BackHandler
import androidx.activity.compose.LocalActivity
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.exclude
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.ime
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.input.TextFieldLineLimits
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.core.net.toUri
import androidx.lifecycle.compose.LifecycleStartEffect
import androidx.webkit.ProfileStore
import androidx.webkit.ProxyConfig
import androidx.webkit.ProxyController
import androidx.webkit.WebViewCompat
import androidx.webkit.WebViewFeature
import kotlin.math.min
import kotlinx.coroutines.cancel
import kotlinx.coroutines.launch
import kotlinx.serialization.json.put

/** The web view of a site, with what the page does in it (Site.swift). It outlives a turn of the device, so it has the app's context and only borrows the activity's. */
class SiteWeb(private val app: Context, private val site: Site) : AutoCloseable {
    /** What a page asks with a window of its own: the words are the page's, so its address stands over them. */
    class Asked(val text: String, val cancel: Boolean, val field: String?, val say: (String?) -> Unit)
    var view by mutableStateOf<WebView?>(null); private set
    var title by mutableStateOf(""); private set
    var progress by mutableIntStateOf(0); private set
    var back by mutableStateOf(false); private set
    var word by mutableStateOf<String?>(null); private set
    var asked by mutableStateOf<Asked?>(null); private set
    var choosing by mutableStateOf<Intent?>(null)
    private var chosen: ValueCallback<Array<Uri>>? = null
    private var pipe: SitePipe? = null
    private val main = Handler(Looper.getMainLooper())
    val pointer = SitePointer(site)

    /** Null: Android's own browser is too old to be led through the computer. */
    fun open(at: Site.Phase.Web): Boolean {
        if (!WebViewFeature.isFeatureSupported(WebViewFeature.PROXY_OVERRIDE) || !WebViewFeature.isFeatureSupported(WebViewFeature.PROXY_OVERRIDE_REVERSE_BYPASS)) return false
        if (pipe === at.pipe) return true
        pipe = at.pipe
        // Only what's called localhost goes to the computer; the rest of a page, its fonts say, goes as on any page. The later rule is the stronger one.
        // It's never taken back: nothing else in the app is a web view, and a closed site's port answers nobody
        val rules = ProxyConfig.Builder().addProxyRule("http://127.0.0.1:${at.proxy}").removeImplicitRules().addBypassRule("localhost").setReverseBypassEnabled(true).build()
        ProxyController.getInstance().setProxyOverride(rules, { main.post(it) }) { if (pipe === at.pipe) (view ?: made().also { view = it }).loadUrl(at.url) }
        return true
    }

    fun reload() { val v = view; if (v?.url == null || v.url == "about:blank") site.look() else v.reload() }
    fun goBack() { view?.goBack() }
    fun chose(all: Array<Uri>?) { choosing = null; chosen?.onReceiveValue(all); chosen = null }
    fun answer(s: String?) { val a = asked; asked = null; a?.say(s) }
    fun borrow(c: Context?) { (view?.context as? MutableContextWrapper)?.baseContext = c ?: app }
    override fun close() { answer(null); chose(null); pipe = null; view?.let { it.stopLoading(); (it.parent as? ViewGroup)?.removeView(it); it.destroy() }; view = null }

    private fun say(s: String) { word = s; main.postDelayed({ if (word == s) word = null }, 5_000) }
    private fun outside(u: Uri) { try { app.startActivity(Intent(Intent.ACTION_VIEW, u).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)) } catch (_: ActivityNotFoundException) {} }

    @SuppressLint("SetJavaScriptEnabled")
    private fun made() = WebView(MutableContextWrapper(app)).apply {
        layoutParams = ViewGroup.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT)
        if (WebViewFeature.isFeatureSupported(WebViewFeature.MULTI_PROFILE)) { ProfileStore.getInstance().getOrCreateProfile(site.keeps); WebViewCompat.setProfile(this, site.keeps) }
        else { CookieManager.getInstance().removeAllCookies(null); WebStorage.getInstance().deleteAllData() } // all are localhost: one project's sign-in isn't another's
        WebView.setWebContentsDebuggingEnabled(BuildConfig.DEBUG)
        settings.apply { javaScriptEnabled = true; domStorageEnabled = true; useWideViewPort = true; loadWithOverviewMode = true; builtInZoomControls = true; displayZoomControls = false; allowFileAccess = false; allowContentAccess = false }
        webViewClient = Client(); webChromeClient = Chrome()
        pointer.ready(this)
        setDownloadListener { _, _, _, _, _ -> say(tr("The page gives a file to download. That works only in the browser on the computer.", "Страница даёт скачать файл. Это работает только в браузере на компьютере.")) }
    }

    private inner class Client : WebViewClient() {
        override fun onPageStarted(v: WebView, url: String?, icon: Bitmap?) { pointer.forget() }
        override fun onScaleChanged(v: WebView, was: Float, now: Float) { pointer.scaled(now) }
        override fun shouldOverrideUrlLoading(v: WebView, r: WebResourceRequest): Boolean {
            val url = r.url.toString()
            return when (r.url.scheme?.lowercase()) {
                "about", "blob", "data" -> false
                "http", "https" -> {
                    val own = SiteLink.of(url)
                    if (!r.isForMainFrame) false
                    // The page stays what it is: another site's link opens in the browser
                    else if (own == null) r.hasGesture().also { if (it) outside(r.url) }
                    else (r.url.host != "localhost").also { if (it) v.loadUrl(own) } // 127.0.0.1 is this device's own; localhost goes to the computer
                }
                "mailto", "tel", "sms" -> { if (r.hasGesture()) outside(r.url); true }
                else -> true // not our own hegemon://, nor other apps
            }
        }
        /** Before anything of it is asked for, on a thread of its own. */
        override fun shouldInterceptRequest(v: WebView, r: WebResourceRequest): WebResourceResponse? { if (r.isForMainFrame) site.again(); return null }
        override fun onReceivedError(v: WebView, r: WebResourceRequest, e: WebResourceError) { if (r.isForMainFrame) site.failed(r.url.toString(), e.description.toString()) }
        override fun onReceivedHttpAuthRequest(v: WebView, h: HttpAuthHandler, host: String, realm: String) { val p = pipe; if (p != null && realm == p.realm) h.proceed(p.user, p.password) else h.cancel() }
        /** A certificate a local server made for itself: the way to it is sealed by us, and it's the project's own port. */
        @SuppressLint("WebViewClientOnReceivedSslError")
        override fun onReceivedSslError(v: WebView, h: SslErrorHandler, e: SslError) { if (e.url.toUri().host == "localhost") h.proceed() else h.cancel() }
        override fun doUpdateVisitedHistory(v: WebView, url: String, again: Boolean) { back = v.canGoBack() }
        override fun onRenderProcessGone(v: WebView, d: RenderProcessGoneDetail): Boolean { close(); site.look(); return true }
    }

    private inner class Chrome : WebChromeClient() {
        override fun onProgressChanged(v: WebView, n: Int) { progress = n }
        override fun onReceivedTitle(v: WebView, t: String?) { title = t.orEmpty().takeIf { !it.startsWith("localhost") }.orEmpty() } // without one of its own it's the address
        private fun ask(a: Asked) = true.also { answer(null); asked = a }
        override fun onJsAlert(v: WebView, url: String, m: String, r: JsResult) = ask(Asked(m, false, null) { r.confirm() })
        override fun onJsConfirm(v: WebView, url: String, m: String, r: JsResult) = ask(Asked(m, true, null) { if (it == null) r.cancel() else r.confirm() })
        override fun onJsPrompt(v: WebView, url: String, m: String, text: String?, r: JsPromptResult) = ask(Asked(m, true, text.orEmpty()) { if (it == null) r.cancel() else r.confirm(it) })
        override fun onJsBeforeUnload(v: WebView, url: String, m: String, r: JsResult) = true.also { r.confirm() }
        override fun onShowFileChooser(v: WebView, then: ValueCallback<Array<Uri>>, p: FileChooserParams) = true.also { chose(null); chosen = then; choosing = p.createIntent() }
    }
}

/** What a chat, a task or a file of a project shows on the computer, opened here (SitePage.swift). */
@Composable fun SitePage(store: Store, r: Route.Site, back: () -> Unit) {
    val context = LocalContext.current; val activity = LocalActivity.current; val site = store.site(r)
    val web = site.web as SiteWeb? ?: SiteWeb(context.applicationContext, site).also { site.web = it }
    val phase = site.phase; val shows = phase is Site.Phase.Web
    LaunchedEffect(phase) { if (phase is Site.Phase.Web && !web.open(phase)) site.cannot() }
    LifecycleStartEffect(site) { site.back(); web.view?.onResume(); onStopOrDispose { site.away(); web.view?.onPause() } }
    // Turned, it's the same page; left, it's over
    DisposableEffect(site) { onDispose { web.borrow(null); if (activity?.isChangingConfigurations != true) store.leave(site) } }
    Every(60_000, site) { site.watch() }
    val choose = rememberLauncherForActivityResult(ActivityResultContracts.StartActivityForResult()) { web.chose(WebChromeClient.FileChooserParams.parseResult(it.resultCode, it.data)) }
    LaunchedEffect(web.choosing) { web.choosing?.let { i -> web.choosing = null; try { choose.launch(i) } catch (_: ActivityNotFoundException) { web.chose(null) } } }
    val pointer = web.pointer; val words = siteWords(store, site); LaunchedEffect(shows) { if (!shows) pointer.stop() }
    BackHandler(shows && web.back) { web.goBack() }
    BackHandler(pointer.on) { pointer.stop() }

    // The page keeps its size while the keyboard is there for the words about it
    Column(Modifier.fillMaxSize().background(Theme.ground).windowInsetsPadding(if (words?.writes == true) WindowInsets.safeDrawing.exclude(WindowInsets.ime) else WindowInsets.safeDrawing)) {
        Bounded { Row(Modifier.fillMaxWidth().heightIn(min = 56.dp).padding(horizontal = 4.dp), verticalAlignment = Alignment.CenterVertically) {
            IconPress(Glyph.Cross, tr("Close", "Закрыть"), Theme.text, 18, back)
            if (shows && web.back) IconPress(Glyph.Left, tr("Back", "Назад"), Theme.text) { web.goBack() }
            Column(Modifier.weight(1f).semantics(mergeDescendants = true) { heading() }, horizontalAlignment = Alignment.CenterHorizontally) {
                val named = shows && web.title.isNotEmpty()
                Text(if (named) web.title else site.address, style = ui(15.5, FontWeight.SemiBold), maxLines = 1, overflow = TextOverflow.Ellipsis)
                if (named) Text(site.address, style = code(11, color = Theme.muted), maxLines = 1, overflow = TextOverflow.MiddleEllipsis)
            }
            if (shows && words != null) Box(Modifier.clip(CircleShape).background(if (pointer.on) Theme.attention else Color.Transparent).semantics { selected = pointer.on }) { IconPress(Glyph.Hand, tr("Show a place", "Показать место"), if (pointer.on) Theme.ground else Theme.text, 18) { if (pointer.on) pointer.stop() else web.view?.let(pointer::start) } }
            IconPress(Glyph.Again, tr("Reload", "Обновить"), Theme.text, 18) { if (shows) web.reload() else site.look() }
        } }
        Box(Modifier.fillMaxWidth().height(2.dp)) {
            Box(Modifier.fillMaxWidth().height(1.dp).background(Theme.line))
            if (shows && web.progress in 1..99) Box(Modifier.fillMaxWidth(web.progress / 100f).height(2.dp).background(Theme.accent))
        }
        Box(Modifier.weight(1f).fillMaxWidth(), Alignment.Center) {
            val v = web.view
            if (shows && v != null) SitePointed(pointer, words) { key(v) { AndroidView({ web.borrow(activity); (v.parent as? ViewGroup)?.removeView(v); v }, Modifier.fillMaxSize()) } } else SiteNote(site, phase, back)
            web.word?.let { Text(it, Modifier.align(Alignment.BottomCenter).padding(24.dp).background(Theme.raised, RoundedCornerShape(16.dp)).border(1.dp, Theme.line, RoundedCornerShape(16.dp)).padding(horizontal = 16.dp, vertical = 11.dp), style = ui(14, FontWeight.Medium), textAlign = TextAlign.Center) }
        }
    }
    web.asked?.let { a -> key(a) {
        val text = rememberTextFieldState(a.field.orEmpty())
        AlertDialog({ web.answer(null) }, { TextButton({ web.answer(text.text.toString()) }) { Text("OK", style = ui(15.5, FontWeight.SemiBold, Theme.accent)) } }, containerColor = Theme.raised,
            dismissButton = if (a.cancel) ({ TextButton({ web.answer(null) }) { Text(tr("Cancel", "Отмена"), style = ui(15.5, FontWeight.Medium, Theme.text)) } }) else null,
            title = { Text(site.address, style = ui(19, FontWeight.SemiBold)) },
            text = { Column(Modifier.verticalScroll(rememberScrollState()), Arrangement.spacedBy(14.dp)) { Text(a.text, style = ui(15, color = Theme.muted)); if (a.field != null) OutlinedTextField(text, Modifier.fillMaxWidth(), textStyle = ui(17, color = Theme.text), lineLimits = TextFieldLineLimits.SingleLine) } })
    } }
}

/** Why there's no page yet, and what to do. */
@Composable private fun SiteNote(site: Site, phase: Site.Phase, back: () -> Unit) {
    @Composable fun card(glyph: Glyph, title: String, text: String?, command: String? = null, dir: String? = null, buttons: @Composable () -> Unit) =
        Column(Modifier.verticalScroll(rememberScrollState()).widthIn(max = 420.dp).padding(28.dp), Arrangement.spacedBy(14.dp), Alignment.CenterHorizontally) {
            Sign(glyph, 34, Theme.muted); Text(title, style = ui(19, FontWeight.SemiBold), textAlign = TextAlign.Center)
            if (text != null) Text(text, style = quiet(15), textAlign = TextAlign.Center)
            if (!command.isNullOrEmpty()) SelectionContainer { Column(Modifier.fillMaxWidth().background(Theme.codeBg, RoundedCornerShape(12.dp)).padding(12.dp), Arrangement.spacedBy(6.dp)) {
                Text(command, style = code(13)); if (dir != null) Text(dir, style = code(11.5, color = Theme.muted))
            } }
            buttons()
        }
    @Composable fun ask() = QuietButton(tr("Ask the chat", "Попросить чат")) { site.askChat() }
    val idle = tr("The site isn't running", "Сайт сейчас не запущен")
    when (phase) {
        Site.Phase.Looking, is Site.Phase.Web -> Waiting()
        Site.Phase.Starting -> Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(14.dp)) { Waiting(); Text(tr("Starting the site on the computer", "Запускаю сайт на компьютере"), style = quiet(16)) }
        is Site.Phase.Stopped -> phase.s.command.let { c ->
            if (c != null) card(Glyph.Play, idle, tr("The computer can start it for a look, with this command. It ends by itself when you've stopped looking.", "Компьютер запустит его на время просмотра этой командой. Потом сайт остановится сам."), c, phase.s.dir) { MainButton(tr("Start", "Запустить")) { site.start(c) } }
            else card(Glyph.Pause, idle, tr("Its server was stopped, and how it's started isn't noted. The chat can put that right.", "Его сервер остановлен, а как он запускается, не записано. Это может сделать чат.")) { MainButton(tr("Ask the chat", "Попросить чат")) { site.askChat() } }
        }
        is Site.Phase.Failed -> card(Glyph.Warning, tr("The site didn't start", "Сайт не запустился"), null, phase.s.output) { phase.s.command?.let { c -> MainButton(tr("Start again", "Запустить ещё раз")) { site.start(c) } }; ask() }
        Site.Phase.Busy -> card(Glyph.Lock, tr("This port isn't this project's", "Этот порт не этого проекта"), tr("Another program on the computer has it. Only what this project's chat and tasks have started opens here.", "Его занимает другая программа на компьютере. Здесь открывается только то, что запустили чат и задачи этого проекта.")) {}
        is Site.Phase.Trouble -> card(Glyph.Warning, tr("Couldn't open it", "Не удалось открыть"), phase.why) { MainButton(tr("Try again", "Попробовать снова")) { site.look() } }
        Site.Phase.Asked -> card(Glyph.Check, tr("The chat is on it", "Чат занимается этим"), tr("When the site opens again, the link comes there.", "Когда сайт снова будет открываться, ссылка придёт туда.")) { MainButton(tr("Close", "Закрыть"), press = back) }
    }
}
