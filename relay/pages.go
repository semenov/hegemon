package main

// Nothing loads from elsewhere: the pair page holds a pairing code.
const pageStyle = `<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="referrer" content="no-referrer">
<style>
  :root { color-scheme: dark; }
  body { font: 17px/1.55 -apple-system, BlinkMacSystemFont, sans-serif; margin: 0; background: #161618; color: #ECECF1; }
  main { max-width: 600px; margin: 0 auto; padding: 64px 24px 80px; }
  h1 { font-size: 40px; margin: 0 0 10px; }
  p { color: #A0A0AB; }
  .beacon { width: 12px; height: 12px; border-radius: 50%; background: #5CF2CF;
            box-shadow: 0 0 18px #5CF2CF; margin-bottom: 22px; }
  .violet { color: #9D8CFF; }
  .button { display: inline-block; margin-top: 18px; padding: 14px 24px; border-radius: 999px;
            background: linear-gradient(90deg, #5CF2CF, #9D8CFF); color: #161618; font-weight: 600;
            text-decoration: none; box-shadow: 0 6px 24px rgba(157,140,255,.45); }
  code { font: 15px ui-monospace, Menlo, monospace; color: #C9B8FF; }
</style>`

const landingHTML = `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Hegemon</title>` + pageStyle + `</head>
<body><main>
<div class="beacon"></div>
<h1>Hegemon</h1>
<p>Chat with <b>Claude Code</b> on your Mac from your iPhone. The Mac runs <code>hegemon serve</code>;
this relay connects the two, so neither needs an open port.</p>
<p>Everything between the phone and the Mac is end-to-end encrypted. The relay passes frames it
can't read, and files it can't read either: they are encrypted on the phone and deleted once the
Mac has them, or after an hour.</p>
</main></body></html>`

// `hegemon pair` prints https://<relay>/pair#<the pairing link's query>: the fragment never reaches
// the server, and the page turns it into a hegemon:// link.
const pairHTML = `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Pair with Hegemon</title>` + pageStyle + `</head>
<body><main>
<div class="beacon"></div>
<h1>Pair with your Mac</h1>
<p id="what">Open this page on your iPhone, with Hegemon installed.</p>
<a id="open" class="button" style="display:none">Open in Hegemon</a>
<script>
  const q = location.hash.slice(1);
  if (q) {
    const a = document.getElementById("open");
    a.href = "hegemon://pair?" + q;
    a.style.display = "inline-block";
    document.getElementById("what").innerHTML = 'This pairs Hegemon with <span class="violet">your Mac</span>. The link works for 10 minutes, once.';
  } else {
    document.getElementById("what").textContent = "No pairing code here. Run hegemon pair on your Mac for a new link.";
  }
</script>
</main></body></html>`
