package ai.semenov.hegemon

import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale
import org.junit.Assert.assertFalse
import org.junit.Test

class DatePatternTest {
    /** One `SimpleDateFormat` can't read ends the window: a chat of the day before yesterday did, by its weekday. */
    @Test fun everyDateCanBeWritten() {
        for (l in listOf("en", "ru", "de", "fr", "es", "pt", "ja", "ko")) for (r in listOf("", "US", "GB", "RU", "RS", "DE", "BR", "JP", "KR"))
            for (t in listOf("E", "EEE", "EEEE", "dMMM", "dMMMM", "EEEdMMM", "EEEEdMMMM", "dMMMy", "MMMMy", "MMM", "LLLL", "Hmm", "hmm", "jmm", "EEEHmm", "dMMMHmm")) {
                val locale = Locale.Builder().setLanguage(l).setRegion(r).build()
                assertFalse("$l $r $t", SimpleDateFormat(datePattern(locale, t), locale).format(Date()).isBlank() && t !in listOf("LLLL"))
            }
    }
}
