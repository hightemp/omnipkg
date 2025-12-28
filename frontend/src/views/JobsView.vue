<script setup lang="ts">
import { onMounted } from 'vue'
import { useJobsStore } from '../stores/jobs'

const st = useJobsStore()

onMounted(() => {
  st.startSse()
  void st.refresh()
})
</script>

<template>
  <h1>Jobs</h1>
  <div style="display:flex; gap: 10px; align-items:center">
    <button @click="st.refresh">Refresh</button>
  </div>

  <p v-if="st.loading">Loading…</p>
  <p v-if="st.error" style="color:#b00020">{{ st.error }}</p>

  <div style="display:flex; flex-direction: column; gap: 10px">
    <div v-for="j in st.items" :key="j.id" style="border:1px solid #eee; padding: 10px">
      <div style="display:flex; gap:10px; align-items:center; flex-wrap:wrap">
        <strong>{{ j.action }}</strong>
        <span style="font-size:12px; padding:2px 6px; border:1px solid #ccc; border-radius:999px">{{ j.source }}</span>
        <code>{{ j.ref }}</code>
        <span style="color:#666">{{ j.state }}</span>
        <span style="color:#666">{{ j.progress }}%</span>
        <button v-if="j.state === 'queued' || j.state === 'running'" @click="st.cancel(j.id)">Cancel</button>
      </div>
      <p v-if="j.error" style="color:#b00020">{{ j.error.code }}: {{ j.error.message }}</p>
      <details>
        <summary>log tail ({{ j.logTail?.length ?? 0 }})</summary>
        <pre style="background:#f6f6f6; padding: 10px; overflow:auto; max-height: 240px">{{ (j.logTail ?? []).map(l => `[${l.stream}] ${l.line}`).join('\n') }}</pre>
      </details>
    </div>
  </div>
</template>

