<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useJobsStore } from '../stores/jobs'

const st = useJobsStore()

onMounted(() => {
  st.startSse()
  void st.refresh()
})

const visibleJobs = computed(() => (st.showSuccess ? st.items : st.items.filter((j) => j.state !== 'success')))
const hasResults = computed(() => visibleJobs.value.length > 0)

function jobStatusClass(state: string) {
  return `status-pill ${state}`
}

function isExpanded(id: string, state: string) {
  return st.expanded.has(id) || state !== 'success'
}
</script>

<template>
  <div class="page-card">
    <h1>Jobs</h1>
    <div class="d-flex gap-2 align-items-center flex-wrap mb-3">
      <button class="btn btn-outline-primary" @click="st.refresh" :disabled="st.loading">Refresh</button>
      <button class="btn btn-outline-secondary" @click="st.toggleShowSuccess">
        {{ st.showSuccess ? 'Hide' : 'Show' }} success
      </button>
      <div class="text-muted small">Live updates enabled.</div>
    </div>

    <div v-if="st.error" class="alert alert-danger d-flex justify-content-between align-items-center">
      <span>{{ st.error }}</span>
      <button class="btn btn-outline-light btn-sm" @click="st.refresh">Retry</button>
    </div>
    <div v-if="st.error && hasResults" class="alert alert-info">Showing last successful results.</div>

    <div v-if="st.loading && !hasResults" class="d-flex flex-column gap-2">
      <div v-for="idx in 5" :key="idx" class="list-card skeleton">
        <div class="skeleton-line"></div>
        <div class="skeleton-line w-70"></div>
      </div>
    </div>

    <div v-if="!st.loading && !hasResults" class="empty-state">
      <strong>No jobs yet.</strong>
      <div class="text-muted">Trigger install/update/remove actions to see activity here.</div>
    </div>

    <div v-if="hasResults" class="d-flex flex-column gap-3">
      <div
        v-for="j in visibleJobs"
        :key="j.id"
        class="list-card job-card"
        :class="j.state"
      >
        <div class="d-flex gap-2 align-items-center flex-wrap">
          <strong>{{ j.action }}</strong>
          <span class="source-pill">{{ j.source }}</span>
          <code>{{ j.ref }}</code>
          <span :class="jobStatusClass(j.state)">{{ j.state }}</span>
          <span class="text-muted small">{{ j.progress }}%</span>
          <button
            v-if="j.state === 'queued' || j.state === 'running'"
            class="btn btn-outline-danger btn-sm"
            @click="st.cancel(j.id)"
          >
            Cancel
          </button>
          <button
            v-if="j.state === 'success'"
            class="btn btn-outline-secondary btn-sm"
            @click="st.toggleExpanded(j.id)"
          >
            {{ isExpanded(j.id, j.state) ? 'Hide log' : 'Show full log' }}
          </button>
        </div>

        <div class="progress mt-2" role="progressbar" :aria-valuenow="j.progress" aria-valuemin="0" aria-valuemax="100">
          <div class="progress-bar" :style="{ width: `${j.progress}%` }"></div>
        </div>

        <div v-if="j.error" class="text-danger mt-2">{{ j.error.code }}: {{ j.error.message }}</div>

        <div v-if="isExpanded(j.id, j.state)" class="mt-2">
          <div class="text-muted small mb-1">Log tail ({{ j.logTail?.length ?? 0 }})</div>
          <pre class="log-tail">{{ (j.logTail ?? []).map(l => `[${l.stream}] ${l.line}`).join('\n') }}</pre>
        </div>
      </div>
    </div>
  </div>
</template>
