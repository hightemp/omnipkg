<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import type { Source } from '../lib/api'
import { useCatalogStore } from '../stores/catalog'
import { useSourcesStore } from '../stores/sources'

const st = useCatalogStore()
const sources = useSourcesStore()

onMounted(() => {
  void sources.refresh()
  void st.refresh()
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
    if (!avail.includes(st.active)) {
      st.active = avail[0]
      void st.refresh(true)
    }
  },
  { immediate: true }
)

const activeState = computed(() => {
  if (st.active === 'apt') return st.apt
  if (st.active === 'snap') return st.snap
  return st.flatpak
})

const hasResults = computed(() => activeState.value.items.length > 0)
</script>

<template>
  <div class="page-card">
    <h1>Catalog</h1>

    <div class="sticky-filters mb-3">
      <div class="d-flex flex-wrap gap-2 align-items-center mb-2">
        <button
          v-if="displaySources.includes('apt')"
          class="btn"
          :class="st.active === 'apt' ? 'btn-primary' : 'btn-outline-primary'"
          @click="st.active = 'apt'; st.refresh(true)"
          :disabled="st.active === 'apt'"
        >
          APT
        </button>
        <button
          v-if="displaySources.includes('snap')"
          class="btn"
          :class="st.active === 'snap' ? 'btn-primary' : 'btn-outline-primary'"
          @click="st.active = 'snap'; st.refresh(true)"
          :disabled="st.active === 'snap'"
        >
          Snap
        </button>
        <button
          v-if="displaySources.includes('flatpak')"
          class="btn"
          :class="st.active === 'flatpak' ? 'btn-primary' : 'btn-outline-primary'"
          @click="st.active = 'flatpak'; st.refresh(true)"
          :disabled="st.active === 'flatpak'"
        >
          Flatpak
        </button>
        <button class="btn btn-outline-primary" @click="st.refresh(true)" :disabled="st.loading">Refresh</button>
      </div>

      <div v-if="st.active === 'apt'" class="d-flex flex-wrap gap-2 align-items-center">
        <input v-model="st.apt.prefix" class="form-control input-narrow" placeholder="prefix" />
        <input v-model="st.apt.q" class="form-control input-medium flex-grow-1" placeholder="Search..." />
        <button class="btn btn-primary" @click="st.refresh(true)" :disabled="st.loading">Load</button>
      </div>
      <div v-else-if="st.active === 'snap'" class="d-flex flex-wrap gap-2 align-items-center">
        <input v-model="st.snap.section" class="form-control input-medium" placeholder="section (optional)" />
        <input v-model="st.snap.prefix" class="form-control input-narrow" placeholder="prefix" />
        <input v-model="st.snap.q" class="form-control input-medium flex-grow-1" placeholder="Search..." />
        <button class="btn btn-primary" @click="st.refresh(true)" :disabled="st.loading">Load</button>
      </div>
      <div v-else class="d-flex flex-wrap gap-2 align-items-center">
        <input v-model="st.flatpak.remote" class="form-control input-medium" placeholder="remote (all/flathub/...)" />
        <input v-model="st.flatpak.q" class="form-control input-medium flex-grow-1" placeholder="Search..." />
        <button class="btn btn-primary" @click="st.refresh(true)" :disabled="st.loading">Load</button>
      </div>

      <div v-if="unavailableSources.length > 0" class="text-muted mt-2">
        Unavailable:
        <span v-for="s in unavailableSources" :key="s.source" class="me-2">{{ s.source }} ({{ s.reason }})</span>
      </div>
    </div>

    <div v-if="flatpakNeedsSetup" class="alert alert-warning">
      Flatpak disabled: no remotes configured. Run
      <code>flatpak remote-add --if-not-exists flathub https://flathub.org/repo/flathub.flatpakrepo</code>.
    </div>

    <div v-if="st.error" class="alert alert-danger d-flex justify-content-between align-items-center">
      <span>{{ st.error }}</span>
      <button class="btn btn-outline-light btn-sm" @click="st.refresh(true)">Retry</button>
    </div>
    <div v-if="st.error && hasResults" class="alert alert-info">Showing last successful results.</div>

    <div v-if="displaySources.length === 0 && !st.loading" class="empty-state">
      <strong>No package sources available.</strong>
      <div class="text-muted">Check connectivity or configure sources in the Repositories screen.</div>
    </div>

    <div v-if="st.loading && !hasResults" class="d-flex flex-column gap-2">
      <div v-for="idx in 6" :key="idx" class="list-card skeleton">
        <div class="skeleton-line"></div>
        <div class="skeleton-line w-70"></div>
      </div>
    </div>

    <div v-if="!st.loading && !hasResults && displaySources.length > 0" class="empty-state">
      <strong>No catalog entries yet.</strong>
      <div class="text-muted">Try another prefix or expand the search.</div>
    </div>

    <div v-if="hasResults" class="d-flex flex-column gap-3">
      <div v-for="p in activeState.items" :key="p.source + ':' + p.ref" class="list-card">
        <div class="d-flex gap-2 align-items-center flex-wrap">
          <RouterLink :to="{ name: 'package', params: { source: p.source, ref: p.ref } }">
            <strong>{{ p.name }}</strong>
          </RouterLink>
          <span class="source-pill">{{ p.source }}</span>
          <span v-if="p.installed" class="status-pill">installed</span>
        </div>
        <div v-if="p.summary" class="text-muted mt-1">{{ p.summary }}</div>
      </div>
      <button v-if="activeState.hasMore" class="btn btn-outline-primary align-self-start" @click="st.loadMore" :disabled="st.loading">
        Load more
      </button>
    </div>
  </div>
</template>
