<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import type { Source, PackageDTO } from '../lib/api'
import { actionInstall, actionRemove, actionUpdate } from '../lib/api'
import { usePackageStore } from '../stores/package'
import { useJobsStore } from '../stores/jobs'

const props = defineProps<{ source: Source; pkgRef: string }>()

const pkgStore = usePackageStore()
const jobs = useJobsStore()

const pkg = ref<PackageDTO | null>(null)
const actionErr = ref<string | null>(null)

onMounted(async () => {
  jobs.startSse()
  pkg.value = await pkgStore.fetch(props.source, props.pkgRef)
})

const canInstall = computed(() => pkg.value && !pkg.value.installed)
const canRemove = computed(() => pkg.value && pkg.value.installed)

async function install() {
  actionErr.value = null
  try {
    await actionInstall({ source: props.source, ref: props.pkgRef, options: {} })
  } catch (e: any) {
    actionErr.value = e?.message ?? String(e)
  }
}
async function remove() {
  actionErr.value = null
  try {
    await actionRemove({ source: props.source, ref: props.pkgRef, options: {} })
  } catch (e: any) {
    actionErr.value = e?.message ?? String(e)
  }
}
async function update() {
  actionErr.value = null
  try {
    await actionUpdate({ source: props.source, ref: props.pkgRef, options: {} })
  } catch (e: any) {
    actionErr.value = e?.message ?? String(e)
  }
}
</script>

<template>
  <h1>Package</h1>
  <p v-if="pkgStore.loading">Loading…</p>
  <p v-if="pkgStore.error" style="color:#b00020">{{ pkgStore.error }}</p>

  <div v-if="pkg" style="display:flex; flex-direction: column; gap: 10px">
    <div style="display:flex; gap:10px; align-items:center; flex-wrap:wrap">
      <strong style="font-size: 20px">{{ pkg.name }}</strong>
      <span style="font-size: 12px; padding:2px 6px; border: 1px solid #ccc; border-radius: 999px">{{ pkg.source }}</span>
      <span v-if="pkg.installed" style="font-size: 12px; padding:2px 6px; border: 1px solid #3a7; border-radius: 999px">installed</span>
    </div>

    <div style="color:#444">{{ pkg.summary }}</div>
    <pre style="white-space: pre-wrap; background:#f6f6f6; padding: 12px">{{ pkg.description }}</pre>

    <div style="display:flex; gap: 12px; flex-wrap: wrap">
      <div>Available: <code>{{ pkg.versionAvailable ?? '' }}</code></div>
      <div>Installed: <code>{{ pkg.versionInstalled ?? '' }}</code></div>
      <div v-if="pkg.homepage">Homepage: <a :href="pkg.homepage" target="_blank" rel="noreferrer">{{ pkg.homepage }}</a></div>
      <div v-if="pkg.publisher">Publisher: <code>{{ pkg.publisher }}</code></div>
    </div>

    <div style="display:flex; gap: 10px; flex-wrap: wrap">
      <button v-if="canInstall" @click="install">Install</button>
      <button v-if="canRemove" @click="remove">Remove</button>
      <button v-if="pkg" @click="update">Update</button>
    </div>
    <p v-if="actionErr" style="color:#b00020">{{ actionErr }}</p>

    <details>
      <summary>Metadata</summary>
      <pre style="background:#f6f6f6; padding: 12px; overflow:auto">{{ JSON.stringify(pkg.metadata, null, 2) }}</pre>
    </details>
  </div>
</template>
