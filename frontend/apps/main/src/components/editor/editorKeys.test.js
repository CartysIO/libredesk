// @vitest-environment jsdom
import { describe, it, expect } from 'vitest'
import { editorKeyAction, isSendChord, shouldLeaveEditorOnEscape } from '@main/components/editor/editorKeys'

const key = (init) => new KeyboardEvent('keydown', init)

describe('editorKeyAction', () => {
  it('sends on Cmd+Enter and on Ctrl+Enter', () => {
    expect(editorKeyAction(key({ key: 'Enter', metaKey: true }))).toBe('send')
    expect(editorKeyAction(key({ key: 'Enter', ctrlKey: true }))).toBe('send')
    expect(isSendChord(key({ key: 'Enter', metaKey: true }))).toBe(true)
    expect(isSendChord(key({ key: 'Enter', ctrlKey: true }))).toBe(true)
  })

  it('never sends on plain Enter or Shift+Enter', () => {
    expect(editorKeyAction(key({ key: 'Enter' }))).toBeNull()
    expect(editorKeyAction(key({ key: 'Enter', shiftKey: true }))).toBeNull()
    expect(isSendChord(key({ key: 'Enter' }))).toBe(false)
    expect(isSendChord(key({ key: 'Enter', shiftKey: true }))).toBe(false)
  })

  it('does not send with an extra modifier or while composing', () => {
    expect(editorKeyAction(key({ key: 'Enter', ctrlKey: true, shiftKey: true }))).toBeNull()
    expect(editorKeyAction(key({ key: 'Enter', metaKey: true, shiftKey: true }))).toBeNull()
    expect(editorKeyAction(key({ key: 'Enter', ctrlKey: true, altKey: true }))).toBeNull()
    expect(editorKeyAction(key({ key: 'Enter', metaKey: true, isComposing: true }))).toBeNull()
    expect(editorKeyAction(key({ key: 'Enter', altKey: true }))).toBeNull()
  })

  it('toggles reply / private note on Mod+P', () => {
    expect(editorKeyAction(key({ key: 'p', ctrlKey: true }))).toBe('toggleType')
    expect(editorKeyAction(key({ key: 'P', metaKey: true }))).toBe('toggleType')
    expect(editorKeyAction(key({ key: 'p', ctrlKey: true, shiftKey: true }))).toBeNull()
    expect(editorKeyAction(key({ key: 'p' }))).toBeNull()
  })

  it('leaves other keys to the editor', () => {
    expect(editorKeyAction(key({ key: 'b', ctrlKey: true }))).toBeNull()
    expect(editorKeyAction(key({ key: 'a' }))).toBeNull()
  })
})

describe('shouldLeaveEditorOnEscape', () => {
  const editorEsc = (init = {}) => {
    document.body.innerHTML = '<div class="ProseMirror" contenteditable="true"><p>x</p></div>'
    const event = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true, ...init })
    document.querySelector('p').dispatchEvent(event)
    return event
  }

  it('leaves on a plain Esc in the editor', () => {
    expect(shouldLeaveEditorOnEscape(editorEsc())).toBe(true)
  })

  it('still leaves when ProseMirror prevented the default (it does for every Esc)', () => {
    const event = editorEsc()
    event.preventDefault()
    expect(shouldLeaveEditorOnEscape(event)).toBe(true)
  })

  it('stays while a dialog or overlay is open', () => {
    expect(shouldLeaveEditorOnEscape(editorEsc(), { dialogOpen: true })).toBe(false)
    expect(shouldLeaveEditorOnEscape(editorEsc(), { overlayOpen: true })).toBe(false)
  })

  it('ignores Esc outside the editor', () => {
    document.body.innerHTML = '<input type="text">'
    const event = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })
    document.querySelector('input').dispatchEvent(event)
    expect(shouldLeaveEditorOnEscape(event)).toBe(false)
  })

  it('ignores Esc with a modifier, while composing, and other keys', () => {
    expect(shouldLeaveEditorOnEscape(editorEsc({ shiftKey: true }))).toBe(false)
    expect(shouldLeaveEditorOnEscape(editorEsc({ ctrlKey: true }))).toBe(false)
    expect(shouldLeaveEditorOnEscape(editorEsc({ metaKey: true }))).toBe(false)
    expect(shouldLeaveEditorOnEscape(editorEsc({ altKey: true }))).toBe(false)
    expect(shouldLeaveEditorOnEscape(editorEsc({ isComposing: true }))).toBe(false)
    expect(shouldLeaveEditorOnEscape(editorEsc({ key: 'a' }))).toBe(false)
  })
})
