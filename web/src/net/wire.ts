// The way to the computer. A wire carries whole messages (docs/protocol.md): what they mean is `Link`'s, how they travel is the wire's alone. Now
// there's one, the door on this very computer (door.ts). From other devices it will be the relay with its encryption: another `Dial`, and nothing
// else in the page changes.

export type Obj = Record<string, any>

export type Welcome = { name: string; api: number; run: string; system?: string; page?: string; /** Of Lunokod there; none: built from the sources. */ version?: string }

export type Ears = {
  welcome(w: Welcome): void
  message(m: Obj): void
  /** It's over. "out": the computer doesn't know this browser, trying again is no use; "ticket": the link was used or too old. */
  closed(why: "lost" | "out" | "ticket"): void
}

export type Wire = { send(m: Obj): void; close(): void }

/** Begins to connect at once; calls `closed` exactly once, unless it's closed from here. */
export type Dial = (ears: Ears) => Wire
