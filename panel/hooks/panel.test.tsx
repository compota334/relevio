import { expect, test } from 'claude-code/testing'

import type { Panel } from '../types'

const some: Panel = {
  views: [
    {
      title: 'Now', waiting: 1,
      sections: [
        { title: 'Waiting', pieces: [{ kind: 'questions', questions: [{ text: 'Publish?', detail: '', answers: ['Yes', 'No'] }] }] },
        { title: 'Doing', pieces: [{ kind: 'text', text: 'One' }] },
        { title: 'Path', pieces: [{ kind: 'path', items: [{ state: 'done', label: 'a', detail: '', depth: 0 }, { state: 'active', label: 'b', detail: '', depth: 0 }] }] },
        { title: 'Bars', pieces: [{ kind: 'bars', bars: [{ label: 'tests', value: 1, max: 2 }] }] },
      ],
    },
    { title: 'What is on', waiting: 0, sections: [{ title: 'Here', pieces: [{ kind: 'tree', more: '2 more', items: [{ state: 'done', label: 'copy', detail: 'on', depth: 0 }, { state: 'active', label: 'x', detail: '', depth: 1 }] }] }] },
  ],
  age: 'measured now', seeMore: 'See %d more', seeLess: 'See less',
}
const pane = (surface: 'terminal' | 'desktop' | 'vscode' | 'mobile', bodyRows: number) => ({
  plugin: 'relevio-panel', component: 'Pane', requestId: 'relevio-panel', surface,
  props: { title: 'relevio', isFocused: false, bodyColumns: 40, placement: 'dock', scroll: { offset: 0, bodyRows }, view: {} },
} as const)
const result = (stdout: string, stderr = '', exitCode = 0) => ({ value: { stdout, stderr, exitCode, isStdoutTruncated: false, isStderrTruncated: false } })

type On = Parameters<Parameters<typeof test>[1]>[1]
function engine(on: On, answers: { isPlaced?: boolean; files: string[]; run: (argv: readonly string[]) => ReturnType<typeof result> }) {
  const seen = { fill: '', mode: '' as string | undefined, runs: [] as string[], now: 0 }
  on('command.register', () => ({ value: { command: 'relevio-panel' } }))
  on('session.start', (_, e) => ({ cwd: e.cwd }))
  on('session.root', () => ({ value: '/p' }))
  on('session.id', () => ({ value: 's-1' }))
  on('clock.every', () => ({ value: undefined }))
  on('clock.now', () => ({ value: seen.now }))
  on('fs.exists', (_, e) => ({ value: answers.files.includes(e.path) }))
  on('fs.read', () => ({ value: '/plugin/scripts\n' }))
  on('ui.open', () => ({ value: { isPlaced: answers.isPlaced ?? true } }))
  on('tool.call', () => ({ result: {} }))
  on('process.run', (_, e) => {
    seen.runs.push(e.argv.join(' '))
    return answers.run(e.argv)
  })
  on('prompt.fill', (_, e) => {
    seen.fill = e.text
    seen.mode = e.mode
    return { isFilled: true }
  })
  return seen
}
const inProject = ['/p/.claude/scripts/relevio-panel.sh']

test('it draws what relevio measured on every surface, and an answer is written but not sent', async ($, on) => {
  const seen = engine(on, { files: inProject, run: () => result(JSON.stringify(some)) })
  await $.session.start({ cwd: '/p', surface: 'desktop', isInteractive: true })
  await $.tool.call({ tool: 'Bash', command: 'ls' })
  expect(seen.runs).toEqual([]) // nobody opened it: it costs nothing
  await $.command.run({ command: 'relevio-panel', args: '' })
  expect(seen.runs).toEqual(['bash /p/.claude/scripts/relevio-panel.sh --json'])
  for (const surface of ['terminal', 'desktop', 'vscode', 'mobile'] as const) {
    const ui = await $.ui.mount(pane(surface, 30))
    expect(await ui.find({ type: 'Text', text: /Path/ })).toBeDefined()
    await ui.press({ key: '0-0-0-0-1' })
    expect([seen.fill, seen.mode]).toEqual(['Publish? No', 'append'])
    await ui.press({ key: 'view-1' })
    expect(await ui.find({ type: 'Text', text: /2 more/ })).toBeDefined()
    await ui.press({ key: 'view-0' })
    await ui.unmount()
  }
  const small = await $.ui.mount(pane('terminal', 12))
  expect(await small.find({ type: 'Text', text: /Path/ })).toBeUndefined()
  expect(await small.find({ type: 'Text', text: /See 2 more/ })).toBeDefined()
  await small.press({ key: 'full' })
  expect(await small.find({ type: 'Text', text: /Path/ })).toBeDefined()
  await small.unmount()
})

test('relevio as a plugin is found where its session start wrote', async ($, on) => {
  const seen = engine(on, {
    files: ['/g/relevio/scripts', '/plugin/scripts/relevio-panel.sh'],
    run: argv => (argv[0] === 'git' ? result('/g\n') : result(JSON.stringify(some))),
  })
  await $.session.start({ cwd: '/p', surface: 'desktop', isInteractive: true })
  await $.command.run({ command: 'relevio-panel', args: '' })
  expect(seen.runs.at(-1)).toBe('bash /plugin/scripts/relevio-panel.sh --json')
})

test('what goes wrong is said, and not drawn as an empty panel', async ($, on) => {
  let files: string[] = []
  engine(on, { get files() { return files }, run: argv => (argv[0] === 'git' ? result('/g\n') : result('', 'ERROR: no program', 3)) })
  await $.session.start({ cwd: '/p', surface: 'desktop', isInteractive: true })
  for (const [there, words] of [[[], /older than its panel/], [inProject, /no program/]] as const) {
    files = [...there]
    await $.command.run({ command: 'relevio-panel', args: '' })
    const ui = await $.ui.mount(pane('desktop', 30))
    expect(await ui.find({ type: 'Text', text: words })).toBeDefined()
    await ui.unmount()
  }
})

test('where there is no pane, the chat gets the text without what is for the agent', async ($, on) => {
  const line = '-'.repeat(70)
  engine(on, { isPlaced: false, files: inProject, run: argv => (argv.includes('--json') ? result(JSON.stringify(some)) : result(`SHOW THE USER\n${line}\n╭─ Now\n${line}\n`)) })
  await $.session.start({ cwd: '/p', surface: 'desktop', isInteractive: true })
  const said = await $.command.run({ command: 'relevio-panel', args: '' })
  expect('text' in said ? said.text : '').toBe('╭─ Now')
})
