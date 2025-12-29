<script setup lang="ts">
import { onMounted, ref } from 'vue'
import type { FlatpakRemote } from '../lib/api'
import {
  addFlatpakRemote,
  clearSnapProxy,
  getAptSources,
  getFlatpakRemotes,
  getSnapProxy,
  removeFlatpakRemote,
  saveAptSources,
  setSnapProxy,
  updateFlatpakRemote
} from '../lib/api'

const aptSources = ref('')
const aptPath = ref('')
const aptLoading = ref(false)
const aptError = ref<string | null>(null)
const aptJobId = ref<string | null>(null)

const flatpakRemotes = ref<FlatpakRemote[]>([])
const flatpakLoading = ref(false)
const flatpakError = ref<string | null>(null)
const flatpakJobId = ref<string | null>(null)
const flatpakName = ref('')
const flatpakUrl = ref('')
const flatpakSystem = ref(false)

const snapProxyStore = ref('')
const snapLoading = ref(false)
const snapError = ref<string | null>(null)
const snapJobId = ref<string | null>(null)

async function loadApt() {
  aptLoading.value = true
  aptError.value = null
  try {
    const res = await getAptSources()
    aptSources.value = res.sourcesList
    aptPath.value = res.path ?? '/etc/apt/sources.list'
  } catch (e: any) {
    aptError.value = e?.message ?? String(e)
  } finally {
    aptLoading.value = false
  }
}

async function saveApt() {
  aptLoading.value = true
  aptError.value = null
  aptJobId.value = null
  try {
    const res = await saveAptSources(aptSources.value)
    aptJobId.value = res.jobId
  } catch (e: any) {
    aptError.value = e?.message ?? String(e)
  } finally {
    aptLoading.value = false
  }
}

async function loadFlatpak() {
  flatpakLoading.value = true
  flatpakError.value = null
  try {
    const res = await getFlatpakRemotes()
    flatpakRemotes.value = res.items
  } catch (e: any) {
    flatpakError.value = e?.message ?? String(e)
  } finally {
    flatpakLoading.value = false
  }
}

async function addRemote() {
  flatpakLoading.value = true
  flatpakError.value = null
  flatpakJobId.value = null
  try {
    const res = await addFlatpakRemote({ name: flatpakName.value, url: flatpakUrl.value, system: flatpakSystem.value })
    flatpakJobId.value = res.jobId
    flatpakName.value = ''
    flatpakUrl.value = ''
  } catch (e: any) {
    flatpakError.value = e?.message ?? String(e)
  } finally {
    flatpakLoading.value = false
  }
}

async function updateRemote(remote: FlatpakRemote) {
  flatpakLoading.value = true
  flatpakError.value = null
  flatpakJobId.value = null
  try {
    const res = await updateFlatpakRemote(remote.name, { url: remote.url, system: flatpakSystem.value })
    flatpakJobId.value = res.jobId
  } catch (e: any) {
    flatpakError.value = e?.message ?? String(e)
  } finally {
    flatpakLoading.value = false
  }
}

async function removeRemote(remote: FlatpakRemote) {
  flatpakLoading.value = true
  flatpakError.value = null
  flatpakJobId.value = null
  try {
    const res = await removeFlatpakRemote(remote.name, flatpakSystem.value)
    flatpakJobId.value = res.jobId
  } catch (e: any) {
    flatpakError.value = e?.message ?? String(e)
  } finally {
    flatpakLoading.value = false
  }
}

async function loadSnap() {
  snapLoading.value = true
  snapError.value = null
  try {
    const res = await getSnapProxy()
    snapProxyStore.value = res.proxyStore ?? ''
  } catch (e: any) {
    snapError.value = e?.message ?? String(e)
  } finally {
    snapLoading.value = false
  }
}

async function saveSnapProxy() {
  snapLoading.value = true
  snapError.value = null
  snapJobId.value = null
  try {
    const res = await setSnapProxy(snapProxyStore.value)
    snapJobId.value = res.jobId
  } catch (e: any) {
    snapError.value = e?.message ?? String(e)
  } finally {
    snapLoading.value = false
  }
}

async function clearSnap() {
  snapLoading.value = true
  snapError.value = null
  snapJobId.value = null
  try {
    const res = await clearSnapProxy()
    snapJobId.value = res.jobId
    snapProxyStore.value = ''
  } catch (e: any) {
    snapError.value = e?.message ?? String(e)
  } finally {
    snapLoading.value = false
  }
}

onMounted(() => {
  void loadApt()
  void loadFlatpak()
  void loadSnap()
})
</script>

<template>
  <h1>Repositories</h1>

  <section style="margin-bottom: 24px">
    <h2>APT</h2>
    <p>Edit <code>{{ aptPath || '/etc/apt/sources.list' }}</code> and run <code>sudo apt-get update</code> afterward.</p>
    <div style="display:flex; gap: 8px; margin-bottom: 8px">
      <button @click="loadApt" :disabled="aptLoading">Reload</button>
      <button @click="saveApt" :disabled="aptLoading">Save</button>
      <RouterLink to="/jobs">Jobs</RouterLink>
    </div>
    <p v-if="aptError" style="color:#b00020">{{ aptError }}</p>
    <p v-if="aptJobId" style="color:#2a7">Job queued: <code>{{ aptJobId }}</code></p>
    <textarea v-model="aptSources" rows="10" style="width: 100%; font-family: monospace"></textarea>
  </section>

  <section style="margin-bottom: 24px">
    <h2>Flatpak remotes</h2>
    <div style="display:flex; gap: 8px; align-items:center; margin-bottom: 8px">
      <button @click="loadFlatpak" :disabled="flatpakLoading">Reload</button>
      <label><input type="checkbox" v-model="flatpakSystem" /> system remotes</label>
      <RouterLink to="/jobs">Jobs</RouterLink>
    </div>
    <p v-if="flatpakError" style="color:#b00020">{{ flatpakError }}</p>
    <p v-if="flatpakJobId" style="color:#2a7">Job queued: <code>{{ flatpakJobId }}</code></p>

    <div style="display:flex; gap: 8px; flex-wrap: wrap; margin-bottom: 12px">
      <input v-model="flatpakName" placeholder="remote name" />
      <input v-model="flatpakUrl" placeholder="remote url" style="min-width: 320px" />
      <button @click="addRemote" :disabled="flatpakLoading">Add remote</button>
    </div>

    <table style="border-collapse: collapse; width: 100%">
      <thead>
        <tr>
          <th style="text-align:left; padding:6px 10px; border-bottom:1px solid #ddd">name</th>
          <th style="text-align:left; padding:6px 10px; border-bottom:1px solid #ddd">url</th>
          <th style="text-align:left; padding:6px 10px; border-bottom:1px solid #ddd">actions</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="r in flatpakRemotes" :key="r.name">
          <td style="padding:6px 10px; border-bottom:1px solid #eee"><code>{{ r.name }}</code></td>
          <td style="padding:6px 10px; border-bottom:1px solid #eee">
            <input v-model="r.url" style="width: 100%" />
          </td>
          <td style="padding:6px 10px; border-bottom:1px solid #eee">
            <button @click="updateRemote(r)" :disabled="flatpakLoading">Update</button>
            <button @click="removeRemote(r)" :disabled="flatpakLoading">Remove</button>
          </td>
        </tr>
      </tbody>
    </table>
  </section>

  <section>
    <h2>Snap store proxy</h2>
    <p>Snap uses a centralized store; set a proxy store URL if your environment requires it.</p>
    <div style="display:flex; gap: 8px; flex-wrap: wrap; align-items:center">
      <input v-model="snapProxyStore" placeholder="https://proxy.example.com" style="min-width: 320px" />
      <button @click="saveSnapProxy" :disabled="snapLoading">Set proxy</button>
      <button @click="clearSnap" :disabled="snapLoading">Clear proxy</button>
      <RouterLink to="/jobs">Jobs</RouterLink>
    </div>
    <p v-if="snapError" style="color:#b00020">{{ snapError }}</p>
    <p v-if="snapJobId" style="color:#2a7">Job queued: <code>{{ snapJobId }}</code></p>
  </section>
</template>
