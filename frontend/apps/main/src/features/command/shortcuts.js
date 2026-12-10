// The one list of keyboard shortcuts. The key handler (useGlobalShortcuts), the help dialog and
// the command palette hints all read it. Keep this file free of Vue and store imports.
//
// A binding is a sequence of chords; most have one chord, "go to" has two ('g' then 'i').
// Chords are normalized strings: 'mod+k', 'alt+e', 'shift+a', '?', 'j', 'enter', 'mod+enter'.
// - mod is Ctrl or Cmd on every platform.
// - alt chords are read from event.code, because macOS Option changes event.key to a symbol.
// - a symbol typed with Shift ('?') is matched by its key, without 'shift'.
//
// Entry fields:
// - labelKey / plural: label, a key in i18n/en-US.json.
// - commandId: the palette command that shows this shortcut as its hint.
// - permission: the entry is hidden from help, and does nothing, without it. An array means any of them.
// - displayOnly: handled elsewhere (the editor or the reply box); listed in help only.

export const SHORTCUT_GROUPS = ['general', 'goto', 'list', 'conversation', 'composer']

export const SHORTCUT_GROUP_LABELS = {
  general: { labelKey: 'globals.terms.general' },
  goto: { labelKey: 'command.section.goTo' },
  list: { labelKey: 'command.section.list' },
  conversation: { labelKey: 'globals.terms.conversation' },
  composer: { labelKey: 'shortcuts.replyEditor' }
}

export const GOTO_PREFIX = 'g'

export const SHORTCUTS = [
  // General
  {
    id: 'palette',
    group: 'general',
    labelKey: 'shortcuts.openCommandBar',
    bindings: [['mod+k']]
  },
  {
    id: 'help',
    group: 'general',
    labelKey: 'navigation.keyboardShortcuts',
    bindings: [['?'], ['mod+/']],
    commandId: 'account.shortcuts'
  },
  {
    id: 'conversation.new',
    group: 'general',
    labelKey: 'conversation.newConversation',
    bindings: [['c'], ['alt+c']],
    commandId: 'create.conversation',
    permission: 'conversations:write'
  },

  // Go to
  {
    id: 'goto.inbox',
    group: 'goto',
    labelKey: 'conversation.myInbox',
    bindings: [['g', 'i']],
    commandId: 'goto.inbox.assigned'
  },
  {
    id: 'goto.unassigned',
    group: 'goto',
    labelKey: 'globals.terms.unassigned',
    bindings: [['g', 'u']],
    commandId: 'goto.inbox.unassigned'
  },
  {
    id: 'goto.mentions',
    group: 'goto',
    labelKey: 'conversation.mentions',
    bindings: [['g', 'm']],
    commandId: 'goto.inbox.mentioned'
  },
  {
    id: 'goto.all',
    group: 'goto',
    labelKey: 'globals.messages.all',
    bindings: [['g', 'a']],
    commandId: 'goto.inbox.all'
  },
  {
    id: 'goto.contacts',
    group: 'goto',
    labelKey: 'globals.terms.contact',
    plural: true,
    bindings: [['g', 'c']],
    commandId: 'goto.contacts',
    permission: 'contacts:read_all'
  },
  {
    id: 'goto.organizations',
    group: 'goto',
    labelKey: 'globals.terms.organization',
    plural: true,
    bindings: [['g', 'o']],
    commandId: 'goto.organizations',
    permission: 'contacts:read'
  },
  {
    id: 'goto.reports',
    group: 'goto',
    labelKey: 'globals.terms.report',
    plural: true,
    bindings: [['g', 'r']],
    commandId: 'goto.reports./reports/overview',
    permission: 'reports:manage'
  },
  {
    id: 'goto.search',
    group: 'goto',
    labelKey: 'conversation.search',
    bindings: [['g', 's']],
    commandId: 'goto.search'
  },
  {
    id: 'goto.profile',
    group: 'goto',
    labelKey: 'globals.terms.profile',
    bindings: [['g', 'p']],
    commandId: 'goto.profile'
  },

  // Conversation list. Alt+J / Alt+K go the same way as j / k (down / up). Arrow keys match k / j.
  {
    id: 'list.next',
    group: 'list',
    labelKey: 'shortcuts.nextConversation',
    bindings: [['j'], ['alt+j'], ['arrowdown']]
  },
  {
    id: 'list.previous',
    group: 'list',
    labelKey: 'shortcuts.previousConversation',
    bindings: [['k'], ['alt+k'], ['arrowup']]
  },
  {
    id: 'list.open',
    group: 'list',
    labelKey: 'shortcuts.openConversation',
    bindings: [['enter'], ['o']]
  },
  {
    id: 'list.select',
    group: 'list',
    labelKey: 'conversation.bulkActions.selectConversation',
    bindings: [['x'], ['alt+x']],
    // Same rule as useBulkActionPermissions().canBulkAct.
    permission: [
      'conversations:update_user_assignee',
      'conversations:update_team_assignee',
      'conversations:update_status',
      'conversations:update_tags',
      'conversations:delete'
    ]
  },

  // Open conversation
  {
    id: 'conversation.reply',
    group: 'conversation',
    labelKey: 'command.switchToReply',
    bindings: [['r'], ['alt+r']],
    commandId: 'conv.reply',
    permission: 'messages:write'
  },
  {
    id: 'conversation.note',
    group: 'conversation',
    labelKey: 'command.switchToPrivateNote',
    bindings: [['n'], ['alt+n']],
    commandId: 'conv.private-note',
    permission: 'messages:write_private'
  },
  {
    id: 'conversation.resolve',
    group: 'conversation',
    labelKey: 'globals.terms.resolve',
    bindings: [['e'], ['alt+e']],
    commandId: 'conv.resolve',
    permission: 'conversations:update_status'
  },
  {
    id: 'conversation.reopen',
    group: 'conversation',
    labelKey: 'globals.terms.reopen',
    bindings: [['alt+o']],
    commandId: 'conv.reopen',
    permission: 'conversations:update_status'
  },
  {
    id: 'conversation.assignMe',
    group: 'conversation',
    labelKey: 'conversation.assignSelfAction',
    bindings: [['a']],
    commandId: 'conv.assign-me',
    permission: 'conversations:update_user_assignee'
  },
  {
    id: 'conversation.assignAgent',
    group: 'conversation',
    labelKey: 'actions.assignAgent',
    bindings: [['shift+a'], ['alt+a']],
    commandId: 'conv.assign-agent',
    permission: 'conversations:update_user_assignee'
  },
  {
    id: 'conversation.status',
    group: 'conversation',
    labelKey: 'actions.setStatus',
    bindings: [['s']],
    commandId: 'conv.status',
    permission: 'conversations:update_status'
  },
  {
    id: 'conversation.priority',
    group: 'conversation',
    labelKey: 'actions.setPriority',
    bindings: [['p'], ['alt+p']],
    commandId: 'conv.priority',
    permission: 'conversations:update_priority'
  },
  {
    id: 'conversation.tag',
    group: 'conversation',
    labelKey: 'actions.addTags',
    bindings: [['t']],
    commandId: 'conv.add-tag',
    permission: 'conversations:update_tags'
  },
  {
    id: 'conversation.snooze',
    group: 'conversation',
    labelKey: 'globals.terms.snooze',
    bindings: [['z'], ['alt+z']],
    commandId: 'conv.snooze',
    permission: 'conversations:update_status'
  },

  // Reply editor
  {
    id: 'composer.send',
    group: 'composer',
    labelKey: 'actions.sendReply',
    bindings: [['mod+enter']],
    displayOnly: true
  },
  {
    id: 'composer.toggleType',
    group: 'composer',
    labelKey: 'shortcuts.toggleReplyType',
    bindings: [['mod+p']],
    displayOnly: true
  },
  {
    id: 'composer.leave',
    group: 'composer',
    labelKey: 'shortcuts.leaveReplyBox',
    bindings: [['escape']],
    displayOnly: true
  },
  {
    id: 'composer.minimize',
    group: 'composer',
    labelKey: 'shortcuts.minimizeReplyBox',
    bindings: [['alt+m']]
  },
  {
    id: 'composer.macros',
    group: 'composer',
    labelKey: 'actions.openMacros',
    bindings: [['mod+m']],
    commandId: 'conv.macro'
  },
  {
    id: 'composer.bold',
    group: 'composer',
    labelKey: 'globals.terms.bold',
    bindings: [['mod+b']],
    displayOnly: true
  },
  {
    id: 'composer.italic',
    group: 'composer',
    labelKey: 'globals.terms.italic',
    bindings: [['mod+i']],
    displayOnly: true
  }
]

const MODIFIER_KEYS = new Set([
  'Shift',
  'Control',
  'Alt',
  'AltGraph',
  'Meta',
  'OS',
  'CapsLock',
  'NumLock',
  'ScrollLock',
  'Fn',
  'Dead',
  'Unidentified',
  'Process'
])

const CODE_KEYS = {
  Slash: '/',
  Enter: 'enter',
  NumpadEnter: 'enter',
  Space: 'space',
  Escape: 'escape'
}

// The key a physical key code stands for on a US layout, or null.
const keyFromCode = (code = '') => {
  if (/^Key[A-Z]$/.test(code)) return code.slice(3).toLowerCase()
  if (/^Digit[0-9]$/.test(code)) return code.slice(5)
  return CODE_KEYS[code] || null
}

/**
 * Normalizes a keydown event to a chord string, or null for a bare modifier key.
 */
export function eventToChord(event) {
  if (!event) return null
  const rawKey = event.key || ''
  const mod = Boolean(event.ctrlKey || event.metaKey)
  const alt = Boolean(event.altKey)

  let key
  if (alt) {
    // Option+letter on macOS gives a symbol ('∂') or a dead key in event.key.
    key = keyFromCode(event.code)
    if (!key) {
      if (MODIFIER_KEYS.has(rawKey) || !rawKey) return null
      key = rawKey === ' ' ? 'space' : rawKey.toLowerCase()
    }
  } else {
    if (MODIFIER_KEYS.has(rawKey) || !rawKey) return null
    if (rawKey === ' ') key = 'space'
    else if (rawKey.length === 1 && rawKey.charCodeAt(0) > 127) {
      // A non-Latin layout: fall back to the physical key.
      key = keyFromCode(event.code) || rawKey.toLowerCase()
    } else key = rawKey.toLowerCase()
  }

  // Shift is part of the chord for letters and named keys, not for symbols it produces ('?').
  const isSymbol = key.length === 1 && !/[a-z0-9]/.test(key)
  const shift = Boolean(event.shiftKey) && !isSymbol

  return [mod && 'mod', alt && 'alt', shift && 'shift', key].filter(Boolean).join('+')
}

/** 'mod' | 'alt' | 'plain': which guard applies to a chord. */
export function chordKind(chord) {
  const parts = String(chord).split('+')
  if (parts.length > 1 && parts.includes('mod')) return 'mod'
  if (parts.length > 1 && parts.includes('alt')) return 'alt'
  return 'plain'
}

const LIST_STEP_SHORTCUT_IDS = ['list.next', 'list.previous']

/** Alt and arrow bindings for list step; plain j/k can also move the row cursor when no conversation is open. */
export const openConversationListStepChords = new Set(
  LIST_STEP_SHORTCUT_IDS.flatMap(
    (id) => SHORTCUTS.find((shortcut) => shortcut.id === id)?.bindings.flat() ?? []
  ).filter((chord) => chordKind(chord) === 'alt' || String(chord).startsWith('arrow'))
)

export function listStepRequiresOpenConversation(chord) {
  return openConversationListStepChords.has(chord)
}

const NON_TYPING_INPUT_TYPES = new Set([
  'checkbox',
  'radio',
  'button',
  'submit',
  'reset',
  'range',
  'color',
  'file',
  'image'
])

const TYPING_ANCESTORS =
  '[contenteditable="true"], [contenteditable=""], [contenteditable="plaintext-only"], .ProseMirror, [role="textbox"], [role="combobox"], [role="searchbox"]'

/**
 * True when a key press on this element types text, so single-key shortcuts must not fire.
 */
export function isTypingTarget(el) {
  if (!el || el.nodeType !== 1) return false
  const tag = el.tagName
  if (tag === 'INPUT') return !NON_TYPING_INPUT_TYPES.has((el.getAttribute('type') || 'text').toLowerCase())
  if (tag === 'TEXTAREA' || tag === 'SELECT') return true
  if (el.isContentEditable) return true
  return Boolean(el.closest?.(TYPING_ANCESTORS))
}

/**
 * Whether a chord may run a shortcut in the current UI state.
 * - mod chords always run (as before the registry).
 * - alt chords run while typing, but not over an open dialog.
 * - plain keys never run while typing or over an open dialog, menu or listbox.
 */
export function chordAllowed(chord, { typing = false, dialogOpen = false, overlayOpen = false } = {}) {
  const kind = chordKind(chord)
  if (kind === 'mod') return true
  if (kind === 'alt') return !dialogOpen
  return !typing && !dialogOpen && !overlayOpen
}

const startsWith = (sequence, prefix) => prefix.every((chord, i) => sequence[i] === chord)

/**
 * Matches chords against the registry, across key presses for sequences.
 * feed(chord, now) returns { match, pending }: the shortcut whose binding just completed, or
 * pending=true when the chords so far start a longer binding. A miss or a timeout resets it.
 */
export function createSequenceMatcher(shortcuts = SHORTCUTS, { timeoutMs = 1200 } = {}) {
  const bindings = shortcuts
    .filter((shortcut) => !shortcut.displayOnly)
    .flatMap((shortcut) => shortcut.bindings.map((sequence) => ({ shortcut, sequence })))

  let prefix = []
  let lastAt = 0

  const reset = () => {
    prefix = []
  }

  const feed = (chord, now = Date.now()) => {
    if (prefix.length && now - lastAt > timeoutMs) reset()
    if (!chord) return { match: null, pending: prefix.length > 0 }
    const candidate = [...prefix, chord]
    const exact = bindings.find(
      ({ sequence }) => sequence.length === candidate.length && startsWith(sequence, candidate)
    )
    if (exact) {
      reset()
      return { match: exact.shortcut, pending: false }
    }
    if (bindings.some(({ sequence }) => sequence.length > candidate.length && startsWith(sequence, candidate))) {
      prefix = candidate
      lastAt = now
      return { match: null, pending: true }
    }
    const hadPrefix = prefix.length > 0
    reset()
    // 'g' then Cmd+K still opens the palette; 'g' then a plain key that completes nothing is dropped.
    if (hadPrefix && chordKind(chord) !== 'plain') return feed(chord, now)
    return { match: null, pending: false }
  }

  return { feed, reset, isPending: () => prefix.length > 0 }
}

const DIALOG_SELECTOR = '[role="dialog"][data-state="open"], [role="alertdialog"][data-state="open"]'
const OVERLAY_SELECTOR =
  '[role="menu"], [role="listbox"][data-state="open"], [data-reka-popper-content-wrapper] [role="listbox"]'

/** What the page looks like to the guards, read from the DOM at key press time. */
export function readUiState(event) {
  if (typeof document === 'undefined') return {}
  return {
    typing: isTypingTarget(event?.target) || isTypingTarget(document.activeElement),
    dialogOpen: Boolean(document.querySelector(DIALOG_SELECTOR)),
    overlayOpen: Boolean(document.querySelector(OVERLAY_SELECTOR))
  }
}

/**
 * Builds the window keydown handler. `actions` maps a registry id to a function
 * (chord, event) => boolean; false means "did not apply", so the key keeps its default.
 * `helpOpen()` lets '?' close the help dialog it opened, although a dialog blocks plain keys.
 */
export function createKeydownHandler({
  actions,
  matcher = createSequenceMatcher(),
  getUiState = readUiState,
  helpOpen = () => false,
  now = () => Date.now()
}) {
  return (event) => {
    if (event.isComposing || event.repeat) return
    const chord = eventToChord(event)
    if (!chord) return
    const state = getUiState(event) || {}
    if (!chordAllowed(chord, state)) {
      matcher.reset()
      if (chord === '?' && !state.typing && helpOpen() && actions.help?.(chord, event) !== false) {
        event.preventDefault()
      }
      return
    }
    const { match, pending } = matcher.feed(chord, now())
    if (pending) {
      event.preventDefault()
      return
    }
    if (!match) return
    const action = actions[match.id]
    if (action && action(chord, event) !== false) event.preventDefault()
  }
}

export const isMacPlatform = () =>
  typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform || '')

const KEY_LABELS = {
  mac: {
    mod: '⌘',
    alt: '⌥',
    shift: '⇧',
    enter: '↵',
    space: 'Space',
    escape: 'Esc',
    arrowup: '↑',
    arrowdown: '↓'
  },
  other: {
    mod: 'Ctrl',
    alt: 'Alt',
    shift: 'Shift',
    enter: 'Enter',
    space: 'Space',
    escape: 'Esc',
    arrowup: '↑',
    arrowdown: '↓'
  }
}

/** 'mod+k' -> ['⌘', 'K'] on a Mac, ['Ctrl', 'K'] elsewhere. */
export function formatChord(chord, { isMac = isMacPlatform() } = {}) {
  const labels = isMac ? KEY_LABELS.mac : KEY_LABELS.other
  // 'mod++' would split wrong; no binding uses '+' as a key.
  return String(chord)
    .split('+')
    .map((part) => labels[part] || (part.length === 1 ? part.toUpperCase() : part))
}

/** A sequence as steps of key labels: [['g'], ['i']] -> [['G'], ['I']]. */
export function formatBinding(sequence, options) {
  return sequence.map((chord) => formatChord(chord, options))
}

/** The entry whose hint a palette command shows. */
export function shortcutForCommand(commandId) {
  if (!commandId) return null
  return SHORTCUTS.find((shortcut) => shortcut.commandId === commandId) || null
}

/** The first binding of the entry for a palette command, as steps of key labels; or null. */
export function hintForCommand(commandId, options) {
  const shortcut = shortcutForCommand(commandId)
  return shortcut ? formatBinding(shortcut.bindings[0], options) : null
}

/** Label of an entry or group. `t` comes from vue-i18n. */
export function shortcutLabel(entry, t) {
  if (!entry) return ''
  return entry.plural ? t(entry.labelKey, 2) : t(entry.labelKey)
}

/** True when the user may use the entry: no permission, or any of its permissions. */
export function shortcutAllowed(shortcut, can = () => true) {
  if (!shortcut?.permission) return true
  return [].concat(shortcut.permission).some((permission) => can(permission))
}

/** Registry entries by group, in SHORTCUT_GROUPS order, without entries `can` rejects. */
export function groupedShortcuts(can = () => true) {
  return SHORTCUT_GROUPS.map((group) => ({
    group,
    items: SHORTCUTS.filter(
      (shortcut) => shortcut.group === group && shortcutAllowed(shortcut, can)
    )
  })).filter(({ items }) => items.length)
}
