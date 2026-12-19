import { api } from '../api.js'

export async function renderSettings(container) {
  container.innerHTML = `
    <div class="page">
      <div class="bar"><h2>Settings</h2></div>
      <form id="settings-form">
        <label class="block">Site title <input id="site-title" /></label>
        <label class="block">Site description <input id="site-desc" /></label>
        <label class="check"><input type="checkbox" id="subs-enabled" /> Enable email subscriptions</label>
        <button class="primary" type="submit">Save</button>
        <p class="ok" id="settings-saved" style="display:none">Saved</p>
        <p class="error" id="settings-error" style="display:none"></p>
      </form>
    </div>`

  const title = container.querySelector('#site-title')
  const desc = container.querySelector('#site-desc')
  const subsEnabled = container.querySelector('#subs-enabled')
  const saved = container.querySelector('#settings-saved')
  const err = container.querySelector('#settings-error')

  const s = await api('/api/settings')
  title.value = s.site_title
  desc.value = s.site_description
  subsEnabled.checked = !!s.subscriptions_enabled

  container.querySelector('#settings-form').addEventListener('submit', async (e) => {
    e.preventDefault()
    saved.style.display = 'none'
    err.style.display = 'none'
    try {
      await api('/api/settings', {
        method: 'PUT',
        body: JSON.stringify({ site_title: title.value, site_description: desc.value, subscriptions_enabled: subsEnabled.checked }),
      })
      saved.style.display = 'block'
    } catch (e) {
      err.textContent = e.message
      err.style.display = 'block'
    }
  })
}
