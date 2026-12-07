<template>
  <div class="editor">
    <div class="editor-pane"><div ref="cmHost"></div></div>
    <div class="editor-pane preview" v-html="html"></div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref, watch } from 'vue'
import { EditorView, basicSetup } from 'codemirror'
import { markdown, markdownLanguage } from '@codemirror/lang-markdown'
import { marked } from 'marked'
import hljs from 'highlight.js'
import 'highlight.js/styles/github.css'

const props = defineProps<{ modelValue: string }>()
const emit = defineEmits<{ (e: 'update:modelValue', value: string): void }>()

const cmHost = ref<HTMLElement>()
const html = ref('')
let view: EditorView | null = null

function render(md: string) {
  const el = document.createElement('div')
  el.innerHTML = marked.parse(md) as string
  el.querySelectorAll('pre code').forEach((b) => hljs.highlightElement(b as HTMLElement))
  html.value = el.innerHTML
}

onMounted(() => {
  view = new EditorView({
    parent: cmHost.value,
    doc: props.modelValue,
    extensions: [
      basicSetup,
      markdown({ base: markdownLanguage }),
      EditorView.updateListener.of((u) => {
        if (u.docChanged) emit('update:modelValue', u.state.doc.toString())
      }),
    ],
  })
  render(props.modelValue)
})

watch(
  () => props.modelValue,
  (val) => {
    render(val)
    if (view && val !== view.state.doc.toString()) {
      view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: val } })
    }
  },
)

onBeforeUnmount(() => view?.destroy())
</script>
