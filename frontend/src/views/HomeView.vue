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
  <h1>Home</h1>
  <p>Backend health: <code>{{ health }}</code></p>
  <p v-if="error" style="color: #b00020">{{ error }}</p>
  <p style="color:#666">
    Основные экраны:
    <RouterLink to="/search">Search</RouterLink>,
    <RouterLink to="/installed">Installed</RouterLink>,
    <RouterLink to="/catalog">Catalog</RouterLink>,
    <RouterLink to="/jobs">Jobs</RouterLink>.
  </p>
</template>
