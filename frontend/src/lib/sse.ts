import type { JobDTO } from './api'

export type SseEvent =
  | { type: 'job.created'; job: JobDTO }
  | { type: 'job.updated'; job: JobDTO }
  | { type: 'job.finished'; job: JobDTO }
  | { type: 'job.log'; jobId: string; ts: string; stream: 'stdout' | 'stderr'; line: string }

export function connectEvents(onEvent: (e: SseEvent) => void): EventSource {
  const es = new EventSource('/api/v1/events')

  const bind = (name: SseEvent['type']) => {
    es.addEventListener(name, (ev: MessageEvent) => {
      try {
        const data = JSON.parse(ev.data)
        if (name === 'job.log') {
          onEvent({ type: 'job.log', ...data })
        } else {
          onEvent({ type: name, job: data.job })
        }
      } catch {
        // ignore parse errors
      }
    })
  }

  bind('job.created')
  bind('job.updated')
  bind('job.finished')
  bind('job.log')
  return es
}

