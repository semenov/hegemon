package main

import (
	"net/http"
	"strings"
)

// The app for Android, given out as a file (docs/android.md, Giving it to friends). All of it appears with the first released version, the one
// in appsOut (about.go): till then there's no page, no file and no word of it on the other pages.

const (
	androidApp = "lunokod-android.apk"
	androidSum = "android.txt" // its version, SHA-256 and size, for the app that updates itself (android/, model/AppUpdate.kt)
	// Whose the app is: the print of the key it's signed with (docs/mine.md), which never changes. tools/android-release.py compares.
	androidPrint = "F0:0C:41:74:09:31:B9:31:80:7F:C8:53:81:B9:78:5D:24:95:82:20:45:E5:4C:AF:63:21:26:84:17:96:D0:B3"
)

// androidOnly shows a page once the app is out.
func androidOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if appsOut["android"] == "" {
			http.NotFound(w, r)
			return
		}
		h(w, r)
	}
}

// androidPart is a text with what stands between <!--android and android--> once the app is out, and without it before.
func androidPart(text, version string) string {
	for {
		before, rest, found := strings.Cut(text, "<!--android")
		part, after, whole := strings.Cut(rest, "android-->")
		if !found || !whole {
			return text
		}
		if version == "" {
			part = ""
		}
		text = before + part + after
	}
}

// withAndroid is a page with what's said of the app in it, once it's out.
func withAndroid(html string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		version := appsOut["android"]
		inTheirs(strings.ReplaceAll(androidPart(html, version), "{version}", version))(w, r)
	}
}

// serveAssetLinks tells Android that https://<relay>/pair#... may be opened by the app itself, without a question.
func serveAssetLinks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "max-age=300")
	w.Write([]byte(`[{"relation":["delegate_permission/common.handle_all_urls"],"target":{"namespace":"android_app","package_name":"app.lunokod","sha256_cert_fingerprints":["` + androidPrint + `"]}},` +
		`{"relation":["delegate_permission/common.handle_all_urls"],"target":{"namespace":"android_app","package_name":"ai.semenov.hegemon","sha256_cert_fingerprints":["` + androidPrint + `"]}}]`))
}

const androidHTML = `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Lunokod</title>` + pageStyle + `</head>
<body><main>
<div class="beacon"></div>
<h1><span class="en">Lunokod for Android</span><span class="ru">Lunokod для Android</span></h1>
<div class="en">
<p>For Android 10 and newer. Open this page on the phone.</p>
<a class="button" href="/dl/{version}/` + androidApp + `">Download {version}</a>
<h2>How to install it</h2>
<ol>
<li>Open the downloaded file: from the browser's notification or its list of downloads.</li>
<li>The phone asks whether the browser may install apps, as this one isn't from Google Play. Tap <strong>Settings</strong>, allow it and go back.</li>
<li>Tap <strong>Install</strong>. If Google Play Protect says that it doesn't know the app, look under <strong>More details</strong> for <strong>Install anyway</strong>.</li>
</ol>
<h2>Connect it to the computer</h2>
<p>Lunokod has to run there too. On a Mac or Linux, in a terminal:</p>
<pre>curl -fsSL https://lunokod.semenov.ai/install | sh</pre>
<p>It shows a code: point the app at it, or type its digits. If Lunokod is there already, <code>~/.local/bin/lunokod pair</code> shows a code.</p>
<h2>Updates</h2>
<p>When a new version is out, the app says so in its settings and installs it by a tap. Your chats stay where they are, on the computer.</p>
<p><a href="/privacy?lang=en">Privacy policy</a></p>
</div>
<div class="ru">
<p>Для Android 10 и новее. Откройте эту страницу на телефоне.</p>
<a class="button" href="/dl/{version}/` + androidApp + `">Скачать {version}</a>
<h2>Как установить</h2>
<ol>
<li>Откройте скачанный файл: из уведомления браузера или из его списка загрузок.</li>
<li>Телефон спросит, можно ли браузеру устанавливать приложения: это не из Google Play. Нажмите <strong>Настройки</strong>, разрешите и вернитесь назад.</li>
<li>Нажмите <strong>Установить</strong>. Если Google Play Защита скажет, что не знает это приложение, откройте <strong>Подробнее</strong> и выберите <strong>Всё равно установить</strong>.</li>
</ol>
<h2>Как подключить к компьютеру</h2>
<p>На нём тоже должен работать Lunokod. На Маке или Linux, в терминале:</p>
<pre>curl -fsSL https://lunokod.semenov.ai/install | sh</pre>
<p>Команда покажет код: наведите на него приложение или введите цифры. Если Lunokod там уже есть, код покажет <code>~/.local/bin/lunokod pair</code>.</p>
<h2>Обновления</h2>
<p>Когда выйдет новая версия, приложение скажет об этом в настройках и установит её по нажатию. Чаты останутся на месте, на компьютере.</p>
<p><a href="/privacy?lang=ru">Политика конфиденциальности</a></p>
</div>
</main></body></html>`
