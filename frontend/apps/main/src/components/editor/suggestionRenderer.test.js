import { describe, expect, it, vi } from 'vitest'
import { createSuggestionRenderer } from './suggestionRenderer'

vi.mock('@tiptap/vue-3', () => ({ VueRenderer: vi.fn() }))

describe('createSuggestionRenderer', () => {
  it('ignores key events before the suggestion list starts', () => {
    const renderer = createSuggestionRenderer({})

    expect(renderer.onKeyDown({ event: { key: 'Enter' } })).toBe(false)
  })

  it('keeps the Esc that closes the list from reaching the reply box', () => {
    const renderer = createSuggestionRenderer({})
    renderer.onStart({ query: '' })
    const event = { key: 'Escape', stopPropagation: vi.fn() }

    expect(renderer.onKeyDown({ event })).toBe(true)
    expect(event.stopPropagation).toHaveBeenCalled()
    // Closed: the next Esc is left alone.
    const next = { key: 'Escape', stopPropagation: vi.fn() }
    expect(renderer.onKeyDown({ event: next })).toBe(false)
    expect(next.stopPropagation).not.toHaveBeenCalled()
  })
})
