<template>
  <!-- 主动公告需要明确确认，预览只关闭面板。滚动锁由共享弹窗按层级维护。 -->
  <BaseDialog
    :show="!!displayedAnnouncement"
    :title="displayedAnnouncement?.title || t('announcements.title')"
    :show-close-button="false"
    :close-on-escape="false"
    :z-index="120"
    width="wide"
  >
    <template v-if="displayedAnnouncement">
      <div class="mb-5 flex flex-wrap items-center gap-3 text-xs text-gray-500 dark:text-dark-400">
        <time :datetime="displayedAnnouncement.created_at">{{ formatRelativeWithDateTime(displayedAnnouncement.created_at) }}</time>
        <span v-if="!preview" class="font-medium text-primary-600 dark:text-primary-400">
          {{ t('announcements.unread') }}
        </span>
      </div>
      <div
        class="markdown-body prose prose-sm max-w-none dark:prose-invert"
        v-html="renderedContent"
      ></div>
    </template>
    <template #footer>
      <button
        type="button"
        data-testid="announcement-popup-dismiss"
        class="btn btn-primary"
        @click="handleDismiss"
      >
        {{ preview ? t('common.close') : t('announcements.markRead') }}
      </button>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { useI18n } from 'vue-i18n'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import { useAnnouncementStore } from '@/stores/announcements'
import { formatRelativeWithDateTime } from '@/utils/format'
import type { Announcement, UserAnnouncement } from '@/types'
import '@/styles/announcement-markdown.css'

type PreviewAnnouncement = Pick<Announcement | UserAnnouncement, 'title' | 'content' | 'created_at'>

const props = withDefaults(defineProps<{
  announcement?: PreviewAnnouncement | null
  preview?: boolean
}>(), {
  announcement: null,
  preview: false,
})

const emit = defineEmits<{
  close: []
}>()

const { t } = useI18n()
const announcementStore = useAnnouncementStore()
const displayedAnnouncement = computed(() => (
  props.preview ? props.announcement : announcementStore.currentPopup
))

marked.setOptions({
  breaks: true,
  gfm: true,
})

const renderedContent = computed(() => {
  const content = displayedAnnouncement.value?.content
  if (!content) return ''
  const html = marked.parse(content) as string
  return DOMPurify.sanitize(html)
})

function handleDismiss() {
  if (props.preview) {
    emit('close')
    return
  }
  announcementStore.dismissPopup()
}
</script>
