import { defineStore } from 'pinia'
import type { PackageDTO, Source } from '../lib/api'
import { getCatalog } from '../lib/api'

export const useCatalogStore = defineStore('catalog', {
  state: () => ({
    active: 'apt' as Source,
    loading: false as boolean,
    error: null as string | null,

    apt: { prefix: 'a', q: '', items: [] as PackageDTO[] },
    snap: { section: '', prefix: 'a', q: '', items: [] as PackageDTO[] },
    flatpak: { remote: 'all', q: '', items: [] as PackageDTO[] }
  }),
  actions: {
    async refresh() {
      this.loading = true
      this.error = null
      try {
        if (this.active === 'apt') {
          const res = await getCatalog('apt', { prefix: this.apt.prefix, q: this.apt.q, limit: 100, offset: 0 })
          this.apt.items = res.items
        } else if (this.active === 'snap') {
          const res = await getCatalog('snap', {
            section: this.snap.section,
            prefix: this.snap.prefix,
            q: this.snap.q,
            limit: 100,
            offset: 0
          })
          this.snap.items = res.items
        } else {
          const res = await getCatalog('flatpak', { remote: this.flatpak.remote, q: this.flatpak.q, limit: 100, offset: 0 })
          this.flatpak.items = res.items
        }
      } catch (e: any) {
        this.error = e?.message ?? String(e)
      } finally {
        this.loading = false
      }
    }
  }
})

