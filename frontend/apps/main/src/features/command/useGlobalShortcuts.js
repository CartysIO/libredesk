import { nextTick, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useConversationStore } from '@main/stores/conversation'
import { useUserStore } from '@main/stores/user'
import { useEmitter } from '@main/composables/useEmitter'
import { useKeyboardShortcutsDialog } from '@main/composables/useKeyboardShortcutsDialog'
import { useBulkActionPermissions } from '@main/composables/useBulkActionPermissions'
import { useBoardMode } from '@main/composables/useBoardMode'
import { useInboxNavigation } from '@main/composables/useInboxNavigation'
import { EMITTER_EVENTS } from '@main/constants/emitterEvents'
import { permissions as perms } from '@main/constants/permissions'
import { CONVERSATION_DEFAULT_STATUSES, MACRO_CONTEXT } from '@main/constants/conversation'
import { MACROS_COMMAND, useCommandPalette } from './useCommandPalette'
import { SNOOZE_COMMAND } from './providers/useConversationCommands'
import { SHORTCUTS, chordKind, createKeydownHandler, shortcutAllowed } from './shortcuts'
import { useListCursor } from './useListCursor'

const LIST_ROUTE = /^(inbox|team-inbox|view-inbox)(-conversation)?$/
// Enter on one of these already does something; the list shortcut must not add to it.
const ACTIVATABLE =
  'a[href], button, summary, input, select, textarea, [role="button"], [role="link"], [role="tab"], [role="menuitem"], [role="option"], [role="checkbox"], [role="switch"]'

const shortcutById = Object.fromEntries(SHORTCUTS.map((shortcut) => [shortcut.id, shortcut]))

// Which keys exist is decided in ./shortcuts.js; this file says what each one does.
// Mod and Alt combos work while typing in the editor; single keys never do.
export function useGlobalShortcuts() {
  const route = useRoute()
  const router = useRouter()
  const emitter = useEmitter()
  const conversationStore = useConversationStore()
  const userStore = useUserStore()
  const palette = useCommandPalette()
  const shortcutsDialog = useKeyboardShortcutsDialog()
  const { canBulkAct } = useBulkActionPermissions()
  const { isBoard } = useBoardMode()
  const { navigateToInbox } = useInboxNavigation()
  const { cursorUuid, setCursor } = useListCursor()

  const conversationOpen = () => conversationStore.isConversationOpen && conversationStore.current
  const onConversationRoute = () => String(route.name).endsWith('-conversation')
  // j/k and the row cursor: inbox, team and view lists, not the board and not search.
  const listActive = () => LIST_ROUTE.test(String(route.name)) && !isBoard.value

  const openMacros = () => {
    const inNewConversation = palette.macroContext.value === MACRO_CONTEXT.NEW_CONVERSATION
    if (!inNewConversation && !conversationOpen()) return false
    palette.openPalette({ parent: MACROS_COMMAND })
    return true
  }

  const openGroup = (parent, permission) => () => {
    if (!conversationOpen() || !userStore.can(permission)) return false
    palette.openPalette({ parent })
    return true
  }

  const stepConversation = (step) => () => {
    if (!conversationOpen() || !onConversationRoute()) return false
    const list = conversationStore.conversationsList
    const index = list.findIndex((c) => c.uuid === route.params.uuid)
    if (index === -1) return false
    const next = list[index + step]
    if (!next) return false
    setCursor(next.uuid)
    router.push({ name: route.name, params: { ...route.params, uuid: next.uuid } })
    return true
  }

  const rowElement = (uuid) =>
    [...document.querySelectorAll('[data-conversation-uuid]')].find(
      (el) => el.dataset.conversationUuid === uuid
    )

  const moveCursor = (step) => {
    const list = conversationStore.conversationsList
    if (!list.length) return false
    const index = list.findIndex((c) => c.uuid === cursorUuid.value)
    const nextIndex = index === -1 ? 0 : Math.min(list.length - 1, Math.max(0, index + step))
    const uuid = list[nextIndex].uuid
    setCursor(uuid)
    nextTick(() => rowElement(uuid)?.scrollIntoView?.({ block: 'nearest' }))
    return true
  }

  // j/k: with a conversation open they open its neighbour; otherwise they move the row cursor.
  // Alt+J / Alt+K keep their older meaning (only step between open conversations).
  const stepList = (step) => (chord) => {
    if (chordKind(chord) === 'alt') return stepConversation(step)()
    if (!listActive()) return false
    if (conversationOpen() && onConversationRoute()) return stepConversation(step)()
    return moveCursor(step)
  }

  const cursorInList = () =>
    cursorUuid.value && conversationStore.conversationsList.some((c) => c.uuid === cursorUuid.value)

  const openCursorRow = (chord, event) => {
    if (!listActive() || conversationOpen() || !cursorInList()) return false
    if (chord === 'enter' && event?.target?.closest?.(ACTIVATABLE)) return false
    const row = rowElement(cursorUuid.value)
    if (!row) return false
    // The row is a router-link: a click opens it on the right route for this list.
    row.click()
    return true
  }

  const setStatus = (status) => () => {
    if (!conversationOpen() || !userStore.can(perms.CONVERSATIONS_UPDATE_STATUS)) return false
    if (conversationStore.current.status !== status) conversationStore.updateStatus(conversationStore.current.uuid, status)
    return true
  }

  const compose = (type, permission) => () => {
    if (!conversationOpen() || !userStore.can(permission)) return false
    emitter.emit(EMITTER_EVENTS.REPLY_BOX_SET_TYPE, type)
    emitter.emit(EMITTER_EVENTS.REPLY_BOX_FOCUS)
    return true
  }

  // Same as the palette's "Assign to me".
  const assignToMe = () => {
    if (!conversationOpen() || !userStore.can(perms.CONVERSATIONS_UPDATE_USER_ASSIGNEE)) return false
    const id = userStore.userID
    if (conversationStore.current.assigned_user_id === id) return true
    conversationStore.current.assigned_user_id = id
    conversationStore.updateAssignee('user', { assignee_id: parseInt(id) })
    return true
  }

  const toggleComposerMinimize = () => {
    if (!conversationOpen()) return false
    emitter.emit(EMITTER_EVENTS.REPLY_BOX_TOGGLE_MINIMIZE)
    return true
  }

  const toggleSelect = (chord) => {
    if (!canBulkAct.value) return false
    if (conversationOpen()) {
      conversationStore.toggleSelect(conversationStore.current.uuid, false)
      return true
    }
    // Alt+X keeps its older meaning: the open conversation only.
    if (chordKind(chord) === 'alt' || !listActive() || !cursorInList()) return false
    conversationStore.toggleSelect(cursorUuid.value, false)
    return true
  }

  const newConversation = () => {
    if (!userStore.can(perms.CONVERSATIONS_WRITE)) return false
    emitter.emit(EMITTER_EVENTS.OPEN_CREATE_CONVERSATION, {})
    return true
  }

  const toggleShortcuts = () => {
    palette.closePalette()
    shortcutsDialog.toggle()
    return true
  }

  const goTo = (id, navigate) => () => {
    if (!shortcutAllowed(shortcutById[id], (permission) => userStore.can(permission))) return false
    navigate()
    return true
  }
  const pushRoute = (name) => () => router.push({ name })

  // One function per registry id. Returning false leaves the key to the browser.
  const actions = {
    palette: () => (palette.togglePalette(), true),
    help: toggleShortcuts,
    'conversation.new': newConversation,

    'goto.inbox': goTo('goto.inbox', () => navigateToInbox('assigned')),
    'goto.unassigned': goTo('goto.unassigned', () => navigateToInbox('unassigned')),
    'goto.mentions': goTo('goto.mentions', () => navigateToInbox('mentioned')),
    'goto.all': goTo('goto.all', () => navigateToInbox('all')),
    'goto.contacts': goTo('goto.contacts', pushRoute('contacts')),
    'goto.organizations': goTo('goto.organizations', pushRoute('organizations')),
    'goto.reports': goTo('goto.reports', pushRoute('overview')),
    'goto.search': goTo('goto.search', pushRoute('search')),
    'goto.profile': goTo('goto.profile', pushRoute('profile')),

    'list.next': stepList(1),
    'list.previous': stepList(-1),
    'list.open': openCursorRow,
    'list.select': toggleSelect,

    'conversation.reply': compose('reply', perms.MESSAGES_WRITE),
    'conversation.note': compose('private_note', perms.MESSAGES_WRITE_PRIVATE),
    'conversation.resolve': setStatus(CONVERSATION_DEFAULT_STATUSES.RESOLVED),
    'conversation.reopen': setStatus(CONVERSATION_DEFAULT_STATUSES.OPEN),
    'conversation.assignMe': assignToMe,
    'conversation.assignAgent': openGroup('conv.assign-agent', perms.CONVERSATIONS_UPDATE_USER_ASSIGNEE),
    'conversation.status': openGroup('conv.status', perms.CONVERSATIONS_UPDATE_STATUS),
    'conversation.priority': openGroup('conv.priority', perms.CONVERSATIONS_UPDATE_PRIORITY),
    'conversation.tag': openGroup('conv.add-tag', perms.CONVERSATIONS_UPDATE_TAGS),
    'conversation.snooze': openGroup(SNOOZE_COMMAND, perms.CONVERSATIONS_UPDATE_STATUS),

    'composer.minimize': toggleComposerMinimize,
    'composer.macros': openMacros
  }

  const onKeydown = createKeydownHandler({
    actions,
    helpOpen: () => shortcutsDialog.open.value
  })

  onMounted(() => window.addEventListener('keydown', onKeydown))
  onUnmounted(() => window.removeEventListener('keydown', onKeydown))

  return { actions, onKeydown }
}
