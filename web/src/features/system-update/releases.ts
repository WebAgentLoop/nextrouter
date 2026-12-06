/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { z } from 'zod'

export const systemReleaseSchema = z.object({
  tag_name: z.string().trim().min(1),
  name: z.string().nullable().optional(),
  body: z.string().nullable().optional(),
  published_at: z.iso.datetime().nullable().optional(),
  prerelease: z.boolean(),
})

/** GitHub repository used as the source for system update checks. */
export const SYSTEM_UPDATE_GITHUB_REPO = 'WebAgentLoop/nextrouter'

export function getSystemReleasesUrl(): string {
  return `https://api.github.com/repos/${SYSTEM_UPDATE_GITHUB_REPO}/releases?per_page=100`
}

export function getSystemLatestReleaseUrl(): string {
  return `https://api.github.com/repos/${SYSTEM_UPDATE_GITHUB_REPO}/releases/latest`
}

export type SystemRelease = z.infer<typeof systemReleaseSchema>

type SystemVersion = {
  family: 'upstream' | 'nextrouter'
  core: bigint[]
  stage: number
  sequence: bigint
  revision: bigint
}

const releaseStages: Record<string, number> = {
  alpha: 0,
  beta: 1,
  rc: 2,
  stable: 3,
  patch: 4,
}

/** Project tags include post-release patches and historical numeric revisions. */
export function parseSystemVersion(
  value: string | null | undefined
): SystemVersion | null {
  const trimmed = value?.trim()
  if (!trimmed) return null

  // NextRouter tags: nextrouter-2026.12.06.1 (DATE.SEQUENCE).
  // Also accept the bare 2026.12.06.1 form (VERSION without prefix).
  const nextrouterMatch = trimmed.match(
    /^(?:nextrouter-)?(\d{4}\.\d{1,2}\.\d{1,2}\.\d+(?:\.\d+)*)(?:\+[\da-zA-Z.-]+)?$/i
  )
  if (nextrouterMatch) {
    const core = nextrouterMatch[1].split('.').map((part) => BigInt(part))
    if (core.every((part) => part === 0n)) return null
    return {
      family: 'nextrouter',
      core,
      stage: releaseStages.stable,
      sequence: 0n,
      revision: 0n,
    }
  }

  const match = trimmed.match(
    /^v?(\d+(?:\.\d+){2,})(?:-(alpha|beta|rc|patch)(?:\.(\d+))?(?:-i18nfix\.(\d+))?)?(?:\+[\da-zA-Z.-]+)?$/
  )
  if (!match || (match[4] && match[2] !== 'rc')) return null

  const core = match[1].split('.').map((part) => BigInt(part))
  if (core.every((part) => part === 0n)) return null

  return {
    family: 'upstream',
    core,
    stage: releaseStages[match[2] ?? 'stable'],
    sequence: BigInt(match[3] ?? '0'),
    revision: BigInt(match[4] ?? '0'),
  }
}

export function compareSystemVersions(
  left: string | null | undefined,
  right: string | null | undefined
): -1 | 0 | 1 | null {
  const a = parseSystemVersion(left)
  const b = parseSystemVersion(right)
  if (!a || !b) return null

  // Cross-family: an old upstream install should be guided to NextRouter releases.
  if (a.family !== b.family) {
    if (a.family === 'upstream' && b.family === 'nextrouter') return -1
    if (a.family === 'nextrouter' && b.family === 'upstream') return 1
    return null
  }

  for (let index = 0; index < Math.max(a.core.length, b.core.length); index++) {
    const leftPart = a.core[index] ?? 0n
    const rightPart = b.core[index] ?? 0n
    if (leftPart !== rightPart) return leftPart < rightPart ? -1 : 1
  }
  if (a.stage !== b.stage) return a.stage < b.stage ? -1 : 1
  if (a.sequence !== b.sequence) return a.sequence < b.sequence ? -1 : 1
  if (a.revision !== b.revision) return a.revision < b.revision ? -1 : 1
  return 0
}

const publishedReleaseSchema = systemReleaseSchema.extend({
  draft: z.boolean(),
})

export function selectLatestRelease(payload: unknown): SystemRelease | null {
  if (!Array.isArray(payload)) throw new Error('Unexpected release payload')

  let latest: SystemRelease | null = null
  let validPayload = payload.length === 0
  for (const item of payload) {
    const parsed = publishedReleaseSchema.safeParse(item)
    if (!parsed.success) continue
    validPayload = true
    const release = parsed.data
    if (release.draft || !parseSystemVersion(release.tag_name)) continue
    if (
      !latest ||
      compareSystemVersions(release.tag_name, latest.tag_name) === 1
    ) {
      latest = systemReleaseSchema.parse(release)
    }
  }
  if (!validPayload) throw new Error('Unexpected release payload')
  return latest
}

export function getSystemReleaseUrl(release: SystemRelease): string {
  return `https://github.com/${SYSTEM_UPDATE_GITHUB_REPO}/releases/tag/${encodeURIComponent(release.tag_name)}`
}
