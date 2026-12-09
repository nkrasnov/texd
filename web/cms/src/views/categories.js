import { api } from '../api.js'
import { escapeHtml } from '../util.js'
import { slugify } from '../slug.js'

export async function renderCategories(container) {
  container.innerHTML = `
    <div class="page">
      <div class="bar"><h2>Categories</h2></div>
      <form class="inline" id="cat-form">
        <input id="cat-name" placeholder="Name" />
        <input id="cat-slug" placeholder="slug (optional)" />
        <button class="primary" type="submit">Add</button>
      </form>
      <ul class="list" id="cat-list"></ul>
      <p class="error" id="cat-error" style="display:none"></p>
    </div>`

  const name = container.querySelector('#cat-name')
  const slug = container.querySelector('#cat-slug')
  const list = container.querySelector('#cat-list')
  const err = container.querySelector('#cat-error')

  let items = []

  async function load() {
    items = (await api('/api/categories')) || []
    list.innerHTML = items
      .map(
        (c) =>
          `<li><span>${escapeHtml(c.name)} <code>/category/${escapeHtml(c.slug)}</code></span><button data-id="${c.id}">Delete</button></li>`,
      )
      .join('')
    list.querySelectorAll('button').forEach((b) => b.addEventListener('click', () => remove(b.dataset.id)))
  }

  async function add() {
    err.style.display = 'none'
    try {
      await api('/api/categories', {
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
    const item = items.find((c) => String(c.id) === id)
    if (confirm(`Delete "${item && item.name}"?`)) {
      await api('/api/categories/' + id, { method: 'DELETE' })
      load()
    }
  }

  container.querySelector('#cat-form').addEventListener('submit', (e) => {
    e.preventDefault()
    add()
  })
  await load()
}
