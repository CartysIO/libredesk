/** The neighbour at `index + step` in a conversation list, or null at the ends / when missing. */
export function adjacentConversation(list, uuid, step) {
  const index = list.findIndex((c) => c.uuid === uuid)
  if (index === -1) return null
  return list[index + step] ?? null
}