<script setup lang="ts">
import { onMounted } from 'vue'
import { useSourcesStore } from '../stores/sources'

const st = useSourcesStore()

onMounted(() => {
  void st.refresh()
})
</script>

<template>
  <h1>Sources</h1>
  <p v-if="st.loading">Loading…</p>
  <p v-if="st.error" style="color: #b00020">{{ st.error }}</p>

  <div v-if="!st.loading && !st.error">
    <p><strong>omnipkgd version:</strong> <code>{{ st.version }}</code></p>
    <table style="border-collapse: collapse">
      <thead>
        <tr>
          <th style="text-align:left; padding:6px 10px; border-bottom:1px solid #ddd">source</th>
          <th style="text-align:left; padding:6px 10px; border-bottom:1px solid #ddd">available</th>
          <th style="text-align:left; padding:6px 10px; border-bottom:1px solid #ddd">version</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="s in st.sources" :key="s.source">
          <td style="padding:6px 10px; border-bottom:1px solid #eee"><code>{{ s.source }}</code></td>
          <td style="padding:6px 10px; border-bottom:1px solid #eee">{{ s.available }}</td>
          <td style="padding:6px 10px; border-bottom:1px solid #eee"><code>{{ s.version ?? '' }}</code></td>
        </tr>
      </tbody>
    </table>

    <details style="margin-top: 12px">
      <summary>Raw details</summary>
      <pre style="background:#f6f6f6; padding: 12px; overflow:auto">{{ JSON.stringify(st.sources, null, 2) }}</pre>
    </details>
  </div>
</template>

