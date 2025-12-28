import { defineStore } from 'pinia'
import type { PackageDTO, Source } from '../lib/api'
import { getInstalled } from '../lib/api'

export const useInstalledStore = defineStore('installed', {
  state: () => ({
    q: '' as string,
    sources: ['apt', 'snap', 'flatpak'] as Source[],
    loading: false as boolean,
    error: null as string | null,
    items: [] as PackageDTO[]
  }),
  actions: {
    async refresh() {
      this.loading = true
      this.error = null
      try {
        const res = await getInstalled({ sources: this.sources, q: this.q, limit: 200, offset: 0 })
        this.items = res.items
      } catch (e: any) {
        this.error = e?.message ?? String(e)
      } finally {
        this.loading = false
      }
    }
  }
})

