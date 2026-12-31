package ai.semenov.hegemon

import androidx.compose.foundation.layout.size
import androidx.compose.material3.Icon
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.graphics.vector.PathParser
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/** Our icons, lines of one width in a square of 24, for what the iPhone has from Apple's set (which may be used only there). `fill`: drawn solid. */
enum class Glyph(private val path: String, private val fill: Boolean = false) {
    Terminal("M4 6l6 6-6 6M12 18h8"), Doc("M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8zM14 3v5h5M9 13h6M9 17h6"),
    Pencil("M12 20h9M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4z"), Compose("M12 4H6a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-6M18.4 2.6a2 2 0 0 1 3 3L12.5 14.5 9 15.5l1-3.500z"),
    Trash("M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v6M14 11v6"), Globe("M12 3a9 9 0 1 0 0 18 9 9 0 1 0 0-18M3 12h18M12 3c5 5 5 13 0 18M12 3c-5 5-5 13 0 18"),
    Unlock("M6 11h12a1.500 1.500 0 0 1 1.500 1.500v7a1.500 1.500 0 0 1-1.500 1.500H6a1.500 1.500 0 0 1-1.500-1.500v-7A1.500 1.500 0 0 1 6 11zM8 11V7a4 4 0 0 1 7.700-1.500"),
    Puzzle("M9 5a2 2 0 1 1 4 0v2h5v5h-2a2 2 0 1 0 0 4h2v5H6v-5h1a2 2 0 1 0 0-4H6V7h3z"), Book("M5 4h12a2 2 0 0 1 2 2v14H7a2 2 0 0 1-2-2zM5 18a2 2 0 0 1 2-2h12M9 8h6"),
    Search("M11 4a7 7 0 1 0 0 14 7 7 0 1 0 0-14M16 16l5 5"), Folder("M3 6a2 2 0 0 1 2-2h4l2 3h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"),
    People("M9 4a4 4 0 1 0 0 8 4 4 0 1 0 0-8M2 20a7 7 0 0 1 14 0M16 4.500a4 4 0 0 1 0 7M18 14a7 7 0 0 1 4 6"), Checklist("M3 6l1.500 1.500L7 5M3 13l1.500 1.500L7 12M3 20l1.500 1.500L7 19M11 6.500h10M11 13.500h10M11 20.500h10"),
    Ask("M4 5h16v12h-9l-5 4v-4H4zM9.800 9.200a2.200 2.200 0 1 1 3 2c-.6.3-.8.6-.8 1.300M12 14.600v.1"), Map("M9 4L3 7v13l6-3 6 3 6-3V4l-6 3zM9 4v13M15 7v13"),
    Wrench("M14.700 6.300a4 4 0 0 0 5 5l-9.200 9.200a2.100 2.100 0 0 1-3-3zM14.700 6.300a4 4 0 0 1 4-3L16 6l2 2 2.700-2.700a4 4 0 0 1-1 6"), Check("M5 12.500l4.500 4.500L19 7"),
    Warning("M12 4L2.500 20h19zM12 10v4M12 17v.1"), Hand("M7 12V6a1.500 1.500 0 0 1 3 0v5V4.500a1.500 1.500 0 0 1 3 0V11V6a1.500 1.500 0 0 1 3 0v6V9a1.500 1.500 0 0 1 3 0v5a7 7 0 0 1-7 7c-3 0-4.500-1.500-6-4l-2-3.500a1.500 1.500 0 0 1 2.500-1.500z"),
    Stop("M12 3a9 9 0 1 0 0 18 9 9 0 1 0 0-18M9 9h6v6H9z"), Timer("M12 5a8 8 0 1 0 0 16 8 8 0 1 0 0-16M12 13l3-3M9 2h6"), Right("M9 5l7 7-7 7"), Down("M5 9l7 7 7-7"), Up("M5 15l7-7 7 7"),
    Key("M8 11a4.500 4.500 0 1 0 0 9 4.500 4.500 0 1 0 0-9M11.500 12.500L20 4M17 7l3 3M14.500 9.500l2 2"), Into("M5 4v6a4 4 0 0 0 4 4h10M15 10l4 4-4 4"), Out("M5 20v-6a4 4 0 0 1 4-4h10M15 6l4 4-4 4"),
    Spark("M12 2c1 6 4 9 10 10-6 1-9 4-10 10-1-6-4-9-10-10 6-1 9-4 10-10z", true), Info("M12 3a9 9 0 1 0 0 18 9 9 0 1 0 0-18M12 11v5M12 8v.1"), Alert("M12 3a9 9 0 1 0 0 18 9 9 0 1 0 0-18M12 7.500v5M12 16v.1"),
    Again("M20 11a8 8 0 1 0-2.300 6.500M20 4v7h-7"), Squeeze("M4 9h16M4 15h16M12 2v4M9.500 4L12 6.500 14.500 4M12 22v-4M9.500 20l2.500-2.500 2.500 2.500"), Copy("M9 9h11v11H9zM5 15H4V4h11v1"),
    Lock("M6 11h12v9H6zM8.500 11V8a3.500 3.500 0 0 1 7 0v3"), Cross("M6 6l12 12M18 6L6 18"), Play("M7 4l13 8-13 8z", true), Pause("M8 5v14M16 5v14"), Hourglass("M6 3h12M6 21h12M7 3c0 5 3 6 5 9-2 3-5 4-5 9M17 3c0 5-3 6-5 9 2 3 5 4 5 9"),
    Back("M8 5L4 9l4 4M4 9h10a6 6 0 0 1 0 12h-3"), Forth("M16 5l4 4-4 4M20 9H10a6 6 0 0 0 0 12h3"), Eye("M2 12c4-8 16-8 20 0-4 8-16 8-20 0zM12 9a3 3 0 1 0 0 6 3 3 0 1 0 0-6"),
    Clip("M20 11l-8.500 8.500a5 5 0 0 1-7-7L13 4a3.300 3.300 0 0 1 4.700 4.700L9.500 17a1.700 1.700 0 0 1-2.400-2.400L14.500 7"), Person("M12 4a4 4 0 1 0 0 8 4 4 0 1 0 0-8M4 21a8 8 0 0 1 16 0z", true),
    Hammer("M13 7l4 4M14.500 9.500L6 18a2 2 0 0 1-3-3l8.500-8.500M10 4c3-2 6-1 8 1l3 3-3 3-4-4z"), Gear("M9.9 5.5L10.2 2.7A9.5 9.5 0 0 1 13.8 2.7L14.1 5.5A6.8 6.8 0 0 1 16.6 7L19.2 5.8A9.5 9.5 0 0 1 21 8.9L18.6 10.6A6.8 6.8 0 0 1 18.6 13.4L21 15.1A9.5 9.5 0 0 1 19.2 18.2L16.6 17.1A6.8 6.8 0 0 1 14.1 18.5L13.8 21.3A9.5 9.5 0 0 1 10.2 21.3L9.9 18.5A6.8 6.8 0 0 1 7.5 17.1L4.8 18.2A9.5 9.5 0 0 1 3 15.1L5.3 13.4A6.8 6.8 0 0 1 5.3 10.6L3 8.9A9.5 9.5 0 0 1 4.8 5.8L7.5 7A6.8 6.8 0 0 1 9.9 5.5zM12 9.2a2.8 2.8 0 1 0 0 5.6 2.8 2.8 0 1 0 0-5.6"),
    Hall("M3 9l9-6 9 6zM5 9v9M10 9v9M14 9v9M19 9v9M3 21h18"), Speaks("M9 5a3.500 3.500 0 1 0 0 7 3.500 3.500 0 1 0 0-7M2.500 20a6.500 6.500 0 0 1 13 0M17 7a5 5 0 0 1 0 6M20 4.500a9 9 0 0 1 0 11"),
    Bubble("M4 5h16v12h-9l-5 4v-4H4z"), Photo("M4 5h16v14H4zM8.500 8a1.500 1.500 0 1 0 0 3 1.500 1.500 0 1 0 0-3M4 17l5-4 3 2.500 4-4.500 4 4"), Load("M12 3a9 9 0 1 0 0 18 9 9 0 1 0 0-18M12 7v9M8.500 12.500L12 16l3.500-3.500"),
    Select("M12 4v16M9 3c2 0 3 .5 3 2 0-1.500 1-2 3-2M9 21c2 0 3-.5 3-2 0 1.500 1 2 3 2M8 8H3v8h5M16 8h5v8h-5"), ArrowUp("M12 20V4M5.500 10.500L12 4l6.500 6.500"), ArrowDown("M12 4v16M5.500 13.500L12 20l6.500-6.500"), Minus("M5 12h14"), Circle("M12 4a8 8 0 1 0 0 16 8 8 0 1 0 0-16"), Dotted("M12 4a8 8 0 0 1 4 1.100M19 8a8 8 0 0 1 1 4M19 16a8 8 0 0 1-3 2.900M12 20a8 8 0 0 1-4-1.100M5 16a8 8 0 0 1-1-4M5 8a8 8 0 0 1 3-2.900M12 9a3 3 0 1 0 0 6 3 3 0 1 0 0-6"),
    Dot("M12 7a5 5 0 1 0 0 10 5 5 0 1 0 0-10", true), Shield("M12 3l8 3v6c0 5-3.500 8-8 9-4.500-1-8-4-8-9V6z"), Unknown("M5 8V5h3M16 5h3v3M19 16v3h-3M8 19H5v-3M10 9.500a2 2 0 1 1 2.800 2c-.6.300-.8.600-.8 1.300M12 15.500v.1"),
    Order("M7 4v15M4 7l3-3 3 3M17 20V5M14 17l3 3 3-3"), Both("M7 8h13M17 5l3 3-3 3M17 16H4M7 13l-3 3 3 3"),
    Camera("M4 8h4l1.500-3h5L16 8h4v11H4zM12 10a3 3 0 1 0 0 6 3 3 0 1 0 0-6"), Clock("M12 3a9 9 0 1 0 0 18 9 9 0 1 0 0-18M12 7.500V12l3 2"),
    Mic("M12 3a3 3 0 0 0-3 3v5a3 3 0 0 0 6 0V6a3 3 0 0 0-3-3zM5.500 11a6.500 6.500 0 0 0 13 0M12 17.500V21M9 21h6"), Left("M15 5l-7 7 7 7"), Plus("M12 5v14M5 12h14"), Pin("M9 3h6l-1 6 4 4v2H6v-2l4-4zM12 15v6"), Archive("M3 4h18v5H3zM5 9v11h14V9M10 13h4"), Tray("M4 13l3-8h10l3 8v6H4zM4 13h5l1 3h4l1-3h5"),
    Bars("M6 20v-7M12 20V5M18 20V10"), Stack("M12 3l9 5-9 5-9-5zM3 12l9 5 9-5M3 16l9 5 9-5"), Phone("M7 2h10a1 1 0 0 1 1 1v18a1 1 0 0 1-1 1H7a1 1 0 0 1-1-1V3a1 1 0 0 1 1-1zM11 19h2"),
    Tablet("M4 4h16v16H4zM11 17.500h2"), Laptop("M5 5h14v11H5zM2 19.500h20"), Dots("M5 11.500v1M12 11.500v1M19 11.500v1"),
    PlusMinus("M12 3v10M7 8h10M7 19h10"), Branch("M7 3v12M7 15a3 3 0 1 0 0 6 3 3 0 1 0 0-6M17 4a3 3 0 1 0 0 6 3 3 0 1 0 0-6M17 10c0 5-7 3-10 7"), Page("M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8zM14 3v5h5"),
    Code("M8 7l-5 5 5 5M16 7l5 5-5 5M14 4l-4 16"), Braces("M9 4H8a2 2 0 0 0-2 2v4l-2 2 2 2v4a2 2 0 0 0 2 2h1M15 4h1a2 2 0 0 1 2 2v4l2 2-2 2v4a2 2 0 0 1-2 2h-1"), Film("M4 5h16v14H4zM8 5v14M16 5v14M4 12h16"),
    Wave("M4 10v4M8 6v12M12 9v6M16 4v16M20 10v4"), Letter("M5 20l7-16 7 16M8 14h8"), Box("M12 3l8 4.500v9L12 21l-8-4.500v-9zM4 7.500l8 4.500 8-4.500M12 12v9"),
    Share("M12 15V3M8 7l4-4 4 4M7 11H5v10h14V11h-2"), Open("M14 4h6v6M20 4l-9 9M17 14v6H4V7h6"), OpenFolder("M3 19V6a2 2 0 0 1 2-2h4l2 3h7a2 2 0 0 1 2 2v2M3 19l3-8h16l-3 8z"), UpDown("M8 9l4-4 4 4M8 15l4 4 4-4");

    val image: ImageVector by lazy {
        ImageVector.Builder(name, 24.dp, 24.dp, 24f, 24f).addPath(PathParser().parsePathString(path).toNodes(), fill = if (fill) SolidColor(Color.Black) else null,
            stroke = if (fill) null else SolidColor(Color.Black), strokeLineWidth = 2f, strokeLineCap = StrokeCap.Round, strokeLineJoin = StrokeJoin.Round).build()
    }
}

/** Beside a text of `size` (as in `ui`), and as large as it at any system font size. `label` where it says something the words don't. */
@Composable fun Sign(glyph: Glyph, size: Number, color: Color, modifier: Modifier = Modifier, label: String? = null) =
    Icon(glyph.image, label, modifier.size(with(LocalDensity.current) { (size.toFloat() * Fonts.scale * 1.12f).sp.toDp() }), color)
