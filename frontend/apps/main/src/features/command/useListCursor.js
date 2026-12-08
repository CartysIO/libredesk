import { ref } from 'vue'

// The conversation row that j/k moved to while no conversation is open. Shared by the key
// handler and the list rows.
const cursorUuid = ref(null)

export function useListCursor() {
  const setCursor = (uuid) => {
    cursorUuid.value = uuid || null
  }
  return { cursorUuid, setCursor }
}
