<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import { useDebounceFn } from '@vueuse/core'
import type { Source } from '../lib/api'
import { useSearchStore } from '../stores/search'
import { useSourcesStore } from '../stores/sources'

const st = useSearchStore()
const sources = useSourcesStore()

const debounced = useDebounceFn(() => {
  void st.run()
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
        void st.run()
      }
    }
  },
  { immediate: true }
)

const hasQuery = computed(() => st.q.trim().length > 0)
</script>

<template>
  <h1>Global Search</h1>

  <div style="display:flex; gap: 12px; align-items:center; flex-wrap: wrap">
    <input v-model="st.q" placeholder="Search packages..." style="min-width: 320px; padding: 8px" />
    <label v-if="displaySources.includes('apt')"><input type="checkbox" value="apt" v-model="st.sources" /> APT</label>
    <label v-if="displaySources.includes('snap')"><input type="checkbox" value="snap" v-model="st.sources" /> Snap</label>
    <label v-if="displaySources.includes('flatpak')"><input type="checkbox" value="flatpak" v-model="st.sources" /> Flatpak</label>
  </div>
  <p v-if="flatpakNeedsSetup" style="color:#b00020">
    Flatpak disabled: no remotes configured. Run
    <code>flatpak remote-add --if-not-exists flathub https://flathub.org/repo/flathub.flatpakrepo</code>.
  </p>

  <p v-if="st.loading">Loading…</p>
  <p v-if="st.error" style="color:#b00020">{{ st.error }}</p>

  <div v-if="hasQuery && !st.loading">
    <p style="color:#666">Results: {{ st.items.length }}</p>
    <div style="display:flex; flex-direction: column; gap: 8px">
      <div v-for="p in st.items" :key="p.source + ':' + p.ref" style="border:1px solid #eee; padding: 10px">
        <div style="display:flex; gap:10px; align-items:center; flex-wrap: wrap">
          <RouterLink :to="{ name: 'package', params: { source: p.source, ref: p.ref } }">
            <strong>{{ p.name }}</strong>
          </RouterLink>
          <span style="font-size: 12px; padding:2px 6px; border: 1px solid #ccc; border-radius: 999px">{{ p.source }}</span>
          <span v-if="p.installed" style="font-size: 12px; padding:2px 6px; border: 1px solid #3a7; border-radius: 999px">installed</span>
          <span style="color:#666; font-size: 12px">avail: <code>{{ p.versionAvailable ?? '' }}</code></span>
          <span style="color:#666; font-size: 12px">inst: <code>{{ p.versionInstalled ?? '' }}</code></span>
        </div>
        <div style="margin-top: 6px; color:#444">{{ p.summary }}</div>
      </div>
    </div>
  </div>
</template>
