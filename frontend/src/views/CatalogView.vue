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

watch(
  displaySources,
  (avail) => {
    if (avail.length === 0) {
      return
    }
    if (!avail.includes(st.active)) {
      st.active = avail[0]
      void st.refresh()
    }
  },
  { immediate: true }
)
</script>

<template>
  <h1>Catalog</h1>

  <div style="display:flex; gap: 12px; align-items:center; flex-wrap: wrap">
    <button v-if="displaySources.includes('apt')" @click="st.active = 'apt'; st.refresh()" :disabled="st.active === 'apt'">APT</button>
    <button v-if="displaySources.includes('snap')" @click="st.active = 'snap'; st.refresh()" :disabled="st.active === 'snap'">Snap</button>
    <button v-if="displaySources.includes('flatpak')" @click="st.active = 'flatpak'; st.refresh()" :disabled="st.active === 'flatpak'">Flatpak</button>
    <button @click="st.refresh">Refresh</button>
  </div>
  <p v-if="flatpakNeedsSetup" style="color:#b00020">
    Flatpak disabled: no remotes configured. Run
    <code>flatpak remote-add --if-not-exists flathub https://flathub.org/repo/flathub.flatpakrepo</code>.
  </p>

  <p v-if="st.loading">Loading…</p>
  <p v-if="st.error" style="color:#b00020">{{ st.error }}</p>
  <p v-if="!st.loading && !st.error && displaySources.length === 0" style="color:#666">
    No package sources available.
  </p>

  <div v-if="st.active === 'apt'" style="margin-top: 12px">
    <div style="display:flex; gap: 10px; align-items:center; flex-wrap: wrap">
      <label>prefix <input v-model="st.apt.prefix" style="width: 60px" /></label>
      <label>q <input v-model="st.apt.q" style="min-width: 240px" /></label>
      <button @click="st.refresh">Load</button>
    </div>
    <ul>
      <li v-for="p in st.apt.items" :key="p.ref">
        <RouterLink :to="{ name: 'package', params: { source: p.source, ref: p.ref } }">{{ p.name }}</RouterLink>
        <span v-if="p.installed" style="color:#2a7"> (installed)</span>
      </li>
    </ul>
  </div>

  <div v-else-if="st.active === 'snap'" style="margin-top: 12px">
    <div style="display:flex; gap: 10px; align-items:center; flex-wrap: wrap">
      <label>section <input v-model="st.snap.section" placeholder="(optional)" /></label>
      <label>prefix <input v-model="st.snap.prefix" style="width: 60px" /></label>
      <label>q <input v-model="st.snap.q" style="min-width: 240px" /></label>
      <button @click="st.refresh">Load</button>
    </div>
    <ul>
      <li v-for="p in st.snap.items" :key="p.ref">
        <RouterLink :to="{ name: 'package', params: { source: p.source, ref: p.ref } }">{{ p.name }}</RouterLink>
        <span v-if="p.installed" style="color:#2a7"> (installed)</span>
      </li>
    </ul>
  </div>

  <div v-else style="margin-top: 12px">
    <div style="display:flex; gap: 10px; align-items:center; flex-wrap: wrap">
      <label>remote <input v-model="st.flatpak.remote" placeholder="all/flathub/..." /></label>
      <label>q <input v-model="st.flatpak.q" style="min-width: 240px" /></label>
      <button @click="st.refresh">Load</button>
    </div>
    <ul>
      <li v-for="p in st.flatpak.items" :key="p.ref">
        <RouterLink :to="{ name: 'package', params: { source: p.source, ref: p.ref } }">{{ p.name }}</RouterLink>
        <span v-if="p.installed" style="color:#2a7"> (installed)</span>
      </li>
    </ul>
  </div>
</template>
