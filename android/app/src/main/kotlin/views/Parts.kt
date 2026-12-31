package ai.semenov.hegemon

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp

/** What `code` stands between backticks in a text of ours; an agent's Markdown is drawn by the chat. */
fun withCode(text: String): AnnotatedString = buildAnnotatedString {
    text.split('`').forEachIndexed { i, part -> if (i % 2 == 0) append(part) else withStyle(SpanStyle(fontFamily = Fonts.mono, color = Theme.codeText)) { append(part) } }
}

/** The main thing to press on a screen: the only place for the gradient. */
@Composable fun MainButton(text: String, modifier: Modifier = Modifier, enabled: Boolean = true, press: () -> Unit) =
    Pressed(modifier.clip(RoundedCornerShape(14.dp)).background(Theme.aurora), enabled, press) { Text(text, style = ui(16, FontWeight.SemiBold, Theme.ground), textAlign = TextAlign.Center) }

@Composable fun QuietButton(text: String, modifier: Modifier = Modifier, press: () -> Unit) =
    Pressed(modifier.clip(RoundedCornerShape(14.dp)).background(Theme.raised), true, press) { Text(text, style = ui(16, FontWeight.Medium), textAlign = TextAlign.Center) }

@Composable private fun Pressed(modifier: Modifier, enabled: Boolean, press: () -> Unit, content: @Composable BoxScope.() -> Unit) =
    Box(modifier.fillMaxWidth().clickable(enabled, role = Role.Button, onClick = press).heightIn(min = 50.dp).padding(horizontal = 12.dp, vertical = 10.dp), Alignment.Center, content = content)
