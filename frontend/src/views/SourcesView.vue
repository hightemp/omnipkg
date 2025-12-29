<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useSourcesStore } from '../stores/sources'

const st = useSourcesStore()

onMounted(() => {
  void st.refresh()
})

const hasResults = computed(() => st.sources.length > 0)
</script>

<template>
  <div class="page-card">
    <h1>Sources</h1>
    <div class="d-flex gap-2 align-items-center flex-wrap mb-3">
      <button class="btn btn-outline-primary" @click="st.refresh" :disabled="st.loading">Refresh</button>
      <span class="text-muted">omnipkgd version: <code>{{ st.version }}</code></span>
    </div>

    <div v-if="st.error" class="alert alert-danger d-flex justify-content-between align-items-center">
      <span>{{ st.error }}</span>
      <button class="btn btn-outline-light btn-sm" @click="st.refresh">Retry</button>
    </div>

    <div v-if="st.loading && !hasResults" class="d-flex flex-column gap-2">
      <div v-for="idx in 3" :key="idx" class="list-card skeleton">
        <div class="skeleton-line"></div>
        <div class="skeleton-line w-65"></div>
      </div>
    </div>

    <div v-if="!st.loading && !hasResults" class="empty-state">
      <strong>No sources reported.</strong>
      <div class="text-muted">Check the backend health or provider configuration.</div>
    </div>

    <div v-if="hasResults" class="section-card">
      <table class="table">
        <thead>
          <tr>
            <th>source</th>
            <th>available</th>
            <th>version</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in st.sources" :key="s.source">
            <td><code>{{ s.source }}</code></td>
            <td>{{ s.available }}</td>
            <td><code>{{ s.version ?? '' }}</code></td>
          </tr>
        </tbody>
      </table>

      <details class="mt-3">
        <summary>Raw details</summary>
        <pre class="log-tail">{{ JSON.stringify(st.sources, null, 2) }}</pre>
      </details>
    </div>
  </div>
</template>
