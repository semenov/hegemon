// The commands after "/" (SlashPick.swift, Composer.swift; GET /api/commands).

export type SlashCommand = { name: string; description?: string; argumentHint?: string }

/** Those that fit what's written: nothing unless it's a "/" and a word not finished yet. */
export function commandsFor(all: SlashCommand[], text: string): SlashCommand[] {
  if (!/^\/\S*$/.test(text)) return []
  const q = text.slice(1).toLowerCase(), first = (c: SlashCommand) => c.name.toLowerCase().startsWith(q) ? 0 : 1
  return all.filter(c => c.name.toLowerCase().includes(q)).sort((a, b) => first(a) - first(b) || (a.name < b.name ? -1 : 1)).slice(0, 30)
}
/** Lit by the arrows, past an end from the other; one that's gone from the list with the next letter: the first one is. */
export const litOf = (some: SlashCommand[], chosen?: string) => Math.max(0, some.findIndex(c => c.name === chosen))
export const moved = (some: SlashCommand[], chosen: string | undefined, by: number) => some[(litOf(some, chosen) + by + some.length) % some.length]?.name
