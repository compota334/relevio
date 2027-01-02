import { atom, read, update } from 'claude-code'
import type { EngineInterface, Register } from 'claude-code'

import type { Answer, Item, Key, Panel, Picks, Piece, Question, Shown, State } from '../types'

// relevio's program measures everything and holds the limits; this only draws it.

const PANE = 'relevio-panel'
const EVERY = 30_000 // between looks, while the panel is open
const LEAST = 5_000 // between looks after a tool
const SMALL = 16 // rows: under it, only the first sections
const BAR = 12 // cells of a progress bar
// The person reads the panel, decides and closes it: it asks for all the room, and the surface gives what it can
// spare (up to 45% of the columns beside the chat; above the prompt, what the layout leaves).
const ROOM = 1000
const OLDER = 'relevio is not in this project, or it is older than its panel. Install or update it, and open a new session.'
const FOLDED = 2 // sections of a small panel until the person asks for all
const nothing: Shown = { panel: null, problem: '' }
const shown = atom({ plugin: 'relevio-panel', key: 'shown' } as const, nothing, { shape: 'shown-4' })
const view = atom({ plugin: 'relevio-panel', key: 'view' } as const, 0, { shape: 'view-1' })
const full = atom({ plugin: 'relevio-panel', key: 'full' } as const, false, { shape: 'full-1' })
const noPicks: Picks = {}
const at = atom({ plugin: 'relevio-panel', key: 'at' } as const, '', { shape: 'at-2' }) // the text of the question that is shown: its place changes when another is settled
const isRefused = atom({ plugin: 'relevio-panel', key: 'isRefused' } as const, false, { shape: 'refused-1' })
const picks = atom({ plugin: 'relevio-panel', key: 'picks' } as const, noPicks, { shape: 'picks-2' })
const isWanted = atom({ plugin: 'relevio-panel', key: 'isWanted' } as const, false, { shape: 'wanted-1' })

// The logo where nothing draws an SVG: before, the stroke that takes the accent, and after.
const LOGO = [
  ['          ▄         ', '  ', ' ▄     '],
  ['▄ ▄▄  ▄▄  █  ▄▄  ▄  ', ' ▄', ' ▄  ▄▄ '],
  ['█▀   █▄▄█ █ █▄▄█ ▀▄ ', '▄▀', ' █ █  █'],
  ['█    ▀▄▄▄ █ ▀▄▄▄  ▀▄', '▀ ', ' █ ▀▄▄▀'],
] as const
const SIGN: Record<State, string> = { done: '✓', active: '●', blocked: '!', todo: '○' }
// The colors come with the data (panel.theme): relevio's program owns them. The accent is for what waits for the
// person and for the answer that is recommended; what is painted carries its ground and its letter, so any terminal
// shows it.

// Where relevio is: where its session start wrote down, inside .git, which no branch can
// change; else in the project.
// relevio's script and the project it was found for: each look would ask git and the disk for it again.
let found = { root: '', script: '' }
async function script($: EngineInterface, root: string): Promise<string> {
  const git = await $.process.run(['git', 'rev-parse', '--path-format=absolute', '--git-common-dir'], { cwd: root })
  if (git.exitCode !== 0) throw new Error('This folder is not inside a git repository, and relevio works in one.')
  const noted = `${git.stdout.trim()}/relevio/scripts`
  if (await $.fs.exists(noted)) {
    const there = `${(await $.fs.read(noted)).trim()}/relevio-panel.sh`
    if (await $.fs.exists(there)) return there
  }
  const own = `${root}/.claude/scripts/relevio-panel.sh`
  if (await $.fs.exists(own)) return own
  throw new Error(OLDER)
}

async function ask($: EngineInterface, ...args: string[]): Promise<string> {
  const root = await $.session.root()
  if (found.root !== root || found.script === '') found = { root, script: await script($, root) }
  const ran = await $.process.run(['bash', found.script, ...args], {
    cwd: root,
    env: { CLAUDE_CODE_SESSION_ID: await $.session.id() },
  })
  if (ran.exitCode !== 0) {
    found = { root: '', script: '' } // it may have moved: an update, or another session's install
    throw new Error(ran.stderr.trim() || `relevio-panel.sh ended with ${ran.exitCode}`)
  }
  return ran.stdout
}

// Added to what the person was writing, on a line of its own, and never sent.
async function answer($: EngineInterface, text: string): Promise<boolean> {
  const { text: draft } = await $.prompt.read()
  const { isFilled } = await $.prompt.fill({ text: `${draft === '' || draft.endsWith('\n') ? '' : '\n'}${text}`, mode: 'append' })
  return isFilled
}

// The answers go together, a line each, and the panel closes: what is left is to read them and send. One that leaves
// the answer to the person goes last, where the cursor is.
let isPassing = false
async function pass($: EngineInterface, answers: Answer[]): Promise<void> {
  if (isPassing) return // a second press would write them twice
  isPassing = true
  try {
    const text = [...answers.filter(one => !one.isOpen), ...answers.filter(one => one.isOpen)].map(one => one.writes).join('\n')
    // The box takes nothing while a question of Claude Code is open: then the answers stay here.
    const isWritten = await answer($, text)
    await update($, isRefused, () => !isWritten)
    if (!isWritten) return
    await update($, picks, () => noPicks)
    await update($, at, () => '')
    await $.ui.close({ id: PANE })
  } finally {
    isPassing = false
  }
}

// How many cells a text takes: two for a letter of Chinese or Japanese and for an emoji.
const cells = (text: string) => [...text].reduce((n, c) => n + (/\p{Mn}|\u200d|[\ufe00-\ufe0f]/u.test(c) ? 0 : /[\u1100-\u115f\u2e80-\ua4cf\uac00-\ud7a3\uf900-\ufaff\ufe30-\ufe6f\uff00-\uff60\uffe0-\uffe6]|\p{Emoji_Presentation}|[\u{20000}-\u{3fffd}]/u.test(c) ? 2 : 1), 0)

const said = (error: unknown) => (error instanceof Error ? error.message : String(error))

let isLooking = false
let isAsked = false // while it was looking: what it finds may be old already
let last = 0 // when the last look ended

async function measure($: EngineInterface): Promise<void> {
  if (isLooking) {
    isAsked = true
    return
  }
  isLooking = true
  try {
    do {
      isAsked = false
      let now: Shown
      try {
        const panel = JSON.parse(await ask($, '--json')) as Panel
        // An older relevio sends no words: said here, and not found out while drawing.
        now = panel.words ? { panel, problem: '' } : { panel: null, problem: OLDER }
      } catch (error) {
        now = { panel: null, problem: said(error) }
      }
      await update($, shown, was => (JSON.stringify(was) === JSON.stringify(now) ? was : now))
      last = await $.clock.now()
    } while (isAsked)
  } finally {
    isLooking = false
  }
}

const pickedOf = (question: Question, chosen: Picks) => question.answers.find(one => one.writes === chosen[question.text])
const placeOf = (questions: Question[], text: string) => Math.max(0, questions.findIndex(one => one.text === text))
const asksOf = (panel: Panel, tab: number) => panel.views[tab]?.sections.flatMap(one => one.pieces).find(one => one.kind === 'questions')?.questions ?? []

// An arrow goes to the question beside, and to the view beside where there are none.
async function turn($: EngineInterface, by: 1 | -1): Promise<void> {
  const { panel } = await read($, shown)
  if (!panel) return
  const tab = Math.min(await read($, view), panel.views.length - 1)
  const beside = (now: number, many: number) => (now + by + many) % many
  const questions = asksOf(panel, tab)
  if (questions.length > 1) await update($, at, now => questions[beside(placeOf(questions, now), questions.length)]!.text)
  else await update($, view, () => beside(tab, panel.views.length))
}

export const register: Register = on => {
  // Taken from Claude Code, where the left one sends the whole session to the background: who was reading the panel
  // thinks that it closed.
  for (const [key, by] of [['left', -1], ['right', 1]] as const) {
    on('ui.key', { component: 'Pane', requestId: PANE, key }, $ => {
      void turn($, by)
      return {}
    })
  }

  on('session.start', async ($, e, next) => {
    await $.command.register({ name: PANE, description: "Show relevio's panel beside the chat" })
    $.clock.every(EVERY, () => void read($, isWanted).then(is => (is ? measure($) : undefined)))
    return next(e)
  })

  on('command.run', { command: PANE }, async $ => {
    await update($, isWanted, () => true)
    await measure($)
    const opened = await $.ui.open({ id: PANE, title: 'relevio', rows: ROOM, columns: ROOM, focus: true, closeOnEscape: true })
    if (opened.isPlaced) return { text: 'relevio ✓' }
    await update($, isWanted, () => false)
    // Where no pane can be drawn, the same content goes in the chat.
    try {
      return { text: (await ask($)).split(/^-{70}$/m)[1]?.trim() ?? '' }
    } catch (error) {
      return { text: said(error) }
    }
  })

  // Closed, it costs nothing again.
  on('ui.close', async ($, e, next) => {
    if (e.id === PANE && e.origin.kind !== 'unload') await update($, isWanted, () => false)
    return next(e)
  })

  on('tool.call', async ($, e, next) => {
    const ran = await next(e)
    // Not waited for: a tool never takes longer because of the panel.
    if (await read($, isWanted)) {
      const isOurs = e.tool === 'Bash' && e.command.includes('relevio-')
      if (isOurs || (await $.clock.now()) - last >= LEAST) void measure($)
    }
    return ran
  })

  on('ui.render', { component: 'Pane', requestId: PANE }, async ($, e) => {
    const { Box, Text, Button, Markdown } = $.ui.resolve(e)
    // The terminal has no Svg.
    const Svg = e.surface === 'terminal' ? undefined : $.ui.resolve(e).Svg
    const { panel, problem } = await read($, shown)
    if (!panel) return <Text color={problem === '' ? 'inactive' : 'error'}>{problem === '' ? '…' : problem}</Text>

    const tab = Math.min(await read($, view), panel.views.length - 1)
    const current = panel.views[tab]!
    const columns = e.props.bodyColumns - 4 // a card's border and its padding
    const isSmall = e.props.placement === 'widget' || e.props.scroll.bodyRows < SMALL
    const canFold = isSmall && tab === 0 && current.sections.length > FOLDED
    const isShort = canFold && !(await read($, full))
    const sections = isShort ? current.sections.slice(0, FOLDED) : current.sections
    const hidden = current.sections.length - sections.length
    const { accent, onAccent, tag, onTag } = panel.theme
    const color = { done: 'text', active: accent, blocked: 'error', todo: 'inactive' } as const

    const isTerminal = e.surface === 'terminal'
    // A filled chip on the terminal; elsewhere the surface's own button.
    const look = (isMain: boolean) => (isTerminal ? { plain: true as const } : { variant: isMain ? ('primary' as const) : ('secondary' as const) })
    const chosen = await read($, picks)
    const asked = await read($, at)
    const wasRefused = await read($, isRefused)
    const { words } = panel
    const chip = (label: string, how: 'main' | 'tag' | 'dim') => {
      if (!isTerminal) return label
      const words = ` ${label} `
      if (how === 'dim') return <Text dimColor>{words}</Text>
      return (
        <Text backgroundColor={how === 'main' ? accent : tag} color={how === 'main' ? onAccent : onTag} weight="semibold">
          {words}
        </Text>
      )
    }
    // Where the layout takes no clicks, a key presses the button: the terminal writes it before the label by itself.
    const button = (id: string, { key, label }: Key, how: 'main' | 'tag' | 'dim', run: () => unknown, n?: number) => (
      <Button key={id} {...look(how === 'main')} hotkey={key} onPress={run}>
        {chip(n === undefined ? label : label.replace('%d', String(n)), how)}
      </Button>
    )
    const mark = (one: Item) => <Text color={color[one.state]}>{SIGN[one.state]}</Text>
    const name = (one: Item) => (
      <Text dimColor={one.state === 'todo'} weight={one.state === 'active' ? 'semibold' : 'regular'} wrap="truncate-end">
        {one.label}
      </Text>
    )

    const draw = (one: Piece, key: string) => {
      const items = one.items ?? []
      switch (one.kind) {
        case 'text':
          return <Markdown text={one.text ?? ''} />
        case 'questions': {
          // One at a time: with several on the screen, nobody could tell which one a number answers.
          const all = one.questions ?? []
          const n = placeOf(all, asked)
          const question = all[n]
          if (!question) return null
          const done = all.filter(other => pickedOf(other, chosen))
          const pick = async (writes: string) => {
            await update($, picks, was => ({ ...was, [question.text]: writes }))
            const next = [...all.slice(n + 1), ...all.slice(0, n)].find(other => !done.includes(other))
            if (next) await update($, at, () => next.text)
          }
          const answers = done.flatMap(other => pickedOf(other, chosen) ?? [])
          // What the person already chose stays; a question with no advice stays without an answer.
          const everything = all.flatMap(other => pickedOf(other, chosen) ?? other.answers.find(one => one.isAdvice) ?? [])
          const left = everything.length - answers.length
          return (
            <Box flexDirection="column">
              <Box flexDirection="row" columnGap={1}>
                <Text dimColor>{words.which.replace('%d', String(n + 1)).replace('%d', String(all.length))}</Text>
                <Text color={accent}>{all.map(other => (other === question ? '●' : done.includes(other) ? '✓' : '○')).join(' ')}</Text>
                <Text dimColor>{words.answered.replace('%d', String(done.length))}</Text>
              </Box>
              <Text weight="semibold">{question.text}</Text>
              {question.detail !== '' && <Text dimColor>{question.detail}</Text>}
              <Box flexDirection="column" marginTop={1} marginBottom={1}>
                {question.answers.map((answer, i) => {
                  const isPicked = chosen[question.text] === answer.writes
                  const text = `${isPicked ? '✓ ' : ''}${answer.label}`
                  return (
                    <Button key={`${key}-${i}`} {...look(answer.isAdvice)} hotkey={String(i + 1)} onPress={() => pick(answer.writes)}>
                      {chip(text, answer.isAdvice ? 'main' : 'tag')}
                      {answer.isAdvice && question.detail === '' && <Text dimColor>{` ${words.advised}`}</Text>}
                    </Button>
                  )
                })}
              </Box>
              <Box flexDirection="row" flexWrap="wrap" columnGap={2}>
                {all.length > 1 && button(`${key}-back`, words.keys.back, 'tag', () => turn($, -1))}
                {all.length > 1 && button(`${key}-next`, words.keys.next, 'tag', () => turn($, 1))}
                {answers.length > 0 && button(`${key}-pass`, words.keys.pass, 'main', () => pass($, answers), answers.length)}
                {left > 0 && button(`${key}-all`, answers.length > 0 ? words.keys.rest : words.keys.all, answers.length > 0 ? 'tag' : 'main', () => pass($, everything), left)}
              </Box>
              {wasRefused && <Text color="error">{words.refused}</Text>}
            </Box>
          )
        }
        case 'path': {
          // A sign and a space each, and an arrow between two.
          const across = items.reduce((n, step) => n + cells(step.label) + 2, 0) + (items.length - 1) * 3
          return across <= columns ? (
            <Box flexDirection="row" columnGap={1}>
              {items.flatMap((step, n) => [...(n > 0 ? [<Text dimColor>→</Text>] : []), mark(step), name(step)])}
            </Box>
          ) : (
            <Box flexDirection="column">
              {items.flatMap((step, n) => [
                ...(n > 0 ? [<Text dimColor>│</Text>] : []),
                <Box flexDirection="row" columnGap={1}>
                  {mark(step)}
                  {name(step)}
                </Box>,
              ])}
            </Box>
          )
        }
        case 'tree': {
          // One column for the names, so the details line up. A branch takes 3 cells.
          const names = Math.max(0, ...items.map(row => cells(row.label) + row.depth * 3))
          const hasDetail = items.some(row => row.detail !== '')
          const wide = Math.max(8, Math.min(names, hasDetail ? Math.floor(columns * 0.7) : columns - 2))
          return (
            <Box flexDirection="column">
              {items.map((row, n) => (
                <Box flexDirection="row" columnGap={1}>
                  {row.depth > 0 && <Text dimColor>{(items[n + 1]?.depth ?? 0) === 0 ? '└─' : '├─'}</Text>}
                  {mark(row)}
                  <Box width={wide - row.depth * 3} flexShrink={0}>
                    {name(row)}
                  </Box>
                  {row.detail !== '' && (
                    <Box flexShrink={1}>
                      <Text dimColor>{row.detail}</Text>
                    </Box>
                  )}
                </Box>
              ))}
              {one.more && <Text dimColor>{`  ${one.more}`}</Text>}
            </Box>
          )
        }
        case 'bars':
          return (
            <Box flexDirection="column">
              {(one.bars ?? []).map(bar => {
                // Neither Progress nor a mono Box: Claude Code 2.1.316 has neither.
                const filled = Math.floor((bar.value / bar.max) * BAR)
                return (
                  <Box flexDirection="row" columnGap={1}>
                    <Text>{bar.label}</Text>
                    <Box flexDirection="row">
                      <Text color={bar.value >= bar.max ? 'text' : accent}>{'▰'.repeat(filled)}</Text>
                      <Text dimColor>{'▱'.repeat(BAR - filled)}</Text>
                    </Box>
                    <Text dimColor>{`${bar.value}/${bar.max}`}</Text>
                  </Box>
                )
              })}
            </Box>
          )
      }
    }

    return (
      <Box flexDirection="column">
        {Svg && panel.logo && <Svg source={panel.logo} alt="relevio" width={122} height={40} />}
        {isTerminal &&
          (isSmall ? [['rele', 'v', 'io']] : LOGO).map(([before, stroke, after], n) => (
            <Box key={`logo-${n}`} flexDirection="row">
              <Text weight="semibold">{before}</Text>
              <Text weight="semibold" color={accent}>{stroke}</Text>
              <Text weight="semibold">{after}</Text>
            </Box>
          ))}
        <Box flexDirection="row" flexWrap="wrap" columnGap={1}>
          {panel.views.map((one, n) => {
            const label = one.waiting > 0 ? `${one.title} ${one.waiting}` : one.title
            return (
              <Button key={`view-${n}`} {...look(n === tab)} onPress={() => update($, view, () => n)}>
                {chip(label, n === tab ? 'main' : 'dim')}
              </Button>
            )
          })}
          {button('view', words.keys.view, 'dim', () => update($, view, () => (tab + 1) % panel.views.length))}
        </Box>
        {sections.map((section, s) => {
          const isTheirs = section.pieces.some(one => one.kind === 'questions')
          const title = isTerminal ? chip(section.title, isTheirs ? 'main' : 'tag') : <Text color={isTheirs ? accent : 'inactive'}>{section.title}</Text>
          return (
            <Box flexDirection="column">
              <Box flexDirection="column" borderStyle="round" borderColor={isTheirs ? accent : tag} paddingX={1}>
                {!isTerminal && title}
                {section.pieces.map((one, p) => draw(one, `${tab}-${s}-${p}`))}
              </Box>
              {/* Over the frame's top line, and after the frame: before it, the line covers it. */}
              {isTerminal && (
                <Box position="absolute" top={0} left={2}>
                  {title}
                </Box>
              )}
            </Box>
          )
        })}
        <Box flexDirection="row" columnGap={1}>
          <Text dimColor>{` ${panel.age}`}</Text>
          {canFold && button('full', isShort ? words.keys.more : { ...words.keys.more, label: words.less }, 'tag', () => update($, full, was => !was), hidden)}
        </Box>
      </Box>
    )
  })
}
