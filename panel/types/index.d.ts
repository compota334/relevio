// What relevio-panel.sh --json prints (internal/handoff/panel.go).
export type State = 'done' | 'active' | 'blocked' | 'todo'
export type Item = { state: State; label: string; detail: string; depth: number }
// A button: what it says, and what it puts in the message box. An open one leaves the answer to the person.
export type Answer = { label: string; writes: string; isAdvice: boolean; isOpen: boolean }
export type Question = { text: string; detail: string; answers: Answer[] }
export type Bar = { label: string; value: number; max: number }
export type Piece = {
  kind: 'text' | 'questions' | 'path' | 'tree' | 'bars'
  text?: string
  items?: Item[]
  more?: string
  questions?: Question[]
  shown?: number // questions before `more`, which opens the others
  bars?: Bar[]
}
export type Section = { title: string; pieces: Piece[] }
export type View = { title: string; waiting: number; sections: Section[] }
export type Theme = { ground: string; raised: string; line: string; text: string; soft: string; accent: string; onAccent: string; tag: string; onTag: string }
// Each ...Key begins with the letter that presses it, and a space.
export type Words = { which: string; answered: string; advised: string; nextKey: string; backKey: string; allKey: string; restKey: string; passKey: string; viewKey: string }
export type Panel = { views: View[]; logo: string; theme: Theme; age: string; seeMore: string; seeLess: string; words: Words }

// What the person chose so far: the label of an answer, by the text of its question.
export type Picks = Record<string, string>
export type Shown = { panel: Panel | null; problem: string }

declare module 'claude-code' {
  interface PluginState {
    'relevio-panel': { shown: Shaped<Shown>; view: Shaped<number>; full: Shaped<boolean>; at: Shaped<number>; picks: Shaped<Picks>; isWanted: Shaped<boolean> }
  }
}
