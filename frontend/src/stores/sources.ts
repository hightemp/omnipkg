import { defineStore } from 'pinia'
import type { SourceStatus, SourcesResponse } from '../lib/api'
import { getSources } from '../lib/api'

export const useSourcesStore = defineStore('sources', {
  state: () => ({
    loading: false as boolean,
    version: '' as string,
    sources: [] as SourceStatus[],
    error: null as string | null
  }),
  getters: {
    availableSources: (state) => state.sources.filter((s) => s.available).map((s) => s.source),
    unavailableSources: (state) =>
      state.sources
        .filter((s) => !s.available)
        .map((s) => {
          const details = s.details as Record<string, unknown> | undefined
          const err = details?.error
          return {
            source: s.source,
            reason: typeof err === 'string' && err ? err : 'unavailable'
          }
        }),
    flatpakNeedsRemotes: (state) => {
      const flatpak = state.sources.find((s) => s.source === 'flatpak')
      const details = flatpak?.details as Record<string, unknown> | undefined
      const remotesCount = details?.remotesCount
      if (typeof remotesCount === 'number') {
        return remotesCount === 0
      }
      const err = details?.error
      return flatpak != null && typeof err === 'string' && err.includes('no flatpak remotes')
    }
  },
  actions: {
    async refresh() {
      this.loading = true
      this.error = null
      try {
        const resp: SourcesResponse = await getSources()
        this.version = resp.version
        this.sources = resp.sources
      } catch (e: any) {
        this.error = e?.message ?? String(e)
      } finally {
        this.loading = false
      }
    }
  }
})
