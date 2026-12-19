import { api } from '../api.js'
import { escapeHtml } from '../util.js'

export async function renderVisitors(container) {
  container.innerHTML = `
    <div class="page">
      <div class="bar"><h2>Visitors</h2></div>
      <div class="tabs" id="tabs">
        <button class="tab active" type="button" data-tab="visitors">Visitors</button>
        <button class="tab" type="button" data-tab="subscribers">Subscribers</button>
      </div>

      <div class="tab-panel" id="panel-visitors">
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
      </div>

      <div class="tab-panel" id="panel-subscribers" style="display:none">
        <div class="visits-wrap">
          <table class="visits">
            <thead>
              <tr><th>#</th><th>Email</th><th>Subscribed</th></tr>
            </thead>
            <tbody id="subs-body"></tbody>
          </table>
        </div>
      </div>
    </div>`

  const ip = container.querySelector('#visits-ip')
  const date = container.querySelector('#visits-date')
  const visitsBody = container.querySelector('#visits-body')
  const subsBody = container.querySelector('#subs-body')

  function fmt(iso) {
    return new Date(iso).toLocaleString()
  }

  async function loadVisits() {
    const params = new URLSearchParams()
    if (ip.value) params.set('ip', ip.value)
    if (date.value) params.set('date', date.value)
    const qs = params.toString()
    const visits = (await api('/api/visits' + (qs ? '?' + qs : ''))) || []
    if (visits.length) {
      visitsBody.innerHTML = visits
        .map(
          (v) =>
            `<tr><td>${v.id}</td><td class="mono">${escapeHtml(v.ip)}</td><td class="mono">${escapeHtml(v.path)}</td><td class="mono">${escapeHtml(v.referrer || '—')}</td><td class="mono">${escapeHtml(v.user_agent || '—')}</td><td>${fmt(v.created_at)}</td></tr>`,
        )
        .join('')
    } else {
      visitsBody.innerHTML = '<tr><td colspan="6" class="empty">No visits recorded.</td></tr>'
    }
  }

  async function loadSubscribers() {
    const subs = (await api('/api/subscribers')) || []
    if (subs.length) {
      subsBody.innerHTML = subs
        .map(
          (s) =>
            `<tr><td>${s.id}</td><td class="mono">${escapeHtml(s.email)}</td><td>${fmt(s.created_at)}</td></tr>`,
        )
        .join('')
    } else {
      subsBody.innerHTML = '<tr><td colspan="3" class="empty">No subscribers yet.</td></tr>'
    }
  }

  function showTab(name) {
    container.querySelectorAll('.tab').forEach((b) => b.classList.toggle('active', b.dataset.tab === name))
    container.querySelector('#panel-visitors').style.display = name === 'visitors' ? '' : 'none'
    container.querySelector('#panel-subscribers').style.display = name === 'subscribers' ? '' : 'none'
    if (name === 'subscribers') loadSubscribers()
  }

  container.querySelector('#tabs').addEventListener('click', (e) => {
    const btn = e.target.closest('.tab')
    if (btn) showTab(btn.dataset.tab)
  })

  container.querySelector('#visits-form').addEventListener('submit', (e) => {
    e.preventDefault()
    loadVisits()
  })
  container.querySelector('#visits-clear').addEventListener('click', () => {
    ip.value = ''
    date.value = ''
    loadVisits()
  })

  await loadVisits()
}
