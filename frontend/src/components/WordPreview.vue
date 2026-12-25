<template>
  <div v-loading="loading" class="word-preview">
    <el-alert :closable="false" :type="failed ? 'warning' : 'info'" :title="t(failed ? 'quality.previewFailed' : 'quality.wordHint')" />
    <template v-for="(block, i) in blocks" :key="i">
      <p v-if="typeof block === 'string'">{{ block }}</p>
      <table v-else>
        <tbody><tr v-for="(row, j) in block" :key="j"><td v-for="(cell, k) in row" :key="k">{{ cell }}</td></tr></tbody>
      </table>
    </template>
    <img v-for="url in photos" :key="url" :src="url" loading="lazy" alt="" />
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { memberBytes, memberText, zipMembers } from '../lib/officeZip'

const props = defineProps<{ source: Blob }>()
const { t } = useI18n()
const blocks = ref<(string | string[][])[]>([])
const photos = ref<string[]>([])
const loading = ref(true)
const failed = ref(false)
let disposed = false
onBeforeUnmount(() => {
  disposed = true
  for (const url of photos.value) URL.revokeObjectURL(url)
})

// Render text as Vue text nodes. Never mount document markup or fetch remote relationships.
function xml(raw: string) {
  if (/<!DOCTYPE/i.test(raw)) throw new Error('Unexpected DTD')
  const doc = new DOMParser().parseFromString(raw, 'application/xml')
  if (doc.querySelector('parsererror')) throw new Error('Invalid XML')
  return doc
}
const elements = (node: Element | Document, name: string) => Array.from(node.getElementsByTagNameNS('*', name))
const text = (node: Element) => elements(node, 't').map(t => t.textContent).join('')

onMounted(async () => {
  try {
    const bytes = new Uint8Array(await props.source.arrayBuffer())
    const entries = zipMembers(bytes)
    const doc = xml(await memberText(bytes, entries, 'word/document.xml', 4 << 20) || '')
    const body = elements(doc, 'body')[0]
    for (const node of Array.from(body.children)) {
      if (node.localName === 'tbl') {
        blocks.value.push(elements(node, 'tr').map(row => elements(row, 'tc').map(text)))
      } else if (text(node)) blocks.value.push(text(node))
    }
    const rels = await memberText(bytes, entries, 'word/_rels/document.xml.rels', 512 << 10)
    if (rels) {
      const targets = new Map(elements(xml(rels), 'Relationship').map(r => [r.getAttribute('Id'), r.getAttribute('Target')]))
      const seen = new Set<string>()
      let remaining = 64 << 20
      for (const image of elements(body, 'blip')) {
        const id = Array.from(image.attributes).find(a => a.localName === 'embed')?.value
        const target = id && targets.get(id)
        if (!target || !/^media\/[^/]+\.(png|jpe?g|gif|webp)$/i.test(target) || seen.has(target)) continue
        seen.add(target)
        const data = await memberBytes(bytes, entries, 'word/' + target, remaining)
        if (disposed) return
        if (!data) continue
        remaining -= data.length
        const type = 'image/' + target.split('.').pop()!.toLowerCase().replace(/^jpg$/, 'jpeg')
        photos.value.push(URL.createObjectURL(new Blob([data], { type })))
      }
    }
    failed.value = !blocks.value.length && !photos.value.length
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.word-preview { max-height: 60vh; min-height: 120px; overflow: auto; overflow-wrap: anywhere; }
table { width: 100%; border-collapse: collapse; }
td { padding: 6px; border: 1px solid var(--el-border-color); }
img { display: block; max-width: 100%; margin: 12px auto; }
</style>
