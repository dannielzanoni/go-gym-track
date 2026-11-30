import { apiClient } from "@/services/http/api-client"
import type { ActivityContributionResponse } from "@/features/activity-contributions/types"

type ActivityContributionParams = {
  from: string
  to: string
  timezone: string
  signal?: AbortSignal
}

export const activityContributionService = {
  get({ from, to, timezone, signal }: ActivityContributionParams) {
    const params = new URLSearchParams({ from, to, timezone })
    return apiClient.request<ActivityContributionResponse>(`/activity-contributions?${params}`, { signal })
  },
}
