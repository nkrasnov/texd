<template>
  <div v-if="username" class="layout">
    <aside>
      <div class="brand">texd</div>
      <nav>
        <router-link to="/articles">Articles</router-link>
        <router-link to="/categories">Categories</router-link>
        <router-link to="/tags">Tags</router-link>
        <router-link to="/visitors">Visitors</router-link>
        <router-link to="/settings">Settings</router-link>
        <router-link to="/profile">Profile</router-link>
      </nav>
      <button class="logout" @click="doLogout">Sign out</button>
    </aside>
    <main class="content"><router-view /></main>
  </div>
  <div v-else class="bare"><router-view /></div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { username } from './store'
import { bootstrap, logout } from './api'

onMounted(bootstrap)

async function doLogout() {
  await logout()
}
</script>
