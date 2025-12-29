import { defineStore } from 'pinia'
import type { PackageDTO, Source } from '../lib/api'
import { getInstalled } from '../lib/api'

export const useInstalledStore = defineStore('installed', {
  state: () => ({
    q: '' as string,
    sources: ['apt', 'snap', 'flatpak'] as Source[],
    loading: false as boolean,
    error: null as string | null,
    items: [] as PackageDTO[],
    lastItems: [] as PackageDTO[],
    limit: 50,
    offset: 0,
    hasMore: false
  }),
  actions: {
    async refresh(reset = true) {
      this.loading = true
      this.error = null
      try {
        if (reset) {
          this.offset = 0
          this.items = []
        }
        const res = await getInstalled({ sources: this.sources, q: this.q, limit: this.limit, offset: this.offset })
        if (this.offset > 0) {
          this.items = [...this.items, ...res.items]
        } else {
          this.items = res.items
        }
        this.lastItems = [...this.items]
        this.hasMore = res.items.length === this.limit
        if (this.hasMore) {
          this.offset += this.limit
        }
      } catch (e: any) {
        this.error = e?.message ?? String(e)
        if (this.lastItems.length > 0 && this.items.length === 0) {
          this.items = [...this.lastItems]
        }
      } finally {
        this.loading = false
      }
    },
    async loadMore() {
      if (this.loading || !this.hasMore) return
      await this.refresh(false)
    }
  }
})
