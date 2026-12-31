package probe
import android.os.*
import android.util.Log
import android.view.FrameMetrics
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.*
import androidx.compose.foundation.gestures.animateScrollBy
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.*
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.*
import kotlin.concurrent.thread

const val WORDS = "Сервер отвечает быстрее, когда список приходит изменениями, а не целиком: `rev` растёт, и приложение само видит пропуск. "
fun rich(s: String, bold: Int) = buildAnnotatedString { append(s); if (s.length > 40) addStyle(SpanStyle(fontWeight = FontWeight.Bold, color = Color(0xFF9D8CFF)), bold % 20, bold % 20 + 12) }

class Main : ComponentActivity() {
  fun say(s: String) { Log.i("PROBE", s) }
  override fun onCreate(b: Bundle?) {
    super.onCreate(b)
    val what = intent.getStringExtra("what") ?: "crypto"
    say("== $what sdk ${Build.VERSION.SDK_INT} cores ${Runtime.getRuntime().availableProcessors()} heap ${Runtime.getRuntime().maxMemory() shr 20} MB")
    when (what) {
      "crypto" -> thread { try { crypto(this) { say(it) } } catch (e: Throwable) { say("failed $e") }; say("done") }
      "asr" -> thread { try { asr(this, intent.getStringExtra("file")!!, intent.getIntExtra("threads", 4)) { say(it) } } catch (e: Throwable) { say("failed $e") }; say("done") }
      else -> chat(what)
    }
  }
  // "whole": the growing answer is one Text; "blocks": a Text for each paragraph, only the last one changes.
  private fun chat(what: String) {
    val total = ArrayList<Long>(); val ui = ArrayList<Long>()
    window.addOnFrameMetricsAvailableListener({ _, m, _ -> total += m.getMetric(FrameMetrics.TOTAL_DURATION)
      ui += m.getMetric(FrameMetrics.INPUT_HANDLING_DURATION) + m.getMetric(FrameMetrics.ANIMATION_DURATION) + m.getMetric(FrameMetrics.LAYOUT_MEASURE_DURATION) + m.getMetric(FrameMetrics.DRAW_DURATION) }, Handler(HandlerThread("m").apply { start() }.looper))
    fun report(name: String, cpu: Long, ms: Long) { val t = synchronized(total) { total.toList() }; val u = ui.toList(); total.clear(); ui.clear(); if (u.isEmpty()) return
      fun p(l: List<Long>, q: Double) = "%.1f".format(l.sorted()[((l.size - 1) * q).toInt()] / 1e6)
      say("$name frames ${u.size} in $ms ms; main ms p50 ${p(u, .5)} p90 ${p(u, .9)} p99 ${p(u, .99)}; whole frame p50 ${p(t, .5)} p90 ${p(t, .9)}; over 16.7 ms ${t.count { it > 16_700_000 } * 100 / t.size}%; main cpu per frame ${"%.2f".format(cpu.toDouble() / u.size)}") }
    setContent {
      MaterialTheme(darkColorScheme()) {
        val list = rememberLazyListState(); var text by remember { mutableStateOf("") }
        val old = remember { List(400) { i -> List(1 + i % 6) { WORDS.repeat(1 + (i + it) % 4) } } }
        LazyColumn(Modifier.fillMaxSize().background(Color(0xFF161618)).padding(horizontal = 14.dp), list) {
          items(old.size) { i -> Column(Modifier.fillMaxWidth().padding(vertical = 8.dp).background(Color(0xFF212125)).padding(10.dp)) { old[i].forEachIndexed { k, p -> Text(rich(p, i + k), fontSize = 17.sp, lineHeight = 24.sp, modifier = Modifier.padding(bottom = 6.dp)) } } }
          if (what == "whole") item { Text(rich(text, 5), fontSize = 17.sp, lineHeight = 24.sp) }
          else item { Column { val parts = text.split("\n\n"); parts.forEachIndexed { k, p -> key(k) { Part(p) } } } }
          item(key = "end") { Spacer(Modifier.height(1.dp)) }
        }
        LaunchedEffect(Unit) {
          var full = ""; repeat(16) { full += WORDS.repeat(3) + "\n\n" }
          kotlinx.coroutines.delay(1500)
          total.clear(); ui.clear(); var c = SystemClock.currentThreadTimeMillis(); var t = SystemClock.uptimeMillis()
          repeat(2) { list.animateScrollBy(9000f, androidx.compose.animation.core.tween<Float>(3000)); }
          report("$what scroll", SystemClock.currentThreadTimeMillis() - c, SystemClock.uptimeMillis() - t)
          list.scrollToItem(402); kotlinx.coroutines.delay(500)
          for (part in 0..2) { total.clear(); ui.clear(); c = SystemClock.currentThreadTimeMillis(); t = SystemClock.uptimeMillis()
            val from = text.length; val until = full.length * (part + 1) / 3
            while (text.length < until) { withFrameNanos {}; text = full.substring(0, minOf(until, maxOf(text.length + 1, from + ((SystemClock.uptimeMillis() - t) * .3).toInt()))); list.scrollToItem(402) }
            report("$what grow to ${text.length}", SystemClock.currentThreadTimeMillis() - c, SystemClock.uptimeMillis() - t) }
          val m = Debug.MemoryInfo(); Debug.getMemoryInfo(m); say("PSS MB ${m.totalPss / 1024}"); say("done")
        }
      }
    }
  }
}
@Composable fun Part(p: String) { val r = remember(p) { rich(p, 5) }; Text(r, fontSize = 17.sp, lineHeight = 24.sp, modifier = Modifier.padding(bottom = 10.dp)) }
