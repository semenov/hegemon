package main

import (
	"regexp"
	"strings"
)

// The names of command_title.go in Russian: what is done as a noun ("Правка chat.go скриптом, запуск
// тестов"), so it reads as a step, in the status line and after "Claude просит разрешения:" alike.

var ruVerbs = map[string]string{
	"Wait": "Ожидание", "Compare": "Сравнение", "Compare files": "Сравнение файлов", "Check": "Проверка", "Check files": "Проверка файлов",
	"Edit": "Правка", "Delete files": "Удаление файлов", "Find": "Поиск файлов", "Find files": "Поиск файлов", "List files": "Список файлов",
	"Ask GitHub": "Запрос к GitHub", "Make folder": "Новая папка", "Make a folder": "Новая папка", "Set permissions of": "Права на",
	"Set the owner of": "Владелец", "Touch": "Обновление", "Link": "Ссылка на", "Open": "Открытие", "Change files": "Изменение файлов",
	"Delete": "Удаление", "Copy": "Копирование", "Copy files": "Копирование файлов", "Move": "Перенос", "Move files": "Перенос файлов",
	"Unpack an archive": "Распаковка архива", "Pack an archive": "Упаковка архива", "Stop": "Остановка", "Stop a process": "Остановка процесса",
	"Check running processes": "Проверка процессов", "Manage a background service": "Управление фоновой службой", "Read the logs": "Чтение логов",
	"Start": "Запуск", "Restart": "Перезапуск", "Reload": "Перезагрузка", "Enable": "Включение", "Disable": "Выключение",
	"Manage a service": "Управление службой", "Check service": "Проверка службы", "Check services": "Проверка служб", "Read the Mac's log": "Чтение журнала Мака",
	"Run": "Запуск", "Run a script": "Запуск скрипта", "Run a command": "Запуск команды", "Check the code": "Проверка кода", "Run the program": "Запуск программы",
	"Update Go modules": "Обновление модулей Go", "Ask Go": "Запрос к Go", "Format the code": "Форматирование кода", "Generate the Xcode project": "Создание проекта Xcode",
	"Install": "Установка", "Install packages": "Установка пакетов", "Check packages": "Проверка пакетов", "Check containers": "Проверка контейнеров",
	"Read a container's logs": "Чтение логов контейнера", "Build a container": "Сборка контейнера", "Deploy": "Деплой", "Query": "Запрос к",
	"Query the database": "Запрос к базе данных", "Process pictures or video": "Обработка картинок или видео", "Check a picture or video": "Проверка картинки или видео",
	"Check signing": "Проверка подписи", "Check the Mac's settings": "Проверка настроек Мака", "Check the network": "Проверка сети",
	"Run test": "Запуск теста", kindTests: "Запуск тестов", "Read": "Чтение", "Read files": "Чтение файлов", "Write": "Запись", "Write a file": "Запись файла",
	"Search": "Поиск", kindSearch: "Поиск в", kindBuild: "Сборка", "Git commit": "Коммит", "Push to git": "Отправка в git", "Check git status": "Проверка состояния git",
	"Look at git history": "Просмотр истории git", "Look at changes": "Просмотр изменений", "Log a step": "Запись шага", "Report on the task": "Отчёт о задаче", "Stop a task": "Остановка задачи", "Stop a task's command": "Остановка команды задачи", "Look at a task's commands": "Просмотр команд задачи", "Look who waits for what": "Просмотр очереди", "Change the order in line": "Изменение порядка в очереди",
	"Add a task": "Новая задача", "Look at what was put off": "Что отложено", "Put something off": "Отложить на потом", "Note what came of a report": "Отметка о разобранном отчёте", "Look at the tasks": "Просмотр задач", "Ask another chat": "Вопрос другому чату", "Ask another project for a task": "Задача для другого проекта", "Wait for another task": "Ожидание другой задачи", "Answer a task": "Ответ задаче", "Take a question back": "Снятие вопроса", "Give the question its context": "Контекст к вопросу", "Tell the user something important": "Важное для вас", "Note what was agreed": "Запись, на что есть согласие", "Move the task to another chat": "Перенос задачи в другой чат", "Start a new session": "Новая сессия", "Make a project of the topic": "Тема становится проектом",
	"Change the order of the tasks": "Порядок задач",
	"List the projects":             "Список проектов", "Look at the models": "Просмотр моделей", "Look at what's left of the limits": "Просмотр остатка лимитов", "Look how busy the computer is": "Проверка, насколько занят компьютер", "Choose who does the task": "Выбор, кто делает задачу", "Use a secret": "Использование секрета", "Call": "Запрос к", "Download from": "Загрузка с", "Make a web request": "Веб-запрос",
	"Manage Python packages": "Управление пакетами Python", "Run UI test": "Запуск UI-теста", "Run the app's tests": "Запуск тестов приложения",
	"Check the Xcode project": "Проверка проекта Xcode", "Build the app": "Сборка приложения", "Install the app on the device": "Установка приложения на устройство",
	"Open the app on the device": "Открытие приложения на устройстве", "Copy files from the device": "Копирование файлов с устройства", "Check the devices": "Проверка устройств",
	"Take a screenshot": "Снимок экрана", "Record the simulator": "Запись видео симулятора", "Open the app in the simulator": "Открытие приложения в симуляторе",
	"Install the app in the simulator": "Установка приложения в симулятор", "List the simulators": "Список симуляторов",
	"Send a test notification": "Отправка тестового уведомления", "Set up the simulator": "Настройка симулятора",
}

// Those with something of the command inside, and what comes after the objects.
var ruTitlePatterns = []struct {
	re *regexp.Regexp
	ru string
}{
	{regexp.MustCompile(`^Wait (\d+) s$`), "Ожидание $1 с"},
	{regexp.MustCompile(`^Commit “(.*)”$`), "Коммит «$1»"},
	{regexp.MustCompile(`^Search for “(.*)”( in)?$`), "Поиск «$1»$2"},
	{regexp.MustCompile(`^Run a (\w+) script$`), "Запуск скрипта $1"},
	{regexp.MustCompile(`^(\w+) the task$`), "Работа с задачей: $1"},
	{regexp.MustCompile(`^Run (.+)$`), "Запуск $1"},
	{regexp.MustCompile(`^Check (.+)$`), "Проверка $1"},
	{regexp.MustCompile(`^ in (.+) and (\d+) more$`), " в $1 и ещё $2"},
	{regexp.MustCompile(`^ in (.+)$`), " в $1"},
	{regexp.MustCompile(`^ with a script$`), " скриптом"},
	{regexp.MustCompile(`^ for the simulator$`), " для симулятора"},
	{regexp.MustCompile(`^ for the Mac$`), " для Мака"},
	{regexp.MustCompile(`^ for the device$`), " для устройства"},
	{regexp.MustCompile(`^ on a server$`), " на сервере"},
	{regexp.MustCompile(`^ on (.+)$`), " на $1"},
}

func ruTitle(s string) string {
	if r, ok := ruVerbs[s]; ok {
		return r
	}
	for _, p := range ruTitlePatterns {
		if p.re.MatchString(s) {
			r := p.re.ReplaceAllString(s, p.ru)
			if strings.HasSuffix(r, " in") {
				r = strings.TrimSuffix(r, " in") + " в"
			}
			return r
		}
	}
	return s // "Git add", "GitHub: pr view", "Docker run"
}
