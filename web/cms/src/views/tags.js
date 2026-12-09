import { api } from '../api.js'
import { escapeHtml } from '../util.js'
import { slugify } from '../slug.js'

export async function renderTags(container) {
  container.innerHTML = `
    <div class="page">
      <div class="bar"><h2>Tags</h2></div>
      <form class="inline" id="tag-form">
        <input id="tag-name" placeholder="Name" />
        <input id="tag-slug" placeholder="slug (optional)" />
        <button class="primary" type="submit">Add</button>
      </form>
      <ul class="list" id="tag-list"></ul>
      <p class="error" id="tag-error" style="display:none"></p>
    </div>`

  const name = container.querySelector('#tag-name')
  const slug = container.querySelector('#tag-slug')
  const list = container.querySelector('#tag-list')
  const err = container.querySelector('#tag-error')

  let items = []

  async function load() {
    items = (await api('/api/tags')) || []
    list.innerHTML = items
      .map(
        (t) =>
          `<li><span>${escapeHtml(t.name)} <code>/tag/${escapeHtml(t.slug)}</code></span><button data-id="${t.id}">Delete</button></li>`,
      )
      .join('')
    list.querySelectorAll('button').forEach((b) => b.addEventListener('click', () => remove(b.dataset.id)))
  }

  async function add() {
    err.style.display = 'none'
    try {
      await api('/api/tags', {
        method: 'POST',
        body: JSON.stringify({ name: name.value, slug: slug.value || slugify(name.value) }),
      })
      name.value = ''
      slug.value = ''
      load()
    } catch (e) {
      err.textContent = e.message
      err.style.display = 'block'
    }
  }

  async function remove(id) {
    const item = items.find((t) => String(t.id) === id)
    if (confirm(`Delete "${item && item.name}"?`)) {
      await api('/api/tags/' + id, { method: 'DELETE' })
      load()
    }
  }

  container.querySelector('#tag-form').addEventListener('submit', (e) => {
    e.preventDefault()
    add()
  })
  await load()
}
