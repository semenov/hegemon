package ai.semenov.hegemon

import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Test
import java.io.File

class LanguageTest {
    @After fun back() { Language.set(null, system = Tongue.English); Computer.linux = false }

    @Test fun firstLanguageWeSpeak() {
        for ((languages, first) in listOf(listOf("ru") to Tongue.Russian, listOf("en", "ru") to Tongue.English, listOf("uk", "ru", "en") to Tongue.Russian, listOf("zh") to Tongue.English, emptyList<String>() to Tongue.English))
            assertEquals("$languages", first, Tongue.first(languages))
    }

    /** The cases of LanguageTests.swift. */
    @Test fun saysInAnother() {
        val de = Wordbook(Tongue.German, mapOf("Tasks" to "Aufgaben", "{1} files in “{2}”" to "In „{2}“: {1} {1|Datei|Dateien}", "Closed ‹Закрытые›" to "Erledigte", "Closed" to "Geschlossen",
            "Open {app}" to "{app} öffnen", "One\nTwo" to "Eins\n\nZwei"))
        assertEquals("Aufgaben", de.say("Tasks", "Задачи"))
        assertEquals("In „shop“: 3 Dateien", de.say("3 files in “shop”", ""))
        assertEquals("In „{2}“: 1 Datei", de.say("1 files in “{2}”", ""))
        assertEquals("Erledigte", de.say("Closed", "Закрытые"))
        assertEquals("Geschlossen", de.say("Closed", "Закрыт"))
        assertEquals("$APP_NAME öffnen", de.say("Open $APP_NAME", ""))
        assertEquals("Eins\n\nZwei", de.say("One\n\n  Two", ""))
        assertEquals("3 unknown", de.say("3 unknown", ""))
        for ((t, n, word) in listOf(Triple(Tongue.German, "0", "b"), Triple(Tongue.German, "1", "a"), Triple(Tongue.French, "0", "a"), Triple(Tongue.French, "1,5", "a"), Triple(Tongue.Portuguese, "2", "b"), Triple(Tongue.Spanish, "shop", "b")))
            assertEquals("$t $n", word, Wordbook.fill("{1|a|b}", listOf(n), t))
        assertEquals("L’ordinateur dort, sur l’ordinateur", Computer.word("Le Mac dort, sur le Mac", Tongue.French))
        assertEquals("컴퓨터가 꺼져 있어요", Computer.word("Mac이 꺼져 있어요", Tongue.Korean))
    }

    @Test fun choiceGoesBeforeTheSystem() {
        Language.set(null, system = Tongue.Russian); assertEquals("Задачи", tr("Tasks", "Задачи"))
        Language.set(Tongue.English, system = Tongue.Russian); assertEquals("Tasks", tr("Tasks", "Задачи"))
        Language.set(Tongue.Russian, system = Tongue.English); assertEquals("Задачи", tr("Tasks", "Задачи"))
    }

    @Test fun numbers() {
        for ((n, s) in listOf(0 to "0 задач", 1 to "1 задача", 3 to "3 задачи", 5 to "5 задач", 11 to "11 задач", 14 to "14 задач", 21 to "21 задача", 112 to "112 задач"))
            assertEquals(s, many(n, "задача", "задачи", "задач"))
    }

    @Test fun linuxIsNoMac() {
        Computer.linux = true
        assertEquals("computer", trc("Mac", "Мак").lowercase())
        assertEquals("The computer is off, Macs aren't", trc("The Mac is off, Macs aren't", ""))
        Language.set(Tongue.Russian, system = Tongue.English)
        assertEquals("Компьютер не в сети, на компьютере", trc("", "Мак не в сети, на Маке"))
    }
}

/** The cases of TestRussianText in backend/russian_test.go. */
class ServerTextTest {
    @Test fun russian() {
        Wordbook.source = { File(System.getProperty("backend"), it).takeIf(File::exists)?.readText() }
        for ((english, russian) in listOf(
            "No such chat" to "Такого чата нет",
            "Renamed to list, in ~/Dev/list" to "Новое имя: list, папка ~/Dev/list",
            "Claude stopped the tasks: the disk is full" to "Claude остановил задачи: the disk is full",
            "The tasks stopped: two tasks in a row failed" to "Задачи остановились: две задачи подряд не получились",
            "Background command “build it” failed (exit code 2)" to "Команда в фоне «build it» не удалась (код 2)",
            "Merged into main: 3 commits" to "Влита в main, коммитов: 3",
            "Merged into main: 1 commit" to "Влита в main, 1 коммит",
            "Task for shop: Fix it: now" to "Задача для «shop»: Fix it: now",
            "something else entirely" to "something else entirely",
            "Renamed to " to "Renamed to ",
            "" to "",
        )) assertEquals(russian, ServerText.russian(english))
    }
}
