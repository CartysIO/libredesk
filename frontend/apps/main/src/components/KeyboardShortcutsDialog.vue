<template>
  <Dialog :open="open" @update:open="$emit('update:open', $event)">
    <DialogContent class="sm:max-w-lg">
      <DialogHeader>
        <DialogTitle>{{ t('navigation.keyboardShortcuts') }}</DialogTitle>
      </DialogHeader>
      <div class="mt-2 max-h-[70vh] space-y-6 overflow-y-auto pr-1">
        <div v-for="group in groups" :key="group.id" class="space-y-3">
          <h4 class="sidebar-section-label">
            {{ group.title }}
          </h4>
          <div class="space-y-2">
            <div
              v-for="item in group.items"
              :key="item.id"
              class="flex items-center justify-between gap-4 text-sm"
            >
              <span class="min-w-0">{{ item.label }}</span>
              <span class="flex shrink-0 flex-wrap items-center justify-end gap-1">
                <template v-for="(binding, bindingIndex) in item.bindings" :key="bindingIndex">
                  <span v-if="bindingIndex > 0" class="px-0.5 text-xs text-muted-foreground">
                    {{ orLabel }}
                  </span>
                  <template v-for="(step, stepIndex) in binding" :key="stepIndex">
                    <span v-if="stepIndex > 0" class="px-0.5 text-xs text-muted-foreground">
                      {{ thenLabel }}
                    </span>
                    <kbd
                      v-for="(key, keyIndex) in step"
                      :key="keyIndex"
                      class="inline-flex h-5 min-w-5 items-center justify-center rounded-md border bg-muted px-1.5 font-mono text-[10px] font-medium text-muted-foreground"
                    >
                      {{ key }}
                    </kbd>
                  </template>
                </template>
              </span>
            </div>
          </div>
        </div>
      </div>
    </DialogContent>
  </Dialog>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@shared-ui/components/ui/dialog'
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
