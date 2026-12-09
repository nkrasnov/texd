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

const NAV = [
  ['/articles', 'Articles'],
  ['/categories', 'Categories'],
  ['/tags', 'Tags'],
  ['/visitors', 'Visitors'],
  ['/settings', 'Settings'],
  ['/profile', 'Profile'],
]

function path() {
  const h = location.hash.replace(/^#/, '')
  return h === '' || h === '/' ? '/articles' : h
}

function renderShell(current) {
  if (getUsername()) {
    const links = NAV.map(
      ([href, label]) =>
        `<a href="#${href}"${href === current ? ' class="router-link-active"' : ''}>${label}</a>`,
    ).join('')
    app.innerHTML = `
      <div class="layout">
        <aside>
          <div class="brand">texd</div>
          <nav>${links}</nav>
          <button class="logout" id="logout-btn">Sign out</button>
        </aside>
        <main class="content" id="content"></main>
      </div>`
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
