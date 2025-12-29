import { defineStore } from 'pinia'
import type { JobDTO } from '../lib/api'
import { cancelJob, getJobs } from '../lib/api'
import { connectEvents, type SseEvent } from '../lib/sse'

export const useJobsStore = defineStore('jobs', {
  state: () => ({
    loading: false as boolean,
    error: null as string | null,
    items: [] as JobDTO[],
    lastItems: [] as JobDTO[],
    es: null as EventSource | null,
    showSuccess: false as boolean,
    expanded: new Set<string>()
  }),
  actions: {
    pruneExpanded() {
      for (const j of this.items) {
        if (j.state === 'success' && this.expanded.has(j.id)) {
          this.expanded.delete(j.id)
        }
      }
    },
    async refresh() {
      this.loading = true
      this.error = null
      try {
        const res = await getJobs({ limit: 100, offset: 0 })
        this.items = res.items
        this.lastItems = [...res.items]
        this.pruneExpanded()
      } catch (e: any) {
        this.error = e?.message ?? String(e)
        if (this.lastItems.length > 0 && this.items.length === 0) {
          this.items = [...this.lastItems]
        }
      } finally {
        this.loading = false
      }
    },
    startSse() {
      if (this.es) return
      this.es = connectEvents((ev: SseEvent) => {
        if (ev.type === 'job.log') {
          const j = this.items.find((x) => x.id === ev.jobId)
          if (j) {
            j.logTail = [...(j.logTail ?? []), { ts: ev.ts, stream: ev.stream, line: ev.line }].slice(-200)
          }
          return
        }
        const job = ev.job
        const idx = this.items.findIndex((x) => x.id === job.id)
        if (idx >= 0) this.items[idx] = job
        else this.items.unshift(job)
        if (job.state === 'success') {
          this.expanded.delete(job.id)
        }
      })
      this.es.onerror = () => {
        // browser auto-reconnects; keep silent
      }
    },
    stopSse() {
      this.es?.close()
      this.es = null
    },
    async cancel(id: string) {
      await cancelJob(id)
    },
    toggleExpanded(id: string) {
      if (this.expanded.has(id)) this.expanded.delete(id)
      else this.expanded.add(id)
    },
    toggleShowSuccess() {
      this.showSuccess = !this.showSuccess
    }
  }
})
