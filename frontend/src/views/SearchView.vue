<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import type { Source } from '../lib/api'
import { useSearchStore } from '../stores/search'
import { useSourcesStore } from '../stores/sources'

const st = useSearchStore()
const sources = useSourcesStore()

const debounced = useDebounceFn(() => {
  void st.run(true)
}, 300)

watch(
  () => st.q,
  () => debounced(),
  { immediate: true }
)

onMounted(() => {
  void sources.refresh()
})

const displaySources = computed<Source[]>(() => {
  if (sources.sources.length === 0) {
    return ['apt', 'snap', 'flatpak']
  }
  return sources.availableSources
})

const flatpakNeedsSetup = computed(() => sources.flatpakNeedsRemotes)
const unavailableSources = computed(() => sources.unavailableSources)

watch(
  displaySources,
  (avail) => {
    if (avail.length === 0) {
      return
    }
    const filtered = st.sources.filter((s) => avail.includes(s))
    const next = filtered.length > 0 ? filtered : [...avail]
    const same = next.length === st.sources.length && next.every((s, i) => st.sources[i] === s)
    if (!same) {
      st.sources = next
      if (st.q.trim()) {
        void st.run(true)
      }
    }
  },
  { immediate: true }
)

const hasQuery = computed(() => st.q.trim().length > 0)
const hasResults = computed(() => st.items.length > 0)
</script>

<template>
  <div class="page-card">
    <h1>Global Search</h1>

    <div class="sticky-filters mb-3">
      <div class="d-flex flex-wrap gap-2 align-items-center">
        <input v-model="st.q" class="form-control flex-grow-1" placeholder="Search packages..." />
        <label v-if="displaySources.includes('apt')" class="d-flex align-items-center gap-2">
          <input type="checkbox" value="apt" v-model="st.sources" /> APT
        </label>
        <label v-if="displaySources.includes('snap')" class="d-flex align-items-center gap-2">
          <input type="checkbox" value="snap" v-model="st.sources" /> Snap
        </label>
        <label v-if="displaySources.includes('flatpak')" class="d-flex align-items-center gap-2">
          <input type="checkbox" value="flatpak" v-model="st.sources" /> Flatpak
        </label>
      </div>
      <div v-if="unavailableSources.length > 0" class="text-muted mt-2">
        Unavailable: <span v-for="s in unavailableSources" :key="s.source" class="me-2">{{ s.source }} ({{ s.reason }})</span>
      </div>
    </div>

    <div v-if="flatpakNeedsSetup" class="alert alert-warning">
      Flatpak disabled: no remotes configured. Run
      <code>flatpak remote-add --if-not-exists flathub https://flathub.org/repo/flathub.flatpakrepo</code>.
    </div>

    <div v-if="st.error" class="alert alert-danger d-flex justify-content-between align-items-center">
      <span>{{ st.error }}</span>
      <button class="btn btn-outline-light btn-sm" @click="st.run(true)">Retry</button>
    </div>
    <div v-if="st.error && hasResults" class="alert alert-info">Showing last successful results.</div>

    <div v-if="st.loading && !hasResults" class="d-flex flex-column gap-2">
      <div v-for="idx in 6" :key="idx" class="list-card skeleton">
        <div class="skeleton-line"></div>
        <div class="skeleton-line w-70"></div>
        <div class="skeleton-line w-45"></div>
      </div>
    </div>

    <div v-if="!hasQuery && !st.loading && !hasResults" class="empty-state">
      <strong>Enter a search query to begin.</strong>
      <div class="text-muted">Try a package name or keyword.</div>
    </div>

    <div v-if="hasQuery && !st.loading && !hasResults" class="empty-state">
      <strong>No results.</strong>
      <div class="text-muted">Try a different query or expand the sources.</div>
    </div>

    <div v-if="hasQuery && hasResults" class="d-flex flex-column gap-3">
      <div class="text-muted">Results: {{ st.items.length }}</div>
      <div v-for="p in st.items" :key="p.source + ':' + p.ref" class="list-card">
        <div class="d-flex gap-2 align-items-center flex-wrap">
          <RouterLink :to="{ name: 'package', params: { source: p.source, ref: p.ref } }">
            <strong>{{ p.name }}</strong>
          </RouterLink>
          <span class="source-pill">{{ p.source }}</span>
          <span v-if="p.installed" class="status-pill">installed</span>
          <span v-if="p.versionAvailable" class="text-muted small">avail: <code>{{ p.versionAvailable }}</code></span>
          <span v-if="p.versionInstalled" class="text-muted small">inst: <code>{{ p.versionInstalled }}</code></span>
        </div>
        <div class="text-muted mt-1">{{ p.summary }}</div>
      </div>
      <button v-if="st.hasMore" class="btn btn-outline-primary align-self-start" @click="st.loadMore" :disabled="st.loading">
        Load more
      </button>
    </div>
  </div>
</template>
