<template>
  <AuthLayout>
    <div class="space-y-5 text-center">
      <h1 class="text-lg font-semibold text-gray-900 dark:text-white">连接无限画布</h1>
      <p v-if="!errorMessage" class="text-sm text-gray-600 dark:text-gray-400">正在验证账号…</p>
      <p v-else role="alert" class="text-sm text-red-600 dark:text-red-400">{{ errorMessage }}</p>
      <button v-if="errorMessage" type="button" class="btn btn-primary" @click="connect">重试</button>
    </div>
  </AuthLayout>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { apiClient } from '@/api/client'
import { AuthLayout } from '@/components/layout'

const route = useRoute()
const errorMessage = ref('')

// 登录回跳保留画布发起的 PKCE 参数，授权码仅由中转站后端签发。
async function connect() {
  const redirectUri = route.query.redirect_uri
  const codeChallenge = route.query.code_challenge
  const state = route.query.state
  if (typeof redirectUri !== 'string' || typeof codeChallenge !== 'string' || typeof state !== 'string') {
    errorMessage.value = '连接参数无效，请返回画布重新登录。'
    return
  }
  errorMessage.value = ''
  try {
    const { data } = await apiClient.post<{ code: string; state: string }>('/auth/canvas/authorize', {
      redirect_uri: redirectUri,
      code_challenge: codeChallenge,
      state
    })
    const callback = new URL(redirectUri)
    callback.searchParams.set('code', data.code)
    callback.searchParams.set('state', data.state)
    window.location.assign(callback.toString())
  } catch {
    errorMessage.value = '账号验证失败，请重试或返回画布。'
  }
}

onMounted(() => void connect())
</script>
