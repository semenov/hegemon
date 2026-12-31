package main

// Nothing loads from elsewhere: the pair page holds a pairing code, the sign-in page a token. Both languages are in the
// page (class en, ru); shown is the browser's, or the one asked for with ?lang=, as the app does.
const pageStyle = `<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="referrer" content="no-referrer">
<style>
  :root { color-scheme: dark; }
  body { font: 17px/1.55 -apple-system, BlinkMacSystemFont, sans-serif; margin: 0; background: #161618; color: #ECECF1; }
  main { max-width: 600px; margin: 0 auto; padding: 64px 24px 80px; }
  h1 { font-size: 40px; line-height: 1.15; margin: 0 0 14px; }
  h2 { font-size: 20px; margin: 36px 0 6px; }
  p, li { color: #A0A0AB; }
  ul, ol { padding-left: 20px; }
  li { margin: 6px 0; }
  strong { color: #ECECF1; font-weight: 600; }
  a { color: #79B8FF; }
  .beacon { width: 12px; height: 12px; border-radius: 50%; background: #5CF2CF;
            box-shadow: 0 0 18px #5CF2CF; margin-bottom: 22px; }
  .violet { color: #9D8CFF; }
  .name { color: #ECECF1; font-weight: 600; overflow-wrap: anywhere; }
  .check { font: 600 34px ui-monospace, Menlo, monospace; letter-spacing: 6px; color: #ECECF1; margin: 4px 0 0; }
  .button { display: inline-block; margin-top: 18px; padding: 14px 24px; border: 0; border-radius: 999px;
            background: linear-gradient(90deg, #5CF2CF, #9D8CFF); color: #161618; font: inherit; font-weight: 600;
            text-decoration: none; cursor: pointer; }
  .button:disabled { opacity: .5; }
  code { font: 15px ui-monospace, Menlo, monospace; color: #C9B8FF; }
  pre { font: 15px/1.5 ui-monospace, Menlo, monospace; color: #ECECF1; background: #0F0F11; border-radius: 12px; padding: 14px 16px;
        margin: 0; white-space: pre-wrap; overflow-wrap: anywhere; user-select: all; -webkit-user-select: all; }
  [hidden], html:not([lang=ru]) .ru, html[lang=ru] .en { display: none !important; }
</style>
<script>if ((new URLSearchParams(location.search).get("lang") || navigator.language || "").toLowerCase().startsWith("ru")) document.documentElement.lang = "ru";</script>`

const landingHTML = `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Hegemon</title>` + pageStyle + `</head>
<body><main>
<div class="beacon"></div>
<h1>Hegemon</h1>
<div class="en">
<p>Chat with the coding agents on your computer (Claude Code, Codex, OpenCode, Antigravity) from your iPhone, iPad or Mac.</p>
<h2>On the computer</h2>
<p>A Mac (macOS 13 or later) or Linux with systemd. In a terminal:</p>
<pre>curl -fsSL https://hegemon.semenov.ai/install | sh</pre>
<p>It installs Hegemon without root and shows a code for the phone. <code>~/.local/bin/hegemon pair</code> shows a new one at any
time, <code>~/.local/bin/hegemon uninstall</code> removes it. Updates come by themselves. The sources are <a href="https://github.com/semenov/hegemon">on GitHub</a>.</p>
<h2>On the phone</h2>
<p>Open the app and point it at the code, or type its digits.</p>
<!--android<p><a href="/android?lang=en">Hegemon for Android</a>: how to install it.</p>android-->
<h2>What this server knows</h2>
<p>Your email, the names of your computers and of the devices tied to them, and when they were last here. Not what you talk
about: that's encrypted between the phone and the computer.
Files are encrypted too, and deleted once the computer has them, or after an hour.
<code>hegemon logout</code> on the computer removes it from here, and your email with the last one.</p>
<p>If you report a problem from the app, what you wrote and the versions and logs it showed you come here readable, go on to us as a letter
and are deleted here once it's out, after a month at the latest. Names, paths and messages are left out of those logs.</p>
<p><a href="/privacy?lang=en">Privacy policy</a></p>
</div>
<div class="ru">
<p>Чат с агентами на вашем компьютере (Claude Code, Codex, OpenCode, Antigravity) с айфона, айпада или Мака.</p>
<h2>На компьютере</h2>
<p>Мак (macOS 13 или новее) или Linux с systemd. В терминале:</p>
<pre>curl -fsSL https://hegemon.semenov.ai/install | sh</pre>
<p>Команда поставит Hegemon без прав администратора и покажет код для телефона. Новый код в любой момент даёт
<code>~/.local/bin/hegemon pair</code>, удаляет Hegemon <code>~/.local/bin/hegemon uninstall</code>. Обновляется он сам. Исходники <a href="https://github.com/semenov/hegemon">на GitHub</a>.</p>
<h2>На телефоне</h2>
<p>Откройте приложение и наведите его на код или введите цифры.</p>
<!--android<p><a href="/android?lang=ru">Hegemon для Android</a>: как установить.</p>android-->
<h2>Что знает этот сервер</h2>
<p>Вашу почту, имена компьютеров и привязанных к ним устройств и когда они были на связи. О чём вы говорите, он не знает:
это зашифровано между телефоном и компьютером.
Файлы тоже зашифрованы и удаляются, как только компьютер их забрал, или через час.
<code>hegemon logout</code> на компьютере убирает его отсюда, а с последним и вашу почту.</p>
<p>Если вы сообщите из приложения о проблеме, ваши слова, версии и журнал, которые оно вам показало, придут сюда в открытом виде и уйдут нам письмом.
Здесь они удаляются, как только письмо ушло, самое позднее через месяц. Имён, путей и сообщений в этом журнале нет.</p>
<p><a href="/privacy?lang=ru">Политика конфиденциальности</a></p>
</div>
</main></body></html>`

// `hegemon pair` prints https://<relay>/pair#<the pairing link's query>: the fragment never reaches
// the server, and the page turns it into a hegemon:// link.
const pairHTML = `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Hegemon</title>` + pageStyle + `</head>
<body><main>
<div class="beacon"></div>
<h1><span class="en">Connect to your computer</span><span class="ru">Подключение к компьютеру</span></h1>
<div id="code" hidden>
<p><span class="en">Open this page on the phone or the tablet where Hegemon is installed. The link works for 10 minutes, once.</span>
<span class="ru">Откройте эту страницу на телефоне или планшете, где стоит Hegemon. Ссылка работает 10 минут, один раз.</span></p>
<a id="open" class="button"><span class="en">Open in Hegemon</span><span class="ru">Открыть в Hegemon</span></a>
<!--android<p id="get" hidden><span class="en">No Hegemon on this phone yet? <a href="/android">Install it</a>, then come back to this page.</span>
<span class="ru">На этом телефоне ещё нет Hegemon? <a href="/android">Установите</a> и вернитесь на эту страницу.</span></p>
<script>document.getElementById("get").hidden = !/Android/.test(navigator.userAgent);</script>android-->
</div>
<p id="none"><span class="en">There's no code in this link. Run <code>~/.local/bin/hegemon pair</code> on the computer for a new one.</span>
<span class="ru">В этой ссылке нет кода. Запустите на компьютере <code>~/.local/bin/hegemon pair</code>, он даст новую.</span></p>
<script>
  const q = location.hash.slice(1);
  if (q) {
    document.getElementById("open").href = "hegemon://pair?" + q;
    document.getElementById("code").hidden = false;
    document.getElementById("none").hidden = true;
  }
</script>
</main></body></html>`

// The link of the letter: /signin#<token>. It only says who is signing in; the button does it.
const signInHTML = `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Hegemon</title>` + pageStyle + `</head>
<body><main>
<div class="beacon"></div>
<div id="ask" hidden>
<h1><span class="en">Let this computer in?</span><span class="ru">Впустить этот компьютер?</span></h1>
<p><span class="name computer"></span><br><span class="mail"></span></p>
<p><span class="en">It has to show this number now:</span><span class="ru">На нём сейчас должно быть это число:</span></p>
<p class="check"></p>
<button id="yes" class="button"><span class="en">Let it in</span><span class="ru">Впустить</span></button>
<p><span class="en">If it isn't your computer or the number is another, close this page.</span>
<span class="ru">Если это не ваш компьютер или число другое, закройте страницу.</span></p>
</div>
<div id="done" hidden>
<h1><span class="en">It's in</span><span class="ru">Готово</span></h1>
<p><span class="name computer"></span> <span class="en">is signed in. This page can be closed.</span><span class="ru">вошёл. Эту страницу можно закрыть.</span></p>
</div>
<div id="old" hidden>
<h1><span class="en">This link no longer works</span><span class="ru">Ссылка больше не работает</span></h1>
<p><span class="en">It's good for 15 minutes, once. Ask for a new letter on the computer: <code>~/.local/bin/hegemon login</code>.</span>
<span class="ru">Она действует 15 минут, один раз. Запросите новое письмо на компьютере: <code>~/.local/bin/hegemon login</code>.</span></p>
</div>
<p id="failed" hidden><span class="en">Something went wrong. Try again in a minute.</span><span class="ru">Что-то пошло не так. Попробуйте через минуту.</span></p>
<script>
  const el = id => document.getElementById(id), token = location.hash.slice(1);
  async function ask(op) {
    el("failed").hidden = true;
    try {
      const r = await fetch("/v1/signin/" + op, {method: "POST", body: JSON.stringify({token})});
      if (r.status == 404 || r.status == 400) { el("ask").hidden = true; el("old").hidden = false; return; }
      if (!r.ok) throw 0;
      const s = await r.json();
      for (const e of document.querySelectorAll(".computer")) e.textContent = s.computer;
      for (const e of document.querySelectorAll(".mail")) e.textContent = s.mail;
      document.querySelector(".check").textContent = s.check;
      el("ask").hidden = op == "confirm"; el("done").hidden = op != "confirm";
    } catch { el("failed").hidden = false; }
  }
  el("yes").onclick = async () => { el("yes").disabled = true; await ask("confirm"); el("yes").disabled = false; };
  ask("look");
</script>
</main></body></html>`
