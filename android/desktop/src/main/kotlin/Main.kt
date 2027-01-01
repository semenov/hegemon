package app.lunokod

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.painter.BitmapPainter
import androidx.compose.ui.window.Window
import androidx.compose.ui.window.application
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withContext
import kotlinx.coroutines.withTimeoutOrNull
import java.io.IOException
import java.net.InetAddress
import java.net.StandardProtocolFamily
import java.net.UnixDomainSocketAddress
import java.nio.ByteBuffer
import java.nio.channels.AsynchronousCloseException
import java.nio.channels.FileChannel
import java.nio.channels.ServerSocketChannel
import java.nio.channels.SocketChannel
import java.nio.file.StandardOpenOption
import kotlin.system.exitProcess

// Lunokod's window on a computer (docs/linux-app.md): what LunokodApp.kt is on Android.

/** The one window: a second start only brings the first to the front, with the link it was started with. Two with one key would take the computer from each other. */
private object Only {
    val called = MutableSharedFlow<String>(extraBufferCapacity = 8)
    private val at = UnixDomainSocketAddress.of(ThisComputer.folder.resolve("window.sock").toPath())
    private var lock: FileChannel? = null // held to the end
    @Volatile private var door: ServerSocketChannel? = null

    /** This one is closing: who starts another now gets a new window. */
    fun end() { try { door?.close() } catch (_: IOException) {} }

    /** False: there's one already, and it has heard. */
    fun begin(link: String): Boolean {
        ownFolder(ThisComputer.folder) // in it only this user can call
        val file = FileChannel.open(ThisComputer.folder.resolve("window.lock").toPath(), StandardOpenOption.CREATE, StandardOpenOption.WRITE)
        for (i in 1..60) { // one that's closing answers no more, and lets go in a moment
            if (file.tryLock() != null) break
            try { SocketChannel.open(at).use { it.write(ByteBuffer.wrap(link.toByteArray())) }; return false } catch (e: IOException) { if (i == 60) { System.err.println("Lunokod is open already"); return false } }
            Thread.sleep(100)
        }
        lock = file
        Runtime.getRuntime().addShutdownHook(Thread(::end)) // Java takes a second or two to go when it's told to
        Thread {
            try {
                at.path.toFile().delete()
                ServerSocketChannel.open(StandardProtocolFamily.UNIX).use { door ->
                    this.door = door
                    door.bind(at)
                    while (true) door.accept().use { c ->
                        val b = ByteBuffer.allocate(8 shl 10)
                        while (b.hasRemaining() && c.read(b) >= 0) { /* to its end */ }
                        called.tryEmit(String(b.array(), 0, b.position()))
                    }
                }
            } catch (_: AsynchronousCloseException) { /* end() */ } catch (e: IOException) { Log.add("nobody can call this window: ${e.brief}") }
        }.apply { isDaemon = true }.start()
        return true
    }
}

/** Without the window; to one that runs already it's nothing. */
private const val HIDDEN = "--hidden"

fun main(args: Array<String>) {
    if ("--check" in args) return check()
    // Without a window nothing would end the rest: no screen, or no libEGL
    try { begin(args) } catch (e: Throwable) { e.printStackTrace(); System.err.println("Lunokod's window can't be shown here"); exitProcess(1) }
}

/** For package/install: whether this one runs on this computer at all, before it's put in place. Without a screen (over ssh) the window's own part isn't tried. */
private fun check() {
    try {
        org.jetbrains.skia.Surface.makeRasterN32Premul(8, 8).close()
        if (!java.awt.GraphicsEnvironment.isHeadless()) java.awt.Toolkit.getDefaultToolkit()
    } catch (e: Throwable) { System.err.println(e); exitProcess(1) }
    println("lunokod ${BuildConfig.VERSION_NAME}"); exitProcess(0)
}

private fun begin(args: Array<String>) {
    val hidden = HIDDEN in args // at login
    val link = args.firstOrNull { it.startsWith("lunokod://") || it.startsWith("hegemon://") }.orEmpty()
    try { if (!Only.begin(if (hidden) HIDDEN else link)) return } catch (e: IOException) { System.err.println("Lunokod can't write to ${ThisComputer.folder}: ${e.message}"); exitProcess(1) }
    if (System.getenv("LUNOKOD_LOG") != null) Log.also = { System.err.println(it) } // nothing private is in it
    Language.start()
    if (BuildConfig.DEBUG) System.getenv("LUNOKOD_RELAY")?.let(Relay::address)?.let { Relay.forCodes = it } // digits typed go to a scratch relay
    if (BuildConfig.DEBUG && System.getenv("LUNOKOD_UPDATES") != null) Update.byItself = true
    if (OS.here == OS.Linux) nameWindow()
    val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main)
    val leave = CompletableDeferred<Unit>(); val installer = ThisInstaller { leave.complete(Unit) }
    scope.launch(Dispatchers.IO) { installer.tidy() }
    var desk: Desk? = null
    val dir = ThisComputer.folder; var networks = Networks.now()
    val disk = Disk(dir); val local = LocalNetwork(disk)
    val world = World(OkNet(local) { networks.all.isNotEmpty() }, FileKeys(dir.resolve("keys")), disk, scope, ::elapsed, local = local, passed = dir.resolve("passed"), mic = ::Microphone, phone = ThisPhone(),
        installer = installer, told = object : Told {
            override fun seen(computer: String, place: Place) { desk?.looks() }
            override fun waits(computer: String, entries: Set<String>) { desk?.waits(computer, entries) }
            override fun forget(computer: String) { if (computer == ThisComputer.id) ThisComputer.forgotten = true; desk?.forget(computer) }
        })
    val computers = Computers(world) { (try { InetAddress.getLocalHost().hostName } catch (_: IOException) { null } ?: "Linux").substringBefore('.').take(40) }
    local.changed = { computers.nearChanged() }

    // Java says neither that the network is another one nor that the computer has slept
    scope.launch {
        local.now(networks.near.ifEmpty { null })
        var wall = System.currentTimeMillis(); var own = System.nanoTime() / 1_000_000
        while (isActive) {
            delay(3_000)
            val w = System.currentTimeMillis(); val o = System.nanoTime() / 1_000_000; val lost = (w - wall) - (o - own); wall = w; own = o
            val now = withContext(Dispatchers.IO) { Networks.now() }; val other = now.all != networks.all; networks = now
            if (lost > 10_000) { slept += lost; Log.add("awake again") }
            local.now(now.near.ifEmpty { null })
            if (other || lost > 10_000) { computers.networkChanged(); desk?.networkChanged() }
        }
    }
    // The server is on this very computer: no code to type
    if (computers.all.isEmpty() && !ThisComputer.forgotten && ThisComputer.there) scope.launch { try { computers.tying.typed(ThisComputer.link()) } catch (e: IOException) { Log.add("no code from the server here") } }
    PairLink.of(link)?.let(computers.tying::opened)

    val icon = resource("icon.png")?.let { BitmapPainter(decodePicture(it, Room(256), 10_000_000)) }
    application(exitProcessOnExit = false) {
        val state = remember { placeKept() }; val here = remember { Desk(world, computers, hidden).also { desk = it; Hears.quit = it::quit } }
        LaunchedEffect(Unit) { leave.await(); here.quit() } // a newer one is in place
        LaunchedEffect(here.ends) { if (here.ends) exitApplication() }
        Window(here::close, state, visible = here.shown, title = "Lunokod", icon = icon, onPreviewKeyEvent = Hears::first, onKeyEvent = Hears::last) {
            LaunchedEffect(Unit) {
                window.addWindowFocusListener(object : java.awt.event.WindowFocusListener {
                    override fun windowGainedFocus(e: java.awt.event.WindowEvent) = here.focus(true)
                    override fun windowLostFocus(e: java.awt.event.WindowEvent) = here.focus(false)
                })
                here.raise = { state.isMinimized = false; scope.launch { delay(50); window.toFront(); (window.mostRecentFocusOwner?.takeIf { it !== window } ?: window.contentPane.typedInto() ?: window).requestFocus() } } // it may have to be shown first; the keys go to what is in the window, not to its frame
                Only.called.collect { l -> if (l != HIDDEN) { here.open(); PairLink.of(l)?.let(computers.tying::opened) } }
            }
            DisposableEffect(state.isMinimized || !here.shown) { if (state.isMinimized || !here.shown) computers.pause() else computers.start(); onDispose {} }
            // As on the Mac: another program in front changes nothing, but nobody is heard by a window they don't see
            DisposableEffect(state.isMinimized || !here.shown) { val away = state.isMinimized || !here.shown; world.speech.own.away = away; if (away) world.dictating?.finish(); onDispose {} }
            CompositionLocalProvider(LocalShell provides Shell(world, here)) { Framed(window, state, here.shown) { Look { Box(Modifier.fillMaxSize().background(Theme.ground)) { Root(computers) }; ConsentCard(world.consent) } } }
        }
    }
    Only.end()
    world.speech.own.leaves()
    runBlocking { desk?.end() }
    // What was written last goes to the disk
    runBlocking { withTimeoutOrNull(3_000) { withContext(world.writing) {} } }
    exitProcess(0)
}

private fun java.awt.Container.typedInto(): java.awt.Component? = (focusCycleRootAncestor ?: this).let { it.focusTraversalPolicy?.getDefaultComponent(it) }

/** By this name the desktop knows whose window it is: Java would say "ai-semenov-lunokod-MainKt". */
private fun nameWindow() {
    try { val kit = java.awt.Toolkit.getDefaultToolkit(); kit.javaClass.getDeclaredField("awtAppClassName").apply { isAccessible = true }.set(kit, "lunokod") } catch (e: ReflectiveOperationException) { Log.add("no name for the window: ${e.brief}") } catch (e: RuntimeException) { Log.add("no name for the window: ${e.brief}") }
}
