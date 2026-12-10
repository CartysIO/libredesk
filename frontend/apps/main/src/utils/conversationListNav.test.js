import { describe, expect, it } from 'vitest'
import { adjacentConversation } from './conversationListNav'

describe('adjacentConversation', () => {
  const list = [{ uuid: 'a' }, { uuid: 'b' }, { uuid: 'c' }]

  it('returns the next and previous row', () => {
    expect(adjacentConversation(list, 'b', -1)?.uuid).toBe('a')
    expect(adjacentConversation(list, 'b', 1)?.uuid).toBe('c')
  })

  it('returns null at the ends and for unknown uuids', () => {
    expect(adjacentConversation(list, 'a', -1)).toBeNull()
    expect(adjacentConversation(list, 'c', 1)).toBeNull()
    expect(adjacentConversation(list, 'zzz', 1)).toBeNull()
  })
})