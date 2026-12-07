<template>
  <div class="page">
    <div class="bar"><h2>Profile</h2></div>

    <div class="section">
      <h3>Change password</h3>
      <form @submit.prevent="savePassword">
        <label class="block"><span>Current password</span><input type="password" v-model="current" /></label>
        <label class="block"><span>New password</span><input type="password" v-model="next" /></label>
        <button class="primary" type="submit">Change password</button>
        <p v-if="pwSaved" class="ok">Password changed</p>
        <p v-if="pwError" class="error">{{ pwError }}</p>
      </form>
    </div>

    <div class="section">
      <h3>About me</h3>
      <form @submit.prevent="saveAbout">
        <label class="block"><span>About text (Markdown)</span><textarea v-model="aboutMarkdown" rows="6"></textarea></label>
        <label class="block"><span>Email</span><input v-model="contactEmail" placeholder="you@example.com" /></label>
        <label class="block"><span>GitHub</span><input v-model="contactGithub" placeholder="username or https://…" /></label>
        <label class="block"><span>Twitter / X</span><input v-model="contactTwitter" placeholder="username or https://…" /></label>
        <label class="block"><span>LinkedIn</span><input v-model="contactLinkedin" placeholder="username or https://…" /></label>
        <label class="block"><span>Website</span><input v-model="contactWebsite" placeholder="https://…" /></label>
        <button class="primary" type="submit">Save about</button>
        <p v-if="aboutSaved" class="ok">Saved</p>
        <p v-if="aboutError" class="error">{{ aboutError }}</p>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../api'

const current = ref('')
const next = ref('')
const pwSaved = ref(false)
const pwError = ref('')

const aboutMarkdown = ref('')
const contactEmail = ref('')
const contactGithub = ref('')
const contactTwitter = ref('')
const contactLinkedin = ref('')
const contactWebsite = ref('')
const aboutSaved = ref(false)
const aboutError = ref('')

onMounted(async () => {
  const s = await api('/api/settings')
  aboutMarkdown.value = s.about_markdown
  contactEmail.value = s.contact_email
  contactGithub.value = s.contact_github
  contactTwitter.value = s.contact_twitter
  contactLinkedin.value = s.contact_linkedin
  contactWebsite.value = s.contact_website
})

async function savePassword() {
  pwSaved.value = false
  pwError.value = ''
  try {
    await api('/api/me/password', {
      method: 'PUT',
      body: JSON.stringify({ current_password: current.value, new_password: next.value }),
    })
    current.value = ''
    next.value = ''
    pwSaved.value = true
  } catch (e: any) {
    pwError.value = e.message
  }
}

async function saveAbout() {
  aboutSaved.value = false
  aboutError.value = ''
  try {
    await api('/api/settings', {
      method: 'PUT',
      body: JSON.stringify({
        about_markdown: aboutMarkdown.value,
        contact_email: contactEmail.value,
        contact_github: contactGithub.value,
        contact_twitter: contactTwitter.value,
        contact_linkedin: contactLinkedin.value,
        contact_website: contactWebsite.value,
      }),
    })
    aboutSaved.value = true
  } catch (e: any) {
    aboutError.value = e.message
  }
}
</script>
