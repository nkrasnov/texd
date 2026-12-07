<template>
  <div class="page">
    <div class="bar"><h2>Tags</h2></div>
    <form class="inline" @submit.prevent="add">
      <input v-model="name" placeholder="Name" />
      <input v-model="slug" placeholder="slug (optional)" />
      <button class="primary" type="submit">Add</button>
    </form>
    <ul class="list">
      <li v-for="t in items" :key="t.id">
        <span>{{ t.name }} <code>/tag/{{ t.slug }}</code></span>
        <button @click="remove(t)">Delete</button>
      </li>
    </ul>
    <p v-if="error" class="error">{{ error }}</p>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../api'
import { slugify } from '../slug'

const items = ref<any[]>([])
const name = ref('')
const slug = ref('')
const error = ref('')

async function load() {
  items.value = await api('/api/tags')
}
async function add() {
  error.value = ''
  try {
    await api('/api/tags', {
      method: 'POST',
      body: JSON.stringify({ name: name.value, slug: slug.value || slugify(name.value) }),
    })
    name.value = ''
    slug.value = ''
    load()
  } catch (e: any) {
    error.value = e.message
  }
}
async function remove(t: any) {
  if (confirm(`Delete "${t.name}"?`)) {
    await api('/api/tags/' + t.id, { method: 'DELETE' })
    load()
  }
}
onMounted(load)
</script>
