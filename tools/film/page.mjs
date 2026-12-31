// A page filmed picture by picture (docs/film.md): its clock goes 1/30 s a picture, so nothing is lost however slow the drawing is.
// node page.mjs <node folder> '{"page", "size": [w, h], "dense": 1, "seconds", "touches": [[t, x, y]], "out"}'; touches in shares of the page.
import {createRequire} from 'module';
import {spawn, execSync} from 'child_process';
const [, , node, words] = process.argv, a = JSON.parse(words);
const puppeteer = createRequire(node + '/')('puppeteer-core');
const shell = execSync(`find '${node}/node_modules/.remotion' -name chrome-headless-shell -type f`).toString().trim().split('\n')[0];
const b = await puppeteer.launch({executablePath: shell, args: ['--allow-file-access-from-files']});
const p = await b.newPage(), [w, h] = a.size;
p.on('pageerror', (e) => { console.error(String(e)); process.exit(1); });
await p.setViewport({width: w, height: h, deviceScaleFactor: a.dense ?? 1});
await p.evaluateOnNewDocument(() => { let next = []; window.requestAnimationFrame = (f) => next.push(f); window.pictureAt = (t) => { const all = next; next = []; all.forEach((f) => f(t)); }; });
await p.goto('file://' + a.page);
if (a.style) await p.addStyleTag({content: a.style});
const ff = spawn('ffmpeg', ['-y', '-v', 'error', '-f', 'image2pipe', '-c:v', 'mjpeg', '-r', '30', '-i', '-', '-c:v', 'h264_videotoolbox', '-b:v', '24M', '-pix_fmt', 'yuv420p', a.out], {stdio: ['pipe', 'inherit', 'inherit']});
const touches = [...(a.touches ?? [])], all = Math.round(a.seconds * 30);
for (let n = 0; n < all; n++) {
  while (touches.length && touches[0][0] <= n / 30) { const [, x, y] = touches.shift(); await p.evaluate((x, y) => window.dispatchEvent(new PointerEvent('pointerdown', {clientX: x * innerWidth, clientY: y * innerHeight})), x, y); }
  await p.evaluate((t) => window.pictureAt(t), 100 + (n * 1000) / 30);
  if (!ff.stdin.write(await p.screenshot({type: 'jpeg', quality: 94}))) await new Promise((ok) => ff.stdin.once('drain', ok));
  if (n % 90 === 0) console.log(`  ${n}/${all}`);
}
ff.stdin.end(); await new Promise((ok) => ff.on('close', ok)); await b.close();
