// The project timeline's weeks: the last 12 weeks, the last one ending
// today. Each week needs its projects, which only a summary gives: either
// one summary per week, or one summary of all the past weeks per project,
// split into weeks by its days. The home asks whichever way takes fewer
// requests (data.ts).

import { addDays } from '#lib/format.ts';
import type { Day, Project, Summary } from '#lib/types.ts';
import { dayHasTime, type DateRange } from './alltime.ts';

/** The timeline's 12 weeks, oldest first; the last one ends on `end` (today). */
export function timelineRanges(end: string): DateRange[] {
	return Array.from({ length: 12 }, (_, i) => {
		const start = addDays(end, -83 + i * 7);
		return { start, end: addDays(start, 6) };
	});
}

/** For each week, whether any of `days` in it has time. */
export function weeksWithTime(days: Day[], weeks: DateRange[]): boolean[] {
	return weeks.map((week) =>
		days.some((day) => day.date >= week.start && day.date <= week.end && dayHasTime(day))
	);
}

const DAY_MS = 24 * 60 * 60 * 1000;

/**
 * The projects that may have time on or after the local date `since`: the
 * ones last active then or later. A day's margin covers every time zone,
 * since `last_activity` is UTC.
 */
export function activeSince(projects: Project[], since: string): string[] {
	const from = Date.parse(`${since}T00:00:00Z`) - DAY_MS;
	return projects
		.filter((p) => p.last_activity !== null && Date.parse(p.last_activity) >= from)
		.map((p) => p.name);
}

/**
 * A project's time in one week, as a week's summary lists it, from the
 * days of a summary of that project alone; null when it has none. Both
 * add up the same minutes, by day here and by project there.
 */
export function projectWeek(
	name: string,
	days: Day[],
	week: DateRange
): Summary['projects'][number] | null {
	const inWeek = days.filter((d) => d.date >= week.start && d.date <= week.end);
	if (!inWeek.some(dayHasTime)) return null;
	const sum = (pick: (d: Day) => number) => inWeek.reduce((total, d) => total + pick(d), 0);
	return {
		name,
		seconds: sum((d) => d.seconds),
		// Null when the user has never had a device, as in a week's summary.
		credited_seconds: inWeek.some((d) => d.credited_seconds !== null)
			? sum((d) => d.credited_seconds ?? 0)
			: null,
		ai_seconds: sum((d) => d.ai_seconds)
	};
}
