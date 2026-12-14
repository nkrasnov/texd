import { api } from '../api.js'
import { escapeHtml } from '../util.js'
import { slugify } from '../slug.js'
import { createEditor, createSimpleEditor } from '../components/editor.js'

export async function renderArticleEditor(container, params) {
  const id = params.id || ''

  container.innerHTML = `
    <div class="page">
      <div class="bar">
        <a href="#/articles">← Back</a>
        <div style="display: flex; gap: 0.5rem">
          <button id="save-draft-btn">Save draft</button>
          <button id="publish-btn" class="primary">Publish</button>
        </div>
      </div>
      <input id="title-input" placeholder="Title" class="title-input" />
      <div class="row">
        <input id="slug-input" placeholder="slug" />
        <select id="category-select"><option value="">No category</option></select>
      </div>
      <div class="tags" id="tags-box"></div>
      <div class="field">
        <span class="field-label">Preview (summary shown on the article list)</span>
        <div id="preview-editor-host" class="preview-editor"></div>
      </div>
      <div class="field">
        <span class="field-label">Content</span>
        <div id="editor-host"></div>
      </div>
      <p class="error" id="editor-error" style="display:none"></p>
    </div>`

  const title = container.querySelector('#title-input')
  const slug = container.querySelector('#slug-input')
  const category = container.querySelector('#category-select')
  const tagsBox = container.querySelector('#tags-box')
  const editorHost = container.querySelector('#editor-host')
  const previewHost = container.querySelector('#preview-editor-host')
  const err = container.querySelector('#editor-error')
  const publishBtn = container.querySelector('#publish-btn')

  let status = 'draft'
  let slugTouched = false
  let body = ''
  let preview = ''

  const [categories, tags] = await Promise.all([api('/api/categories'), api('/api/tags')])

  category.innerHTML =
    '<option value="">No category</option>' +
    categories.map((c) => `<option value="${c.id}">${escapeHtml(c.name)}</option>`).join('')

  tagsBox.innerHTML = tags
    .map((t) => `<label><input type="checkbox" value="${t.id}" /> ${escapeHtml(t.name)}</label>`)
    .join('')

  if (id) {
    const a = await api('/api/articles/' + id)
    title.value = a.title
    slug.value = a.slug
    slugTouched = true
    body = a.body_markdown
    preview = a.preview_markdown || ''
    status = a.status
    category.value = a.category_id ?? ''
    const tagIds = (a.tags || []).map((t) => t.id)
    tagsBox.querySelectorAll('input').forEach((cb) => {
      cb.checked = tagIds.includes(Number(cb.value))
    })
  }

  function updatePublishButton() {
    if (status === 'published') {
      publishBtn.textContent = 'Unpublish'
      publishBtn.classList.remove('primary')
    } else {
      publishBtn.textContent = 'Publish'
      publishBtn.classList.add('primary')
    }
  }

  title.addEventListener('input', () => {
    if (!slugTouched) slug.value = slugify(title.value)
  })
  slug.addEventListener('input', () => {
    slugTouched = true
  })

  async function save(s) {
    err.style.display = 'none'
    const checked = [...tagsBox.querySelectorAll('input:checked')].map((cb) => Number(cb.value))
    const payload = {
      slug: slug.value,
      title: title.value,
      body_markdown: body,
      preview_markdown: preview,
      status: s,
      category_id: category.value ? Number(category.value) : null,
      tag_ids: checked,
    }
    try {
      if (id) {
        await api('/api/articles/' + id, { method: 'PUT', body: JSON.stringify(payload) })
      } else {
        await api('/api/articles', { method: 'POST', body: JSON.stringify(payload) })
      }
      location.hash = '#/articles'
    } catch (e) {
      err.textContent = e.message
      err.style.display = 'block'
    }
  }

  const editor = createEditor(editorHost, body, (md) => {
    body = md
  })
  const previewEditor = createSimpleEditor(previewHost, preview, (md) => {
    preview = md
  })

  container.querySelector('#save-draft-btn').addEventListener('click', () => save('draft'))
  publishBtn.addEventListener('click', () => save(status === 'published' ? 'draft' : 'published'))

  updatePublishButton()

  return () => {
    editor.destroy()
    previewEditor.destroy()
  }
}
