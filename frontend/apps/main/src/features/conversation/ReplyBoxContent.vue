<template>
  <!-- Set fixed width only when not in fullscreen. -->
  <div
    class="flex flex-col h-full"
    :class="{ 'max-h-[600px]': !isFullscreen }"
    @keydown="handleRootKeydown"
  >
    <!-- Message type + window controls -->
    <div
      class="flex shrink-0 items-center justify-between gap-2"
      :class="{ 'mb-2': !isFullscreen, 'border-b border-border pb-3 mb-3': isFullscreen }"
    >
      <Tabs v-model="messageType" class="desk-reply-tabs min-w-0 rounded-lg">
        <TabsList :class="isFullscreen ? '' : 'h-8 p-0.5'">
          <TabsTrigger
            v-if="canSendReply"
            value="reply"
            :class="isFullscreen ? 'max-md:py-2.5' : 'px-2.5 py-0.5 text-xs max-md:py-2 max-md:text-sm'"
          >
            {{ $t('globals.terms.reply') }}
          </TabsTrigger>
          <TabsTrigger
            v-if="canSendPrivateNote"
            value="private_note"
            :class="isFullscreen ? 'max-md:py-2.5' : 'px-2.5 py-0.5 text-xs max-md:py-2 max-md:text-sm'"
          >
            {{ $t('globals.terms.privateNote') }}
          </TabsTrigger>
        </TabsList>
      </Tabs>
      <div class="flex shrink-0 items-center gap-0.5">
        <Button
          v-if="!isFullscreen"
          type="button"
          variant="ghost"
          size="icon"
          class="h-8 w-8 text-muted-foreground"
          :aria-label="t('globals.terms.collapse')"
          @click="emit('minimize')"
        >
          <Minus class="h-4 w-4" />
        </Button>
        <Button
          type="button"
          variant="ghost"
          size="icon"
          class="h-8 w-8 text-muted-foreground max-md:h-11 max-md:w-11"
          :aria-label="isFullscreen ? t('kanban.collapseDrawer') : t('kanban.expandDrawer')"
          @click="toggleFullscreen"
        >
          <component :is="isFullscreen ? Minimize2 : Maximize2" class="h-4 w-4" />
        </Button>
      </div>
    </div>

    <!-- To, CC, and BCC fields -->
    <div v-if="conversationStore.current.inbox_channel === 'email'">
      <div
        v-if="messageType === 'reply' && !isFullscreen && !recipientsExpanded"
        class="mb-2 flex w-full items-center gap-1 rounded-md border border-border/60 bg-muted/25 px-1 py-0.5"
      >
        <button
          type="button"
          class="flex min-w-0 flex-1 items-center gap-1.5 rounded-sm px-1.5 py-1 text-left transition-colors hover:bg-muted/40"
          :aria-expanded="false"
          @click="recipientsExpanded = true"
        >
          <span class="shrink-0 text-xs font-medium text-muted-foreground">{{ $t('globals.terms.to') }}</span>
          <span class="min-w-0 flex-1 truncate text-sm">{{ to || $t('replyBox.emailAddresess') }}</span>
          <ChevronDown class="h-4 w-4 shrink-0 text-muted-foreground" aria-hidden="true" />
        </button>
        <Button
          v-if="!showCc"
          type="button"
          variant="ghost"
          size="sm"
          class="h-7 shrink-0 px-1.5 text-xs text-muted-foreground"
          @click="expandRecipients('cc')"
        >
          {{ $t('replyBox.cc') }}
        </Button>
        <Button
          v-if="!showBcc"
          type="button"
          variant="ghost"
          size="sm"
          class="h-7 shrink-0 px-1.5 text-xs text-muted-foreground"
          @click="expandRecipients('bcc')"
        >
          {{ $t('replyBox.bcc') }}
        </Button>
      </div>

      <div
        :class="[
          'flex flex-col gap-1.5',
          isFullscreen ? 'border-b border-border p-4 gap-2' : 'mb-2',
          messageType !== 'reply' ? 'hidden' : ''
        ]"
        v-show="messageType === 'reply' && (isFullscreen || recipientsExpanded)"
      >
        <div
          v-if="
            !isFullscreen &&
            !showCc &&
            !showBcc &&
            conversationStore.currentFromOptions.length <= 1
          "
          class="flex items-center justify-end"
        >
          <Button
            type="button"
            variant="ghost"
            size="sm"
            class="h-7 gap-1 px-2 text-xs text-muted-foreground"
            :aria-expanded="true"
            @click="recipientsExpanded = false"
          >
            <ChevronUp class="h-3.5 w-3.5" aria-hidden="true" />
            {{ $t('globals.terms.collapse') }}
          </Button>
        </div>
        <div v-if="conversationStore.currentFromOptions.length > 1" :class="RECIPIENT_ROW_CLASS">
          <label :for="`${recipientId}-from`" :class="RECIPIENT_LABEL_CLASS">{{ $t('globals.terms.from') }}</label>
          <Select v-model="sendFrom" class="min-w-0 flex-1">
            <SelectTrigger :id="`${recipientId}-from`" :class="RECIPIENT_INPUT_CLASS"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem v-for="address in conversationStore.currentFromOptions" :key="address" :value="address">
                {{ address }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div :class="RECIPIENT_ROW_CLASS">
          <label :for="`${recipientId}-to`" :class="RECIPIENT_LABEL_CLASS">{{ $t('globals.terms.to') }}</label>
          <Input
            :id="`${recipientId}-to`"
            type="text"
            :placeholder="t('replyBox.emailAddresess')"
            v-model="to"
            :class="[RECIPIENT_INPUT_CLASS, 'flex-1']"
            @blur="validateEmails"
          />
          <Button
            v-if="!showCc"
            type="button"
            size="sm"
            variant="ghost"
            :class="RECIPIENT_TOGGLE_CLASS"
            @click="showRecipientField('cc')"
          >
            {{ $t('replyBox.cc') }}
          </Button>
          <Button
            v-if="!showBcc"
            type="button"
            size="sm"
            variant="ghost"
            :class="RECIPIENT_TOGGLE_CLASS"
            @click="showRecipientField('bcc')"
          >
            {{ $t('replyBox.bcc') }}
          </Button>
        </div>
        <div v-if="showCc" :class="RECIPIENT_ROW_CLASS">
          <label :for="`${recipientId}-cc`" :class="RECIPIENT_LABEL_CLASS">{{ $t('replyBox.cc') }}</label>
          <Input
            ref="ccInputRef"
            :id="`${recipientId}-cc`"
            type="text"
            :placeholder="t('replyBox.emailAddresess')"
            v-model="cc"
            :class="[RECIPIENT_INPUT_CLASS, 'flex-1']"
            @blur="validateEmails"
          />
          <Button
            type="button"
            size="sm"
            variant="ghost"
            :class="RECIPIENT_TOGGLE_CLASS"
            :aria-label="t('replyBox.removeCC')"
            @click="hideRecipientField('cc')"
          >
            <X class="h-4 w-4" />
          </Button>
        </div>
        <div v-if="showBcc" :class="RECIPIENT_ROW_CLASS">
          <label :for="`${recipientId}-bcc`" :class="RECIPIENT_LABEL_CLASS">{{ $t('replyBox.bcc') }}</label>
          <Input
            ref="bccInputRef"
            :id="`${recipientId}-bcc`"
            type="text"
            :placeholder="t('replyBox.emailAddresess')"
            v-model="bcc"
            :class="[RECIPIENT_INPUT_CLASS, 'flex-1']"
            @blur="validateEmails"
          />
          <Button
            type="button"
            size="sm"
            variant="ghost"
            :class="RECIPIENT_TOGGLE_CLASS"
            :aria-label="t('replyBox.removeBCC')"
            @click="hideRecipientField('bcc')"
          >
            <X class="h-4 w-4" />
          </Button>
        </div>
      </div>

      <!-- email errors -->
      <div
        v-if="emailErrors.length > 0"
        class="mb-2 rounded-md border border-destructive bg-destructive/10 px-2 py-1.5 text-destructive"
      >
        <p v-for="error in emailErrors" :key="error" class="text-sm">{{ error }}</p>
      </div>
    </div>

    <!-- Main tiptap editor -->
    <div class="flex-grow flex flex-col overflow-hidden">
      <Editor
        ref="editorRef"
        v-model:htmlContent="htmlContent"
        v-model:textContent="textContent"
        :message-type="messageType"
        :placeholder="isCramped ? t('globals.terms.typeMessage') : editorHint"
        :insertContent="insertContent"
        :autoFocus="false"
        :disabled="isDraftLoading"
        :enableMentions="messageType === 'private_note'"
        :enableConversationReferences="messageType === 'private_note'"
        :enableInlineImages="conversationStore.current.inbox_channel === 'email'"
        :getSuggestions="getSuggestions"
        :getConversationSuggestions="getConversationSuggestions"
        @aiGenerationChange="emit('aiGenerationChange', $event)"
        @send="handleKeyboardSend"
        @mentionsChanged="handleMentionsChanged"
        @filesDropped="handleFilesDropped"
        @toggleMessageType="toggleMessageType"
      />
    </div>

    <!-- Macro preview -->
    <MacroActionsPreview
      v-if="conversationStore.getMacro(MACRO_CONTEXT.REPLY)?.actions?.length > 0"
      :actions="conversationStore.getMacro(MACRO_CONTEXT.REPLY).actions"
      :onRemove="(action) => conversationStore.removeMacroAction(action, MACRO_CONTEXT.REPLY)"
      class="mt-1.5"
    />

    <!-- Attachments preview -->
    <ReplyBoxAttachmentPreview
      :attachments="uploadedFiles"
      :uploadingFiles="uploadingFiles"
      :onDelete="handleOnFileDelete"
      v-if="uploadedFiles.length > 0 || uploadingFiles.length > 0"
      class="mt-1.5"
    />

    <!-- Editor menu bar with send button -->
    <ReplyBoxMenuBar
      class="mt-1 border-t border-border/50 pt-1.5"
      :isFullscreen="isFullscreen"
      :isWhatsApp="isWhatsAppReply"
      :showWhatsAppTemplate="isWhatsAppReply"
      :handleFileUpload="handleFileUpload"
      :isSending="isSending"
      :enableSend="enableSend"
      :handleSend="handleSend"
      :handleSendAndSetStatus="handleSendAndSetStatus"
      :isGenerating="isGenerating"
      :showGenerateReply="messageType !== 'private_note'"
      @emojiSelect="handleEmojiSelect"
      @generateReply="$emit('generateReply')"
    />
  </div>
</template>

<script setup>
const RECIPIENT_ROW_CLASS = 'flex min-w-0 items-center gap-2'
const RECIPIENT_LABEL_CLASS =
  'w-9 shrink-0 text-right text-xs font-medium text-muted-foreground'
const RECIPIENT_INPUT_CLASS =
  'h-8 min-w-0 flex-1 border-input bg-card px-2 py-1 text-sm shadow-none focus-visible:ring-1 focus-visible:ring-ring'
const RECIPIENT_TOGGLE_CLASS = 'h-7 shrink-0 px-1.5 text-xs text-muted-foreground'

import { ref, computed, nextTick, watch, useId } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import { EMITTER_EVENTS } from '@main/constants/emitterEvents.js'
import { MACRO_CONTEXT } from '@main/constants/conversation'
import { Maximize2, Minimize2, Minus, X, ChevronDown, ChevronUp } from 'lucide-vue-next'
import Editor from '@main/components/editor/ConversationEditor.vue'
import { hasInlineImage, hasPendingInlineUpload } from '@main/composables/useInlineImageUpload'
import { useConversationStore } from '@main/stores/conversation'
import { WHATSAPP_CHANNEL } from '@main/features/conversation/whatsappTemplate'
import { useIsComposerCramped } from '@main/composables/useIsComposerCramped'
import { Input } from '@shared-ui/components/ui/input'
import { Button } from '@shared-ui/components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '@shared-ui/components/ui/tabs'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@shared-ui/components/ui/select'
import { useEmitter } from '@main/composables/useEmitter'
import ReplyBoxAttachmentPreview from '@/features/conversation/message/attachment/ReplyBoxAttachmentPreview.vue'
import MacroActionsPreview from '@/features/conversation/MacroActionsPreview.vue'
import ReplyBoxMenuBar from '@/features/conversation/ReplyBoxMenuBar.vue'
import { useI18n } from 'vue-i18n'
import { formatChord, isMacPlatform, readUiState } from '@main/features/command/shortcuts'
import { validateEmail } from '@shared-ui/utils/string'
import { useMacroStore } from '@main/stores/macro'
import api from '@main/api'
import { isSendChord, shouldLeaveEditorOnEscape } from '@main/components/editor/editorKeys'
import {
  createLatestConversationSuggestionFetcher,
  getConversationSuggestions as fetchConversationSuggestions
} from '@main/components/editor/conversationReference'

const MENTION_LIMIT = 10
const MENTION_DEBOUNCE_MS = 250

const messageType = defineModel('messageType', { default: 'reply' })
const to = defineModel('to', { default: '' })
const cc = defineModel('cc', { default: '' })
const bcc = defineModel('bcc', { default: '' })
const sendFrom = defineModel('sendFrom', { default: '' })
const showCc = defineModel('showCc', { default: false })
const showBcc = defineModel('showBcc', { default: false })
const emailErrors = defineModel('emailErrors', { default: () => [] })
const htmlContent = defineModel('htmlContent', { default: '' })
const textContent = defineModel('textContent', { default: '' })
const mentions = defineModel('mentions', { default: () => [] })
const macroStore = useMacroStore()

// Get suggestions for the mention dropdown
const fetchSuggestions = async (query) => {
  // Mentions run their own query so typing here never disturbs the shared agent and team pickers.
  const [agentsResponse, teamsResponse] = await Promise.all([
    api.getUsersCompact({ q: query, page_size: MENTION_LIMIT, type: 'agent', enabled: true }),
    api.getTeamsCompact({ q: query, page_size: MENTION_LIMIT })
  ])

  const users = (agentsResponse?.data?.data || [])
    .map((u) => ({
      id: u.id,
      type: 'agent',
      label: `${u.first_name} ${u.last_name}`.trim(),
      avatar_url: u.avatar_url
    }))

  const teams = (teamsResponse?.data?.data || []).map((t) => ({
    id: t.id,
    type: 'team',
    label: t.name,
    emoji: t.emoji
  }))

  return [...users, ...teams].slice(0, MENTION_LIMIT)
}

const debouncedFetchSuggestions = useDebounceFn(fetchSuggestions, MENTION_DEBOUNCE_MS)

const getSuggestions = async (query) => {
  if (messageType.value !== 'private_note') return []
  return (await debouncedFetchSuggestions(query)) || []
}

const debouncedFetchConversationSuggestions = useDebounceFn(fetchConversationSuggestions, MENTION_DEBOUNCE_MS)
const fetchLatestConversationSuggestions = createLatestConversationSuggestionFetcher(
  debouncedFetchConversationSuggestions
)

const getConversationSuggestions = async (query) => {
  if (messageType.value !== 'private_note') return []
  const messageTypeAtRequest = messageType.value
  const suggestions = (await fetchLatestConversationSuggestions(query)) || []
  return messageType.value === messageTypeAtRequest ? suggestions : []
}

// Handle mentions changed from editor
const handleMentionsChanged = (newMentions) => {
  mentions.value = newMentions
}

const toggleMessageType = () => {
  if (props.isGenerating || !props.canSendReply || !props.canSendPrivateNote) return
  messageType.value = messageType.value === 'private_note' ? 'reply' : 'private_note'
}

const props = defineProps({
  isFullscreen: {
    type: Boolean,
    default: false
  },
  isSending: {
    type: Boolean,
    required: true
  },
  uploadingFiles: {
    type: Array,
    required: true
  },
  uploadedFiles: {
    type: Array,
    required: false,
    default: () => []
  },
  isDraftLoading: {
    type: Boolean,
    required: false,
    default: false
  },
  isGenerating: {
    type: Boolean,
    default: false
  },
  canSendReply: {
    type: Boolean,
    required: true
  },
  canSendPrivateNote: {
    type: Boolean,
    required: true
  }
})

const emit = defineEmits([
  'toggleFullscreen',
  'minimize',
  'send',
  'sendAndSetStatus',
  'fileUpload',
  'inlineImageUpload',
  'fileDelete',
  'filesDropped',
  'aiGenerationChange',
  'generateReply'
])

const conversationStore = useConversationStore()
const isWhatsAppReply = computed(
  () =>
    conversationStore.current?.inbox_channel === WHATSAPP_CHANNEL &&
    messageType.value !== 'private_note'
)
const isCramped = useIsComposerCramped()
const emitter = useEmitter()
const { t } = useI18n()

// Platform key labels: ⌘↵ / ⌘K on a Mac, Ctrl+Enter / Ctrl+K elsewhere.
const isMac = isMacPlatform()
const keyLabel = (chord) => formatChord(chord, { isMac }).join(isMac ? '' : '+')
const editorHint = computed(() =>
  t('editor.hint.fullKeys', { send: keyLabel('mod+enter'), palette: keyLabel('mod+k') })
)
const recipientId = useId()
const insertContent = ref(null)
const editorRef = ref(null)
const ccInputRef = ref(null)
const bccInputRef = ref(null)
const recipientsExpanded = ref(false)

const syncRecipientsExpanded = () => {
  if (
    props.isFullscreen ||
    showCc.value ||
    showBcc.value ||
    conversationStore.currentFromOptions.length > 1
  ) {
    recipientsExpanded.value = true
  }
}

watch(
  [
    () => props.isFullscreen,
    showCc,
    showBcc,
    () => conversationStore.currentFromOptions.length,
    emailErrors
  ],
  () => {
    if (emailErrors.value.length > 0) recipientsExpanded.value = true
    else syncRecipientsExpanded()
  },
  { immediate: true }
)

watch(
  () => conversationStore.current?.uuid,
  () => {
    recipientsExpanded.value = false
    syncRecipientsExpanded()
  }
)

const expandRecipients = async (field) => {
  recipientsExpanded.value = true
  await showRecipientField(field)
}

const showRecipientField = async (field) => {
  if (field === 'cc') showCc.value = true
  else showBcc.value = true
  await nextTick()
  const input = field === 'cc' ? ccInputRef.value : bccInputRef.value
  input?.$el?.focus()
}

// A hidden field must stay empty, its address would still be sent otherwise.
const hideRecipientField = async (field) => {
  if (field === 'cc') {
    showCc.value = false
    cc.value = ''
  } else {
    showBcc.value = false
    bcc.value = ''
  }
  await nextTick()
  validateEmails()
}

const toggleFullscreen = () => {
  emit('toggleFullscreen')
}

const enableSend = computed(() => {
  const html = htmlContent.value
  return (
    !hasPendingInlineUpload(html) &&
    (textContent.value.trim().length > 0 ||
      hasInlineImage(html) ||
      conversationStore.getMacro('reply')?.actions?.length > 0 ||
      props.uploadedFiles.length > 0) &&
    emailErrors.value.length === 0 &&
    !props.uploadingFiles.length &&
    !props.isDraftLoading
  )
})

/**
 * Validates email addresses in To, CC, and BCC fields.
 * Populates `emailErrors` with invalid emails grouped by field.
 */
const validateEmails = async () => {
  emailErrors.value = []
  await nextTick()

  const fields = ['to', 'cc', 'bcc']
  const values = { to: to.value, cc: cc.value, bcc: bcc.value }

  fields.forEach((field) => {
    const invalid = values[field]
      .split(',')
      .map((e) => e.trim())
      .filter((e) => e && !validateEmail(e))

    if (invalid.length)
      emailErrors.value.push(`${t('replyBox.invalidEmailsIn')} '${field}': ${invalid.join(', ')}`)
  })
}

const validateBeforeSend = async () => {
  await validateEmails()
  if (emailErrors.value.length > 0) {
    emitter.emit(EMITTER_EVENTS.SHOW_TOAST, {
      variant: 'destructive',
      description: t('globals.messages.correctEmailErrors')
    })
    return false
  }
  return true
}

/**
 * Send the reply or private note
 */
const handleSend = async () => {
  if (!(await validateBeforeSend())) return
  emit('send')
}

/**
 * Cmd+Enter / Ctrl+Enter sends from any field of the reply box (To, CC, BCC, subject).
 * The editor handles the chord itself, so its events are skipped here.
 * Esc in the editor blurs it (single-key shortcuts work again) unless a popup or dialog used it.
 * An Esc that closed a mention/reference popup never gets here: the popup stops its propagation.
 */
const handleRootKeydown = (event) => {
  if (shouldLeaveEditorOnEscape(event, readUiState(event))) {
    event.target.closest('.ProseMirror').blur()
    return
  }
  if (event.defaultPrevented || !isSendChord(event)) return
  if (event.target?.closest?.('.ProseMirror')) return
  event.preventDefault()
  handleKeyboardSend()
}

/**
 * Send from the keyboard. Same rules as the Send button: nothing goes out while a send is in
 * flight, or when the button would be disabled (empty reply, upload in progress, draft loading).
 */
const handleKeyboardSend = async () => {
  if (props.isSending) return
  if (!(await validateBeforeSend())) return
  if (!enableSend.value) return
  emit('send')
}

/**
 * Send the reply or private note and set conversation status
 */
const handleSendAndSetStatus = async (status) => {
  if (!(await validateBeforeSend())) return
  emit('sendAndSetStatus', status)
}

const handleFileUpload = (event) => {
  emit('fileUpload', event)
}

const handleFilesDropped = (files) => {
  emit('filesDropped', files)
}

const handleOnFileDelete = (uuid) => {
  emit('fileDelete', uuid)
}

const handleEmojiSelect = (emoji) => {
  insertContent.value = undefined
  // Force reactivity so the user can select the same emoji multiple times
  nextTick(() => (insertContent.value = emoji))
}

// Watch and update macro view based on message type this filters our macros.
watch(
  messageType,
  (newType) => {
    if (newType === 'reply') {
      macroStore.setCurrentView('replying')
    } else if (newType === 'private_note') {
      macroStore.setCurrentView('adding_private_note')
    }
  },
  { immediate: true }
)

watch(
  [messageType, () => props.isDraftLoading, () => conversationStore.current?.uuid],
  async () => {
    await nextTick()
    if (props.isDraftLoading || document.activeElement?.matches('input, textarea')) return
    editorRef.value?.focus()
  },
  { immediate: true, flush: 'post' }
)

// Expose focus method for parent components
const focus = () => {
  editorRef.value?.focus()
}
defineExpose({ focus })
</script>
