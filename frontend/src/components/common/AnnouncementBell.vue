<template>
  <div>
    <button
      type="button"
      class="btn-ghost btn-icon relative flex h-9 w-9 items-center justify-center"
      :aria-label="t('announcements.title')"
      :title="t('announcements.title')"
      aria-haspopup="dialog"
      @click="openModal"
    >
      <Icon name="bell" size="md" />
      <span v-if="unreadCount" aria-hidden="true" class="absolute right-1.5 top-1.5 h-2 w-2 rounded-full bg-red-500"></span>
    </button>

    <!-- 详情叠在列表之上，仅最上层响应 Esc，关闭后焦点回到原来的公告。 -->
    <BaseDialog
      :show="isModalOpen"
      :title="t('announcements.title')"
      :z-index="100"
      :close-on-escape="!detailModalOpen"
      close-on-click-outside
      @close="closeModal"
    >
      <div v-if="unreadCount" class="mb-2 flex flex-wrap items-center justify-between gap-2">
        <span class="text-sm text-gray-600 dark:text-dark-300">
          <strong class="font-semibold tabular-nums text-primary-600 dark:text-primary-400">{{ unreadCount }}</strong>
          {{ t('announcements.unread') }}
        </span>
        <button type="button" class="btn btn-secondary btn-sm" :disabled="loading" @click="markAllAsRead">
          {{ t('announcements.markAllRead') }}
        </button>
      </div>
      <div v-if="loading" class="flex justify-center py-12" role="status">
        <span class="spinner text-primary-600 dark:text-primary-400"></span>
      </div>
      <ul v-else-if="announcements.length" class="divide-y divide-gray-100 dark:divide-dark-700">
        <li v-for="item in announcements" :key="item.id">
          <button
            type="button"
            class="flex w-full items-center gap-3 rounded-md px-2 py-3 text-left hover:bg-gray-50 dark:hover:bg-dark-700"
            @click="openDetail(item)"
          >
            <span class="min-w-0 flex-1">
              <span class="block truncate text-sm" :class="{ 'font-semibold': !item.read_at }">{{ item.title }}</span>
              <time class="mt-1 block text-xs text-gray-500 dark:text-dark-400" :datetime="item.created_at">
                {{ formatRelativeTime(item.created_at) }}
              </time>
            </span>
            <span v-if="!item.read_at" class="text-xs font-medium text-primary-600 dark:text-primary-400">
              {{ t('announcements.unread') }}
            </span>
            <Icon name="chevronRight" size="sm" class="text-gray-500 dark:text-dark-400" />
          </button>
        </li>
      </ul>
      <div v-else class="empty-state">
        <p class="text-sm font-medium">{{ t('announcements.empty') }}</p>
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ t('announcements.emptyDescription') }}</p>
      </div>
    </BaseDialog>

    <BaseDialog
      :show="detailModalOpen"
      :title="selectedAnnouncement?.title || t('announcements.title')"
      :z-index="110"
      width="wide"
      close-on-click-outside
      @close="closeDetail"
    >
      <template v-if="selectedAnnouncement">
        <div class="mb-5 flex flex-wrap items-center gap-3 text-xs text-gray-500 dark:text-dark-400">
          <time :datetime="selectedAnnouncement.created_at">{{ formatRelativeWithDateTime(selectedAnnouncement.created_at) }}</time>
          <span>{{ selectedAnnouncement.read_at ? t('announcements.read') : t('announcements.unread') }}</span>
        </div>
        <div
          class="markdown-body prose prose-sm max-w-none dark:prose-invert"
          v-html="renderMarkdown(selectedAnnouncement.content)"
        ></div>
      </template>
      <template #footer>
        <div v-if="selectedAnnouncement" class="flex w-full flex-wrap items-center justify-end gap-3">
          <span class="mr-auto text-xs text-gray-500 dark:text-dark-400">
            {{ selectedAnnouncement.read_at ? t('announcements.readStatus') : t('announcements.markReadHint') }}
          </span>
          <button type="button" class="btn btn-secondary" @click="closeDetail">
            {{ t('common.close') }}
          </button>
          <button
            v-if="!selectedAnnouncement.read_at"
            type="button"
            class="btn btn-primary"
            @click="markAsReadAndClose(selectedAnnouncement.id)"
          >
            {{ t('announcements.markRead') }}
          </button>
        </div>
      </template>
    </BaseDialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { storeToRefs } from 'pinia'
import { marked } from 'marked'
import DOMPurify from 'dompurify'
import { useAppStore } from '@/stores/app'
import { useAnnouncementStore } from '@/stores/announcements'
import { formatRelativeTime, formatRelativeWithDateTime } from '@/utils/format'
import type { UserAnnouncement } from '@/types'
import Icon from '@/components/icons/Icon.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import '@/styles/announcement-markdown.css'

const { t } = useI18n()
const appStore = useAppStore()
const announcementStore = useAnnouncementStore()

// Configure marked
marked.setOptions({
  breaks: true,
  gfm: true,
})

// Use store state (storeToRefs for reactivity)
const { announcements, loading } = storeToRefs(announcementStore)
const unreadCount = computed(() => announcementStore.unreadCount)

// Local modal state
const isModalOpen = ref(false)
const detailModalOpen = ref(false)
const selectedAnnouncement = ref<UserAnnouncement | null>(null)

// Methods
function renderMarkdown(content: string): string {
  if (!content) return ''
  const html = marked.parse(content) as string
  return DOMPurify.sanitize(html)
}

function openModal() {
  isModalOpen.value = true
}

function closeModal() {
  isModalOpen.value = false
}

function openDetail(announcement: UserAnnouncement) {
  selectedAnnouncement.value = announcement
  detailModalOpen.value = true
  if (!announcement.read_at) {
    markAsRead(announcement.id)
  }
}

function closeDetail() {
  detailModalOpen.value = false
  selectedAnnouncement.value = null
}

async function markAsRead(id: number) {
  try {
    await announcementStore.markAsRead(id)
  } catch (err: any) {
    appStore.showError(err?.message || t('common.unknownError'))
  }
}

async function markAsReadAndClose(id: number) {
  await markAsRead(id)
  appStore.showSuccess(t('announcements.markedAsRead'))
  closeDetail()
}

async function markAllAsRead() {
  try {
    await announcementStore.markAllAsRead()
    appStore.showSuccess(t('announcements.allMarkedAsRead'))
  } catch (err: any) {
    appStore.showError(err?.message || t('common.unknownError'))
  }
}
</script>
