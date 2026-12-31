package ai.semenov.hegemon

import androidx.compose.animation.core.CubicBezierEasing
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.size
import androidx.compose.material3.LocalContentColor
import androidx.compose.material3.LocalTextStyle
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/** Dark graphite, lit by an aurora: mint for what is alive, violet in its glow, pink for what needs you. The same as Theme.swift: change both. */
object Theme {
    val ground = Color(0xFF161618)
    val surface = Color(0xFF212125)
    val raised = Color(0xFF2C2C31)
    val line = Color.White.copy(alpha = 0.08f)
    val accent = Color(0xFF5CF2CF)
    val violet = Color(0xFF9D8CFF)
    val attention = Color(0xFFFF6BA8)
    val link = Color(0xFF79B8FF)
    val codeText = Color(0xFFC9B8FF)
    val codeBg = Color(0xFF0F0F11)
    val text = Color(0xFFECECEE)
    val muted = Color(0xFF8B8B93)
    val faint = Color(0xFF5E5E66)
    val green = Color(0xFF4ADE9A)
    val red = Color(0xFFFF5C6C)
    val yellow = Color(0xFFFFD166)
    val userBubble = Color(0xFF2E2E34)
    /** Only on what's the main thing to press. */
    val aurora = Brush.linearGradient(listOf(accent, violet))
    /** Round the box one dictates in. */
    val glow = Brush.linearGradient(listOf(accent.copy(alpha = 0.5f), violet.copy(alpha = 0.5f)))
}

/** Exo 2 for everything, JetBrains Mono for code. The files are the iPhone's, put in by the build (app/build.gradle.kts). */
object Fonts {
    /** One knob for all text sizes. */
    const val scale = 1.12f

    val exo = FontFamily(
        Font(R.font.exo2_regular), Font(R.font.exo2_italic, style = FontStyle.Italic), Font(R.font.exo2_medium, FontWeight.Medium),
        Font(R.font.exo2_semibold, FontWeight.SemiBold), Font(R.font.exo2_bold, FontWeight.Bold),
    )
    val mono = FontFamily(Font(R.font.jetbrainsmono_regular), Font(R.font.jetbrainsmono_medium, FontWeight.Medium))
}

/** The only two ways to a text's look. In sp, so it grows with the system's font size; hence no fixed heights around a text. */
fun ui(size: Number, weight: FontWeight = FontWeight.Normal, color: Color = Color.Unspecified) =
    TextStyle(fontFamily = Fonts.exo, fontSize = (size.toFloat() * Fonts.scale).sp, fontWeight = weight, color = color)
fun code(size: Number, weight: FontWeight = FontWeight.Normal, color: Color = Color.Unspecified) =
    TextStyle(fontFamily = Fonts.mono, fontSize = (size.toFloat() * Fonts.scale).sp, fontWeight = weight, color = color)

/** Around every screen: what Material draws by itself (sheets, menus, the cursor) is in our colors too. */
@Composable fun Look(content: @Composable () -> Unit) {
    val colors = darkColorScheme(
        primary = Theme.accent, onPrimary = Theme.ground, secondary = Theme.violet, onSecondary = Theme.ground, tertiary = Theme.attention,
        background = Theme.ground, onBackground = Theme.text, surface = Theme.ground, onSurface = Theme.text, onSurfaceVariant = Theme.muted,
        surfaceVariant = Theme.raised, surfaceContainerLowest = Theme.ground, surfaceContainerLow = Theme.surface, surfaceContainer = Theme.surface,
        surfaceContainerHigh = Theme.raised, surfaceContainerHighest = Theme.raised, outline = Theme.faint, outlineVariant = Theme.line, error = Theme.red,
    )
    MaterialTheme(colors) {
        CompositionLocalProvider(LocalContentColor provides Theme.text, LocalTextStyle provides ui(17), content = content)
    }
}

/** The tower light: pulses while the agent works, burns steady with a ring when it needs you, dims when idle. */
enum class Beacon { Idle, Working, Waiting, Unread, Offline }

@Composable fun Beacon(mode: Beacon, size: Dp = 9.dp) {
    val color = when (mode) {
        Beacon.Idle -> Theme.faint
        Beacon.Working, Beacon.Unread -> Theme.accent
        Beacon.Waiting -> Theme.attention
        Beacon.Offline -> Theme.red.copy(alpha = 0.7f)
    }
    val label = when (mode) {
        Beacon.Idle -> tr("Idle", "Не занят")
        Beacon.Working -> tr("Working", "Работает")
        Beacon.Waiting -> tr("Waiting for you", "Ждёт вас")
        Beacon.Unread -> tr("New answer", "Новый ответ")
        Beacon.Offline -> tr("Offline", "Не в сети")
    }
    // With the system's animations off it stands at its end, where the pulse isn't seen.
    val pulse = if (mode == Beacon.Working) rememberInfiniteTransition().animateFloat(0f, 1f, infiniteRepeatable(tween(1300, easing = CubicBezierEasing(0f, 0f, 0.58f, 1f)))) else null
    Canvas(Modifier.size(size * 2).semantics { contentDescription = label }) {
        val r = size.toPx() / 2
        pulse?.value?.let { t -> drawCircle(Theme.violet.copy(alpha = 0.4f * (1 - t)), 2 * r * (1 + 1.4f * t)) } // read here, so that only the drawing goes on
        if (mode == Beacon.Waiting) drawCircle(Theme.attention.copy(alpha = 0.6f), 2 * r - 0.75.dp.toPx(), style = Stroke(1.5.dp.toPx()))
        if (mode != Beacon.Idle && mode != Beacon.Offline) {
            val glow = r * 2.2f
            drawCircle(Brush.radialGradient(0f to color.copy(alpha = 0.55f), r / glow to color.copy(alpha = 0.42f), 1f to Color.Transparent, center = Offset(center.x, center.y), radius = glow), glow)
        }
        drawCircle(color, r)
    }
}
