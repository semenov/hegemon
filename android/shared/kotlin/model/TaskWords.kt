package ai.semenov.hegemon

import java.time.Instant
import java.time.ZoneId

// What a task's page and menu say and offer, by the task alone (TaskPage.swift, TaskCard.swift, TaskCancel.swift).

val Todo.agent get() = doer.title
val Todo.runsLong get() = long.isNotEmpty()
val Todo.canStart get() = status == Stage.New && waits == null && behind == null && !go && !answered
val Todo.canCancel get() = done == null && key != null

/** The agent has written something: then what was asked for steps back to a few lines. */
val Todo.hasWords get() = status == Stage.NeedsYou || status == Stage.Done || status == Stage.Cancelled || thread != null || lastStep != null
/** What it's at: the last step of this go. */
val Todo.lastStep get() = steps.lastOrNull()?.takeIf { s -> status == Stage.Running && s.at >= (events?.lastOrNull { it.kind == "started" }?.at ?: 0.0) }

/** What the agent's place holds. */
val Todo.placeName: String get() = if (waitsForRun) tr("Long process running", "Идёт долгий процесс") else when (status) {
    Stage.Running, Stage.Waiting -> tr("How it's going", "Как идёт")
    Stage.NeedsYou -> if (failed) tr("What went wrong", "Что пошло не так") else tr("Question", "Вопрос")
    Stage.Done -> tr("Result", "Результат")
    Stage.Cancelled -> tr("Cancelled", "Отменена")
    Stage.New -> when {
        toMerge -> tr("Finished", "Работа готова")
        asker != null -> tr("It's asked", "Её спрашивают")
        relay != null && isParked -> tr("Waits for an answer", "Ждёт ответа")
        isParked -> tr("Waits for others", "Ждёт других")
        answered || goesOn -> tr("Goes on", "Продолжится")
        sent && waits == null -> tr("Stopped", "Остановлена")
        else -> tr("Not started yet", "Ещё не начата")
    }
}

/** The agent's words that stand on top now: the report, the question, what broke. */
val Todo.report: String get() {
    val last = thread?.lastOrNull { it.kind == "asked" || it.kind == "failed" || it.kind == "done" }
    return last?.text?.ifEmpty { null }?.let { if (last.kind == "failed") ServerText.show(it) else it } ?: signedOut(signin, skipped)?.let { tr("${it.signedOutWords}. Once you sign in, the task goes on by itself.", "${it.signedOutWords}. После входа задача продолжится сама.") } ?: skippedWords ?: result.orEmpty()
}

/** Under "Finished", with why it isn't merged yet. */
val Todo.mergeLine: String get() {
    val a = behind ?: return mergeWords.removePrefix(tr("Finished. ", "Готова. "))
    return tr("It's merged by itself after ${a.key}, “${a.name}”.", "Вольётся сама после ${a.key} «${a.name}».") + when (stands) {
        "folder" -> tr(" That one works in the project's own folder, so nothing is changed there until it ends.", " Та работает в самой папке проекта, поэтому до её конца там ничего не меняется.")
        "merging" -> tr(" That one is being merged now.", " Та сливается сейчас.")
        else -> ""
    }
}

/** Why it doesn't start yet, whole. */
val Todo.standsLine get() = when (stands) {
    "place" -> tr("It goes on by itself as soon as a place is free: before those not begun yet.", "Продолжится сама, как только освободится место: раньше ещё не начатых.")
    "alone" -> tr("It goes alone: it goes on by itself as soon as the tasks being done now end.", "Она идёт одна: продолжится сама, как только закончатся те, что сейчас в работе.")
    "one" -> tr("It goes on by itself after the task that is being done now and goes alone.", "Продолжится сама после задачи, которая сейчас в работе и идёт одна.")
    "hold" -> tr("The project's tasks are on hold. It goes on once you let them go.", "Задачи проекта на паузе. Продолжится, когда вы их отпустите.")
    "busy" -> tr("The computer is overloaded. The task starts by itself once that's over, in ten minutes at most.", "Компьютер перегружен. Задача начнётся сама, когда станет свободнее, но не позже чем через десять минут.")
    else -> tr("It goes on by itself, next in turn.", "Продолжится сама, следующей в очереди.")
}

/** Why others wait for its long command, or that they don't. */
val Todo.keepsLine get() = when (keeps) {
    "folder" -> tr("It uses the project's own folder, so other tasks that change files wait too.", "Она работает прямо в папке проекта, поэтому другие задачи, которые меняют файлы, тоже ждут.")
    "copies" -> tr("Too many copies of the project are kept by waiting tasks, so the next one waits too.", "Копий проекта у ждущих задач уже много, поэтому следующая тоже ждёт.")
    "disk" -> tr("The disk is nearly full, so there's no copy of the project for the next task, and it waits too.", "На диске почти нет места на ещё одну копию проекта, поэтому следующая задача тоже ждёт.")
    else -> tr("$agent has started a long process and waits for its end, then goes on with the task by itself. Other tasks go on meanwhile.", "$agent ждёт, когда закончится долгий процесс, и потом сам продолжит задачу. Другие задачи тем временем идут.")
}

/** What has become of a cancelled one's work: a sentence for each place it's in. */
val Todo.leftWords get() = buildList {
    val parts = work?.parts.orEmpty()
    if (parts.any { it.branch != null }) add(tr("What it hadn't merged stays on its branch, outside the project.", "Что она не успела влить, осталось в её ветке, в проект это не попало."))
    if (left == "folder") add(tr("It worked in the project's folder itself, so what it changed there stays.", "Она работала в самой папке проекта, поэтому всё, что она успела там изменить, осталось."))
    else if (parts.any { it.branch == null }) add(tr("What it had merged stays in the project.", "Что она уже влила, осталось в проекте."))
}
val Todo.cancelledWords: String get() { val e = events?.lastOrNull { it.kind == "cancelled" }; return cancelled(e?.who) + ", " + Times.moment((e?.at ?: done ?: 0.0).toLong()) + fullStop }

/** How it stands, for the one that waits for it. */
val LinkedTask.standing get() = when (now) {
    "running", "answering" -> tr("Being done now", "Сейчас в работе")
    "waits" -> tr("Waits for others itself", "Сама ждёт других")
    "you" -> tr("Waits for your answer", "Ждёт вашего ответа")
    "failed" -> tr("Didn't go through", "Не получилось")
    "place" -> tr("Goes on as soon as a place is free there", "Продолжится, как только там освободится место")
    "alone" -> tr("Goes on as soon as the other tasks there end", "Продолжится, как только там закончатся другие задачи")
    "one" -> tr("Goes on after the task that goes alone there", "Продолжится после задачи, которая идёт там одна")
    "hold", "held" -> tr("On hold there, until you let it go", "Стоит там, пока вы её не отпустите")
    "folder", "merging" -> tr("Finished, waits to be merged", "Готова, ждёт слияния")
    "queued" -> tr("In line there", "Там в очереди")
    else -> null
}
val LinkedTask.needsYou get() = now in setOf("you", "failed", "hold", "held")
/** When this one answers what it's asked. */
val Todo.answersWhen get() = if (answering != null) tr("$agent is answering it now", "$agent отвечает сейчас")
    else if (status == Stage.Running) tr("Being done now, and answers as it goes", "Сейчас в работе, ответит по ходу дела")
    else if (status == Stage.NeedsYou) tr("Answers once you've answered above", "Ответит, как только вы ответите выше")
    else when (stands) {
        "place" -> tr("Answers as soon as a place is free", "Ответит, как только освободится место")
        "alone" -> tr("Answers as soon as the other tasks end", "Ответит, как только закончатся другие задачи")
        "one" -> tr("Answers after the task that goes alone", "Ответит после задачи, которая идёт одна")
        else -> tr("Answers in a moment", "Сейчас ответит")
    }

/** Of those of its project how many its session does now, itself too: Stop is for them all. */
fun Todo.together(all: List<Todo>) = maxOf(1, all.count { it.running && it.room != null && it.room == room })
/** Where one of the queue is to go within its section. */
enum class Move { First, Up, Down }
/** All the project's open tasks with that one moved: the computer has one queue for all, so those of the other sections stay at their places in it. Null if it can't. */
fun moved(all: List<Todo>, id: String, to: Move): List<String>? {
    val queue = all.filter { it.status == Stage.New }; val one = queue.firstOrNull { it.id == id } ?: return null
    val own = queue.filter { it.standing == one.standing }.toMutableList(); val i = own.indexOf(one)
    val at = when (to) { Move.First -> 0; Move.Up -> i - 1; Move.Down -> i + 1 }
    if (at !in own.indices || at == i) return null
    own.removeAt(i); own.add(at, one)
    val next = own.iterator()
    return (all.filter { it.status == Stage.Running } + queue.map { if (it.standing == one.standing) next.next() else it } + all.filter { it.status == Stage.NeedsYou }).map { it.id }
}

/** The names of the lists' sections. */
val Stage.section get() = when (this) {
    Stage.NeedsYou -> tr("Needs you", "Ждёт вас"); Stage.Running -> tr("In progress", "В работе"); Stage.Waiting -> tr("Waiting", "В ожидании")
    Stage.New -> tr("Not started", "Не начаты"); Stage.Done -> tr("Done", "Готово"); Stage.Cancelled -> tr("Cancelled", "Отменены")
}

/** A row of a list of tasks. */
sealed class TaskLine(val key: String) {
    class Title(val stage: Stage, val text: String, val n: Int) : TaskLine(" ${stage.tag}")
    /** Over a project's own among those not begun. */
    class Of(val chat: String, val project: String) : TaskLine(" of $chat")
    class One(val task: Todo, val named: Boolean) : TaskLine(task.id)
    /** Several that one agent does in one session. */
    class Shared(val tasks: List<Todo>) : TaskLine("shared ${tasks[0].id}")
    class Today(val n: Int) : TaskLine(" today")
    class More(val n: Int) : TaskLine(" more")

    companion object {
        /** The page is about now and stays short: of a hundred done today only the latest, the rest are in the history. */
        const val LATEST = 5

        private fun MutableList<TaskLine>.section(s: Stage, all: List<Todo>, named: Boolean) { if (all.isNotEmpty()) { add(Title(s, s.section, all.size)); all.forEach { add(One(it, named)) } } }
        private fun MutableList<TaskLine>.works(all: List<Todo>, named: Boolean) {
            val works = Home.works(all).ifEmpty { return }
            add(Title(Stage.Running, Stage.Running.section, works.size))
            for (w in works) add(if (w.size == 1) One(w[0], named) else Shared(w))
        }

        /** Of all the projects (AllTasks.swift). `before`: something was done on other days, so the way to the history is there with nothing done today too. */
        fun everywhere(all: List<Todo>, now: Long, before: Boolean = false): List<TaskLine> = buildList {
            fun of(s: Stage) = all.filter { it.standing == s }
            section(Stage.NeedsYou, of(Stage.NeedsYou), true)
            works(of(Stage.Running), true)
            section(Stage.Waiting, of(Stage.Waiting), true)
            of(Stage.New).ifEmpty { null }?.let { new ->
                add(Title(Stage.New, Stage.New.section, new.size))
                for ((chat, tasks) in new.groupBy { it.chat }.toList().sortedBy { it.second[0].project.lowercase() }) { add(Of(chat, tasks[0].project)); tasks.forEach { add(One(it, false)) } }
            }
            val from = Home.dayStart(Instant.ofEpochMilli(now).atZone(ZoneId.systemDefault()))
            fun today(s: Stage) = of(s).filter { (it.done ?: 0.0) >= from }
            if (before || of(Stage.Done).isNotEmpty()) {
                val done = today(Stage.Done)
                add(Today(done.size)); done.take(LATEST).forEach { add(One(it, true)) }
                if (done.size > LATEST) add(More(done.size))
            }
            today(Stage.Cancelled).ifEmpty { null }?.let { off -> add(Title(Stage.Cancelled, tr("Cancelled today", "Отменены сегодня"), off.size)); off.take(LATEST).forEach { add(One(it, true)) } }
        }

        /** Of one project: the open ones, and its last finished ones (TaskList.swift). */
        fun project(open: List<Todo>, done: List<Todo>): List<TaskLine> = buildList {
            fun of(s: Stage) = open.filter { it.standing == s }
            section(Stage.NeedsYou, of(Stage.NeedsYou), false)
            works(of(Stage.Running), false)
            // One that keeps its place in work isn't in the queue
            for (s in listOf(Stage.Waiting, Stage.New)) section(s, of(s).sortedBy { it.status == Stage.New }, false)
            for (s in listOf(Stage.Done, Stage.Cancelled)) section(s, done.filter { it.standing == s }, false)
        }

        /** What a search has found: the open ones by how they stand, then the finished, the latest first. */
        fun found(open: List<Todo>, done: List<Todo>): List<TaskLine> = buildList {
            for (s in listOf(Stage.NeedsYou, Stage.Running, Stage.Waiting, Stage.New)) section(s, open.filter { it.standing == s }, true)
            if (done.isNotEmpty()) { add(Title(Stage.Done, if (done.none { it.standing == Stage.Cancelled }) Stage.Done.section else tr("Done and cancelled", "Готово и отменено"), done.size)); done.forEach { add(One(it, true)) } }
        }
    }
}
