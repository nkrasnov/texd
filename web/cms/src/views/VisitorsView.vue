<template>
  <div class="page">
    <div class="bar"><h2>Visitors</h2></div>
    <form class="inline" @submit.prevent="load">
      <input v-model="ip" placeholder="Filter by IP" />
      <input type="date" v-model="date" />
      <button class="primary" type="submit">Filter</button>
      <button type="button" @click="reset">Clear</button>
    </form>
    <div class="visits-wrap">
      <table class="visits">
        <thead>
          <tr><th>#</th><th>IP</th><th>Page</th><th>Referrer</th><th>User Agent</th><th>Timestamp</th></tr>
        </thead>
        <tbody>
          <tr v-for="v in visits" :key="v.id">
            <td>{{ v.id }}</td>
            <td class="mono">{{ v.ip }}</td>
            <td class="mono">{{ v.path }}</td>
            <td class="mono">{{ v.referrer || '—' }}</td>
            <td class="mono">{{ v.user_agent || '—' }}</td>
            <td>{{ fmt(v.created_at) }}</td>
          </tr>
          <tr v-if="!visits || !visits.length"><td colspan="6" class="empty">No visits recorded.</td></tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../api'

const visits = ref<any[]>([])
const ip = ref('')
const date = ref('')

async function load() {
  const params = new URLSearchParams()
  if (ip.value) params.set('ip', ip.value)
  if (date.value) params.set('date', date.value)
  const qs = params.toString()
  visits.value = await api('/api/visits' + (qs ? '?' + qs : ''))
}

function reset() {
  ip.value = ''
  date.value = ''
  load()
}

function fmt(iso: string) {
  return new Date(iso).toLocaleString()
}

onMounted(load)
</script>
