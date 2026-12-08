// What the signed-in home asks the API for, and what it reuses.
//
// A load asks for today, the range's summary (All Time: one per year), the
// project list and the project timeline. Summaries that end before today,
// and the project list, come from a PastCache for a few minutes, so a live
// reload asks again only for what includes today: today, the summary
// ending today and the current week.

import { addDays } from '#lib/format.ts';
import type { Project, Range, Summary, Today } from '#lib/types.ts';
import { allTimeRanges, mergeSummaries, type DateRange } from './alltime.ts';
import type { PastCache } from './cache.ts';
import { withProjectDefaults, withSummaryDefaults } from './compat.ts';
import type { Week } from './dashboard.ts';
import { timelineRanges, weeksWithTime } from './weeks.ts';

/** The API calls the home makes (Api has them). */
export interface HomeApi {
	today(): Promise<Today>;
	summary(q: DateRange): Promise<Summary>;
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
	const summary = (r: DateRange): Promise<Summary> => {
		const ask = async () => withSummaryDefaults(await api.summary({ start: r.start, end: r.end }));
		return r.end < end ? cache.get(`${scope} summary ${r.start} ${r.end}`, ask) : ask();
	};
	const [rangeSummary, projects, projectTimeline] = await Promise.all([
		range === 'all'
			? allTime(end, today.timezone, summary)
			: summary({ start: addDays(end, -(RANGE_DAYS[range] - 1)), end }),
		cache.get(`${scope} projects`, async () => (await api.projects()).map(withProjectDefaults)),
		timeline(end, summary)
	]);
	return { range, today, summary: rangeSummary, projects, projectTimeline };
}

/** All Time: a summary per year since Logbook's history starts, merged. */
async function allTime(
	end: string,
	timezone: string,
	summary: (r: DateRange) => Promise<Summary>
): Promise<Summary> {
	const parts = await Promise.all(allTimeRanges(end).map(summary));
	return mergeSummaries(parts, end, timezone);
}

/**
 * The timeline's weeks with their projects. One summary of the 11 past
 * weeks says which have time; only those, and the current week, are asked
 * for their projects.
 */
async function timeline(end: string, summary: (r: DateRange) => Promise<Summary>): Promise<Week[]> {
	const weeks = timelineRanges(end);
	const past = weeks.slice(0, -1);
	const window = await summary({ start: past[0].start, end: past[past.length - 1].end });
	const busy = [...weeksWithTime(window.days, past), true];
	return Promise.all(
		weeks.map(async (week, i) => ({
			...week,
			projects: busy[i] ? (await summary(week)).projects : []
		}))
	);
}
