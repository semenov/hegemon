// What the film is made of (docs/film.md, The look): the colors, the sign of the icon, the ground, the words. All of it from tools/Icon.swift's moon and tracks.
import React from 'react';
import {AbsoluteFill, Easing, interpolate, spring, useCurrentFrame} from 'remotion';

export const C = {ground: '#09090D', high: '#1B1B22', cream: '#FFF6E0', mint: '#5CF2CF', deep: '#2FB597', violet: '#9D8CFF', pink: '#FF6BA8', amber: '#FFB65C', text: '#F4F3EF', muted: '#9A9AA6'};
export const tones: Record<string, string> = {mint: C.mint, pink: C.pink, violet: C.violet, amber: C.amber};
export const clamp = {extrapolateLeft: 'clamp', extrapolateRight: 'clamp'} as const;
export const soft = Easing.bezier(0.22, 0.9, 0.24, 1);
export const inout = Easing.bezier(0.65, 0, 0.2, 1);

/** The icon's sign in its own square of 1024: `out` is how far the tracks have been laid, 0..1. */
export const Sign: React.FC<{size: number; out?: number; moon?: number; style?: React.CSSProperties}> = ({size, out = 1, moon = 1, style}) => {
  const long = 1500 * out;
  return (
    <svg width={size} height={size} viewBox="0 0 1024 1024" style={{overflow: 'visible', ...style}}>
      <defs><linearGradient id="t" x1="1" x2="0"><stop stopColor={C.mint} /><stop offset="0.55" stopColor={C.deep} /><stop offset="1" stopColor={C.deep} stopOpacity="0" /></linearGradient>
        <mask id="gap"><rect x="-3000" y="-3000" width="6000" height="6000" fill="#fff" /><circle cx="622" cy="402" r="318" fill="#000" /></mask></defs>
      <g mask="url(#gap)"><g transform="translate(622 402) rotate(-45)">
        {long > 1 ? [-262, 28].map((y) => <rect key={y} x={-long} y={y} width={long} height={234} fill="url(#t)" />) : null}
      </g></g>
      <circle cx="622" cy="402" r={262 * moon} fill={C.cream} />
    </svg>
  );
};

/** Black with a breath of the piece's color, stars, and the two tracks far behind, going by as the film goes on. */
export const Ground: React.FC<{tone: string; was: string; now: number}> = ({tone, was, now}) => {
  const f = useCurrentFrame(), k = interpolate(f, [0, 18], [0, 1], clamp);
  const stars = React.useMemo(() => Array.from({length: 70}, (_, i) => [(i * 7919) % 1920, (i * 104729) % 1080, 0.8 + ((i * 31) % 10) / 7, (i * 13) % 60]), []);
  const light = (c: string, o: number) => <AbsoluteFill style={{opacity: o, background: `radial-gradient(900px 700px at ${74 + Math.sin(now / 110) * 5}% 42%, ${c}3d, transparent 70%), radial-gradient(700px 600px at 8% 104%, ${c}24, transparent 70%)`}} />;
  return (
    <AbsoluteFill style={{background: `linear-gradient(160deg, #15151c, ${C.ground} 60%)`}}>
      {light(was, 1 - k)}{light(tone, k)}
      <svg width={1920} height={1080} style={{position: 'absolute'}}>
        {stars.map(([x, y, r, p], i) => <circle key={i} cx={(x - now * 0.12 * r + 19200) % 1920} cy={y} r={r} fill={C.cream} opacity={0.16 + 0.14 * Math.sin((now + p * 9) / 22)} />)}
        <g transform={`translate(${1240 + Math.sin(now / 140) * 30} 540) rotate(-45)`} opacity={0.075}>
          {[-300, 40].map((y) => <rect key={y} x={-2400} y={y} width={4800} height={260} fill={tone} />)}
        </g>
      </svg>
    </AbsoluteFill>
  );
};

/** Large words that come up line by line out of nowhere, *so* in the tone. */
export const Big: React.FC<{text: string; tone: string; size: number; center?: boolean; delay?: number}> = ({text, tone, size, center, delay = 3}) => {
  const f = useCurrentFrame();
  let on = false;
  const words = text.split(' ').map((w) => { const a = w.startsWith('*'); if (a) on = true; const is = on; const z = /\*[,.!?:]*$/.test(w) && (w.length > 1); if (z && !(a && w.indexOf('*', 1) < 0)) on = false; return {w: w.replace(/\*/g, ''), is}; });
  return (
    <div style={{display: 'flex', flexWrap: 'wrap', justifyContent: center ? 'center' : 'flex-start', columnGap: size * 0.26, fontSize: size, fontWeight: 700, lineHeight: 1.04, letterSpacing: -size * 0.022}}>
      {words.map(({w, is}, i) => {
        const k = spring({frame: f - delay - i * 2.5, fps: 30, config: {damping: 19, stiffness: 150, mass: 0.7}});
        return <span key={i} style={{display: 'inline-block', overflow: 'hidden', padding: `${size * 0.04}px ${size * 0.03}px ${size * 0.14}px`, margin: `0 ${-size * 0.03}px ${-size * 0.1}px`}}><span style={{display: 'inline-block', color: is ? tone : C.text, transform: `translateY(${(1 - k) * 115}%) rotate(${(1 - k) * 5}deg)`, transformOrigin: '0 100%'}}>{w}</span></span>;
      })}
    </div>
  );
};

/** The film's own cut: the moon flies across and its two tracks close the picture, then open it. `at` 0..1; closed only for a moment in the middle, where the scenes change. */
export const Wipe: React.FC<{at: number}> = ({at}) => {
  if (at <= 0 || at >= 1) return null;
  const wide = 470, long = 3400, bars = [-1, 0, 1, 2]; // four bands side by side fill the frame, one after another
  return (
    <svg width={1920} height={1080} style={{position: 'absolute', overflow: 'visible'}}>
      <g transform="translate(960 540) rotate(-45)">
        {bars.map((b, i) => {
          const late = Math.abs(b - 0.5) * 0.07, head = interpolate(at, [late, 0.6 + late], [-long / 2, long / 2], {...clamp, easing: inout}), tail = interpolate(at, [0.3 + late, 0.9 + late], [-long / 2, long / 2], {...clamp, easing: inout});
          return <rect key={i} x={tail} y={(b - 1) * wide} width={Math.max(0, head - tail)} height={wide + 2} fill={i % 2 ? C.mint : C.deep} />;
        })}
        <circle cx={interpolate(at, [0.02, 0.5], [-long / 2 - 200, long / 2 + 400], {...clamp, easing: inout})} cy={0} r={250} fill={C.cream} />
      </g>
    </svg>
  );
};
