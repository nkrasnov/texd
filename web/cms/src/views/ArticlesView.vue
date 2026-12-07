<template>
  <div class="page">
    <div class="bar">
      <h2>Articles</h2>
      <router-link class="btn" to="/articles/new">New article</router-link>
    </div>
    <select v-model="status" style="width: 12rem">
      <option value="">All</option>
      <option value="draft">Draft</option>
      <option value="published">Published</option>
    </select>
    <ul class="list">
      <li v-for="a in articles" :key="a.id">
        <router-link :to="'/articles/' + a.id">{{ a.title }}</router-link>
        <span class="badge" :class="a.status">{{ a.status }}</span>
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { api } from '../api'

const articles = ref<any[]>([])
const status = ref('')

async function load() {
  const q = status.value ? `?status=${status.value}` : ''
  articles.value = await api('/api/articles' + q)
}
onMounted(load)
watch(status, load)
</script>
