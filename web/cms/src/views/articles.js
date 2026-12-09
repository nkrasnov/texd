import { api } from '../api.js'
import { escapeHtml } from '../util.js'

export async function renderArticles(container) {
  container.innerHTML = `
    <div class="page">
      <div class="bar">
        <h2>Articles</h2>
        <a class="btn" href="#/articles/new">New article</a>
      </div>
      <select id="status-filter" style="width: 12rem">
        <option value="">All</option>
        <option value="draft">Draft</option>
        <option value="published">Published</option>
      </select>
      <ul class="list" id="articles-list"></ul>
    </div>`

  const select = container.querySelector('#status-filter')
  const list = container.querySelector('#articles-list')

  async function load() {
    const q = select.value ? `?status=${select.value}` : ''
    const articles = (await api('/api/articles' + q)) || []
    list.innerHTML = articles
      .map(
        (a) =>
          `<li><a href="#/articles/${a.id}">${escapeHtml(a.title)}</a><span class="badge ${escapeHtml(a.status)}">${escapeHtml(a.status)}</span></li>`,
      )
      .join('')
  }

  select.addEventListener('change', load)
  await load()
}
