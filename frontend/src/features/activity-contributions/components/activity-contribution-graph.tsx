import { useMemo } from "react"
import { useQuery } from "@tanstack/react-query"
import { CalendarDays } from "lucide-react"
import { useTranslation } from "react-i18next"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from "@/components/ui/tooltip"
import { useAuth } from "@/features/auth/context/auth-context"
import { activityContributionService } from "@/features/activity-contributions/api/activity-contribution-service"
import type { ActivityContributionDay } from "@/features/activity-contributions/types"
import { cn } from "@/lib/utils"

type ActivityContributionGraphProps = {
  from?: string
  to?: string
  className?: string
}

type ContributionCell = {
  date: string
  inRange: boolean
  contribution?: ActivityContributionDay
}

const intensityClasses = [
  "bg-muted/65 ring-1 ring-inset ring-foreground/8",
  "bg-primary/20 ring-1 ring-inset ring-primary/15",
  "bg-primary/40",
  "bg-primary/65",
  "bg-primary",
]

function localDateKey(date: Date) {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, "0")
  const day = String(date.getDate()).padStart(2, "0")
  return `${year}-${month}-${day}`
}

function parseDateKey(value: string) {
  return new Date(`${value}T12:00:00Z`)
}

function shiftDateKey(value: string, days: number) {
  const date = parseDateKey(value)
  date.setUTCDate(date.getUTCDate() + days)
  return date.toISOString().slice(0, 10)
}

function buildContributionWeeks(from: string, to: string, days: ActivityContributionDay[]) {
  const contributions = new Map(days.map((day) => [day.date, day]))
  const first = parseDateKey(from)
  first.setUTCDate(first.getUTCDate() - first.getUTCDay())
  const last = parseDateKey(to)
  last.setUTCDate(last.getUTCDate() + (6 - last.getUTCDay()))

  const weeks: ContributionCell[][] = []
  let currentWeek: ContributionCell[] = []
  for (const cursor = new Date(first); cursor <= last; cursor.setUTCDate(cursor.getUTCDate() + 1)) {
    const date = cursor.toISOString().slice(0, 10)
    currentWeek.push({
      date,
      inRange: date >= from && date <= to,
      contribution: contributions.get(date),
    })
    if (currentWeek.length === 7) {
      weeks.push(currentWeek)
      currentWeek = []
    }
  }
  return weeks
}

export function ActivityContributionGraph({ from: fromProp, to: toProp, className }: ActivityContributionGraphProps) {
  const { user } = useAuth()
  const { t, i18n } = useTranslation()
  const locale = i18n.resolvedLanguage === "pt-BR" ? "pt-BR" : "en-US"
  const to = toProp ?? localDateKey(new Date())
  const from = fromProp ?? shiftDateKey(to, -364)
  const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone || "America/Sao_Paulo"
  const query = useQuery({
    queryKey: ["activity-contributions", user?.id, from, to, timezone],
    queryFn: ({ signal }) => activityContributionService.get({ from, to, timezone, signal }),
  })

  const weeks = useMemo(
    () => buildContributionWeeks(from, to, query.data?.days ?? []),
    [from, query.data?.days, to],
  )
  const monthFormatter = useMemo(
    () => new Intl.DateTimeFormat(locale, { month: "short", timeZone: "UTC" }),
    [locale],
  )
  const dateFormatter = useMemo(
    () => new Intl.DateTimeFormat(locale, { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" }),
    [locale],
  )
  const weekdayFormatter = useMemo(
    () => new Intl.DateTimeFormat(locale, { weekday: "short", timeZone: "UTC" }),
    [locale],
  )
  const weekdayLabels = useMemo(() => Array.from({ length: 7 }, (_, index) => {
    const date = new Date("2024-01-07T12:00:00Z")
    date.setUTCDate(date.getUTCDate() + index)
    return weekdayFormatter.format(date).replace(".", "").slice(0, 3)
  }), [weekdayFormatter])
  const monthLabels = useMemo(() => (
    weeks.map((week, index) => {
      const firstInRange = week.find((cell) => cell.inRange)
      if (!firstInRange) return ""
      const date = parseDateKey(firstInRange.date)
      const previousInRange = weeks[index - 1]?.[6]
      if (previousInRange && parseDateKey(previousInRange.date).getUTCMonth() === date.getUTCMonth()) return ""
      return monthFormatter.format(date).replace(".", "")
    })
  ), [monthFormatter, weeks])

  function activityNames(day?: ActivityContributionDay) {
    if (!day) return t("activityContributions.noActivity")
    const names: string[] = []
    if (day.hasWorkout) names.push(t("activityContributions.workout"))
    for (const cardioType of day.cardioTypes) {
      names.push(t(`cardio.${cardioType}`, { defaultValue: cardioType }))
    }
    return names.join(" + ")
  }

  return (
    <Card className={cn("gap-0 border-border bg-card/70 p-4 sm:p-6", className)}>
      <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div>
          <p className="flex items-center gap-2 text-xs font-semibold uppercase tracking-[.16em] text-primary"><CalendarDays className="size-4" /> {t("activityContributions.eyebrow")}</p>
          <h2 className="font-display mt-1 text-2xl font-bold">{t("activityContributions.title")}</h2>
          <p className="mt-1 max-w-2xl text-xs leading-relaxed text-muted-foreground">{t("activityContributions.description")}</p>
        </div>
        {query.data && (
          <div className="flex flex-wrap gap-2">
            <Badge variant="secondary">{t("activityContributions.activeDays", { count: query.data.totalActiveDays })}</Badge>
            <Badge variant="outline">{t("activityContributions.activities", { count: query.data.totalActivities })}</Badge>
          </div>
        )}
      </div>

      {query.isLoading && <div className="mt-6 h-28 animate-pulse rounded-xl bg-muted/55" aria-label={t("activityContributions.loading")} />}
      {query.isError && !query.isLoading && (
        <div className="mt-6 rounded-xl border border-destructive/20 bg-destructive/5 p-5 text-center">
          <p className="text-sm font-semibold">{t("activityContributions.loadError")}</p>
          <Button type="button" variant="outline" size="sm" className="mt-3" onClick={() => void query.refetch()}>{t("common.retry")}</Button>
        </div>
      )}

      {query.data && (
        <TooltipProvider>
          <div dir="rtl" className="mt-6 overflow-x-auto pb-2" aria-label={t("activityContributions.graphLabel")}>
            <div dir="ltr" className="w-max min-w-full">
              <div className="ml-8 flex h-5 gap-1 text-[10px] text-muted-foreground">
                {monthLabels.map((label, index) => <div key={`${index}-${label}`} className="relative w-3 shrink-0"><span className="absolute left-0 whitespace-nowrap">{label}</span></div>)}
              </div>
              <div className="flex gap-2">
                <div className="grid w-6 shrink-0 grid-rows-7 gap-1 text-[9px] text-muted-foreground">
                  {weekdayLabels.map((label, index) => <span key={label} className="flex h-3 items-center">{index % 2 === 1 ? label : ""}</span>)}
                </div>
                <div className="flex gap-1">
                  {weeks.map((week, weekIndex) => (
                    <div key={week[0]?.date ?? weekIndex} className="flex flex-col gap-1">
                      {week.map((cell) => {
                        if (!cell.inRange) return <span key={cell.date} className="size-3" aria-hidden="true" />
                        const level = cell.contribution?.intensityLevel ?? 0
                        const formattedDate = dateFormatter.format(parseDateKey(cell.date))
                        const details = activityNames(cell.contribution)
                        const ariaLabel = cell.contribution
                          ? `${formattedDate}: ${t("activityContributions.activityCount", { count: cell.contribution.activityCount })}. ${details}`
                          : `${formattedDate}: ${details}`
                        return (
                          <Tooltip key={cell.date}>
                            <TooltipTrigger type="button" className={cn("size-3 rounded-[3px] transition-transform hover:scale-125 focus-visible:scale-125", intensityClasses[level])} aria-label={ariaLabel} />
                            <TooltipContent className="flex-col items-start gap-0.5">
                              <span className="font-semibold">{formattedDate}</span>
                              <span>{cell.contribution ? t("activityContributions.activityCount", { count: cell.contribution.activityCount }) : t("activityContributions.noActivity")}</span>
                              {cell.contribution && <span className="opacity-75">{details}</span>}
                            </TooltipContent>
                          </Tooltip>
                        )
                      })}
                    </div>
                  ))}
                </div>
              </div>
            </div>
          </div>
          <div className="mt-3 flex items-center justify-end gap-1.5 text-[10px] text-muted-foreground">
            <span>{t("activityContributions.less")}</span>
            {intensityClasses.map((className, level) => <span key={level} className={cn("size-3 rounded-[3px]", className)} aria-hidden="true" />)}
            <span>{t("activityContributions.more")}</span>
          </div>
        </TooltipProvider>
      )}
    </Card>
  )
}
