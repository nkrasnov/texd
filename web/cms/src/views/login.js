import { login } from '../api.js'

export async function renderLogin(container) {
  container.innerHTML = `
    <form class="card" id="login-form">
      <h1>texd</h1>
      <input id="login-user" placeholder="Username" autocomplete="username" value="admin" />
      <input id="login-pass" type="password" placeholder="Password" autocomplete="current-password" />
      <button class="primary" type="submit">Sign in</button>
      <p class="error" id="login-error" style="display:none"></p>
    </form>`

  const user = container.querySelector('#login-user')
  const pass = container.querySelector('#login-pass')
  const err = container.querySelector('#login-error')

  container.querySelector('#login-form').addEventListener('submit', async (e) => {
    e.preventDefault()
    err.style.display = 'none'
    try {
      await login(user.value, pass.value)
      location.hash = '#/articles'
    } catch (e) {
      err.textContent = e.message || 'Login failed'
      err.style.display = 'block'
    }
  })
}
