package ai.semenov.hegemon

import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Paint
import android.os.Bundle
import android.os.Handler
import android.os.HandlerThread
import android.util.Log
import android.view.FrameMetrics
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.addJsonObject
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.put
import kotlinx.serialization.json.putJsonArray
import kotlinx.serialization.json.putJsonObject
import java.io.ByteArrayOutputStream

/**
 * The chat with recorded messages, without a computer: docs/android.md, Looking at the chat. `show`: chat (protocol/chat.json, then events.json with
 * `events`), more, words, grow (400 old messages and an answer that grows, its frames measured into the log under DEMO).
 */
class DemoActivity : ComponentActivity() {
    class Held : ViewModel() { var chat: ChatModel? = null }
    override fun attachBaseContext(base: android.content.Context) = super.attachBaseContext(Language.dress(base))

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val clear = SystemBarStyle.dark(android.graphics.Color.TRANSPARENT)
        enableEdgeToEdge(clear, clear)
        intent.getStringExtra("language")?.let { Language.pick(this, if (it == "ru") Language.Choice.Russian else Language.Choice.English) }
        Known.projects(listOf("garden"))
        val held = ViewModelProvider(this)[Held::class.java]; val show = intent.getStringExtra("show") ?: "chat"
        val chat = held.chat ?: ChatModel("demo").also { c -> held.chat = c; held.viewModelScope.launch { fill(c, show) } }
        if (show == "grow") measure(chat)
        setContent { Look {
            val pictures = remember { object : Pictures {
                override suspend fun of(item: String, n: Int): ByteArray { delay(600); return picture(if (n % 2 == 0) 1170 else 1600, if (n % 2 == 0) 2532 else 900) }
                override suspend fun file(item: String, src: String): ByteArray { delay(900); if (src == "gone.png") throw PictureTrouble(tr("No such file", "Нет такого файла")); return picture(1600, 900) }
            } }
            val taps = remember { Taps(link = { i, l -> Log.i("DEMO", "link $i $l") }, task = { Log.i("DEMO", "task ${it.key}") }, reply = { b, r -> chat.answered(b.id); chat.add(Item(LOCAL + "1", "user", r, "sending")) },
                drop = { chat.answered(it.id) }, answer = { i, ok, a -> Log.i("DEMO", "answer ${i.id} $ok $a") }, entry = { Log.i("DEMO", "entry $it") }, earlier = { Log.i("DEMO", "earlier") }) }
            CompositionLocalProvider(LocalPictures provides pictures, LocalTaps provides taps) {
                Box(Modifier.fillMaxSize().background(Theme.ground)) { ChatLines(chat, room = WindowInsets.safeDrawing.asPaddingValues()) }
            }
        } }
    }

    private suspend fun fill(chat: ChatModel, show: String) {
        fun text(name: String) = assets.open(name).bufferedReader().use { it.readText() }
        fun read(o: JsonObject) = ChatPush.read(o)!!
        suspend fun bring(o: () -> JsonObject) = chat.apply(withContext(Dispatchers.Default) { read(o()) })
        when (show) {
            "chat" -> { bring { wire.parseToJsonElement(text("chat.json")).jsonObject["message"]!!.jsonObject }; if (intent.hasExtra("events")) { delay(2500); bring { wire.parseToJsonElement(text("events.json")).jsonObject["message"]!!.jsonObject } } }
            "more" -> bring { wire.parseToJsonElement(text("more.json")).jsonObject }
            "words" -> bring { snap(listOf(Triple("a", "text", text("words.md"))), "idle") }
            "grow" -> {
                val old = List(400) { i -> if (i % 4 == 0) Triple("o$i", "user", WORDS.repeat(1 + i % 3)) else Triple("o$i", "text", List(1 + i % 6) { WORDS.repeat(1 + (i + it) % 4) }.joinToString("\n\n")) }
                bring { snap(old + Triple("last", "user", "Расскажи подробно"), "running") }
                delay(2000)
                val full = (1..intent.getIntExtra("parts", 6)).joinToString("\n\n") { "## Часть $it\n\n" + WORDS.repeat(3) + "\n\n" + text("words.md").substringAfter("## Списки").substringBefore("\n---\n") }
                var seq = 2L
                bring { events(seq++) { put("op", "put"); putJsonObject("item") { put("id", "new"); put("kind", "text"); put("state", "streaming"); put("text", "") } } }
                for (part in full.chunked(12)) { delay(40); bring { events(seq++) { put("op", "append"); put("id", "new"); put("field", "text"); put("s", part) } } }
                bring { events(seq++) { put("op", "put"); putJsonObject("item") { put("id", "new"); put("kind", "text"); put("state", "done"); put("text", full) } } }
                bring { events(seq++) { put("op", "state"); putJsonObject("state") { put("status", "idle") } } }
                delay(3000)
                Log.i("DEMO", "grown")
            }
        }
    }
    private fun snap(items: List<Triple<String, String, String>>, status: String) = buildJsonObject {
        put("t", "snap"); put("chat", "demo"); put("seq", 1)
        putJsonObject("state") { put("status", status) }; putJsonObject("meta") { put("project", "garden"); put("engine", "claude"); put("holds", true) }
        putJsonArray("items") { for ((id, kind, text) in items) addJsonObject { put("id", id); put("kind", kind); put("text", text); put("state", if (kind == "user") "sent" else "done"); put("ts", "2026-12-31T08:00:00Z") } }
    }
    private fun events(seq: Long, event: kotlinx.serialization.json.JsonObjectBuilder.() -> Unit) = buildJsonObject {
        put("t", "evs"); put("chat", "demo"); putJsonArray("events") { addJsonObject { put("seq", seq); event() } }
    }

    private fun picture(w: Int, h: Int): ByteArray {
        val b = Bitmap.createBitmap(w, h, Bitmap.Config.ARGB_8888); val c = Canvas(b); val p = Paint(Paint.ANTI_ALIAS_FLAG)
        c.drawColor(0xFF26263A.toInt()); p.color = 0xFF9D8CFF.toInt(); c.drawCircle(w / 2f, h / 2f, minOf(w, h) / 3f, p); p.color = 0xFF5CF2CF.toInt(); c.drawCircle(w / 2f, h / 2f, minOf(w, h) / 6f, p)
        return ByteArrayOutputStream().also { b.compress(Bitmap.CompressFormat.PNG, 90, it) }.toByteArray()
    }

    /** The main thread's work for a frame, by how long the answer has grown, every 1500 letters. */
    private fun measure(chat: ChatModel) {
        val work = ArrayList<Long>(); val whole = ArrayList<Long>(); var from = 0
        window.addOnFrameMetricsAvailableListener({ _, m, _ ->
            val long = chat.boxes.lastOrNull { it.id == "new" }?.text?.length ?: return@addOnFrameMetricsAvailableListener
            work += listOf(FrameMetrics.INPUT_HANDLING_DURATION, FrameMetrics.ANIMATION_DURATION, FrameMetrics.LAYOUT_MEASURE_DURATION, FrameMetrics.DRAW_DURATION).sumOf(m::getMetric); whole += m.getMetric(FrameMetrics.TOTAL_DURATION)
            if (long - from < 1500 && !(chat.state.status == "idle" && work.size >= 100)) return@addOnFrameMetricsAvailableListener
            fun at(l: List<Long>, q: Double) = "%.1f".format(l.sorted()[((l.size - 1) * q).toInt()] / 1e6)
            Log.i("DEMO", "letters $from-$long: frames ${work.size}; main thread ms p50 ${at(work, .5)} p90 ${at(work, .9)} p99 ${at(work, .99)} most ${at(work, 1.0)}; over 16.7: ${work.count { it > 16_700_000 }}; whole p50 ${at(whole, .5)} p90 ${at(whole, .9)}")
            work.clear(); whole.clear(); from = long
        }, Handler(HandlerThread("frames").apply { start() }.looper))
    }
    private companion object { const val WORDS = "Сервер отвечает быстрее, когда список приходит **изменениями**, а не целиком: `rev` растёт, и приложение само видит пропуск. " }
}
