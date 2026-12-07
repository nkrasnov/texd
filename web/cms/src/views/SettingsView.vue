<template>
  <div class="page">
    <div class="bar"><h2>Settings</h2></div>
    <form @submit.prevent="save">
      <label class="block">Site title <input v-model="siteTitle" /></label>
      <label class="block">Site description <input v-model="siteDescription" /></label>
      <button class="primary" type="submit">Save</button>
      <p v-if="saved" class="ok">Saved</p>
      <p v-if="error" class="error">{{ error }}</p>
    </form>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../api'

const siteTitle = ref('')
const siteDescription = ref('')
const saved = ref(false)
const error = ref('')

onMounted(async () => {
  const s = await api('/api/settings')
  siteTitle.value = s.site_title
  siteDescription.value = s.site_description
})
async function save() {
  saved.value = false
  error.value = ''
  try {
    await api('/api/settings', {
      method: 'PUT',
      body: JSON.stringify({ site_title: siteTitle.value, site_description: siteDescription.value }),
    })
    saved.value = true
  } catch (e: any) {
    error.value = e.message
  }
}
</script>
