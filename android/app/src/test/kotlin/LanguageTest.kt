package ai.semenov.hegemon

import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Test
import java.io.File

class LanguageTest {
    @After fun back() { Language.set(Language.Choice.System, system = false); Computer.linux = false }

    @Test fun firstLanguageWeSpeak() {
        for ((languages, russian) in listOf(listOf("ru") to true, listOf("en", "ru") to false, listOf("uk", "ru", "en") to true, listOf("de") to false, emptyList<String>() to false))
            assertEquals("$languages", russian, Language.isRussian(languages))
    }

    @Test fun choiceGoesBeforeTheSystem() {
        Language.set(Language.Choice.System, system = true); assertEquals("Задачи", tr("Tasks", "Задачи"))
        Language.set(Language.Choice.English, system = true); assertEquals("Tasks", tr("Tasks", "Задачи"))
        Language.set(Language.Choice.Russian, system = false); assertEquals("Задачи", tr("Tasks", "Задачи"))
    }

    @Test fun numbers() {
        for ((n, s) in listOf(0 to "0 задач", 1 to "1 задача", 3 to "3 задачи", 5 to "5 задач", 11 to "11 задач", 14 to "14 задач", 21 to "21 задача", 112 to "112 задач"))
            assertEquals(s, many(n, "задача", "задачи", "задач"))
    }

    @Test fun linuxIsNoMac() {
        Computer.linux = true
        assertEquals("computer", trc("Mac", "Мак").lowercase())
        assertEquals("The computer is off, Macs aren't", trc("The Mac is off, Macs aren't", ""))
        Language.set(Language.Choice.Russian, system = false)
        assertEquals("Компьютер не в сети, на компьютере", trc("", "Мак не в сети, на Маке"))
    }
}

/** The cases of TestRussianText in backend/russian_test.go. */
class ServerTextTest {
    @Test fun russian() {
        ServerText.source = { File(System.getProperty("backend"), "russian.json").readText() }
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
