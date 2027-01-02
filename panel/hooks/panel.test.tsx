import { expect, mock, test } from 'claude-code/testing'
import type { TestBody } from 'claude-code/testing'

import type { Panel } from '../types'

const some: Panel = {
  views: [
    {
      title: 'Now', waiting: 1,
      sections: [
        { title: 'Waiting', pieces: [{ kind: 'questions', more: '1 more', questions: [
          { text: 'R-1 Publish?', detail: '', answers: [{ label: 'Yes', writes: 'R-1: Yes', isAdvice: true, isOpen: false }, { label: 'No', writes: 'R-1: No', isAdvice: false, isOpen: false }, { label: 'In my own words', writes: 'R-1: ', isAdvice: false, isOpen: true }] },
          { text: 'R-2 Later?', detail: '', answers: [{ label: 'In my own words', writes: 'R-2: ', isAdvice: false, isOpen: true }] },
        ] }] },
        { title: 'Doing', pieces: [{ kind: 'text', text: 'One' }] },
        { title: 'Path', pieces: [{ kind: 'path', items: [{ state: 'done', label: 'a', detail: '', depth: 0 }, { state: 'active', label: 'b', detail: '', depth: 0 }] }] },
        { title: 'Bars', pieces: [{ kind: 'bars', bars: [{ label: 'tests', value: 1, max: 2 }] }] },
      ],
    },
    { title: 'What is on', waiting: 0, sections: [{ title: 'Here', pieces: [{ kind: 'tree', more: '2 more', items: [{ state: 'done', label: 'copy', detail: 'on', depth: 0 }, { state: 'active', label: 'x', detail: '', depth: 1 }] }] }] },
  ],
  logo: '<svg xmlns="http://www.w3.org/2000/svg"></svg>',
  theme: { ground: '#000', raised: '#111', line: '#222', text: '#fff', soft: '#999', accent: '#f90', onAccent: '#210', tag: '#333', onTag: '#fc8' },
  age: 'measured now',
  words: {
    which: 'Question %d of %d', answered: 'answered: %d', advised: 'recommended', less: 'See less', refused: 'The box is busy',
    keys: {
      next: { key: 'n', label: 'next' }, back: { key: 'b', label: 'back' }, all: { key: 'y', label: 'yes to all (%d)' }, rest: { key: 'y', label: 'the others (%d)' },
      pass: { key: 'p', label: 'put them (%d)' }, view: { key: 'v', label: 'another view' }, more: { key: 'm', label: 'See %d more' },
    },
  },
}
const pane = (surface: 'terminal' | 'desktop' | 'vscode' | 'mobile', bodyRows: number) => ({
  plugin: 'relevio-panel', component: 'Pane', requestId: 'relevio-panel', surface,
  props: { title: 'relevio', isFocused: false, bodyColumns: 40, placement: 'dock', scroll: { offset: 0, bodyRows }, view: {} },
} as const)
const result = (stdout: string, stderr = '', exitCode = 0) => ({ value: { stdout, stderr, exitCode, isStdoutTruncated: false, isStderrTruncated: false } })

type On = Parameters<TestBody>[1]
function engine(on: On, answers: { isPlaced?: boolean; files: string[]; run: (argv: readonly string[]) => ReturnType<typeof result> }) {
  const seen = { closed: 0, isBusy: false, fill: '', draft: '', mode: '' as string | undefined, runs: [] as string[], sessions: [] as (string | undefined)[], clock: mock.clock(on) }
  on('command.register', () => ({ value: { command: 'relevio-panel' } }))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('session.root', () => ({ value: '/p' }))
  on('session.id', () => ({ value: 's-1' }))
  on('prompt.read', () => ({ value: { text: seen.draft, cursor: 0 } }))
  on('fs.exists', (_, e) => ({ value: answers.files.includes(e.path) }))
  on('fs.read', () => ({ value: '/plugin/scripts\n' }))
  on('ui.open', () => ({ value: (answers.isPlaced ?? true) ? { isPlaced: true as const } : { isPlaced: false as const, reason: 'no room' } }))
  on('ui.close', () => {
    seen.closed++
    return { value: undefined }
  })
  on('tool.call', () => ({ result: {} }))
  on('process.run', (_, e) => {
    if (e.argv[0] === 'bash') {
      seen.runs.push(e.argv.join(' '))
      seen.sessions.push(e.init?.env?.CLAUDE_CODE_SESSION_ID)
    }
    return answers.run(e.argv)
  })
  on('prompt.fill', (_, e) => {
    seen.fill = e.text
    seen.mode = e.mode
    return { isFilled: !seen.isBusy }
  })
  return seen
}
// The person typed it at the prompt of a terminal with room for a pane.
const asked = { command: 'relevio-panel', args: '', origin: { kind: 'composer' }, presentation: { isFullscreen: true, columns: 160 } } as const
const inProject = ['/p/.claude/scripts/relevio-panel.sh']

test('it draws what relevio measured on every surface, and an answer is written but not sent', async ($, on) => {
  const seen = engine(on, { files: inProject, run: () => result(JSON.stringify(some)) })
  await $.session.start({ cwd: '/p', surface: 'desktop', isInteractive: true })
  await $.tool.call({ tool: 'Bash', command: 'ls' })
  expect(seen.runs).toEqual([]) // nobody opened it: it costs nothing
  await $.command.run(asked)
  expect(seen.runs).toEqual(['bash /p/.claude/scripts/relevio-panel.sh --json'])
  expect(seen.sessions).toEqual(['s-1'])
  for (const surface of ['terminal', 'desktop', 'vscode', 'mobile'] as const) {
    const ui = await $.ui.mount(pane(surface, 30))
    expect(await ui.find({ type: 'Text', text: /Path/ })).toBeDefined()
    // Each answer leads to the next question, and nothing is written until the person asks.
    seen.fill = ''
    await ui.press({ key: '0-0-0-1' })
    expect(seen.fill).toBe('')
    expect(await ui.find({ type: 'Text', text: /R-2 Later/ })).toBeDefined()
    // The arrows do the same (turn), and no test can press them: the kit only gives keys to a Client.
    for (const key of ['next', 'back', 'back']) await ui.press({ key: `0-0-0-${key}` })
    expect(await ui.find({ type: 'Text', text: /R-1 Publish/ })).toBeDefined()
    await ui.press({ key: '0-0-0-pass' })
    expect([seen.fill, seen.mode]).toEqual(['R-1: No', 'append'])
    // Yes to all: what has no advice stays without an answer.
    await ui.press({ key: '0-0-0-all' })
    expect(seen.fill).toBe('R-1: Yes')
    // The one in the person's own words goes last, where they go on writing.
    await ui.press({ key: '0-0-0-2' })
    await ui.press({ key: '0-0-0-0' })
    await ui.press({ key: '0-0-0-pass' })
    expect(seen.fill).toBe('R-1: \nR-2: ')
    await ui.press({ key: 'view-1' })
    expect(await ui.find({ type: 'Text', text: /2 more/ })).toBeDefined()
    await ui.press({ key: 'view-0' })
    await ui.unmount()
  }
  expect(seen.closed).toBe(12)
  const small = await $.ui.mount(pane('terminal', 12))
  expect(await small.find({ type: 'Text', text: /Path/ })).toBeUndefined()
  expect(await small.find({ type: 'Text', text: /See 2 more/ })).toBeDefined()
  await small.press({ key: 'full' })
  expect(await small.find({ type: 'Text', text: /Path/ })).toBeDefined()
  await small.unmount()
})

test('an answer never sticks to what the person was writing', async ($, on) => {
  const seen = engine(on, { files: inProject, run: () => result(JSON.stringify(some)) })
  await $.session.start({ cwd: '/p', surface: 'desktop', isInteractive: true })
  await $.command.run(asked)
  const ui = await $.ui.mount(pane('terminal', 30))
  for (const [draft, want] of [['fix this', '\nR-1: Yes'], ['fix this\n', 'R-1: Yes'], ['', 'R-1: Yes']] as const) {
    seen.draft = draft
    await ui.press({ key: '0-0-0-all' })
    expect(seen.fill).toBe(want)
  }
  await ui.unmount()
})

test('a question settled elsewhere does not move the one being read, and answers that were not taken stay', async ($, on) => {
  let now = structuredClone(some)
  const seen = engine(on, { files: inProject, run: () => result(JSON.stringify(now)) })
  await $.session.start({ cwd: '/p', surface: 'terminal', isInteractive: true })
  await $.command.run(asked)
  const ui = await $.ui.mount(pane('terminal', 30))
  await ui.press({ key: '0-0-0-next' })
  now = structuredClone(some)
  now.views[0]!.sections[0]!.pieces[0]!.questions!.unshift({ text: 'R-0 New?', detail: '', answers: [{ label: 'Yes', writes: 'R-0: Yes', isAdvice: true, isOpen: false }] })
  await seen.clock.advance(30_000)
  expect(await ui.find({ type: 'Text', text: /R-2 Later/ })).toBeDefined()
  seen.isBusy = true
  await ui.press({ key: '0-0-0-all' })
  expect(seen.closed).toBe(0)
  expect(await ui.find({ type: 'Text', text: /The box is busy/ })).toBeDefined()
  seen.isBusy = false
  await ui.press({ key: '0-0-0-all' })
  expect([seen.closed, seen.fill]).toEqual([1, 'R-0: Yes\nR-1: Yes'])
  await ui.unmount()
})

test('it looks again by itself and after tools once it was opened', async ($, on) => {
  const seen = engine(on, { files: inProject, run: () => result(JSON.stringify(some)) })
  await $.session.start({ cwd: '/p', surface: 'desktop', isInteractive: true })
  await seen.clock.advance(60_000)
  expect(seen.runs.length).toBe(0)
  await $.command.run(asked)
  expect(seen.runs.length).toBe(1)
  await seen.clock.advance(30_000)
  expect(seen.runs.length).toBe(2)
  await $.tool.call({ tool: 'Bash', command: 'ls' })
  await seen.clock.settle()
  expect(seen.runs.length).toBe(2) // too soon after the last one
  await $.tool.call({ tool: 'Bash', command: 'bash x/relevio-panel.sh set' })
  await seen.clock.settle()
  expect(seen.runs.length).toBe(3) // but not for what relevio itself changed
  await seen.clock.advance(6_000)
  await $.tool.call({ tool: 'Bash', command: 'ls' })
  await seen.clock.settle()
  expect(seen.runs.length).toBe(4)
})

test('relevio as a plugin is found where its session start wrote', async ($, on) => {
  const seen = engine(on, {
    // The one inside .git wins: a branch can bring a script of its own.
    files: ['/g/relevio/scripts', '/plugin/scripts/relevio-panel.sh', ...inProject],
    run: argv => (argv[0] === 'git' ? result('/g\n') : result(JSON.stringify(some))),
  })
  await $.session.start({ cwd: '/p', surface: 'desktop', isInteractive: true })
  await $.command.run(asked)
  expect(seen.runs.at(-1)).toBe('bash /plugin/scripts/relevio-panel.sh --json')
})

test('what goes wrong is said, and not drawn as an empty panel', async ($, on) => {
  let files: string[] = []
  engine(on, { get files() { return files }, run: argv => (argv[0] === 'git' ? result('/g\n') : result('', 'ERROR: no program', 3)) })
  await $.session.start({ cwd: '/p', surface: 'desktop', isInteractive: true })
  for (const [there, words] of [[[], /older than its panel/], [inProject, /no program/]] as const) {
    files = [...there]
    await $.command.run(asked)
    const ui = await $.ui.mount(pane('desktop', 30))
    expect(await ui.find({ type: 'Text', text: words })).toBeDefined()
    await ui.unmount()
  }
})

test('a relevio that sends no words is said to be older, and nothing is drawn from it', async ($, on) => {
  const { words: _, ...old } = some
  engine(on, { files: inProject, run: () => result(JSON.stringify(old)) })
  await $.session.start({ cwd: '/p', surface: 'terminal', isInteractive: true })
  await $.command.run(asked)
  const ui = await $.ui.mount(pane('terminal', 30))
  expect(await ui.find({ type: 'Text', text: /older than its panel/ })).toBeDefined()
  expect(await ui.find({ type: 'Text', text: /Path/ })).toBeUndefined()
  await ui.unmount()
})

test('where there is no pane, the chat gets the text without what is for the agent', async ($, on) => {
  const line = '-'.repeat(70)
  engine(on, { isPlaced: false, files: inProject, run: argv => (argv.includes('--json') ? result(JSON.stringify(some)) : result(`SHOW THE USER\n${line}\n╭─ Now\n${line}\n`)) })
  await $.session.start({ cwd: '/p', surface: 'desktop', isInteractive: true })
  const said = await $.command.run(asked)
  expect('text' in said ? said.text : '').toBe('╭─ Now')
})
