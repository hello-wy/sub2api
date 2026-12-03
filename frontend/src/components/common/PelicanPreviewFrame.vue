<template>
  <iframe
    :key="html"
    ref="frame"
    src="/api/v1/pelican-preview"
    sandbox="allow-scripts"
    referrerpolicy="no-referrer"
  />
</template>

<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref } from 'vue'

const props = defineProps<{ html: string }>()
const frame = ref<HTMLIFrameElement | null>(null)
let renderedFrame: HTMLIFrameElement | null = null

function sendPreview(event: MessageEvent) {
  const current = frame.value
  if (!current || renderedFrame === current || event.source !== current.contentWindow ||
      event.origin !== 'null' || event.data !== 'pelican-preview-ready') return
  const port = event.ports[0]
  if (!port) return
  renderedFrame = current
  port.postMessage(props.html)
  port.close()
}

onMounted(() => window.addEventListener('message', sendPreview))
onBeforeUnmount(() => window.removeEventListener('message', sendPreview))
</script>
