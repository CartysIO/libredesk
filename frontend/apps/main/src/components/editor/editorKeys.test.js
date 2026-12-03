// @vitest-environment jsdom
import { describe, it, expect } from 'vitest'
import { editorKeyAction, isSendChord } from '@main/components/editor/editorKeys'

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
