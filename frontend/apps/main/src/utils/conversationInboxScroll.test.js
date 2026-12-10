// @vitest-environment jsdom
import { describe, expect, it, vi } from 'vitest'
import {
  boardCardElement,
  conversationListRowElement,
  scrollBoardCard,
  scrollConversationListRow,
  scrollIntoViewNearest
} from './conversationInboxScroll'

describe('conversationInboxScroll', () => {
  it('finds list rows and board cards by uuid', () => {
    document.body.innerHTML = `
      <a data-conversation-uuid="list-a"></a>
      <div class="board-card" data-uuid="board-b"></div>
    `
    expect(conversationListRowElement('list-a')?.dataset.conversationUuid).toBe('list-a')
    expect(boardCardElement('board-b')?.dataset.uuid).toBe('board-b')
    expect(conversationListRowElement('missing')).toBeUndefined()
    expect(boardCardElement('missing')).toBeNull()
  })

  it('scrolls the matching element nearest into view', () => {
    const scroll = vi.fn()
    const el = document.createElement('div')
    el.scrollIntoView = scroll
    scrollIntoViewNearest(el)
    expect(scroll).toHaveBeenCalledWith({ block: 'nearest' })
    scrollConversationListRow('nope')
    document.body.innerHTML = '<a data-conversation-uuid="x"></a>'
    const row = conversationListRowElement('x')
    row.scrollIntoView = scroll
    scrollConversationListRow('x')
    expect(scroll).toHaveBeenCalled()
    document.body.innerHTML = '<div data-uuid="y"></div>'
    const card = boardCardElement('y')
    card.scrollIntoView = scroll
    scrollBoardCard('y')
    expect(scroll).toHaveBeenCalled()
  })
})