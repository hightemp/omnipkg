<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import type { Source } from '../lib/api'
import { useInstalledStore } from '../stores/installed'
import { useSourcesStore } from '../stores/sources'
import { useDebounceFn } from '@vueuse/core'

const st = useInstalledStore()
const sources = useSourcesStore()

const debounced = useDebounceFn(() => {
  void st.refresh()
}, 250)

onMounted(() => {
  void sources.refresh()
  void st.refresh()
})

watch(
  () => st.q,
  () => debounced()
)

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
    const filtered = st.sources.filter((s) => avail.includes(s))
    const next = filtered.length > 0 ? filtered : [...avail]
    const same = next.length === st.sources.length && next.every((s, i) => st.sources[i] === s)
    if (!same) {
      st.sources = next
      void st.refresh()
    }
  },
  { immediate: true }
)
</script>

<template>
  <h1>Installed</h1>
  <div style="display:flex; gap: 12px; align-items:center; flex-wrap: wrap">
    <input v-model="st.q" placeholder="Filter..." style="min-width: 320px; padding: 8px" />
    <label v-if="displaySources.includes('apt')"><input type="checkbox" value="apt" v-model="st.sources" /> APT</label>
    <label v-if="displaySources.includes('snap')"><input type="checkbox" value="snap" v-model="st.sources" /> Snap</label>
    <label v-if="displaySources.includes('flatpak')"><input type="checkbox" value="flatpak" v-model="st.sources" /> Flatpak</label>
    <button @click="st.refresh">Refresh</button>
  </div>
  <p v-if="flatpakNeedsSetup" style="color:#b00020">
    Flatpak disabled: no remotes configured. Run
    <code>flatpak remote-add --if-not-exists flathub https://flathub.org/repo/flathub.flatpakrepo</code>.
  </p>

  <p v-if="st.loading">Loading…</p>
  <p v-if="st.error" style="color:#b00020">{{ st.error }}</p>

  <div style="display:flex; flex-direction: column; gap: 8px">
    <div v-for="p in st.items" :key="p.source + ':' + p.ref" style="border:1px solid #eee; padding: 10px">
      <div style="display:flex; gap:10px; align-items:center; flex-wrap: wrap">
        <RouterLink :to="{ name: 'package', params: { source: p.source, ref: p.ref } }">
          <strong>{{ p.name }}</strong>
        </RouterLink>
        <span style="font-size: 12px; padding:2px 6px; border: 1px solid #ccc; border-radius: 999px">{{ p.source }}</span>
        <span style="color:#666; font-size: 12px">inst: <code>{{ p.versionInstalled ?? '' }}</code></span>
      </div>
    </div>
  </div>
</template>
