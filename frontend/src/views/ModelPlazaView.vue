<template>
  <!-- 首页与控制台共用独立广场页面，不再根据入口切换后台侧栏布局。 -->
  <div class="min-h-screen bg-[var(--wn-paper)]">
    <PublicHeader />
    <main class="wn-wrap pb-16 pt-8 lg:pt-12">
      <ModelPlazaContent :response="data" :loading="loading" :error="loadFailed" @retry="loadModelPlaza" />
    </main>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import PublicHeader from '@/components/home/PublicHeader.vue'
import ModelPlazaContent from '@/components/modelPlaza/ModelPlazaContent.vue'
import { getModelPlaza, type ModelPlazaResponse } from '@/api/modelPlaza'

const data = ref<ModelPlazaResponse | null>(null)
const loading = ref(true)
const loadFailed = ref(false)

async function loadModelPlaza() {
  loading.value = true
  loadFailed.value = false

  try {
    data.value = await getModelPlaza()
  } catch {
    loadFailed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(loadModelPlaza)
</script>
