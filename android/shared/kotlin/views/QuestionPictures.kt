package ai.semenov.hegemon

import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp

// The pictures of a question (QuestionPictures.swift): one that stands for a ready answer is over that answer's button; what belongs to the whole question is
// before the buttons. The question is there before they are. A tap opens it large, and there the answer can be given too.

/** Where they come from: the computer's copies, a small one of each. */
val LocalShots = staticCompositionLocalOf<suspend (entry: String, id: String, small: Boolean) -> ByteArray> { { _, _, _ -> throw PictureTrouble("") } }

private val corner = RoundedCornerShape(14.dp)
private val CARD = Room(2000)
private val WHOLE = Room(4096)

private class Got(val image: ImageBitmap?, val failed: Boolean = false)

@Composable private fun Shot(entry: String, p: QuestionPicture, modifier: Modifier, scale: ContentScale = ContentScale.Fit, room: Room = CARD, whole: Boolean = false) {
    val shots = LocalShots.current; val key = "shot/${p.id}/s"
    val got by produceState(Got(Unpacked.now(key, room)), p.id, shots, room) {
        if (Unpacked.now(key, room).let { it == null || it !== value.image }) value = try { Got(Unpacked.get(key, room) { shots(entry, p.id, true) }) } catch (_: PictureTrouble) { Got(value.image, value.image == null) }
        if (whole && p.w > 800 && value.image != null) try { value = Got(Unpacked.get("shot/${p.id}", room) { shots(entry, p.id, false) }) } catch (_: PictureTrouble) {}
    }
    val image = got.image
    if (image != null) Image(image, p.name, modifier, Alignment.TopCenter, scale)
    else Box(modifier, Alignment.Center) { if (got.failed) Sign(Glyph.Photo, 17, Theme.muted) else Beacon(Beacon.Working, 7.dp) }
}

private fun Modifier.framed() = clip(corner).background(Theme.codeBg).border(1.dp, Theme.line, corner)

@Composable private fun Large(entry: String, list: List<QuestionPicture>, first: Int, close: () -> Unit, choose: ((String) -> Unit)? = null) {
    val shots = LocalShots.current
    Viewer(list.size, first, close, { n -> Unpacked.get("shot/${list[n].id}/s", CARD) { shots(entry, list[n].id, true) } }, { n ->
        val r = list[n].reply
        if (choose != null && r.isNotEmpty()) Box(Modifier.clip(CircleShape).background(Theme.aurora).clickable(role = Role.Button) { close(); choose(r) }.heightIn(min = 48.dp).padding(horizontal = 26.dp, vertical = 10.dp), Alignment.Center) {
            Text(r, style = ui(16, FontWeight.SemiBold, Theme.ground), textAlign = TextAlign.Center)
        }
    }) { n -> Unpacked.get("shot/${list[n].id}", WHOLE) { shots(entry, list[n].id, false) } }
}

/** The ready answers, those with a picture under it. Without any it's `Replies`. */
@Composable fun PictureReplies(entry: String, pictures: List<QuestionPicture>, replies: List<String>, on: Boolean = true, send: (String) -> Unit) {
    val own = remember(pictures, replies) { replies.mapNotNull { r -> pictures.firstOrNull { it.reply == r } } }
    if (own.isEmpty()) return Replies(replies, on, send)
    val plain = replies.filter { r -> own.none { it.reply == r } }; var viewing by rememberSaveable { mutableIntStateOf(-1) }
    // As high for its width as the highest of them, within reason
    val shape = own.minOf { it.shape }.coerceIn(1 / if (own.size > 3) 1.5f else 2.2f, 1 / 0.45f)
    val window = roomWide(640.dp); val density = LocalDensity.current
    @Composable fun Cell(n: Int, modifier: Modifier, wide: Int) = Box(modifier.aspectRatio(shape).framed().clickable(role = Role.Image) { viewing = n }) { Shot(entry, own[n], Modifier.fillMaxSize(), room = Room(wide, 4096)) }
    Column(Modifier.widthIn(max = 640.dp), Arrangement.spacedBy(14.dp)) {
        if (own.size == 3 && shape < 1.7f && own.any { it.reply.length > 14 }) for (n in own.indices) Row(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically) {
            Cell(n, Modifier.width(if (shape < 0.6f) 104.dp else 124.dp), with(density) { 124.dp.roundToPx() }); Box(Modifier.weight(1f)) { Replies(listOf(own[n].reply), on, send) }
        } else {
            val columns = if (shape > 1.7f || own.size == 1) 1 else if (own.size == 3) 3 else 2
            for (line in own.indices.chunked(columns)) Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                for (n in line) Column(Modifier.weight(1f), Arrangement.spacedBy(8.dp)) { Cell(n, Modifier.fillMaxWidth(), window / columns); Replies(listOf(own[n].reply), on, send) }
                repeat(columns - line.size) { Box(Modifier.weight(1f)) }
            }
        }
        if (plain.isNotEmpty()) Replies(plain, on, send)
    }
    if (viewing >= 0) Large(entry, own, viewing, { viewing = -1 }, if (on) send else null)
}

/** What belongs to the whole question: one as wide as the text, a long sheet its top; several side by side. */
@Composable fun SharedPictures(entry: String, list: List<QuestionPicture>) {
    if (list.isEmpty()) return
    var viewing by rememberSaveable { mutableIntStateOf(-1) }; val p = list[0]
    if (list.size > 1) Row(Modifier.horizontalScroll(rememberScrollState()), Arrangement.spacedBy(8.dp)) {
        for (n in list.indices) Box(Modifier.framed().clickable(role = Role.Image) { viewing = n }.size((200 * list[n].shape).coerceIn(90f, 300f).dp, 200.dp)) { Shot(entry, list[n], Modifier.fillMaxSize(), ContentScale.Crop, with(LocalDensity.current) { Room(90.dp.roundToPx(), 200.dp.roundToPx(), true) }) }
    } else if (p.shape < 0.4f) Box(Modifier.widthIn(max = 460.dp).fillMaxWidth().aspectRatio(0.8f).framed().clickable(role = Role.Image) { viewing = 0 }) { // a sheet: fitted into the height nothing in it could be read
        Shot(entry, p, Modifier.fillMaxSize(), ContentScale.Crop, Room(roomWide(460.dp), 1, true), true)
        Text(tr("Show all", "Показать целиком"), Modifier.align(Alignment.BottomCenter).padding(bottom = 10.dp).clip(CircleShape).background(Theme.raised).padding(horizontal = 12.dp, vertical = 7.dp), style = ui(13.5, FontWeight.Medium))
    } else Box(Modifier.heightIn(max = 440.dp).aspectRatio(p.shape, p.shape < 0.8f).framed().clickable(role = Role.Image) { viewing = 0 }) { Shot(entry, p, Modifier.fillMaxSize(), room = Room(roomWide(760.dp), with(LocalDensity.current) { 440.dp.roundToPx() }), whole = true) }
    if (viewing >= 0) Large(entry, list, viewing, { viewing = -1 })
}

/** In a list: small, only to be seen. */
@Composable fun PictureThumbs(entry: String, list: List<QuestionPicture>) {
    if (list.isEmpty()) return
    val shape = RoundedCornerShape(10.dp); val some = list.take(4); val room = with(LocalDensity.current) { Room(60.dp.roundToPx(), 84.dp.roundToPx(), true) }
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
        for (p in some) Box(Modifier.weight(1f, false).widthIn(max = (84 * p.shape).coerceIn(60f, 200f).dp).fillMaxWidth().heightIn(min = 84.dp, max = 84.dp).clip(shape).background(Theme.codeBg).border(1.dp, Theme.line, shape)) { Shot(entry, p, Modifier.fillMaxSize(), ContentScale.Crop, room) }
        if (list.size > some.size) Text("+${list.size - some.size}", style = ui(13.5, FontWeight.Medium, Theme.muted))
    }
}
