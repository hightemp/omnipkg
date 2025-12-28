import { defineStore } from 'pinia'
import type { PackageDTO, Source } from '../lib/api'
import { searchPackages } from '../lib/api'

export const useSearchStore = defineStore('search', {
  state: () => ({
    q: '' as string,
    sources: ['apt', 'snap', 'flatpak'] as Source[],
    loading: false as boolean,
    error: null as string | null,
    items: [] as PackageDTO[]
  }),
  actions: {
    async run() {
      const q = this.q.trim()
      if (!q) {
        this.items = []
        return
      }
      this.loading = true
      this.error = null
      try {
        const res = await searchPackages({ q, sources: this.sources, limit: 50, offset: 0 })
        this.items = res.items
      } catch (e: any) {
        this.error = e?.message ?? String(e)
      } finally {
        this.loading = false
      }
    }
  }
})

