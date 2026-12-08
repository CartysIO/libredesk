/**
 * The term to send to the conversation search: agents type "#101" for a reference number,
 * the API matches only the bare number.
 */
export function normalizeConversationTerm(term) {
  return String(term ?? '')
    .trim()
    .replace(/^#+\s*/, '')
}
