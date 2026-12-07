<template>
  <div class="page">
    <div class="bar">
      <router-link to="/articles">← Back</router-link>
      <div class="actions">
        <button @click="save('draft')">Save draft</button>
        <button v-if="status !== 'published'" class="primary" @click="save('published')">Publish</button>
        <button v-else @click="save('draft')">Unpublish</button>
      </div>
    </div>

    <input v-model="title" placeholder="Title" class="title-input" />
    <div class="row">
      <input v-model="slug" placeholder="slug" @input="onSlugInput" />
      <select v-model="categoryId">
        <option :value="null">No category</option>
        <option v-for="c in categories" :key="c.id" :value="c.id">{{ c.name }}</option>
      </select>
    </div>
    <div v-if="tags.length" class="tags">
      <label v-for="t in tags" :key="t.id">
        <input type="checkbox" :value="t.id" v-model="tagIds" /> {{ t.name }}
      </label>
    </div>

    <Editor v-model="body" />
    <p v-if="error" class="error">{{ error }}</p>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { api } from '../api'
import { slugify } from '../slug'
import Editor from '../components/Editor.vue'

const route = useRoute()
const router = useRouter()
const id = typeof route.params.id === 'string' ? route.params.id : ''

const title = ref('')
const slug = ref('')
const body = ref('')
const status = ref('draft')
const categoryId = ref<number | null>(null)
const tagIds = ref<number[]>([])
const categories = ref<any[]>([])
const tags = ref<any[]>([])
const error = ref('')
const slugTouched = ref(false)

watch(title, (t) => {
  if (!slugTouched.value) {
    slug.value = slugify(t)
  }
})

function onSlugInput() {
  slugTouched.value = true
}

onMounted(async () => {
  const [cats, ts] = await Promise.all([api('/api/categories'), api('/api/tags')])
  categories.value = cats
  tags.value = ts
  if (id) {
    const a = await api('/api/articles/' + id)
    title.value = a.title
    slug.value = a.slug
    slugTouched.value = true
    body.value = a.body_markdown
    status.value = a.status
    categoryId.value = a.category_id
    tagIds.value = (a.tags || []).map((t: any) => t.id)
  }
})

async function save(s: string) {
  error.value = ''
  const payload = {
    slug: slug.value,
    title: title.value,
    body_markdown: body.value,
    status: s,
    category_id: categoryId.value,
    tag_ids: tagIds.value,
  }
  try {
    if (id) {
      await api('/api/articles/' + id, { method: 'PUT', body: JSON.stringify(payload) })
    } else {
      await api('/api/articles', { method: 'POST', body: JSON.stringify(payload) })
    }
    router.push('/articles')
  } catch (e: any) {
    error.value = e.message
  }
}
</script>
