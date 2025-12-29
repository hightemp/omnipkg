<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { getHealth } from '../lib/api'

const health = ref<string>('loading...')
const error = ref<string | null>(null)

onMounted(async () => {
  try {
    const resp = await getHealth()
    health.value = resp.status
  } catch (e: any) {
    error.value = e?.message ?? String(e)
  }
})
</script>

<template>
  <div class="page-card">
    <h1>Home</h1>
    <p>Backend health: <code>{{ health }}</code></p>
    <div v-if="error" class="alert alert-danger">{{ error }}</div>

    <div class="section-card">
      <div class="text-muted mb-2">Основные экраны:</div>
      <div class="d-flex flex-wrap gap-2">
        <RouterLink class="btn btn-outline-primary" to="/search">Search</RouterLink>
        <RouterLink class="btn btn-outline-primary" to="/installed">Installed</RouterLink>
        <RouterLink class="btn btn-outline-primary" to="/catalog">Catalog</RouterLink>
        <RouterLink class="btn btn-outline-primary" to="/jobs">Jobs</RouterLink>
        <RouterLink class="btn btn-outline-primary" to="/repos">Repositories</RouterLink>
      </div>
    </div>
  </div>
</template>
