import './style.css'
import { getUsername } from './store.js'
import { bootstrap, logout } from './api.js'
import { renderLogin } from './views/login.js'
import { renderArticles } from './views/articles.js'
import { renderArticleEditor } from './views/articleEditor.js'
import { renderCategories } from './views/categories.js'
import { renderTags } from './views/tags.js'
import { renderVisitors } from './views/visitors.js'
import { renderSettings } from './views/settings.js'
import { renderProfile } from './views/profile.js'

const app = document.getElementById('app')

function icon(paths) {
  return `<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${paths}</svg>`
}

const ICONS = {
  articles: icon(
    '<path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/>',
  ),
  categories: icon(
    '<path d="M22 19a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h5l2 3h9a2 2 0 0 1 2 2z"/>',
  ),
  tags: icon(
    '<path d="M20.59 13.41l-7.17 7.17a2 2 0 0 1-2.83 0L2 12V2h10l8.59 8.59a2 2 0 0 1 0 2.82z"/><line x1="7" y1="7" x2="7.01" y2="7"/>',
  ),
  visitors: icon(
    '<path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/>',
  ),
  settings: icon(
    '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"/>',
  ),
  profile: icon(
    '<path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/>',
  ),
}

const MENU_ICON = icon(
  '<line x1="3" y1="12" x2="21" y2="12"/><line x1="3" y1="6" x2="21" y2="6"/><line x1="3" y1="18" x2="21" y2="18"/>',
)
const LOGOUT_ICON = icon(
  '<path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><polyline points="16 17 21 12 16 7"/><line x1="21" y1="12" x2="9" y2="12"/>',
)

const NAV = [
  ['/articles', 'Articles', 'articles'],
  ['/categories', 'Categories', 'categories'],
  ['/tags', 'Tags', 'tags'],
  ['/visitors', 'Visitors', 'visitors'],
  ['/settings', 'Settings', 'settings'],
  ['/profile', 'Profile', 'profile'],
]

let collapsed = false
try {
  collapsed = localStorage.getItem('texd-sidebar-collapsed') === '1'
} catch {
  /* ignore */
}

function toggleSidebar() {
  collapsed = !collapsed
  try {
    localStorage.setItem('texd-sidebar-collapsed', collapsed ? '1' : '0')
  } catch {
    /* ignore */
  }
  const layout = app.querySelector('.layout')
  if (layout) layout.classList.toggle('collapsed', collapsed)
}

function path() {
  const h = location.hash.replace(/^#/, '')
  return h === '' || h === '/' ? '/articles' : h
}

function renderShell(current) {
  if (getUsername()) {
    const links = NAV.map(
      ([href, label, key]) =>
        `<a href="#${href}"${href === current ? ' class="router-link-active"' : ''} title="${label}"><span class="icon">${ICONS[key]}</span><span class="label">${label}</span></a>`,
    ).join('')
    app.innerHTML = `
      <div class="layout${collapsed ? ' collapsed' : ''}">
        <aside>
          <div class="brand">
            <span class="brand-text">texd</span>
            <button class="sidebar-toggle" id="sidebar-toggle" title="${collapsed ? 'Expand menu' : 'Collapse menu'}">${MENU_ICON}</button>
          </div>
          <nav>${links}</nav>
          <button class="logout" id="logout-btn" title="Sign out"><span class="icon">${LOGOUT_ICON}</span><span class="label">Sign out</span></button>
        </aside>
        <main class="content" id="content"></main>
      </div>`
    app.querySelector('#sidebar-toggle').addEventListener('click', toggleSidebar)
    app.querySelector('#logout-btn').addEventListener('click', logout)
    return app.querySelector('#content')
  }
  app.innerHTML = `<div class="bare"><div id="content"></div></div>`
  return app.querySelector('#content')
}

const routes = [
  [/^\/login$/, () => ({ render: renderLogin })],
  [/^\/articles$/, () => ({ render: renderArticles })],
  [/^\/articles\/new$/, () => ({ render: renderArticleEditor, params: {} })],
  [/^\/articles\/(\d+)$/, (m) => ({ render: renderArticleEditor, params: { id: m[1] } })],
  [/^\/categories$/, () => ({ render: renderCategories })],
  [/^\/tags$/, () => ({ render: renderTags })],
  [/^\/visitors$/, () => ({ render: renderVisitors })],
  [/^\/settings$/, () => ({ render: renderSettings })],
  [/^\/profile$/, () => ({ render: renderProfile })],
]

let cleanup = null

async function navigate() {
  const p = path()
  if (cleanup) cleanup()
  cleanup = null
  const content = renderShell(p)
  const route = routes.find(([re]) => re.test(p))
  if (!route) {
    content.innerHTML = '<div class="page"><h2>Not found</h2></div>'
    return
  }
  const [re, factory] = route
  const { render, params = {} } = factory(p.match(re))
  cleanup = (await render(content, params)) || null
}

window.addEventListener('hashchange', navigate)

bootstrap().then(() => navigate())
