// The signs, the same as on Android (Icons.kt): lines in a field of 24.

const paths = {
  terminal: "M4 6l6 6-6 6M12 18h8",
  doc: "M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8zM14 3v5h5M9 13h6M9 17h6",
  pencil: "M12 20h9M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4z",
  trash: "M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v6M14 11v6",
  globe: "M12 3a9 9 0 1 0 0 18 9 9 0 1 0 0-18M3 12h18M12 3c5 5 5 13 0 18M12 3c-5 5-5 13 0 18",
  lock: "M6 11h12a1.5 1.5 0 0 1 1.5 1.5v7a1.5 1.5 0 0 1-1.5 1.5H6a1.5 1.5 0 0 1-1.5-1.5v-7A1.5 1.5 0 0 1 6 11zM8 11V7a4 4 0 0 1 7.7-1.5",
  puzzle: "M9 5a2 2 0 1 1 4 0v2h5v5h-2a2 2 0 1 0 0 4h2v5H6v-5h1a2 2 0 1 0 0-4H6V7h3z",
  book: "M5 4h12a2 2 0 0 1 2 2v14H7a2 2 0 0 1-2-2zM5 18a2 2 0 0 1 2-2h12M9 8h6",
  search: "M11 4a7 7 0 1 0 0 14 7 7 0 1 0 0-14M16 16l5 5",
  folder: "M3 6a2 2 0 0 1 2-2h4l2 3h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z",
  people: "M9 4a4 4 0 1 0 0 8 4 4 0 1 0 0-8M2 20a7 7 0 0 1 14 0M16 4.5a4 4 0 0 1 0 7M18 14a7 7 0 0 1 4 6",
  list: "M3 6l1.5 1.5L7 5M3 13l1.5 1.5L7 12M3 20l1.5 1.5L7 19M11 6.5h10M11 13.5h10M11 20.5h10",
  ask: "M4 5h16v12h-9l-5 4v-4H4zM9.8 9.2a2.2 2.2 0 1 1 3 2c-.6.3-.8.6-.8 1.3M12 14.6v.1",
  map: "M9 4L3 7v13l6-3 6 3 6-3V4l-6 3zM9 4v13M15 7v13",
  wrench: "M14.7 6.3a4 4 0 0 0 5 5l-9.2 9.2a2.1 2.1 0 0 1-3-3zM14.7 6.3a4 4 0 0 1 4-3L16 6l2 2 2.7-2.7a4 4 0 0 1-1 6",
  check: "M5 12.5l4.5 4.5L19 7",
  warning: "M12 4L2.5 20h19zM12 10v4M12 17v.1",
  hand: "M7 12V6a1.5 1.5 0 0 1 3 0v5V4.5a1.5 1.5 0 0 1 3 0V11V6a1.5 1.5 0 0 1 3 0v6V9a1.5 1.5 0 0 1 3 0v5a7 7 0 0 1-7 7c-3 0-4.5-1.5-6-4l-2-3.5a1.5 1.5 0 0 1 2.5-1.5z",
  stop: "M12 3a9 9 0 1 0 0 18 9 9 0 1 0 0-18M9 9h6v6H9z",
  timer: "M12 5a8 8 0 1 0 0 16 8 8 0 1 0 0-16M12 13l3-3M9 2h6",
  right: "M9 5l7 7-7 7",
  down: "M5 9l7 7 7-7",
  up: "M5 15l7-7 7 7",
  left: "M15 5l-7 7 7 7",
  into: "M5 4v6a4 4 0 0 0 4 4h10M15 10l4 4-4 4",
  out: "M5 20v-6a4 4 0 0 1 4-4h10M15 6l4 4-4 4",
  spark: "M12 2c1 6 4 9 10 10-6 1-9 4-10 10-1-6-4-9-10-10 6-1 9-4 10-10z",
  info: "M12 3a9 9 0 1 0 0 18 9 9 0 1 0 0-18M12 11v5M12 8v.1",
  alert: "M12 3a9 9 0 1 0 0 18 9 9 0 1 0 0-18M12 7.5v5M12 16v.1",
  again: "M20 11a8 8 0 1 0-2.3 6.5M20 4v7h-7",
  squeeze: "M4 9h16M4 15h16M12 2v4M9.5 4L12 6.5 14.5 4M12 22v-4M9.5 20l2.5-2.5 2.5 2.5",
  copy: "M9 9h11v11H9zM5 15H4V4h11v1",
  cross: "M6 6l12 12M18 6L6 18",
  play: "M7 4l13 8-13 8z",
  pause: "M8 5v14M16 5v14",
  hourglass: "M6 3h12M6 21h12M7 3c0 5 3 6 5 9-2 3-5 4-5 9M17 3c0 5-3 6-5 9 2 3 5 4 5 9",
  back: "M8 5L4 9l4 4M4 9h10a6 6 0 0 1 0 12h-3",
  forth: "M16 5l4 4-4 4M20 9H10a6 6 0 0 0 0 12h3",
  eye: "M2 12c4-8 16-8 20 0-4 8-16 8-20 0zM12 9a3 3 0 1 0 0 6 3 3 0 1 0 0-6",
  clip: "M20 11l-8.5 8.5a5 5 0 0 1-7-7L13 4a3.3 3.3 0 0 1 4.7 4.7L9.5 17a1.7 1.7 0 0 1-2.4-2.4L14.5 7",
  person: "M12 4a4 4 0 1 0 0 8 4 4 0 1 0 0-8M4 21a8 8 0 0 1 16 0z",
  hammer: "M13 7l4 4M14.5 9.5L6 18a2 2 0 0 1-3-3l8.5-8.5M10 4c3-2 6-1 8 1l3 3-3 3-4-4z",
  gear: "M12 9a3 3 0 1 0 0 6 3 3 0 1 0 0-6M12 3v3M12 18v3M3 12h3M18 12h3M5.6 5.6l2.2 2.2M16.2 16.2l2.2 2.2M18.4 5.6l-2.2 2.2M7.8 16.2l-2.2 2.2",
  hall: "M3 9l9-6 9 6zM5 9v9M10 9v9M14 9v9M19 9v9M3 21h18",
  speaks: "M9 5a3.5 3.5 0 1 0 0 7 3.5 3.5 0 1 0 0-7M2.5 20a6.5 6.5 0 0 1 13 0M17 7a5 5 0 0 1 0 6M20 4.5a9 9 0 0 1 0 11",
  bubble: "M4 5h16v12h-9l-5 4v-4H4z",
  arrowUp: "M12 20V4M5.5 10.5L12 4l6.5 6.5",
  arrowDown: "M12 4v16M5.5 13.5L12 20l6.5-6.5",
  minus: "M5 12h14",
  circle: "M12 4a8 8 0 1 0 0 16 8 8 0 1 0 0-16",
  dotted: "M12 4a8 8 0 0 1 4 1.1M19 8a8 8 0 0 1 1 4M19 16a8 8 0 0 1-3 2.9M12 20a8 8 0 0 1-4-1.1M5 16a8 8 0 0 1-1-4M5 8a8 8 0 0 1 3-2.9M12 9a3 3 0 1 0 0 6 3 3 0 1 0 0-6",
  dot: "M12 7a5 5 0 1 0 0 10 5 5 0 1 0 0-10",
  shield: "M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6z",
  unknown: "M5 8V5h3M16 5h3v3M19 16v3h-3M8 19H5v-3M10 9.5a2 2 0 1 1 2.8 2c-.6.3-.8.6-.8 1.3M12 15.5v.1",
  order: "M7 4v15M4 7l3-3 3 3M17 20V5M14 17l3 3 3-3",
  both: "M7 8h13M17 5l3 3-3 3M17 16H4M7 13l-3 3 3 3",
  pin: "M9 3h6l-1 6 4 4v2H6v-2l4-4zM12 15v6",
  stack: "M12 3l9 5-9 5-9-5zM3 12l9 5 9-5M3 16l9 5 9-5",
  tray: "M4 13l3-8h10l3 8v6H4zM4 13h5l1 3h4l1-3h5",
  key: "M8 11a4.5 4.5 0 1 0 0 9 4.5 4.5 0 1 0 0-9M11.5 12.5L20 4M17 7l3 3M14.5 9.5l2 2",
  clock: "M12 3a9 9 0 1 0 0 18 9 9 0 1 0 0-18M12 7.5V12l3 2",
  archive: "M3 4h18v5H3zM5 9v11h14V9M10 13h4",
}
const filled = new Set<string>(["spark", "play", "person", "dot"])
export type Sign = keyof typeof paths

/** `label`: for who listens; without one it's only beside words that say it. */
export function Icon({ of, size = 16, color, label, className }: { of: Sign; size?: number; color?: string; label?: string; className?: string }) {
  const solid = filled.has(of)
  return <svg className={"icon " + (className ?? "")} width={size} height={size} viewBox="0 0 24 24" fill={solid ? "currentColor" : "none"} stroke={solid ? "none" : "currentColor"}
    strokeWidth={2} strokeLinecap="round" strokeLinejoin="round" style={color ? { color } : undefined} role={label ? "img" : undefined} aria-label={label} aria-hidden={label ? undefined : true}>
    {label && <title>{label}</title>}<path d={paths[of]} />
  </svg>
}
