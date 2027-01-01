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
  bars?: Bar[]
}
export type Section = { title: string; pieces: Piece[] }
export type View = { title: string; waiting: number; sections: Section[] }
export type Theme = { ground: string; raised: string; line: string; text: string; soft: string; accent: string; onAccent: string; tag: string; onTag: string }
// A button that a letter presses.
export type Key = { key: string; label: string }
export type Words = { which: string; answered: string; advised: string; less: string; refused: string; keys: Record<'next' | 'back' | 'all' | 'rest' | 'pass' | 'view' | 'more', Key> }
export type Panel = { views: View[]; logo: string; theme: Theme; age: string; words: Words }

// What the person chose so far: what the answer writes, by the text of its question.
export type Picks = Record<string, string>
export type Shown = { panel: Panel | null; problem: string }

declare module 'claude-code' {
  interface PluginState {
    'relevio-panel': { shown: Shaped<Shown>; view: Shaped<number>; full: Shaped<boolean>; at: Shaped<string>; isRefused: Shaped<boolean>; picks: Shaped<Picks>; isWanted: Shaped<boolean> }
  }
}
