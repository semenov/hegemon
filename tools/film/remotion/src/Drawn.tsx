// Pictures drawn for what no screen shows: sitting and waiting for a chat, five windows at once, life going on while the tasks do. Nobody's real program.
import React from 'react';
import {interpolate, spring, useCurrentFrame} from 'remotion';
import {C, clamp, soft} from './Look';

const mono = {fontFamily: "'JetBrains Mono'"} as const;
const Window: React.FC<{w: number; h: number; title: string; children: React.ReactNode; style?: React.CSSProperties}> = ({w, h, title, children, style}) => (
  <div style={{position: 'absolute', width: w, height: h, borderRadius: 20, background: '#15151C', border: '2px solid #ffffff1f', boxShadow: '0 40px 90px #000c', overflow: 'hidden', ...style}}>
    <div style={{height: 46, background: '#22222B', display: 'flex', alignItems: 'center', gap: 10, padding: '0 18px', color: C.muted, fontSize: 21}}>{['#4A4A55', '#4A4A55', '#4A4A55'].map((c, i) => <i key={i} style={{width: 14, height: 14, borderRadius: 7, background: c}} />)}<span style={{marginLeft: 10}}>{title}</span></div>
    <div style={{padding: 28}}>{children}</div>
  </div>
);
const Said: React.FC<{me?: boolean; at: number; children: React.ReactNode}> = ({me, at, children}) => {
  const f = useCurrentFrame(), k = spring({frame: f - at, fps: 30, config: {damping: 20}});
  return f < at ? null : <div style={{display: 'flex', justifyContent: me ? 'flex-end' : 'flex-start', marginBottom: 20, opacity: k, transform: `translateY(${(1 - k) * 24}px)`}}><div style={{background: me ? '#3A3A48' : 'transparent', color: me ? C.text : C.muted, borderRadius: 22, padding: me ? '14px 24px' : '6px 4px', fontSize: 31}}>{children}</div></div>;
};
const Dots: React.FC = () => { const f = useCurrentFrame(); return <span style={{display: 'inline-flex', gap: 9, marginLeft: 12}}>{[0, 1, 2].map((i) => <i key={i} style={{width: 12, height: 12, borderRadius: 6, background: C.pink, opacity: 0.25 + 0.75 * Math.max(0, Math.sin(f / 5 - i * 0.9))}} />)}</span>; };

/** A chat with one who answers for ever, and a clock that runs. */
export const Wait: React.FC<{frames: number}> = ({frames}) => {
  const f = useCurrentFrame(), a = (f / frames) * 360 * 4;
  return (
    <div style={{position: 'absolute', left: 940, top: 190, perspective: 2200}}>
      <Window w={880} h={560} title="чат" style={{transform: `rotateY(-10deg) rotateX(3deg) scale(${1 + f / frames * 0.05})`}}>
        <Said me at={4}>Сделай карту города</Said>
        <Said at={26}>{f < frames * 0.42 ? <>Работаю<Dots /></> : 'Карта готова.'}</Said>
        <Said me at={frames * 0.5}>Теперь добавь высотки</Said>
        <Said at={frames * 0.58}>{f < frames * 0.84 ? <>Работаю<Dots /></> : 'Высотки готовы.'}</Said>
        <Said me at={frames * 0.88}>И соперников…</Said>
      </Window>
      <svg width={250} height={250} viewBox="-60 -60 120 120" style={{position: 'absolute', left: 710, top: 440, filter: 'drop-shadow(0 20px 40px #000c)'}}>
        <circle r={54} fill={C.cream} /><circle r={54} fill="none" stroke={C.pink} strokeWidth={5} />
        {Array.from({length: 12}, (_, i) => <rect key={i} x={-1.5} y={-47} width={3} height={i % 3 ? 6 : 11} fill="#3a3530" transform={`rotate(${i * 30})`} />)}
        <rect x={-3} y={-26} width={6} height={30} rx={3} fill="#1b1b22" transform={`rotate(${a / 12 + 60})`} /><rect x={-2} y={-40} width={4} height={44} rx={2} fill={C.pink} transform={`rotate(${a})`} /><circle r={5} fill="#1b1b22" />
      </svg>
    </div>
  );
};

const lines = ['$ npm test', '  ✓ 14 passed', 'reading map.js …', 'editing towers.js', '+ 128  − 41', 'thinking …', 'running build', 'warning: unused', '  ✓ done in 8 s', 'reading rivals.js'];
export const Mess: React.FC<{frames: number}> = ({frames}) => {
  const f = useCurrentFrame(), all = [['карта', 880, 120, -5], ['высотки', 1210, 210, 4], ['значок?', 940, 420, 3], ['сборка', 1270, 500, -4], ['что это было', 1060, 310, -1]] as const;
  return (
    <>
      {all.map(([t, x, y, r], i) => {
        const at = i * 9, k = spring({frame: f - at, fps: 30, config: {damping: 15}}), asks = i === 2 && f > frames * 0.62;
        if (f < at) return null;
        return (
          <Window key={i} w={600} h={370} title={t} style={{left: x, top: y, transform: `scale(${k * (asks ? 1.06 : 1)}) rotate(${r + Math.sin((f + i * 40) / 30)}deg)`, zIndex: asks ? 9 : i, ...(asks ? {borderColor: C.pink, boxShadow: `0 0 ${50 + 25 * Math.sin(f / 4)}px ${C.pink}`} : {})}}>
            <div style={{...mono, fontSize: 24, lineHeight: 1.62, color: '#8d8da0', whiteSpace: 'pre'}}>
              {asks ? <><div>Продолжать? (да / нет)</div><div style={{color: C.pink}}>жду ответа 43 минуты…</div></> : Array.from({length: 7}, (_, n) => <div key={n} style={{opacity: 0.35 + n / 10}}>{lines[(Math.floor(f / 7) + n + i * 3) % lines.length]}</div>)}
            </div>
          </Window>
        );
      })}
    </>
  );
};

const P: React.FC<{d: string; c?: string}> = ({d, c = C.cream}) => <path d={d} fill="none" stroke={c} strokeWidth={5} strokeLinecap="round" strokeLinejoin="round" />;
/** Coffee, a walk, a film; under each a task that goes on by itself. */
export const Life: React.FC<{frames: number}> = ({frames}) => {
  const f = useCurrentFrame(), steam = Math.sin(f / 9) * 3;
  const all: [string, React.ReactNode][] = [
    ['Карта города', <><P d="M22 48h46v22a16 16 0 0 1-16 16H38a16 16 0 0 1-16-16z" /><P d="M68 54h8a9 9 0 0 1 0 20h-8" /><P c={C.mint} d={`M36 36q${steam} -6 0 -12t0 -12M52 36q${-steam} -6 0 -12t0 -12`} /></>],
    ['Высотки', <><P d="M50 88V56M50 70l12-10" /><P c={C.mint} d="M50 12c18 0 28 14 26 27s-13 19-26 19-24-6-26-19 8-27 26-27z" /><P d="M14 88h72" /></>],
    ['Приложение', <><P d="M16 42h68v42H16z" /><P c={C.mint} d={`M16 42l${64 + steam} -18`} /><P d="M34 42l-8 0M42 54l18 9-18 10z" /></>],
  ];
  return (
    <div style={{position: 'absolute', left: 210, top: 350, display: 'flex', gap: 60}}>
      {all.map(([t, art], i) => {
        const k = spring({frame: f - 5 - i * 6, fps: 30, config: {damping: 16}}), done = interpolate(f, [12 + i * 7, frames * (0.62 + i * 0.13)], [0, 1], {...clamp, easing: soft});
        return (
          <div key={i} style={{width: 460, height: 470, borderRadius: 44, background: '#17171Fee', border: '2px solid #ffffff17', opacity: k, transform: `translateY(${(1 - k) * 160 + Math.sin((f + i * 30) / 24) * 7}px)`, display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center'}}>
            <svg width={240} height={240} viewBox="0 0 100 100">{art}</svg>
            <div style={{width: 350, marginTop: 34, display: 'flex', justifyContent: 'space-between', fontSize: 33, color: C.text, fontWeight: 600}}><span>{t}</span><span style={{color: C.mint}}>{done > 0.99 ? '✓' : Math.round(done * 100) + '%'}</span></div>
            <div style={{width: 350, height: 12, borderRadius: 6, background: '#ffffff1a', marginTop: 16}}><div style={{width: `${done * 100}%`, height: 12, borderRadius: 6, background: `linear-gradient(90deg, ${C.deep}, ${C.mint})`}} /></div>
          </div>
        );
      })}
    </div>
  );
};
export const drawn: Record<string, React.FC<{frames: number}>> = {wait: Wait, mess: Mess, life: Life};
