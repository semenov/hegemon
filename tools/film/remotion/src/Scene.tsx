// The picture of one scene (docs/film.md): tools/film.py gives the pieces with their lengths and shots already cut to them, this lays them out.
import React from 'react';
import {AbsoluteFill, Audio, Easing, OffthreadVideo, Sequence, interpolate, spring, staticFile, useCurrentFrame} from 'remotion';
import {fonts} from './fonts';

export type Touch = {t: number; at: number; x: number; y: number; dx?: number; dy?: number};
export type Shot = {take?: string; of?: string; src: string; touches: Touch[]; size: [number, number]; rate: number; look?: number[]};
export type Piece = {id: string; frames: number; text: string; big: string; card: null | {title: string; line: string}; shots: Shot[]; wav: string; speech: number};
export type SceneProps = {id: string; number: number; title: string; name: string; shown: boolean; frames: number; pieces: Piece[]};

const C = {ground: '#161618', surface: '#212125', mint: '#5CF2CF', violet: '#9D8CFF', pink: '#FF6BA8', text: '#ECECEE', muted: '#8B8B93'};
const clamp = {extrapolateLeft: 'clamp', extrapolateRight: 'clamp'} as const;
const soft = Easing.bezier(0.3, 0, 0.15, 1);
const isPhone = (s: Shot) => s.size[1] > s.size[0];

const Ground: React.FC = () => {
  const f = useCurrentFrame();
  return (
    <AbsoluteFill style={{background: C.ground}}>
      <div style={{position: 'absolute', width: 1300, height: 1300, left: -420 + Math.sin(f / 90) * 40, top: -620, borderRadius: '50%', background: `radial-gradient(circle, ${C.violet}26, transparent 65%)`}} />
      <div style={{position: 'absolute', width: 1300, height: 1300, right: -480, bottom: -700 + Math.cos(f / 80) * 40, borderRadius: '50%', background: `radial-gradient(circle, ${C.mint}1f, transparent 65%)`}} />
    </AbsoluteFill>
  );
};

/** A finger's touch, or a swipe's way. */
const Finger: React.FC<{shot: Shot; w: number; h: number}> = ({shot, w, h}) => {
  const now = useCurrentFrame() / 30;
  return (
    <>
      {shot.touches.map((t, i) => {
        const late = 0.35 / shot.rate, a = now - t.at - late; // the hand notes a touch a moment before it comes
        if (a < -0.25 || a > 0.7) return null;
        const way = t.dy || t.dx ? interpolate(a, [0, 0.5], [0, 1], {...clamp, easing: soft}) : 0;
        const x = (t.x + (t.dx ?? 0) * way) * w, y = (t.y + (t.dy ?? 0) * way) * h;
        const seen = interpolate(a, [-0.25, -0.05, 0.4, 0.7], [0, 1, 1, 0], clamp), ring = interpolate(a, [0, 0.6], [0.5, 1.7], clamp);
        return (
          <React.Fragment key={i}>
            <div style={{position: 'absolute', left: x - 34, top: y - 34, width: 68, height: 68, borderRadius: 34, background: '#ffffff66', border: '3px solid #ffffffcc', opacity: seen, transform: `scale(${a < 0 ? 1.25 : 1})`}} />
            {a > 0 && !way ? <div style={{position: 'absolute', left: x - 34, top: y - 34, width: 68, height: 68, borderRadius: 34, border: `4px solid ${C.mint}`, opacity: seen * 0.9, transform: `scale(${ring})`}} /> : null}
          </React.Fragment>
        );
      })}
    </>
  );
};

/** The virtual Mac's screen comes without its pointer: this one goes from click to click. */
const Pointer: React.FC<{shot: Shot; w: number; h: number; scale: number}> = ({shot, w, h, scale}) => {
  const now = useCurrentFrame() / 30, all = shot.touches;
  if (!all.length) return null;
  const next = all.findIndex((t) => t.at + 0.55 / shot.rate > now), late = 0.55 / shot.rate;
  const to = all[next < 0 ? all.length - 1 : next], from = next > 0 ? all[next - 1] : next < 0 ? to : {x: 0.62, y: 0.72, at: to.at - 1.4};
  const go = interpolate(now, [Math.min(Math.max(from.at + late + 0.3, to.at + late - 0.8), to.at + late - 0.15), to.at + late - 0.05], [0, 1], {...clamp, easing: soft});
  const x = (from.x + (to.x - from.x) * go) * w, y = (from.y + (to.y - from.y) * go) * h;
  const last = [...all].reverse().find((t) => now >= t.at + late), a = last ? now - last.at - late : 9;
  return (
    <>
      {a < 0.5 ? <div style={{position: 'absolute', left: x - 30, top: y - 30, width: 60, height: 60, borderRadius: 30, border: `4px solid ${C.mint}`, opacity: interpolate(a, [0, 0.5], [0.9, 0]), transform: `scale(${interpolate(a, [0, 0.5], [0.3, 1.4])})`}} /> : null}
      <svg width={34 / scale} height={46 / scale} viewBox="0 0 34 46" style={{position: 'absolute', left: x - 3 / scale, top: y - 2 / scale, filter: 'drop-shadow(0 2px 4px #000a)'}}>
        <path d="M3 2 L3 35 L11 28 L17 42 L23 39.5 L17 26 L28 26 Z" fill="#111" stroke="#fff" strokeWidth="2.6" strokeLinejoin="round" />
      </svg>
    </>
  );
};

const Phone: React.FC<{shot: Shot; h: number}> = ({shot, h}) => {
  const w = (h * shot.size[0]) / shot.size[1], r = w * 0.155;
  return (
    <div style={{position: 'relative', width: w + 24, height: h + 24, borderRadius: r + 12, background: '#050506', boxShadow: '0 0 0 2px #45454d, 0 40px 90px #000a', padding: 12}}>
      <div style={{position: 'relative', width: w, height: h, borderRadius: r, overflow: 'hidden'}}>
        <OffthreadVideo muted src={staticFile(shot.src)} style={{width: w, height: h}} />
        <Finger shot={shot} w={w} h={h} />
      </div>
    </div>
  );
};

/** look: the part of the screen that's shown, [left, top, right, bottom] in shares of it. */
const Mac: React.FC<{shot: Shot; w: number; h: number; before?: number[]}> = ({shot, w, h, before}) => {
  const f = useCurrentFrame(), to = shot.look ?? [0, 0, 1, 1], from = before ?? to;
  const k = interpolate(f, [0, 26], [0, 1], {...clamp, easing: soft}), v = to.map((x, i) => from[i] + (x - from[i]) * k);
  const full = w / (v[2] - v[0]), fullH = (full * shot.size[1]) / shot.size[0];
  return (
    <div style={{position: 'relative', width: w, height: h, borderRadius: 18, overflow: 'hidden', background: '#000', boxShadow: '0 0 0 2px #3a3a42, 0 40px 90px #000a'}}>
      <div style={{position: 'absolute', width: full, height: fullH, left: -v[0] * full, top: h / 2 - ((v[1] + v[3]) / 2) * fullH}}>
        <OffthreadVideo muted src={staticFile(shot.src)} style={{width: full, height: fullH}} />
        <Pointer shot={shot} w={full} h={fullH} scale={1} />
      </div>
    </div>
  );
};

const Card: React.FC<{title: string; line: string; frames: number; first: boolean}> = ({title, line, first}) => {
  const f = useCurrentFrame() + (first ? 0 : 60), a = spring({frame: f, fps: 30, config: {damping: 18}}), b = spring({frame: f - 14, fps: 30, config: {damping: 20}});
  return (
    <AbsoluteFill style={{alignItems: 'center', justifyContent: 'center', paddingBottom: 90}}>
      <div style={{fontSize: 200, fontWeight: 700, color: C.text, letterSpacing: -4, transform: `translateY(${(1 - a) * 60}px)`, opacity: a}}>{title}</div>
      <div style={{width: 520 * b, height: 8, borderRadius: 4, margin: '14px 0 34px', background: `linear-gradient(90deg, ${C.mint}, ${C.violet})`}} />
      <div style={{fontSize: 54, color: C.muted, opacity: b, transform: `translateY(${(1 - b) * 24}px)`}}>{line}</div>
    </AbsoluteFill>
  );
};

const Shown: React.FC<{text: string; frames: number}> = ({text, frames}) => {
  const f = useCurrentFrame(), o = interpolate(f, [0, 5, frames - 4, frames], [0, 1, 1, 0], clamp);
  return (
    <div style={{position: 'absolute', left: 0, right: 0, bottom: 34, display: 'flex', justifyContent: 'center', opacity: o}}>
      <div style={{maxWidth: 1560, padding: '14px 34px', borderRadius: 22, background: '#0c0c0ee0', color: C.text, fontSize: 38, lineHeight: 1.3, textAlign: 'center'}}>{text}</div>
    </div>
  );
};

/** What's said in a piece, a sentence or two at a time, each for its share of the letters. */
const parts = (text: string): string[] => {
  const all = text.match(/[^.!?]+[.!?]+\s*/g) ?? [text], out: string[] = [];
  for (const s of all) (out.length && (out[out.length - 1] + s).length < 92 ? (out[out.length - 1] += s) : out.push(s));
  return out.map((s) => s.trim());
};

const PieceView: React.FC<{p: Piece; before?: Piece; scene: SceneProps}> = ({p, before, scene}) => {
  const f = useCurrentFrame(), phones = p.shots.filter(isPhone), macs = p.shots.filter((s) => !isPhone(s));
  const was = before?.shots.filter((s) => !isPhone(s))[0], same = before && before.shots.length === p.shots.length && before.shots[0]?.take === p.shots[0]?.take;
  const come = same ? 1 : spring({frame: f, fps: 30, config: {damping: 22}});
  const heading = spring({frame: f - 3, fps: 30, config: {damping: 20}});
  const texts = parts(p.text), total = texts.reduce((n, s) => n + s.length, 0);
  let at = 0;
  return (
    <AbsoluteFill>
      {p.card ? <Card {...p.card} frames={p.frames} first={!before?.card} /> : null}
      {macs.length && !phones.length ? (
        <div style={{position: 'absolute', left: 210, top: 34, transform: `translateY(${(1 - come) * 50}px)`, opacity: come}}><Mac shot={macs[0]} w={1500} h={900} before={same ? was?.look ?? [0, 0, 1, 1] : undefined} /></div>
      ) : null}
      {macs.length && phones.length ? (
        <>
          <div style={{position: 'absolute', left: 60, top: 100}}><Mac shot={macs[0]} w={1280} h={768} before={same ? was?.look ?? [0, 0, 1, 1] : undefined} /></div>
          <div style={{position: 'absolute', right: 70, top: 30, transform: `translateX(${(1 - come) * 300}px)`, opacity: come}}><Phone shot={phones[0]} h={870} /></div>
        </>
      ) : null}
      {phones.length && !macs.length ? (
        <>
          <div style={{position: 'absolute', left: 1130, top: 26, transform: `translateY(${(1 - come) * 60}px)`, opacity: come}}><Phone shot={phones[0]} h={890} /></div>
          <div style={{position: 'absolute', left: 130, top: 0, height: 940, width: 880, display: 'flex', flexDirection: 'column', justifyContent: 'center'}}>
            {scene.title ? <div style={{color: C.mint, fontSize: 34, fontWeight: 600, marginBottom: 26}}>{scene.title}</div> : null}
            <div style={{color: C.text, fontSize: 84, fontWeight: 700, lineHeight: 1.1, letterSpacing: -1, opacity: heading, transform: `translateY(${(1 - heading) * 30}px)`}}>{p.big}</div>
          </div>
        </>
      ) : null}
      {scene.shown ? texts.map((s, i) => {
        const from = Math.round(at), long = (s.length / total) * p.speech * 30 + (i === texts.length - 1 ? 8 : 0);
        at += (s.length / total) * p.speech * 30;
        return <Sequence key={i} from={from} durationInFrames={Math.max(1, Math.round(long))} layout="none"><Shown text={s} frames={Math.round(long)} /></Sequence>;
      }) : null}
    </AbsoluteFill>
  );
};

export const Scene: React.FC<SceneProps> = (scene) => {
  let at = 0;
  const f = useCurrentFrame(), shade = interpolate(f, [0, 8, scene.frames - 8, scene.frames], [1, 0, 0, 1], clamp);
  return (
    <AbsoluteFill style={{fontFamily: "'Exo 2'"}}>
      <style>{fonts}</style>
      <Ground />
      {scene.pieces.map((p, i) => {
        const from = at; at += p.frames;
        return (
          <Sequence key={p.id} from={from} durationInFrames={p.frames}>
            <PieceView p={p} before={scene.pieces[i - 1]} scene={scene} />
            <Audio src={staticFile(p.wav)} />
          </Sequence>
        );
      })}
      <AbsoluteFill style={{background: C.ground, opacity: shade}} />
    </AbsoluteFill>
  );
};
