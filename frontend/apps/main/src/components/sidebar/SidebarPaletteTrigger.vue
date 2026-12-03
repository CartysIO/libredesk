<template>
  <SidebarMenuItem>
    <SidebarMenuButton
      class="desk-palette-trigger gap-1"
      data-testid="palette-trigger"
      :tooltip="label"
      :aria-keyshortcuts="ariaKeys"
      @click="open"
    >
      <Command />
      <span class="min-w-0 flex-1 truncate text-xs">{{ label }}</span>
      <span
        class="flex shrink-0 items-center gap-0.5 group-data-[collapsible=icon]:hidden"
        aria-hidden="true"
      >
        <kbd v-for="key in keys" :key="key" class="desk-kbd">{{ key }}</kbd>
      </span>
    </SidebarMenuButton>
  </SidebarMenuItem>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Command } from 'lucide-vue-next'
import { SidebarMenuButton, SidebarMenuItem, useSidebar } from '@shared-ui/components/ui/sidebar'
import { useCommandPalette } from '@main/features/command/useCommandPalette'
import { formatChord, isMacPlatform } from '@main/features/command/shortcuts'

const { t } = useI18n()
const { isMobile, setOpenMobile } = useSidebar()
const { openPalette } = useCommandPalette()

const isMac = isMacPlatform()
const keys = formatChord('mod+k', { isMac })
const ariaKeys = isMac ? 'Meta+K' : 'Control+K'
const label = computed(() => t('command.searchOrJumpTo'))

const open = () => {
  // On a phone the sidebar is a drawer: close it so the palette is not stacked on top of it.
  if (isMobile.value) setOpenMobile(false)
  openPalette()
}
</script>
