import { api } from '../api.js'

export async function renderProfile(container) {
  container.innerHTML = `
    <div class="page">
      <div class="bar"><h2>Profile</h2></div>

      <div class="section">
        <h3>Change password</h3>
        <form id="password-form">
          <label class="block"><span>Current password</span><input type="password" id="current-password" /></label>
          <label class="block"><span>New password</span><input type="password" id="new-password" /></label>
          <button class="primary" type="submit">Change password</button>
          <p class="ok" id="pw-saved" style="display:none">Password changed</p>
          <p class="error" id="pw-error" style="display:none"></p>
        </form>
      </div>

      <div class="section">
        <h3>About me</h3>
        <form id="about-form">
          <label class="block"><span>About text (Markdown)</span><textarea id="about-markdown" rows="6"></textarea></label>
          <label class="block"><span>Email</span><input id="contact-email" placeholder="you@example.com" /></label>
          <label class="block"><span>GitHub</span><input id="contact-github" placeholder="username or https://…" /></label>
          <label class="block"><span>Twitter / X</span><input id="contact-twitter" placeholder="username or https://…" /></label>
          <label class="block"><span>LinkedIn</span><input id="contact-linkedin" placeholder="username or https://…" /></label>
          <label class="block"><span>Website</span><input id="contact-website" placeholder="https://…" /></label>
          <button class="primary" type="submit">Save about</button>
          <p class="ok" id="about-saved" style="display:none">Saved</p>
          <p class="error" id="about-error" style="display:none"></p>
        </form>
      </div>
    </div>`

  const current = container.querySelector('#current-password')
  const next = container.querySelector('#new-password')
  const pwSaved = container.querySelector('#pw-saved')
  const pwErr = container.querySelector('#pw-error')

  const aboutMarkdown = container.querySelector('#about-markdown')
  const email = container.querySelector('#contact-email')
  const github = container.querySelector('#contact-github')
  const twitter = container.querySelector('#contact-twitter')
  const linkedin = container.querySelector('#contact-linkedin')
  const website = container.querySelector('#contact-website')
  const aboutSaved = container.querySelector('#about-saved')
  const aboutErr = container.querySelector('#about-error')

  const s = await api('/api/settings')
  aboutMarkdown.value = s.about_markdown
  email.value = s.contact_email
  github.value = s.contact_github
  twitter.value = s.contact_twitter
  linkedin.value = s.contact_linkedin
  website.value = s.contact_website

  container.querySelector('#password-form').addEventListener('submit', async (e) => {
    e.preventDefault()
    pwSaved.style.display = 'none'
    pwErr.style.display = 'none'
    try {
      await api('/api/me/password', {
        method: 'PUT',
        body: JSON.stringify({ current_password: current.value, new_password: next.value }),
      })
      current.value = ''
      next.value = ''
      pwSaved.style.display = 'block'
    } catch (e) {
      pwErr.textContent = e.message
      pwErr.style.display = 'block'
    }
  })

  container.querySelector('#about-form').addEventListener('submit', async (e) => {
    e.preventDefault()
    aboutSaved.style.display = 'none'
    aboutErr.style.display = 'none'
    try {
      await api('/api/settings', {
        method: 'PUT',
        body: JSON.stringify({
          about_markdown: aboutMarkdown.value,
          contact_email: email.value,
          contact_github: github.value,
          contact_twitter: twitter.value,
          contact_linkedin: linkedin.value,
          contact_website: website.value,
        }),
      })
      aboutSaved.style.display = 'block'
    } catch (e) {
      aboutErr.textContent = e.message
      aboutErr.style.display = 'block'
    }
  })
}
