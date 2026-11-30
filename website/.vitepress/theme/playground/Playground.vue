<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue'
import { withBase } from 'vitepress'

// The examples of the repository, by file name without .pun.
const sources = import.meta.glob('../../../../examples/*.pun', { query: '?raw', import: 'default', eager: true })
const examples: Record<string, string> = {}
for (const [path, src] of Object.entries(sources)) {
  const name = path.split('/').pop()!.replace('.pun', '')
  if (name !== 'server') examples[name] = src as string // a server can't listen in a browser
}

const example = ref('fibonacci')
const source = ref(examples[example.value])
const output = ref<{ kind: string; text: string }[]>([])
const status = ref('')
const running = ref(false)
let worker: Worker | undefined

function choose() {
  source.value = examples[example.value]
  output.value = []
  status.value = ''
}

function append(kind: string, text: string) {
  const last = output.value[output.value.length - 1]
  if (last && last.kind === kind) last.text += text
  else output.value.push({ kind, text })
}

function stop() {
  worker?.terminate()
  worker = undefined
  running.value = false
  status.value = 'Stopped.'
}

function run() {
  if (running.value) return stop()
  worker ??= new Worker(new URL('./worker.js', import.meta.url))
  worker.onmessage = ({ data }) => {
    if (data.kind === 'status') status.value = data.text
    else if (data.kind === 'done') {
      running.value = false
      status.value = data.text
    } else append(data.kind, data.text)
  }
  output.value = []
  running.value = true
  status.value = 'Loading…'
  worker.postMessage({ base: location.origin + withBase('/playground/'), source: source.value })
}

// Tab indents, as Pun blocks are indentation-based; Ctrl/Cmd+Enter runs.
function keydown(e: KeyboardEvent) {
  if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) {
    e.preventDefault()
    run()
  } else if (e.key === 'Tab' && !e.shiftKey) {
    e.preventDefault()
    document.execCommand('insertText', false, '    ')
  }
}

onBeforeUnmount(() => worker?.terminate())
</script>

<template>
  <div class="playground">
    <div class="bar">
      <label>
        Example
        <select v-model="example" @change="choose">
          <option v-for="(_, name) in examples" :key="name" :value="name">{{ name }}</option>
        </select>
      </label>
      <span class="status" aria-live="polite">{{ status }}</span>
      <button class="run" @click="run">{{ running ? 'Stop' : 'Run' }}</button>
    </div>
    <textarea
      v-model="source"
      class="editor"
      spellcheck="false"
      autocapitalize="off"
      aria-label="Pun source"
      @keydown="keydown"
    />
    <pre class="output" aria-label="Output"><span
      v-for="(chunk, i) in output"
      :key="i"
      :class="chunk.kind"
    >{{ chunk.text }}</span><span v-if="!output.length" class="hint">Press Run, or Ctrl+Enter, to compile and run the program in your browser.</span></pre>
  </div>
</template>

<style scoped>
.playground {
  display: grid;
  gap: 12px;
  margin-top: 24px;
}
.bar {
  display: flex;
  align-items: center;
  gap: 16px;
  flex-wrap: wrap;
  font-size: 14px;
  color: var(--vp-c-text-2);
}
select {
  margin-left: 8px;
  padding: 4px 8px;
  border: 1px solid var(--pun-line-strong);
  border-radius: 6px;
  color: var(--vp-c-text-1);
  background: var(--vp-c-bg);
}
.status {
  flex: 1;
}
.run {
  padding: 6px 22px;
  border-radius: 20px;
  font-weight: 600;
  color: #fff;
  background: var(--vp-button-brand-bg);
}
.run:hover {
  background: var(--vp-button-brand-hover-bg);
}
.editor,
.output {
  width: 100%;
  margin: 0;
  padding: 16px 20px;
  border-radius: 12px;
  font-family: var(--vp-font-family-mono);
  font-size: 14px;
  line-height: 1.6;
  tab-size: 4;
}
.editor {
  min-height: 420px;
  resize: vertical;
  color: var(--vp-code-block-color);
  background: var(--vp-code-block-bg);
  white-space: pre;
}
.output {
  min-height: 140px;
  max-height: 420px;
  overflow: auto;
  white-space: pre-wrap;
  color: var(--vp-c-text-1);
  background: var(--vp-c-bg-soft);
  border: 1px solid var(--pun-line);
}
.stderr {
  color: #c4321a;
}
.hint {
  color: var(--vp-c-text-3);
}
</style>
