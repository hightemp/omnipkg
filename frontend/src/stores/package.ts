import { defineStore } from 'pinia'
import type { PackageDTO, Source } from '../lib/api'
import { getPackage } from '../lib/api'

type Key = `${Source}:${string}`

export const usePackageStore = defineStore('package', {
  state: () => ({
    loading: false as boolean,
    error: null as string | null,
    cache: new Map<Key, PackageDTO>()
  }),
  actions: {
    async fetch(source: Source, ref: string): Promise<PackageDTO | null> {
      const key: Key = `${source}:${ref}`
      const cached = this.cache.get(key)
      if (cached) return cached

      this.loading = true
      this.error = null
      try {
        const pkg = await getPackage(source, ref)
        this.cache.set(key, pkg)
        return pkg
      } catch (e: any) {
        this.error = e?.message ?? String(e)
        return null
      } finally {
        this.loading = false
      }
    }
  }
})

