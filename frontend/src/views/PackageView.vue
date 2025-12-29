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
const copied = ref(false)
const activeTab = ref<'overview' | 'channels' | 'metadata'>('overview')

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

const channelRows = computed(() => {
  const meta = pkg.value?.metadata as Record<string, any> | undefined
  const channels = meta?.channels
  if (!channels || typeof channels !== 'object') return []
  return Object.entries(channels).map(([name, info]) => ({
    name,
    version: info?.version ?? '',
    size: typeof info?.size === 'number' ? info.size : null,
    confinement: info?.confinement ?? ''
  }))
})

const channelLabel = computed(() => {
  const meta = pkg.value?.metadata as Record<string, any> | undefined
  return typeof meta?.channel === 'string' ? meta.channel : ''
})

const sizeBytes = computed(() => {
  if (!pkg.value) return null
  if (typeof pkg.value.sizeDownload === 'number') return pkg.value.sizeDownload
  const meta = pkg.value.metadata as Record<string, any> | undefined
  const channels = meta?.channels
  if (channels && typeof channels === 'object') {
    const preferredKey = typeof meta?.channel === 'string' ? meta.channel : 'latest/stable'
    const preferred = channels[preferredKey]
    if (preferred && typeof preferred.size === 'number') return preferred.size
  }
  return null
})

const sizeLabel = computed(() => (sizeBytes.value ? formatBytes(sizeBytes.value) : ''))

function formatBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  const units = ['KB', 'MB', 'GB', 'TB']
  let value = bytes / 1024
  let idx = 0
  while (value >= 1024 && idx < units.length - 1) {
    value /= 1024
    idx += 1
  }
  return `${value.toFixed(1)} ${units[idx]}`
}

async function copyRef() {
  try {
    await navigator.clipboard.writeText(props.pkgRef)
    copied.value = true
    setTimeout(() => {
      copied.value = false
    }, 1500)
  } catch {
    copied.value = false
  }
}
</script>

<template>
  <div class="page-card">
    <h1>Package</h1>
    <div v-if="pkgStore.loading && !pkg" class="d-flex flex-column gap-2">
      <div class="list-card skeleton">
        <div class="skeleton-line"></div>
        <div class="skeleton-line w-65"></div>
      </div>
    </div>
    <div v-if="pkgStore.error" class="alert alert-danger d-flex justify-content-between align-items-center">
      <span>{{ pkgStore.error }}</span>
    </div>

    <div v-if="pkg" class="d-flex flex-column gap-3">
      <div class="d-flex gap-2 align-items-center flex-wrap">
        <strong class="title-lg">{{ pkg.name }}</strong>
        <span class="source-pill">{{ pkg.source }}</span>
        <span v-if="pkg.installed" class="status-pill">installed</span>
        <button class="btn btn-outline-secondary btn-sm" @click="copyRef">Copy ref</button>
        <span v-if="copied" class="text-success small">Copied.</span>
      </div>

      <div class="text-muted">{{ pkg.summary }}</div>

      <ul class="nav nav-tabs">
        <li class="nav-item">
          <button class="nav-link" :class="{ active: activeTab === 'overview' }" @click="activeTab = 'overview'">Overview</button>
        </li>
        <li class="nav-item" v-if="channelRows.length > 0">
          <button class="nav-link" :class="{ active: activeTab === 'channels' }" @click="activeTab = 'channels'">Channels</button>
        </li>
        <li class="nav-item">
          <button class="nav-link" :class="{ active: activeTab === 'metadata' }" @click="activeTab = 'metadata'">Metadata</button>
        </li>
      </ul>

      <div class="tab-card" v-if="activeTab === 'overview'">
        <div class="meta-grid mb-3">
          <div>Available: <code>{{ pkg.versionAvailable ?? '' }}</code></div>
          <div>Installed: <code>{{ pkg.versionInstalled ?? '' }}</code></div>
          <div v-if="sizeLabel">Size: <code>{{ sizeLabel }}</code></div>
          <div v-if="channelLabel">Channel: <code>{{ channelLabel }}</code></div>
          <div v-if="pkg.publisher">Publisher: <code>{{ pkg.publisher }}</code></div>
          <div v-if="pkg.homepage">
            Homepage:
            <a :href="pkg.homepage" target="_blank" rel="noreferrer">{{ pkg.homepage }}</a>
          </div>
        </div>
        <pre class="log-tail pre-wrap">{{ pkg.description }}</pre>
      </div>

      <div class="tab-card" v-if="activeTab === 'channels'">
        <table class="table">
          <thead>
            <tr>
              <th>channel</th>
              <th>version</th>
              <th>size</th>
              <th>confinement</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="c in channelRows" :key="c.name">
              <td><code>{{ c.name }}</code></td>
              <td><code>{{ c.version }}</code></td>
              <td><code>{{ c.size ? formatBytes(c.size) : '' }}</code></td>
              <td><code>{{ c.confinement }}</code></td>
            </tr>
          </tbody>
        </table>
        <div v-if="channelRows.length === 0" class="text-muted">No channels available for this source.</div>
      </div>

      <div class="tab-card" v-if="activeTab === 'metadata'">
        <pre class="log-tail">{{ JSON.stringify(pkg.metadata, null, 2) }}</pre>
      </div>

      <div class="d-flex gap-2 flex-wrap">
        <button v-if="canInstall" class="btn btn-primary" @click="install">Install</button>
        <button v-if="canRemove" class="btn btn-outline-danger" @click="remove">Remove</button>
        <button v-if="pkg" class="btn btn-outline-primary" @click="update">Update</button>
        <RouterLink class="btn btn-light" to="/jobs">Jobs</RouterLink>
      </div>
      <div v-if="actionErr" class="alert alert-danger">{{ actionErr }}</div>
    </div>
  </div>
</template>
