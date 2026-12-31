// The picture of one scene (docs/film.md): tools/film.py gives the pieces with their lengths and shots already cut to them, this lays them out.
import React from 'react';
import {AbsoluteFill, Audio, OffthreadVideo, Sequence, interpolate, spring, staticFile, useCurrentFrame} from 'remotion';
import {drawn} from './Drawn';
import {fonts} from './fonts';
import {Big, C, Ground, Sign, Wipe, clamp, inout, soft, tones} from './Look';

export type Touch = {t: number; at: number; x: number; y: number; dx?: number; dy?: number};
export type Shot = {kind: 'phone' | 'mac' | 'page' | 'watch'; src: string; touches: Touch[]; size: [number, number]; rate: number; look?: number[]; looks?: {at: number; look: number[]}[]};
export type Piece = {id: string; frames: number; text: string; big: string; draw: string; look: {at?: string; tone?: string; note?: string; zoom?: number[]}; card: null | {title: string; line: string}; shots: Shot[]; wav: string; speech: number};
export type SceneProps = {id: string; number: number; last: boolean; title: string; name: string; shown: boolean; frames: number; pieces: Piece[]};

const mix = (a: number, b: number, k: number) => a + (b - a) * k;
const tone = (p?: Piece) => tones[p?.look.tone ?? 'mint'];

/** A finger's touch, or a swipe's way. */
const Finger: React.FC<{shot: Shot; w: number; h: number}> = ({shot, w, h}) => {
  const now = useCurrentFrame() / 30;
  return (
    <>
      {shot.touches.map((t, i) => {
        const late = 0.35 / shot.rate, a = now - t.at - late; // the hand notes a touch a moment before it comes
        if (a < -0.25 || a > 0.7) return null;
        const way = t.dy || t.dx ? interpolate(a, [0, 0.5], [0, 1], {...clamp, easing: inout}) : 0;
        const x = (t.x + (t.dx ?? 0) * way) * w, y = (t.y + (t.dy ?? 0) * way) * h;
        const seen = interpolate(a, [-0.25, -0.05, 0.4, 0.7], [0, 1, 1, 0], clamp), ring = interpolate(a, [0, 0.6], [0.5, 2.1], clamp);
        return (
          <React.Fragment key={i}>
            <div style={{position: 'absolute', left: x - 32, top: y - 32, width: 64, height: 64, borderRadius: 32, background: '#FFF6E088', border: `3px solid ${C.cream}`, opacity: seen, transform: `scale(${a < 0 ? 1.3 : 1})`}} />
            {a > 0 && !way ? <div style={{position: 'absolute', left: x - 32, top: y - 32, width: 64, height: 64, borderRadius: 32, border: `4px solid ${C.mint}`, opacity: seen * 0.9, transform: `scale(${ring})`}} /> : null}
          </React.Fragment>
        );
      })}
    </>
  );
};

/** The virtual Mac's screen comes without its pointer: this one goes from click to click. */
const Pointer: React.FC<{shot: Shot; w: number; h: number}> = ({shot, w, h}) => {
  const now = useCurrentFrame() / 30, all = shot.touches;
  if (!all.length) return null;
  const next = all.findIndex((t) => t.at + 0.55 / shot.rate > now), late = 0.55 / shot.rate;
  const to = all[next < 0 ? all.length - 1 : next], from = next > 0 ? all[next - 1] : next < 0 ? to : {x: 0.62, y: 0.72, at: to.at - 1.4};
  const go = interpolate(now, [Math.min(Math.max(from.at + late + 0.3, to.at + late - 0.8), to.at + late - 0.15), to.at + late - 0.05], [0, 1], {...clamp, easing: inout});
  const x = mix(from.x, to.x, go) * w, y = mix(from.y, to.y, go) * h;
  const last = [...all].reverse().find((t) => now >= t.at + late), a = last ? now - last.at - late : 9;
  return (
    <>
      {a < 0.5 ? <div style={{position: 'absolute', left: x - 36, top: y - 36, width: 72, height: 72, borderRadius: 36, border: `5px solid ${C.mint}`, opacity: interpolate(a, [0, 0.5], [0.9, 0]), transform: `scale(${interpolate(a, [0, 0.5], [0.3, 1.5])})`}} /> : null}
      <svg width={40} height={54} viewBox="0 0 34 46" style={{position: 'absolute', left: x - 3, top: y - 2, filter: 'drop-shadow(0 2px 4px #000a)'}}>
        <path d="M3 2 L3 35 L11 28 L17 42 L23 39.5 L17 26 L28 26 Z" fill="#111" stroke="#fff" strokeWidth="2.6" strokeLinejoin="round" />
      </svg>
    </>
  );
};

const metal = 'linear-gradient(105deg, #6d6d78, #2a2a31 18%, #3b3b44 50%, #202027 82%, #777783)';
const Phone: React.FC<{shot: Shot; h: number; glow: string}> = ({shot, h, glow}) => {
  const w = Math.round((h * shot.size[0]) / shot.size[1]), r = w * 0.155;
  return (
    <div style={{position: 'relative', width: w + 30, height: h + 30, borderRadius: r + 15, background: metal, padding: 4, boxShadow: `0 60px 120px #000d, 0 0 130px ${glow}30`}}>
      {[[-4, 150, 34], [-4, 215, 62], [-4, 292, 62]].map(([x, y, l], i) => <i key={i} style={{position: 'absolute', left: x, top: y, width: 5, height: l, borderRadius: 2, background: '#4b4b55'}} />)}
      <i style={{position: 'absolute', right: -4, top: 235, width: 5, height: 98, borderRadius: 2, background: '#4b4b55'}} />
      <div style={{width: '100%', height: '100%', borderRadius: r + 11, background: '#000', padding: 11, boxSizing: 'border-box'}}>
        <div style={{position: 'relative', width: w, height: h, borderRadius: r, overflow: 'hidden'}}>
          <div style={{width: w, height: h}}><OffthreadVideo muted src={staticFile(shot.src)} style={{width: w, height: h}} /><Finger shot={shot} w={w} h={h} /></div>
        </div>
      </div>
    </div>
  );
};

const Watch: React.FC<{shot: Shot; w: number}> = ({shot, w}) => {
  const h = (w * shot.size[1]) / shot.size[0], b = w * 0.075;
  return (
    <div style={{position: 'relative', width: w + b * 2, height: h + b * 2}}>
      {[-1, 1].map((s) => <div key={s} style={{position: 'absolute', left: b + w * 0.1, width: w * 0.8, height: h * 0.62, [s < 0 ? 'bottom' : 'top']: h * 0.96 + b, background: `linear-gradient(${s < 0 ? 0 : 180}deg, #26262e, #15151b 60%, #15151b00)`, borderRadius: w * 0.12}} />)}
      <div style={{position: 'absolute', right: -w * 0.035, top: h * 0.27, width: w * 0.06, height: h * 0.18, borderRadius: 8, background: 'linear-gradient(#777783, #3b3b44, #777783)'}} />
      <div style={{position: 'absolute', inset: 0, borderRadius: w * 0.3, background: metal, padding: 4, boxShadow: `0 50px 100px #000d, 0 0 110px ${C.mint}33`}}>
        <div style={{width: '100%', height: '100%', borderRadius: w * 0.29, background: '#000', display: 'flex', alignItems: 'center', justifyContent: 'center'}}>
          <OffthreadVideo muted src={staticFile(shot.src)} style={{width: w, height: h, borderRadius: w * 0.235}} />
        </div>
      </div>
    </div>
  );
};

/** look: the part of the screen that's shown, [left, top, right, bottom] in shares of it. */
const Mac: React.FC<{shot: Shot; w: number; h: number}> = ({shot, w, h}) => {
  const f = useCurrentFrame(), to = shot.look ?? [0, 0, 1, 1], k = interpolate(f, [4, 40], [0, 1], {...clamp, easing: inout}), n = (shot.looks ?? []).filter((l) => l.at <= f).length - 1;
  const v = n > 0 ? shot.looks![n].look : (n === 0 ? shot.looks![0].look : to).map((x, i) => mix([0, 0, 1, 1][i], x, k)); // goes near to the first, the next ones are cuts
  const full = w / (v[2] - v[0]), fullH = (full * shot.size[1]) / shot.size[0], base = 2880 / 1.6; // drawn at one size and scaled: smooth, and the pointer grows with it
  return (
    <div style={{position: 'relative', width: w + 28, height: h + 28}}>
      <div style={{position: 'absolute', inset: 0, borderRadius: 30, background: metal, padding: 3, boxShadow: `0 60px 130px #000d, 0 0 160px ${C.mint}22`}}>
        <div style={{width: '100%', height: '100%', borderRadius: 28, background: '#000', padding: 11, boxSizing: 'border-box'}}>
          <div style={{position: 'relative', width: w, height: h, borderRadius: 16, overflow: 'hidden', background: '#000'}}>
            <div style={{position: 'absolute', width: base, height: (base * shot.size[1]) / shot.size[0], transformOrigin: '0 0', transform: `translate(${-v[0] * full}px, ${h / 2 - ((v[1] + v[3]) / 2) * fullH}px) scale(${full / base})`}}>
              <OffthreadVideo muted src={staticFile(shot.src)} style={{width: '100%', height: '100%'}} />
              <Pointer shot={shot} w={base} h={(base * shot.size[1]) / shot.size[0]} />
            </div>
          </div>
        </div>
      </div>
      <div style={{position: 'absolute', left: -90, right: -90, top: h + 26, height: 26, borderRadius: '4px 4px 26px 26px', background: 'linear-gradient(#5a5a66, #26262d 60%, #111116)', boxShadow: '0 40px 60px #000c'}} />
    </div>
  );
};

/** The title: the moon comes rolling, its tracks behind it, and the name out of its way. */
const Card: React.FC<{title: string; line: string}> = ({title, line}) => {
  const f = useCurrentFrame(), roll = interpolate(f, [0, 26], [0, 1], {...clamp, easing: soft}), k = spring({frame: f - 20, fps: 30, config: {damping: 18}});
  const size = 380, away = (1 - roll) * 1500, push = 1 + f / 3000;
  return (
    <AbsoluteFill style={{alignItems: 'center', justifyContent: 'center', transform: `scale(${push})`}}>
      <div style={{display: 'flex', alignItems: 'center', gap: 50, marginTop: -110}}>
        <div style={{width: size, height: size, borderRadius: size * 0.225, position: 'relative', overflow: roll < 1 ? 'visible' : 'hidden', background: roll < 1 ? undefined : `linear-gradient(#31313B, ${C.high})`}}>
          <div style={{position: 'absolute', inset: 0, borderRadius: size * 0.225, background: `linear-gradient(#31313B, ${C.high})`, opacity: interpolate(f, [14, 26], [0, 1], clamp)}} />
          <Sign size={size} style={{position: 'absolute', transform: `translate(${-away * 0.7}px, ${away * 0.7}px)`}} />
        </div>
        <div style={{overflow: 'hidden', padding: '0 20px 20px 0', width: interpolate(k, [0, 1], [0, 860]), whiteSpace: 'nowrap'}}><div style={{fontSize: 210, fontWeight: 700, letterSpacing: -7, color: C.text, transform: `translateX(${(1 - k) * -120}px)`}}>{title}</div></div>
      </div>
      <div style={{marginTop: 46}}><Big text={line} tone={C.mint} size={66} center delay={32} /></div>
    </AbsoluteFill>
  );
};

const Shown: React.FC<{text: string; frames: number; full: boolean}> = ({text, frames, full}) => {
  const f = useCurrentFrame(), o = interpolate(f, [0, 4, frames - 3, frames], [0, 1, 1, 0], {...clamp});
  return (
    <div style={{position: 'absolute', left: 0, right: 0, bottom: 36, display: 'flex', justifyContent: 'center', opacity: o}}>
      <div style={{maxWidth: 1640, padding: '12px 32px 14px', borderRadius: 24, background: full ? '#09090dd9' : '#09090de6', color: C.text, fontSize: 44, fontWeight: 600, lineHeight: 1.22, textAlign: 'center', textWrap: 'balance'}}>{text}</div>
    </div>
  );
};

/** What's said in a piece, a sentence or two at a time, each for its share of the letters. */
const parts = (text: string): string[] => {
  const all = text.match(/[^.!?]+[.!?]+\s*/g) ?? [text], out: string[] = [];
  // One line at a time: a long sentence is cut at the comma or colon nearest to its middle.
  const cut = (s: string): string[] => {
    if (s.length <= 68) return [s];
    const at = [...s.matchAll(/[,:] /g)].map((m) => m.index! + 2).sort((a, b) => Math.abs(a - s.length / 2) - Math.abs(b - s.length / 2))[0];
    return at ? [...cut(s.slice(0, at)), ...cut(s.slice(at))] : [s];
  };
  for (const s of all.flatMap(cut)) (out.length && /[.!?]\s*$/.test(out[out.length - 1]) && (out[out.length - 1] + s).length < 68 ? (out[out.length - 1] += s) : out.push(s));
  return out.map((s) => s.trim());
};

type Place = {x: number; turn: number; lean: number};
const places: Record<string, Place> = {right: {x: 1410, turn: -15, lean: 1.5}, left: {x: 510, turn: 15, lean: -1.5}};
/** The camera on the phone: how near, and how far it's moved so that the place it looks at stands in the middle. zoom: [the place, in shares of its height; times]. */
const near = (p?: Piece) => { const z = p?.look.zoom; return z ? {by: z[1], dy: -34 - (z[0] - 0.5) * 880 * z[1]} : {by: 1, dy: 0}; };
const isPhone = (p?: Piece) => !!p && p.shots[0]?.kind === 'phone' && !!places[p.look.at ?? 'right'];

const PieceView: React.FC<{p: Piece; before?: Piece; scene: SceneProps; from: number}> = ({p, before, scene, from}) => {
  const f = useCurrentFrame(), now = from + f + scene.number * 400, at = p.look.at ?? 'right', color = tone(p);
  const phone = p.shots.find((s) => s.kind === 'phone'), mac = p.shots.find((s) => s.kind === 'mac'), watch = p.shots.find((s) => s.kind === 'watch'), page = p.shots.find((s) => s.kind === 'page');
  const Draw = drawn[p.draw], push = 1 + (f / p.frames) * 0.035;
  // The phone doesn't jump from place to place: it goes there, or comes up from below if it wasn't in the picture.
  const goal = places[at] ?? places.right, was = isPhone(before) ? places[before!.look.at ?? 'right'] : undefined;
  const go = spring({frame: f, fps: 30, config: {damping: 22, stiffness: 90}}), x = was ? mix(was.x, goal.x, go) : goal.x;
  const turn = (was ? mix(was.turn, goal.turn, go) : goal.turn + (1 - go) * 40) + Math.sin(now / 45) * 2.5, rise = was ? 0 : (1 - go) * 900;
  const cam = near(p), cam0 = was ? near(before) : near(), k = interpolate(f, [6, 36], [0, 1], {...clamp, easing: inout}), by = mix(cam0.by, cam.by, k) * (was ? push + 0.035 * (1 - go) : push), dy = mix(cam0.dy, cam.dy, k);
  const left = at === 'left', head = {position: 'absolute', left: left ? 860 : 130, width: 930, top: 0, height: 930, display: 'flex', flexDirection: 'column', justifyContent: 'center'} as const;
  const texts = parts(p.text), total = texts.reduce((n, s) => n + s.length, 0);
  let begins = 0;
  const label = scene.title ? <div style={{display: 'flex', alignItems: 'center', gap: 16, color: C.muted, fontSize: 36, fontWeight: 600, marginBottom: 26}}><Sign size={46} style={{overflow: 'hidden'}} />{scene.title}</div> : null;
  return (
    <AbsoluteFill>
      <Ground tone={color} was={tone(before)} now={now} />
      {page ? (
        <AbsoluteFill style={{transform: `scale(${1.02 + (f / p.frames) * 0.07})`}}>
          <OffthreadVideo muted src={staticFile(page.src)} style={{width: 1920, height: 1080}} />
          <AbsoluteFill style={{background: 'linear-gradient(90deg, #09090de0, #09090d88 38%, transparent 68%), linear-gradient(0deg, #09090dcc, transparent 32%)'}} />
        </AbsoluteFill>
      ) : null}
      {p.card ? <Card {...p.card} /> : null}
      {Draw ? <AbsoluteFill style={{transform: `scale(${push})`}}><Draw frames={p.frames} /></AbsoluteFill> : null}
      {mac ? (
        <AbsoluteFill style={{perspective: 2600}}>
          <div style={{position: 'absolute', left: 620, top: 128, transform: `translateX(${(1 - go) * 700}px) rotateY(${-9 + go * 1 + Math.sin(now / 60) * 1.2}deg) rotateX(2deg) scale(${push})`, transformOrigin: '60% 50%'}}><Mac shot={mac} w={1180} h={708} /></div>
        </AbsoluteFill>
      ) : null}
      {phone ? (
        <AbsoluteFill style={{perspective: 2400}}>
          <div style={{position: 'absolute', left: x - 215 - (watch ? 130 : 0), top: 34, transform: `translateY(${rise + dy}px) rotateY(${turn}deg) rotateZ(${goal.lean * 0.6}deg) scale(${by})`}}><Phone shot={phone} h={850} glow={color} /></div>
        </AbsoluteFill>
      ) : null}
      {watch ? (
        <AbsoluteFill style={{perspective: 2000}}>
          <div style={{position: 'absolute', left: phone ? 1520 : 1130, top: phone ? 330 : 190, transform: `translateY(${(1 - spring({frame: f - (phone ? 34 : 0), fps: 30, config: {damping: 17}})) * 900}px) rotateY(${-14 + Math.sin(now / 40) * 4}deg) rotateZ(4deg) scale(${push})`}}><Watch shot={watch} w={phone ? 250 : 450} /></div>
        </AbsoluteFill>
      ) : null}
      {p.big && !p.card ? (
        at === 'full' && !page ? <div style={{position: 'absolute', left: 0, right: 0, top: 130}}><Big text={p.big} tone={color} size={118} center /></div>
          : <div style={mac ? {...head, left: 90, width: 520} : Draw ? {...head, left: 100, width: 740} : head}>{label}<Big text={p.big} tone={color} size={mac ? 92 : page ? 150 : Draw ? 106 : 116} /></div>
      ) : null}
      {p.look.note ? <div style={{position: 'absolute', left: left ? 860 : 130, top: 868, width: 900, color: C.muted, fontSize: 30, opacity: interpolate(f, [30, 45], [0, 1], clamp)}}>{p.look.note}</div> : null}
      {scene.shown && !p.card ? texts.map((s, i) => {
        const start = Math.round(begins), long = (s.length / total) * p.speech * 30 + (i === texts.length - 1 ? 6 : 0);
        begins += (s.length / total) * p.speech * 30;
        return <Sequence key={i} from={start} durationInFrames={Math.max(1, Math.round(long))} layout="none"><Shown text={s} frames={Math.round(long)} full={!!page} /></Sequence>;
      }) : null}
    </AbsoluteFill>
  );
};

export const WIPE = 15; // frames on each side of a cut between scenes
export const Scene: React.FC<SceneProps> = (scene) => {
  let at = 0;
  const f = useCurrentFrame(), first = scene.number === 1;
  return (
    <AbsoluteFill style={{fontFamily: "'Exo 2'", background: C.ground}}>
      <style>{fonts}</style>
      {scene.pieces.map((p, i) => {
        const from = at; at += p.frames;
        return (
          <Sequence key={p.id} from={from} durationInFrames={p.frames}>
            <PieceView p={p} before={scene.pieces[i - 1]} scene={scene} from={from} />
            <Audio src={staticFile(p.wav)} />
          </Sequence>
        );
      })}
      {first ? null : <Wipe at={0.5 + f / (WIPE * 2)} />}
      {scene.last ? <AbsoluteFill style={{background: '#000', opacity: interpolate(f, [scene.frames - 20, scene.frames - 2], [0, 1], clamp)}} /> : <Wipe at={0.5 - (scene.frames - f) / (WIPE * 2)} />}
    </AbsoluteFill>
  );
};
