import { EditorView, basicSetup } from 'codemirror'
import { markdown, markdownLanguage } from '@codemirror/lang-markdown'
import { marked } from 'marked'
import hljs from 'highlight.js'
import 'highlight.js/styles/github.css'

export function createEditor(parent, initialValue, onChange) {
  parent.innerHTML = `
    <div class="editor">
      <div class="editor-pane"><div class="cm-host"></div></div>
      <div class="editor-pane preview"></div>
    </div>`

  const cmHost = parent.querySelector('.cm-host')
  const preview = parent.querySelector('.preview')

  function render(md) {
    const tmp = document.createElement('div')
    tmp.innerHTML = marked.parse(md)
    tmp.querySelectorAll('pre code').forEach((b) => hljs.highlightElement(b))
    preview.innerHTML = tmp.innerHTML
  }

  const view = new EditorView({
    parent: cmHost,
    doc: initialValue,
    extensions: [
      basicSetup,
      markdown({ base: markdownLanguage }),
      EditorView.updateListener.of((u) => {
        if (u.docChanged) {
          const md = u.state.doc.toString()
          onChange(md)
          render(md)
        }
      }),
    ],
  })

  render(initialValue)

  return {
    destroy() {
      view.destroy()
    },
  }
}

export function createSimpleEditor(parent, initialValue, onChange) {
  parent.innerHTML = `<div class="cm-host"></div>`
  const host = parent.querySelector('.cm-host')
  const view = new EditorView({
    parent: host,
    doc: initialValue,
    extensions: [
      basicSetup,
      markdown({ base: markdownLanguage }),
      EditorView.updateListener.of((u) => {
        if (u.docChanged) onChange(u.state.doc.toString())
      }),
    ],
  })
  return {
    destroy() {
      view.destroy()
    },
  }
}
