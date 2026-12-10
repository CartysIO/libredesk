// @vitest-environment jsdom
import { describe, it, expect, vi, afterEach } from 'vitest'
import enUS from '../../../../../../i18n/en-US.json'
import {
  GOTO_PREFIX,
  SHORTCUTS,
  SHORTCUT_GROUPS,
  SHORTCUT_GROUP_LABELS,
  chordAllowed,
  chordKind,
  createKeydownHandler,
  createSequenceMatcher,
  eventToChord,
  listStepRequiresOpenConversation,
  openConversationListStepChords,
  formatBinding,
  formatChord,
  groupedShortcuts,
  shortcutAllowed,
  hintForCommand,
  isTypingTarget,
  shortcutForCommand,
  shortcutLabel
} from '@main/features/command/shortcuts'

const key = (init) => new KeyboardEvent('keydown', { bubbles: true, cancelable: true, ...init })
const CHORD =
  /^(mod\+)?(alt\+)?(shift\+)?([a-z0-9]|[/?]|enter|space|escape|arrowup|arrowdown)$/

afterEach(() => {
  document.body.innerHTML = ''
})

describe('shortcut registry', () => {
  const allBindings = SHORTCUTS.flatMap((s) => s.bindings.map((sequence) => ({ id: s.id, sequence })))

  it('has unique ids, a known group and a label for every entry', () => {
    const ids = SHORTCUTS.map((s) => s.id)
    expect(new Set(ids).size).toBe(ids.length)
    for (const shortcut of SHORTCUTS) {
      expect(SHORTCUT_GROUPS, shortcut.id).toContain(shortcut.group)
      expect(shortcut.labelKey, shortcut.id).toBeTruthy()
      expect(shortcut.bindings.length, shortcut.id).toBeGreaterThan(0)
    }
    for (const group of SHORTCUT_GROUPS) expect(SHORTCUT_GROUP_LABELS[group]).toBeTruthy()
  })

  it('uses only normalized chords', () => {
    for (const { id, sequence } of allBindings) {
      expect(sequence.length, id).toBeGreaterThan(0)
      for (const chord of sequence) expect(chord, id).toMatch(CHORD)
    }
  })

  it('never binds the same keys twice', () => {
    const seen = new Map()
    for (const { id, sequence } of allBindings) {
      const signature = sequence.join(' ')
      expect(seen.get(signature), `${signature} is bound to ${seen.get(signature)} and ${id}`).toBeUndefined()
      seen.set(signature, id)
    }
  })

  it('keeps "g" as a prefix only, and no binding is the prefix of another', () => {
    const sequences = allBindings.map((b) => b.sequence)
    expect(sequences.some((s) => s.length === 1 && s[0] === GOTO_PREFIX)).toBe(false)
    for (const { id, sequence } of allBindings) {
      if (sequence.length > 1) {
        expect(sequence[0], id).toBe(GOTO_PREFIX)
        expect(sequence, id).toHaveLength(2)
      }
    }
    for (const a of sequences) {
      for (const b of sequences) {
        if (a !== b && a.length < b.length) expect(b.slice(0, a.length)).not.toEqual(a)
      }
    }
  })

  it('keeps every shortcut that existed before the registry', () => {
    const bound = new Set(allBindings.map((b) => b.sequence.join(' ')))
    const legacy = ['mod+k', 'mod+/', 'mod+m', 'mod+p', 'mod+enter']
    for (const letter of 'jkzparnmxceo') legacy.push(`alt+${letter}`)
    for (const chord of legacy) expect(bound.has(chord), chord).toBe(true)
  })

  it('lists send as Mod+Enter, handled by the composer', () => {
    const send = SHORTCUTS.find((s) => s.id === 'composer.send')
    expect(send.bindings).toEqual([['mod+enter']])
    expect(send.displayOnly).toBe(true)
  })
})

describe('eventToChord', () => {
  it('normalizes letters and named keys', () => {
    expect(eventToChord(key({ key: 'j', code: 'KeyJ' }))).toBe('j')
    expect(eventToChord(key({ key: 'J', code: 'KeyJ' }))).toBe('j')
    expect(eventToChord(key({ key: 'A', code: 'KeyA', shiftKey: true }))).toBe('shift+a')
    expect(eventToChord(key({ key: 'Enter', code: 'Enter' }))).toBe('enter')
    expect(eventToChord(key({ key: 'ArrowUp', code: 'ArrowUp' }))).toBe('arrowup')
    expect(eventToChord(key({ key: 'ArrowDown', code: 'ArrowDown' }))).toBe('arrowdown')
  })

  it('matches a shifted symbol by its key', () => {
    expect(eventToChord(key({ key: '?', code: 'Slash', shiftKey: true }))).toBe('?')
    // German layout: "/" is Shift+7.
    expect(eventToChord(key({ key: '/', code: 'Digit7', shiftKey: true, ctrlKey: true }))).toBe('mod+/')
  })

  it('reads alt chords from event.code', () => {
    expect(eventToChord(key({ key: 'e', code: 'KeyE', altKey: true }))).toBe('alt+e')
    // macOS: Option+D types "∂", Option+E is a dead key.
    expect(eventToChord(key({ key: '∂', code: 'KeyD', altKey: true }))).toBe('alt+d')
    expect(eventToChord(key({ key: 'Dead', code: 'KeyE', altKey: true }))).toBe('alt+e')
    expect(eventToChord(key({ key: 'E', code: 'KeyE', altKey: true, shiftKey: true }))).toBe('alt+shift+e')
  })

  it('treats ctrl and meta as mod', () => {
    expect(eventToChord(key({ key: 'k', code: 'KeyK', ctrlKey: true }))).toBe('mod+k')
    expect(eventToChord(key({ key: 'k', code: 'KeyK', metaKey: true }))).toBe('mod+k')
    expect(eventToChord(key({ key: 'Enter', code: 'Enter', metaKey: true }))).toBe('mod+enter')
    expect(eventToChord(key({ key: 'K', code: 'KeyK', metaKey: true, shiftKey: true }))).toBe('mod+shift+k')
  })

  it('falls back to the physical key on a non-Latin layout', () => {
    expect(eventToChord(key({ key: 'л', code: 'KeyK', ctrlKey: true }))).toBe('mod+k')
  })

  it('ignores bare modifier keys', () => {
    for (const name of ['Shift', 'Control', 'Alt', 'Meta', 'CapsLock']) {
      expect(eventToChord(key({ key: name }))).toBeNull()
    }
    expect(eventToChord(key({ key: 'Alt', code: 'AltLeft', altKey: true }))).toBeNull()
  })
})

describe('createSequenceMatcher', () => {
  it('matches a single key', () => {
    const matcher = createSequenceMatcher()
    expect(matcher.feed('e', 0).match.id).toBe('conversation.resolve')
    expect(matcher.feed('alt+e', 0).match.id).toBe('conversation.resolve')
    expect(matcher.feed('mod+k', 0).match.id).toBe('palette')
  })

  it('moves Alt+J down and Alt+K up, like j and k', () => {
    const matcher = createSequenceMatcher()
    expect(matcher.feed('alt+j', 0).match.id).toBe('list.next')
    expect(matcher.feed('j', 0).match.id).toBe('list.next')
    expect(matcher.feed('alt+k', 0).match.id).toBe('list.previous')
    expect(matcher.feed('k', 0).match.id).toBe('list.previous')
    expect(matcher.feed('arrowdown', 0).match.id).toBe('list.next')
    expect(matcher.feed('arrowup', 0).match.id).toBe('list.previous')
  })

  it('leaves Esc to the reply box: listed in help, not matched on the window', () => {
    const leave = SHORTCUTS.find((s) => s.id === 'composer.leave')
    expect(leave.bindings).toEqual([['escape']])
    expect(leave.displayOnly).toBe(true)
    expect(createSequenceMatcher().feed('escape', 0).match).toBeNull()
  })

  it('matches g then i, and reports the prefix as pending', () => {
    const matcher = createSequenceMatcher()
    expect(matcher.feed('g', 0)).toEqual({ match: null, pending: true })
    const result = matcher.feed('i', 300)
    expect(result.match.id).toBe('goto.inbox')
    expect(result.pending).toBe(false)
    expect(matcher.isPending()).toBe(false)
  })

  it('resets on a key that completes nothing, without running that key', () => {
    const matcher = createSequenceMatcher()
    matcher.feed('g', 0)
    expect(matcher.feed('x', 100)).toEqual({ match: null, pending: false })
    // The sequence is gone: "i" alone is not a shortcut.
    expect(matcher.feed('i', 200)).toEqual({ match: null, pending: false })
    // And "x" works again as itself.
    expect(matcher.feed('x', 300).match.id).toBe('list.select')
  })

  it('still runs a mod chord pressed after the prefix', () => {
    const matcher = createSequenceMatcher()
    matcher.feed('g', 0)
    expect(matcher.feed('mod+k', 100).match.id).toBe('palette')
  })

  it('resets after the timeout', () => {
    const matcher = createSequenceMatcher(SHORTCUTS, { timeoutMs: 1200 })
    matcher.feed('g', 0)
    // After the timeout "c" is the plain shortcut, not "go to contacts".
    expect(matcher.feed('c', 1500).match.id).toBe('conversation.new')
    matcher.feed('g', 2000)
    expect(matcher.feed('c', 3000).match.id).toBe('goto.contacts')
  })

  it('does not match display-only entries or unknown keys', () => {
    const matcher = createSequenceMatcher()
    expect(matcher.feed('mod+enter', 0).match).toBeNull()
    expect(matcher.feed('mod+b', 0).match).toBeNull()
    expect(matcher.feed('q', 0).match).toBeNull()
    expect(matcher.feed('g', 0).match).toBeNull()
  })
})

describe('isTypingTarget', () => {
  const el = (html) => {
    document.body.innerHTML = html
    return document.body.firstElementChild
  }

  it('is true where a key types text', () => {
    expect(isTypingTarget(el('<input type="text">'))).toBe(true)
    expect(isTypingTarget(el('<input>'))).toBe(true)
    expect(isTypingTarget(el('<input type="email">'))).toBe(true)
    expect(isTypingTarget(el('<textarea></textarea>'))).toBe(true)
    expect(isTypingTarget(el('<select><option>a</option></select>'))).toBe(true)
    expect(isTypingTarget(el('<div contenteditable="true"></div>'))).toBe(true)
    expect(isTypingTarget(el('<div class="ProseMirror"><p><span>x</span></p></div>').querySelector('span'))).toBe(true)
    expect(isTypingTarget(el('<div role="textbox"></div>'))).toBe(true)
    expect(isTypingTarget(el('<button role="combobox"></button>'))).toBe(true)
  })

  it('is false elsewhere', () => {
    expect(isTypingTarget(el('<input type="checkbox">'))).toBe(false)
    expect(isTypingTarget(el('<input type="radio">'))).toBe(false)
    expect(isTypingTarget(el('<button>ok</button>'))).toBe(false)
    expect(isTypingTarget(el('<a href="#">row</a>'))).toBe(false)
    expect(isTypingTarget(document.body)).toBe(false)
    expect(isTypingTarget(null)).toBe(false)
    expect(isTypingTarget(document)).toBe(false)
  })
})

describe('listStepRequiresOpenConversation', () => {
  it('is derived from list.next and list.previous bindings in the registry', () => {
    expect(openConversationListStepChords).toEqual(
      new Set(['alt+j', 'arrowdown', 'alt+k', 'arrowup'])
    )
    expect(listStepRequiresOpenConversation('arrowdown')).toBe(true)
    expect(listStepRequiresOpenConversation('arrowup')).toBe(true)
    expect(listStepRequiresOpenConversation('alt+j')).toBe(true)
    expect(listStepRequiresOpenConversation('j')).toBe(false)
    expect(listStepRequiresOpenConversation('k')).toBe(false)
  })
})

describe('chord guards', () => {
  it('classifies chords', () => {
    expect(chordKind('mod+k')).toBe('mod')
    expect(chordKind('alt+e')).toBe('alt')
    expect(chordKind('shift+a')).toBe('plain')
    expect(chordKind('?')).toBe('plain')
  })

  it('blocks plain keys while typing or over an overlay; mod always runs', () => {
    expect(chordAllowed('e', {})).toBe(true)
    expect(chordAllowed('e', { typing: true })).toBe(false)
    expect(chordAllowed('e', { dialogOpen: true })).toBe(false)
    expect(chordAllowed('e', { overlayOpen: true })).toBe(false)
    expect(chordAllowed('alt+e', { typing: true })).toBe(true)
    expect(chordAllowed('alt+e', { dialogOpen: true })).toBe(false)
    expect(chordAllowed('mod+k', { typing: true, dialogOpen: true, overlayOpen: true })).toBe(true)
  })
})

describe('createKeydownHandler', () => {
  const setup = (overrides = {}) => {
    const actions = {
      palette: vi.fn(() => true),
      help: vi.fn(() => true),
      'conversation.resolve': vi.fn(() => true),
      'conversation.reply': vi.fn(() => false),
      'goto.contacts': vi.fn(() => true),
      'conversation.new': vi.fn(() => true)
    }
    const handler = createKeydownHandler({ actions, ...overrides })
    window.addEventListener('keydown', handler)
    const press = (target, init) => {
      const event = key(init)
      target.dispatchEvent(event)
      return event
    }
    return { actions, press, stop: () => window.removeEventListener('keydown', handler) }
  }

  const mount = (html) => {
    document.body.innerHTML = html
    return document.body.firstElementChild
  }

  it('does not run a single key typed in an input, but runs mod+k there', () => {
    const { actions, press, stop } = setup()
    const input = mount('<input type="text">')
    input.focus()

    const typed = press(input, { key: 'e', code: 'KeyE' })
    expect(actions['conversation.resolve']).not.toHaveBeenCalled()
    expect(typed.defaultPrevented).toBe(false)

    const palette = press(input, { key: 'k', code: 'KeyK', metaKey: true })
    expect(actions.palette).toHaveBeenCalledTimes(1)
    expect(palette.defaultPrevented).toBe(true)

    press(input, { key: 'k', code: 'KeyK', ctrlKey: true })
    expect(actions.palette).toHaveBeenCalledTimes(2)
    stop()
  })

  it('does not run a single key typed in the rich text editor, but runs alt chords there', () => {
    const { actions, press, stop } = setup()
    const paragraph = mount('<div class="ProseMirror" contenteditable="true"><p>x</p></div>').querySelector('p')
    press(paragraph, { key: 'e', code: 'KeyE' })
    expect(actions['conversation.resolve']).not.toHaveBeenCalled()
    press(paragraph, { key: 'Dead', code: 'KeyE', altKey: true })
    expect(actions['conversation.resolve']).toHaveBeenCalledTimes(1)
    stop()
  })

  it('runs a single key outside inputs and prevents the default', () => {
    const { actions, press, stop } = setup()
    const event = press(document.body, { key: 'e', code: 'KeyE' })
    expect(actions['conversation.resolve']).toHaveBeenCalledWith('e', event)
    expect(event.defaultPrevented).toBe(true)
    stop()
  })

  it('leaves the key alone when the action does not apply', () => {
    const { actions, press, stop } = setup()
    const event = press(document.body, { key: 'r', code: 'KeyR' })
    expect(actions['conversation.reply']).toHaveBeenCalled()
    expect(event.defaultPrevented).toBe(false)
    stop()
  })

  it('prevents default for arrow keys when the list action applies', () => {
    const actions = {
      'list.next': vi.fn(() => true),
      'list.previous': vi.fn(() => true)
    }
    const handler = createKeydownHandler({ actions })
    window.addEventListener('keydown', handler)
    const down = key({ key: 'ArrowDown', code: 'ArrowDown', bubbles: true, cancelable: true })
    document.body.dispatchEvent(down)
    expect(actions['list.next']).toHaveBeenCalledWith('arrowdown', down)
    expect(down.defaultPrevented).toBe(true)
    const up = key({ key: 'ArrowUp', code: 'ArrowUp', bubbles: true, cancelable: true })
    document.body.dispatchEvent(up)
    expect(actions['list.previous']).toHaveBeenCalledWith('arrowup', up)
    expect(up.defaultPrevented).toBe(true)
    window.removeEventListener('keydown', handler)
  })

  it('does not prevent default for arrow keys when the list action does not apply', () => {
    const actions = {
      'list.next': vi.fn(() => false),
      'list.previous': vi.fn(() => false)
    }
    const handler = createKeydownHandler({ actions })
    window.addEventListener('keydown', handler)
    const down = key({ key: 'ArrowDown', code: 'ArrowDown', bubbles: true, cancelable: true })
    document.body.dispatchEvent(down)
    expect(down.defaultPrevented).toBe(false)
    const up = key({ key: 'ArrowUp', code: 'ArrowUp', bubbles: true, cancelable: true })
    document.body.dispatchEvent(up)
    expect(up.defaultPrevented).toBe(false)
    window.removeEventListener('keydown', handler)
  })

  it('runs a go-to sequence and swallows the prefix', () => {
    const { actions, press, stop } = setup()
    const prefix = press(document.body, { key: 'g', code: 'KeyG' })
    expect(prefix.defaultPrevented).toBe(true)
    press(document.body, { key: 'Shift', code: 'ShiftLeft', shiftKey: true })
    press(document.body, { key: 'c', code: 'KeyC' })
    expect(actions['goto.contacts']).toHaveBeenCalledTimes(1)
    expect(actions['conversation.new']).not.toHaveBeenCalled()
    stop()
  })

  it('drops a pending prefix when focus moves into an input', () => {
    const { actions, press, stop } = setup()
    press(document.body, { key: 'g', code: 'KeyG' })
    const input = mount('<input type="text">')
    press(input, { key: 'c', code: 'KeyC' })
    press(document.body, { key: 'c', code: 'KeyC' })
    expect(actions['goto.contacts']).not.toHaveBeenCalled()
    expect(actions['conversation.new']).toHaveBeenCalledTimes(1)
    stop()
  })

  it('ignores single keys over an open dialog or menu, and IME or repeated presses', () => {
    const { actions, press, stop } = setup()
    mount('<div role="dialog" data-state="open"><button>x</button></div>')
    press(document.body, { key: 'e', code: 'KeyE' })
    press(document.body, { key: 'e', code: 'KeyE', altKey: true })
    document.body.innerHTML = '<div role="menu"></div>'
    press(document.body, { key: 'e', code: 'KeyE' })
    document.body.innerHTML = ''
    press(document.body, { key: 'e', code: 'KeyE', repeat: true })
    press(document.body, { key: 'e', code: 'KeyE', isComposing: true })
    expect(actions['conversation.resolve']).not.toHaveBeenCalled()
    stop()
  })

  it('lets "?" close the help dialog it opened, but not act over another dialog', () => {
    let helpOpen = false
    const { actions, press, stop } = setup({ helpOpen: () => helpOpen })
    press(document.body, { key: '?', code: 'Slash', shiftKey: true })
    expect(actions.help).toHaveBeenCalledTimes(1)

    mount('<div role="dialog" data-state="open"></div>')
    press(document.body, { key: '?', code: 'Slash', shiftKey: true })
    expect(actions.help).toHaveBeenCalledTimes(1)

    helpOpen = true
    const event = press(document.body, { key: '?', code: 'Slash', shiftKey: true })
    expect(actions.help).toHaveBeenCalledTimes(2)
    expect(event.defaultPrevented).toBe(true)
    stop()
  })
})

describe('formatting', () => {
  it('formats chords for Mac and for other platforms', () => {
    expect(formatChord('mod+k', { isMac: true })).toEqual(['⌘', 'K'])
    expect(formatChord('mod+k', { isMac: false })).toEqual(['Ctrl', 'K'])
    expect(formatChord('alt+e', { isMac: true })).toEqual(['⌥', 'E'])
    expect(formatChord('alt+e', { isMac: false })).toEqual(['Alt', 'E'])
    expect(formatChord('shift+a', { isMac: true })).toEqual(['⇧', 'A'])
    expect(formatChord('shift+a', { isMac: false })).toEqual(['Shift', 'A'])
    expect(formatChord('mod+enter', { isMac: true })).toEqual(['⌘', '↵'])
    expect(formatChord('mod+enter', { isMac: false })).toEqual(['Ctrl', 'Enter'])
    expect(formatChord('?', { isMac: false })).toEqual(['?'])
    expect(formatChord('mod+/', { isMac: false })).toEqual(['Ctrl', '/'])
    expect(formatChord('arrowup', { isMac: true })).toEqual(['↑'])
    expect(formatChord('arrowdown', { isMac: false })).toEqual(['↓'])
  })

  it('formats a sequence as steps', () => {
    expect(formatBinding(['g', 'i'], { isMac: true })).toEqual([['G'], ['I']])
    expect(formatBinding(['mod+k'], { isMac: false })).toEqual([['Ctrl', 'K']])
  })
})

describe('palette hints and labels', () => {
  it('finds the shortcut of a palette command, single key first', () => {
    expect(shortcutForCommand('conv.resolve').id).toBe('conversation.resolve')
    expect(hintForCommand('conv.resolve', { isMac: false })).toEqual([['E']])
    expect(hintForCommand('conv.reopen', { isMac: true })).toEqual([['⌥', 'O']])
    expect(hintForCommand('goto.inbox.assigned', { isMac: false })).toEqual([['G'], ['I']])
    expect(hintForCommand('goto.organizations', { isMac: false })).toEqual([['G'], ['O']])
    expect(hintForCommand('conv.macro', { isMac: true })).toEqual([['⌘', 'M']])
    expect(hintForCommand('account.shortcuts', { isMac: false })).toEqual([['?']])
    expect(shortcutForCommand('conv.unknown')).toBeNull()
    expect(shortcutForCommand(undefined)).toBeNull()
    expect(hintForCommand('conv.unknown')).toBeNull()
  })

  it('maps each command id to one entry', () => {
    const ids = SHORTCUTS.map((s) => s.commandId).filter(Boolean)
    expect(new Set(ids).size).toBe(ids.length)
  })

  it('labels an entry from its catalog key, plural when asked', () => {
    const entry = SHORTCUTS.find((s) => s.id === 'list.open')
    const t = (k, count) => (count ? `${k}:${count}` : k)
    expect(shortcutLabel(entry, t)).toBe('shortcuts.openConversation')
    const plural = SHORTCUTS.find((s) => s.id === 'goto.contacts')
    expect(shortcutLabel(plural, t)).toBe('globals.terms.contact:2')
  })

  it('has every label key in en-US.json', () => {
    const entries = [...SHORTCUTS, ...Object.values(SHORTCUT_GROUP_LABELS)]
    for (const entry of entries) {
      expect(enUS[entry.labelKey], entry.labelKey).toBeTruthy()
    }
  })

  it('groups entries in order and hides those the user may not use', () => {
    const all = groupedShortcuts()
    expect(all.map((g) => g.group)).toEqual(SHORTCUT_GROUPS)
    const none = groupedShortcuts(() => false)
    const ids = none.flatMap((g) => g.items.map((i) => i.id))
    expect(ids).toContain('goto.inbox')
    expect(ids).not.toContain('goto.contacts')
    expect(ids).not.toContain('conversation.resolve')
  })
})

describe('shortcutAllowed', () => {
  const select = SHORTCUTS.find((shortcut) => shortcut.id === 'list.select')

  it('treats an array permission as any-of', () => {
    expect(shortcutAllowed(select, (p) => p === 'conversations:update_tags')).toBe(true)
    expect(shortcutAllowed(select, () => false)).toBe(false)
  })

  it('hides X select from help for a user with no bulk-action permission', () => {
    const items = groupedShortcuts(() => false).flatMap(({ items }) => items)
    expect(items.some((shortcut) => shortcut.id === 'list.select')).toBe(false)
  })
})
