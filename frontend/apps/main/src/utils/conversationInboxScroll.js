const escapeAttr = (value) =>
  globalThis.CSS?.escape ? globalThis.CSS.escape(value) : String(value)

export function conversationListRowElement(uuid) {
  if (typeof document === 'undefined') return null
  return [...document.querySelectorAll('[data-conversation-uuid]')].find(
    (el) => el.dataset.conversationUuid === uuid
  )
}

export function boardCardElement(uuid) {
  if (typeof document === 'undefined') return null
  return document.querySelector(`[data-uuid="${escapeAttr(uuid)}"]`)
}

export function scrollIntoViewNearest(element) {
  element?.scrollIntoView?.({ block: 'nearest' })
}

export function scrollConversationListRow(uuid) {
  scrollIntoViewNearest(conversationListRowElement(uuid))
}

export function scrollBoardCard(uuid) {
  scrollIntoViewNearest(boardCardElement(uuid))
}