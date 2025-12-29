import { defineStore } from 'pinia'
import type { PackageDTO, Source } from '../lib/api'
import { getCatalog } from '../lib/api'

export const useCatalogStore = defineStore('catalog', {
  state: () => ({
    active: 'apt' as Source,
    loading: false as boolean,
    error: null as string | null,

    apt: { prefix: 'a', q: '', items: [] as PackageDTO[], lastItems: [] as PackageDTO[], limit: 40, offset: 0, hasMore: false },
    snap: { section: '', prefix: 'a', q: '', items: [] as PackageDTO[], lastItems: [] as PackageDTO[], limit: 40, offset: 0, hasMore: false },
    flatpak: { remote: 'all', q: '', items: [] as PackageDTO[], lastItems: [] as PackageDTO[], limit: 40, offset: 0, hasMore: false }
  }),
  actions: {
    async refresh(reset = true) {
      this.loading = true
      this.error = null
      try {
        if (this.active === 'apt') {
          if (reset) {
            this.apt.offset = 0
            this.apt.items = []
          }
          const res = await getCatalog('apt', {
            prefix: this.apt.prefix,
            q: this.apt.q,
            limit: this.apt.limit,
            offset: this.apt.offset
          })
          if (this.apt.offset > 0) {
            this.apt.items = [...this.apt.items, ...res.items]
          } else {
            this.apt.items = res.items
          }
          this.apt.lastItems = [...this.apt.items]
          this.apt.hasMore = res.items.length === this.apt.limit
          if (this.apt.hasMore) {
            this.apt.offset += this.apt.limit
          }
        } else if (this.active === 'snap') {
          if (reset) {
            this.snap.offset = 0
            this.snap.items = []
          }
          const res = await getCatalog('snap', {
            section: this.snap.section,
            prefix: this.snap.prefix,
            q: this.snap.q,
            limit: this.snap.limit,
            offset: this.snap.offset
          })
          if (this.snap.offset > 0) {
            this.snap.items = [...this.snap.items, ...res.items]
          } else {
            this.snap.items = res.items
          }
          this.snap.lastItems = [...this.snap.items]
          this.snap.hasMore = res.items.length === this.snap.limit
          if (this.snap.hasMore) {
            this.snap.offset += this.snap.limit
          }
        } else {
          if (reset) {
            this.flatpak.offset = 0
            this.flatpak.items = []
          }
          const res = await getCatalog('flatpak', {
            remote: this.flatpak.remote,
            q: this.flatpak.q,
            limit: this.flatpak.limit,
            offset: this.flatpak.offset
          })
          if (this.flatpak.offset > 0) {
            this.flatpak.items = [...this.flatpak.items, ...res.items]
          } else {
            this.flatpak.items = res.items
          }
          this.flatpak.lastItems = [...this.flatpak.items]
          this.flatpak.hasMore = res.items.length === this.flatpak.limit
          if (this.flatpak.hasMore) {
            this.flatpak.offset += this.flatpak.limit
          }
        }
      } catch (e: any) {
        this.error = e?.message ?? String(e)
        if (this.active === 'apt' && this.apt.lastItems.length > 0 && this.apt.items.length === 0) {
          this.apt.items = [...this.apt.lastItems]
        }
        if (this.active === 'snap' && this.snap.lastItems.length > 0 && this.snap.items.length === 0) {
          this.snap.items = [...this.snap.lastItems]
        }
        if (this.active === 'flatpak' && this.flatpak.lastItems.length > 0 && this.flatpak.items.length === 0) {
          this.flatpak.items = [...this.flatpak.lastItems]
        }
      } finally {
        this.loading = false
      }
    },
    async loadMore() {
      if (this.loading) return
      if (this.active === 'apt' && this.apt.hasMore) {
        await this.refresh(false)
      } else if (this.active === 'snap' && this.snap.hasMore) {
        await this.refresh(false)
      } else if (this.active === 'flatpak' && this.flatpak.hasMore) {
        await this.refresh(false)
      }
    }
  }
})
