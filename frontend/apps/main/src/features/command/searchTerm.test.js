import { describe, expect, it } from 'vitest'
import { normalizeConversationTerm } from './searchTerm'

describe('normalizeConversationTerm', () => {
  it('strips a leading # and the spaces around it', () => {
    expect(normalizeConversationTerm('#101')).toBe('101')
    expect(normalizeConversationTerm('  # 101 ')).toBe('101')
    expect(normalizeConversationTerm('##101')).toBe('101')
  })

  it('leaves other terms alone', () => {
    expect(normalizeConversationTerm('101')).toBe('101')
    expect(normalizeConversationTerm(' bank feed ')).toBe('bank feed')
    expect(normalizeConversationTerm('issue #101')).toBe('issue #101')
  })

  it('handles empty input', () => {
    expect(normalizeConversationTerm('#')).toBe('')
    expect(normalizeConversationTerm(undefined)).toBe('')
    expect(normalizeConversationTerm(null)).toBe('')
  })
})
