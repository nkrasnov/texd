<template>
  <form class="card" @submit.prevent="submit">
    <h1>texd</h1>
    <input v-model="u" placeholder="Username" autocomplete="username" />
    <input v-model="p" type="password" placeholder="Password" autocomplete="current-password" />
    <button class="primary" type="submit" :disabled="loading">Sign in</button>
    <p v-if="error" class="error">{{ error }}</p>
  </form>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { login } from '../api'

const u = ref('admin')
const p = ref('')
const error = ref('')
const loading = ref(false)
const router = useRouter()

async function submit() {
  loading.value = true
  error.value = ''
  try {
    await login(u.value, p.value)
    router.push('/articles')
  } catch (e: any) {
    error.value = e.message || 'Login failed'
  } finally {
    loading.value = false
  }
}
</script>
