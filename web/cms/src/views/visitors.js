import { api } from '../api.js'
import { escapeHtml } from '../util.js'

export async function renderVisitors(container) {
  container.innerHTML = `
    <div class="page">
      <div class="bar"><h2>Visitors</h2></div>
      <form class="inline" id="visits-form">
        <input id="visits-ip" placeholder="Filter by IP" />
        <input id="visits-date" type="date" />
        <button class="primary" type="submit">Filter</button>
        <button type="button" id="visits-clear">Clear</button>
      </form>
      <div class="visits-wrap">
        <table class="visits">
          <thead>
            <tr><th>#</th><th>IP</th><th>Page</th><th>Referrer</th><th>User Agent</th><th>Timestamp</th></tr>
          </thead>
          <tbody id="visits-body"></tbody>
        </table>
      </div>
    </div>`

  const ip = container.querySelector('#visits-ip')
  const date = container.querySelector('#visits-date')
  const tbody = container.querySelector('#visits-body')

  function fmt(iso) {
    return new Date(iso).toLocaleString()
  }

  async function load() {
    const params = new URLSearchParams()
    if (ip.value) params.set('ip', ip.value)
    if (date.value) params.set('date', date.value)
    const qs = params.toString()
    const visits = (await api('/api/visits' + (qs ? '?' + qs : ''))) || []
    if (visits.length) {
      tbody.innerHTML = visits
        .map(
          (v) =>
            `<tr><td>${v.id}</td><td class="mono">${escapeHtml(v.ip)}</td><td class="mono">${escapeHtml(v.path)}</td><td class="mono">${escapeHtml(v.referrer || '—')}</td><td class="mono">${escapeHtml(v.user_agent || '—')}</td><td>${fmt(v.created_at)}</td></tr>`,
        )
        .join('')
    } else {
      tbody.innerHTML = '<tr><td colspan="6" class="empty">No visits recorded.</td></tr>'
    }
  }

  container.querySelector('#visits-form').addEventListener('submit', (e) => {
    e.preventDefault()
    load()
  })
  container.querySelector('#visits-clear').addEventListener('click', () => {
    ip.value = ''
    date.value = ''
    load()
  })

  await load()
}
