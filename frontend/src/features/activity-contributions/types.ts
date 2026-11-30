export type ActivityContributionDay = {
  date: string
  activityCount: number
  workoutCount: number
  cardioCount: number
  hasWorkout: boolean
  hasCardio: boolean
  cardioTypes: string[]
  intensityLevel: 0 | 1 | 2 | 3 | 4
}

export type ActivityContributionResponse = {
  from: string
  to: string
  totalActiveDays: number
  totalActivities: number
  days: ActivityContributionDay[]
}
