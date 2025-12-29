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
  <div class="page-card">
    <h1>Repositories</h1>

    <section class="section-card mb-4">
      <h2>APT</h2>
      <p class="text-muted">Edit <code>{{ aptPath || '/etc/apt/sources.list' }}</code> and run <code>sudo apt-get update</code> afterward.</p>
      <div class="d-flex gap-2 flex-wrap mb-2">
        <button class="btn btn-outline-primary" @click="loadApt" :disabled="aptLoading">Reload</button>
        <button class="btn btn-primary" @click="saveApt" :disabled="aptLoading">Save</button>
        <RouterLink class="btn btn-light" to="/jobs">Jobs</RouterLink>
      </div>
      <div v-if="aptError" class="alert alert-danger">{{ aptError }}</div>
      <div v-if="aptJobId" class="alert alert-success">Job queued: <code>{{ aptJobId }}</code></div>
      <textarea v-model="aptSources" rows="10" class="form-control w-100"></textarea>
    </section>

    <section class="section-card mb-4">
      <h2>Flatpak remotes</h2>
      <div class="d-flex gap-2 flex-wrap align-items-center mb-2">
        <button class="btn btn-outline-primary" @click="loadFlatpak" :disabled="flatpakLoading">Reload</button>
        <label class="form-check d-flex align-items-center gap-2 mb-0">
          <input class="form-check-input" type="checkbox" v-model="flatpakSystem" />
          <span class="form-check-label">system remotes</span>
        </label>
        <RouterLink class="btn btn-light" to="/jobs">Jobs</RouterLink>
      </div>
      <div v-if="flatpakError" class="alert alert-danger">{{ flatpakError }}</div>
      <div v-if="flatpakJobId" class="alert alert-success">Job queued: <code>{{ flatpakJobId }}</code></div>

      <div class="d-flex gap-2 flex-wrap mb-3">
        <input v-model="flatpakName" class="form-control" placeholder="remote name" />
        <input v-model="flatpakUrl" class="form-control" placeholder="remote url" />
        <button class="btn btn-primary" @click="addRemote" :disabled="flatpakLoading">Add remote</button>
      </div>

      <div v-if="!flatpakLoading && flatpakRemotes.length === 0" class="empty-state mb-3">
        <strong>No Flatpak remotes configured.</strong>
        <div class="text-muted">Add flathub or another remote to enable Flatpak search.</div>
      </div>

      <table v-if="flatpakRemotes.length > 0" class="table">
        <thead>
          <tr>
            <th>name</th>
            <th>url</th>
            <th>actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="r in flatpakRemotes" :key="r.name">
            <td><code>{{ r.name }}</code></td>
            <td>
              <input v-model="r.url" class="form-control" />
            </td>
            <td class="d-flex gap-2 flex-wrap">
              <button class="btn btn-outline-primary btn-sm" @click="updateRemote(r)" :disabled="flatpakLoading">Update</button>
              <button class="btn btn-outline-danger btn-sm" @click="removeRemote(r)" :disabled="flatpakLoading">Remove</button>
            </td>
          </tr>
        </tbody>
      </table>
    </section>

    <section class="section-card">
      <h2>Snap store proxy</h2>
      <p class="text-muted">Snap uses a centralized store; set a proxy store URL if your environment requires it.</p>
      <div class="d-flex gap-2 flex-wrap align-items-center">
        <input v-model="snapProxyStore" class="form-control" placeholder="https://proxy.example.com" />
        <button class="btn btn-primary" @click="saveSnapProxy" :disabled="snapLoading">Set proxy</button>
        <button class="btn btn-outline-secondary" @click="clearSnap" :disabled="snapLoading">Clear proxy</button>
        <RouterLink class="btn btn-light" to="/jobs">Jobs</RouterLink>
      </div>
      <div v-if="snapError" class="alert alert-danger mt-2">{{ snapError }}</div>
      <div v-if="snapJobId" class="alert alert-success mt-2">Job queued: <code>{{ snapJobId }}</code></div>
    </section>
  </div>
</template>
