import axios from 'axios'

export type Source = 'apt' | 'snap' | 'flatpak'

export type JobState = 'queued' | 'running' | 'success' | 'failed' | 'canceled'
export type JobStream = 'stdout' | 'stderr'

export interface SourceStatus {
  source: Source
  available: boolean
  version?: string
  details?: Record<string, unknown>
}

export interface PackageDTO {
  id: string
  source: Source
  name: string
  ref: string
  summary: string
  description: string
  versionAvailable: string | null
  versionInstalled: string | null
  installed: boolean
  sizeDownload: number | null
  homepage: string | null
  license: string | null
  publisher: string | null
  metadata: Record<string, unknown>
  iconUrl: string | null
}

export interface SearchResultDTO {
  items: PackageDTO[]
  totalApprox?: number
  sourcesUsed: Source[]
}

export interface JobLogLine {
  ts: string
  stream: JobStream
  line: string
}

export interface JobDTO {
  id: string
  action: 'install' | 'remove' | 'update'
  source: Source
  ref: string
  state: JobState
  progress: number
  createdAt: string
  startedAt: string | null
  finishedAt: string | null
  error: { code: string; message: string; details?: Record<string, unknown> } | null
  logTail: JobLogLine[]
}

export interface SourcesResponse {
  version: string
  sources: SourceStatus[]
}

export interface AptSourcesResponse {
  sourcesList: string
  path?: string
}

export interface FlatpakRemote {
  name: string
  url: string
  comment?: string
}

export interface FlatpakRemotesResponse {
  items: FlatpakRemote[]
}

export interface SnapProxyResponse {
  proxyStore: string
}

export const api = axios.create({
  baseURL: '/api/v1',
  timeout: 15_000
})

export async function getHealth(): Promise<{ status: string }> {
  const { data } = await api.get('/health')
  return data
}

export async function getSources(): Promise<SourcesResponse> {
  const { data } = await api.get('/sources')
  return data
}

export async function searchPackages(params: {
  q: string
  sources?: Source[]
  limit?: number
  offset?: number
}): Promise<SearchResultDTO> {
  const { q, sources, limit, offset } = params
  const { data } = await api.get('/search', {
    params: {
      q,
      sources: sources?.join(','),
      limit,
      offset
    }
  })
  return data
}

export async function getPackage(source: Source, ref: string): Promise<PackageDTO> {
  const { data } = await api.get(`/package/${encodeURIComponent(source)}/${encodeURIComponent(ref)}`)
  return data
}

export async function getInstalled(params: {
  sources?: Source[]
  q?: string
  limit?: number
  offset?: number
}): Promise<SearchResultDTO> {
  const { data } = await api.get('/installed', {
    params: {
      sources: params.sources?.join(','),
      q: params.q,
      limit: params.limit,
      offset: params.offset
    }
  })
  return data
}

export async function getCatalog(source: Source, params: {
  q?: string
  prefix?: string
  remote?: string
  section?: string
  limit?: number
  offset?: number
}): Promise<{ items: PackageDTO[]; totalApprox?: number }> {
  const { data } = await api.get(`/catalog/${encodeURIComponent(source)}`, { params })
  return data
}

export async function getAptSources(): Promise<AptSourcesResponse> {
  const { data } = await api.get('/repos/apt')
  return data
}

export async function saveAptSources(sourcesList: string): Promise<{ jobId: string }> {
  const { data } = await api.put('/repos/apt', { sourcesList })
  return data
}

export async function getFlatpakRemotes(): Promise<FlatpakRemotesResponse> {
  const { data } = await api.get('/repos/flatpak')
  return data
}

export async function addFlatpakRemote(params: { name: string; url: string; system?: boolean }): Promise<{ jobId: string }> {
  const { data } = await api.post('/repos/flatpak', params)
  return data
}

export async function updateFlatpakRemote(name: string, params: { url: string; system?: boolean }): Promise<{ jobId: string }> {
  const { data } = await api.put(`/repos/flatpak/${encodeURIComponent(name)}`, params)
  return data
}

export async function removeFlatpakRemote(name: string, system?: boolean): Promise<{ jobId: string }> {
  const { data } = await api.delete(`/repos/flatpak/${encodeURIComponent(name)}`, {
    params: { system: system ? 1 : 0 }
  })
  return data
}

export async function getSnapProxy(): Promise<SnapProxyResponse> {
  const { data } = await api.get('/repos/snap')
  return data
}

export async function setSnapProxy(proxyStore: string): Promise<{ jobId: string }> {
  const { data } = await api.put('/repos/snap', { proxyStore })
  return data
}

export async function clearSnapProxy(): Promise<{ jobId: string }> {
  const { data } = await api.put('/repos/snap', { clear: true })
  return data
}

export async function actionInstall(body: { source: Source; ref: string; options?: Record<string, unknown> }): Promise<{ jobId: string }> {
  const { data } = await api.post('/actions/install', body)
  return data
}
export async function actionRemove(body: { source: Source; ref: string; options?: Record<string, unknown> }): Promise<{ jobId: string }> {
  const { data } = await api.post('/actions/remove', body)
  return data
}
export async function actionUpdate(body: { source: Source; ref: string; options?: Record<string, unknown> }): Promise<{ jobId: string }> {
  const { data } = await api.post('/actions/update', body)
  return data
}

export async function getJobs(params: { limit?: number; offset?: number } = {}): Promise<{ items: JobDTO[]; totalApprox: number }> {
  const { data } = await api.get('/jobs', { params })
  return data
}

export async function getJob(jobId: string): Promise<JobDTO> {
  const { data } = await api.get(`/jobs/${encodeURIComponent(jobId)}`)
  return data
}

export async function cancelJob(jobId: string): Promise<{ ok: boolean }> {
  const { data } = await api.post(`/jobs/${encodeURIComponent(jobId)}/cancel`)
  return data
}
