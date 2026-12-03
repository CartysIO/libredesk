<template>
  <Dialog :open="open" @update:open="$emit('update:open', $event)">
    <DialogContent
      class="flex max-h-[min(88dvh,760px)] w-[calc(100%-1.5rem)] flex-col gap-0 p-0 shadow-lg sm:max-w-3xl"
    >
      <DialogHeader class="shrink-0 space-y-1 border-b border-border/60 px-5 py-4 pr-12 text-left">
        <DialogTitle>{{ t('navigation.keyboardShortcuts') }}</DialogTitle>
        <DialogDescription>{{ introLabel }}</DialogDescription>
      </DialogHeader>
      <div class="min-h-0 flex-1 overflow-y-auto overflow-x-hidden px-5 py-4">
        <div class="gap-x-10 md:columns-2">
          <section
            v-for="group in groups"
            :key="group.id"
            class="mb-5 break-inside-avoid last:mb-0"
          >
            <h4 class="sidebar-section-label mb-1.5">
              {{ group.title }}
            </h4>
            <div
              v-for="item in group.items"
              :key="item.id"
              class="flex min-h-8 items-center justify-between gap-3 py-1 text-sm"
            >
              <span class="min-w-0 truncate" :title="item.label">{{ item.label }}</span>
              <span class="flex shrink-0 items-center justify-end gap-1 whitespace-nowrap">
                <template v-for="(binding, bindingIndex) in item.bindings" :key="bindingIndex">
                  <span v-if="bindingIndex > 0" class="desk-kbd-joiner px-0.5">{{ orLabel }}</span>
                  <template v-for="(step, stepIndex) in binding" :key="stepIndex">
                    <span v-if="stepIndex > 0" class="desk-kbd-joiner">{{ thenLabel }}</span>
                    <kbd v-for="(key, keyIndex) in step" :key="keyIndex" class="desk-kbd">
                      {{ key }}
                    </kbd>
                  </template>
                </template>
              </span>
            </div>
          </section>
        </div>
      </div>
    </DialogContent>
  </Dialog>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle
} from '@shared-ui/components/ui/dialog'
import { useUserStore } from '@main/stores/user'
import {
  SHORTCUT_GROUP_LABELS,
  formatBinding,
  groupedShortcuts,
  isMacPlatform,
  shortcutLabel
} from '@main/features/command/shortcuts'

defineProps({
  open: {
    type: Boolean,
    default: false
  }
})
defineEmits(['update:open'])

const { t, te } = useI18n()
const userStore = useUserStore()

const isMac = isMacPlatform()

// New keys carry a fallback: the running backend can serve an older catalog.
const tf = (key, fallback) => (te(key) ? t(key) : fallback)
const thenLabel = computed(() => tf('shortcuts.then', 'then'))
const orLabel = computed(() => tf('shortcuts.or', 'or'))
const introLabel = computed(() =>
  tf('shortcuts.helpIntro', "Single-key shortcuts work when you're not typing.")
)

// Everything listed here comes from the shortcut registry, the same one the key handler reads.
const groups = computed(() =>
  groupedShortcuts((permission) => userStore.can(permission)).map(({ group, items }) => ({
    id: group,
    title: shortcutLabel(SHORTCUT_GROUP_LABELS[group], t, te),
    items: items.map((item) => ({
      id: item.id,
      label: shortcutLabel(item, t, te),
      bindings: item.bindings.map((sequence) => formatBinding(sequence, { isMac }))
    }))
  }))
)
</script>
