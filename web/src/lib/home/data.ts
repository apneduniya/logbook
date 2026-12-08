// What the signed-in home asks the API for, and what it reuses.
//
// A load asks for today, the range's summary (All Time: one per year), the
// project list and the project timeline. Summaries that end before today,
// and the project list, come from a PastCache for a few minutes, so a live
// reload asks again only for what includes today: today, the summary
// ending today and the current week. Within a load, the same summary is
// asked for once: on Last 7 days, the range is the current week.
//
// The timeline's 11 past weeks need their projects. The home asks for each
// past week with time, or for each project active in those weeks over all
// of them, whichever is fewer requests (weeks.ts). Which weeks have time
// comes from the range's summary when it covers them (All Time, the last
// year), and otherwise from one summary of the past weeks.

import { addDays } from '#lib/format.ts';
import type { Project, Range, Summary, Today } from '#lib/types.ts';
import { allTimeRanges, mergeSummaries, type DateRange } from './alltime.ts';
import { PastCache } from './cache.ts';
import { withProjectDefaults, withSummaryDefaults } from './compat.ts';
import type { Week } from './dashboard.ts';
import { activeSince, projectWeek, timelineRanges, weeksWithTime } from './weeks.ts';

/** A summary's dates, and the one project it counts; every project when unset. */
export type SummaryQuery = DateRange & { project?: string };

/** The API calls the home makes (Api has them). */
export interface HomeApi {
	today(): Promise<Today>;
	summary(q: SummaryQuery): Promise<Summary>;
	projects(): Promise<Project[]>;
}

/** Everything the dashboard shows. */
export interface HomeData {
	range: Range;
	today: Today;
	summary: Summary;
	projects: Project[];
	projectTimeline: Week[];
}

/** How many days each range other than All Time covers, today included. */
const RANGE_DAYS: Record<Exclude<Range, 'all'>, number> = { '7d': 7, '30d': 30, year: 365 };

type Ask = (q: SummaryQuery) => Promise<Summary>;

/**
 * Loads the home for `user` (an id) and `range`. Answers that can't change
 * often are reused from `cache`; the cache keys say whose they are, in
 * which time zone, and whether the user had a device yet, so a new device
 * or a time zone change asks again at once.
 */
export async function loadHome(
	api: HomeApi,
	cache: PastCache,
	user: string,
	range: Range
): Promise<HomeData> {
	const today = withSummaryDefaults(await api.today());
	const end = today.end;
	const scope = `${user} ${today.timezone} ${today.credited_seconds === null ? 'raw' : 'counted'}`;
	const thisLoad = new PastCache(Infinity);
	const summary: Ask = (q) => {
		const project = q.project === undefined ? '' : ` project ${JSON.stringify(q.project)}`;
		const key = `${scope} summary ${q.start} ${q.end}${project}`;
		const ask = async () => withSummaryDefaults(await api.summary(q));
		return (q.end < end ? cache : thisLoad).get(key, ask);
	};
	const years = allTimeRanges(end);
	const first = range === 'all' ? years[0].start : addDays(end, -(RANGE_DAYS[range] - 1));
	const rangeSummary =
		range === 'all'
			? Promise.all(years.map(summary)).then((parts) => mergeSummaries(parts, end, today.timezone))
			: summary({ start: first, end });
	const projects = cache.get(`${scope} projects`, async () =>
		(await api.projects()).map(withProjectDefaults)
	);
	const weeks = timelineRanges(end);
	const [s, list, projectTimeline] = await Promise.all([
		rangeSummary,
		projects,
		timeline(weeks, summary, projects, first <= weeks[0].start ? rangeSummary : null)
	]);
	return { range, today, summary: s, projects: list, projectTimeline };
}

/**
 * The timeline's weeks with their projects. `covering` is the range's
 * summary when its days cover the past weeks, else null.
 */
async function timeline(
	weeks: DateRange[],
	summary: Ask,
	projects: Promise<Project[]>,
	covering: Promise<Summary> | null
): Promise<Week[]> {
	const past = weeks.slice(0, -1);
	const current = weeks[weeks.length - 1];
	const pastDates = { start: past[0].start, end: past[past.length - 1].end };
	const [busy, active, thisWeek] = await Promise.all([
		(covering ?? summary(pastDates)).then((s) => weeksWithTime(s.days, past)),
		projects.then((list) => activeSince(list, pastDates.start)),
		summary(current)
	]);
	let pastWeeks: Week[];
	if (active.length < busy.filter(Boolean).length) {
		// One summary of the past weeks per active project, split into weeks.
		const parts = await Promise.all(active.map((project) => summary({ ...pastDates, project })));
		pastWeeks = past.map((week) => ({
			...week,
			projects: parts.flatMap((part, i) => projectWeek(active[i], part.days, week) ?? [])
		}));
	} else {
		pastWeeks = await Promise.all(
			past.map(async (week, i) => ({
				...week,
				projects: busy[i] ? (await summary(week)).projects : []
			}))
		);
	}
	return [...pastWeeks, { ...current, projects: thisWeek.projects }];
}
