// The project timeline's weeks: the last 12 weeks, the last one ending
// today. Each week needs its own summary for its projects, so the home
// first asks one summary of the 11 past weeks which of them have any time
// and skips the rest.

import { addDays } from '#lib/format.ts';
import type { Day } from '#lib/types.ts';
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
