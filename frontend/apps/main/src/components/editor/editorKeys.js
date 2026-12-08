const isMod = (event) => event.ctrlKey || event.metaKey

/**
 * True for Cmd+Enter or Ctrl+Enter with no other modifier: the "send" chord in every composer.
 * Plain Enter (new paragraph) and Shift+Enter (line break) never send.
 */
export function isSendChord(event) {
  return Boolean(
    event && event.key === 'Enter' && isMod(event) && !event.shiftKey && !event.altKey && !event.isComposing
  )
}

/**
 * What the reply editor does with a key press: 'send', 'toggleType' (reply / private note) or
 * null (the editor handles the key itself).
 */
export function editorKeyAction(event) {
  if (isSendChord(event)) return 'send'
  if (
    isMod(event) &&
    !event.shiftKey &&
    !event.altKey &&
    String(event.key).toLowerCase() === 'p'
  ) {
    return 'toggleType'
  }
  return null
}

/**
 * True when Esc should take focus out of the reply editor, so single-key shortcuts work again.
 * Only a plain Esc pressed inside the editor; open dialogs (fullscreen reply included) and menus
 * keep their own Esc. defaultPrevented is no signal here: ProseMirror prevents every Esc. A
 * suggestion popup that closes on Esc stops its propagation instead (suggestionRenderer.js).
 */
export function shouldLeaveEditorOnEscape(event, { dialogOpen = false, overlayOpen = false } = {}) {
  if (!event || event.key !== 'Escape') return false
  if (event.isComposing) return false
  if (event.shiftKey || event.altKey || isMod(event)) return false
  if (dialogOpen || overlayOpen) return false
  return Boolean(event.target?.closest?.('.ProseMirror'))
}
