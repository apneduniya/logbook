// All Time on the home: one summary per calendar year (the API caps a summary
// at 366 days), merged into one. Dates are local dates in the user's time
// zone, from the server's today.

import type { Day, Labels, Named, Summary } from '#lib/types.ts';

/**
 * The first local date All Time covers. Logbook holds nothing older: the
 * Hackatime import starts on 1 January 2024 and the server refuses agent
 * minutes before it. It doesn't depend on the Hackatime link or the
 * account's age, so history stays when Hackatime is unlinked.
 */
export const HISTORY_START = '2024-01-01';

/** A range of local dates, both inclusive. */
export interface DateRange {
	start: string;
	end: string;
}

/**
 * The summaries All Time is made of, oldest first: one per calendar year
 * from HISTORY_START to `end` (today), the last one ending at `end`. Past
 * years never change their dates, so their answers can be reused. Never
 * empty.
 */
export function allTimeRanges(end: string): DateRange[] {
	if (end < HISTORY_START) return [{ start: end, end }];
	const ranges: DateRange[] = [];
	const last = Number(end.slice(0, 4));
	// HISTORY_START is a 1 January, so every range is one calendar year.
	for (let year = Number(HISTORY_START.slice(0, 4)); year <= last; year++) {
		ranges.push({ start: `${year}-01-01`, end: year === last ? end : `${year}-12-31` });
	}
	return ranges;
}

/** Whether a day has any time: at the keyboard, counted or agent alone. */
export function dayHasTime(day: Day): boolean {
	return day.seconds > 0 || (day.credited_seconds ?? 0) > 0 || day.ai_seconds > 0;
}

function sumNamed(lists: Named[][]): Named[] {
	const totals = new Map<string, number>();
	for (const list of lists)
		for (const item of list) totals.set(item.name, (totals.get(item.name) ?? 0) + item.seconds);
	return [...totals.entries()]
		.map(([name, seconds]) => ({ name, seconds }))
		.sort((a, b) => b.seconds - a.seconds || a.name.localeCompare(b.name));
}

function sumLabels(labels: (Labels | null)[]): Labels {
	const sum: Labels = { you: 0, agent: 0, idle: 0 };
	for (const l of labels) {
		sum.you += l?.you ?? 0;
		sum.agent += l?.agent ?? 0;
		sum.idle += l?.idle ?? 0;
	}
	return sum;
}

/**
 * One summary for All Time from the yearly ones, which must be in date
 * order. It starts on the first day with any time (today when there is
 * none) and ends on `end`. Credited fields stay null when the user has
 * never had a device.
 */
export function mergeSummaries(parts: Summary[], end: string, timezone: string): Summary {
	const days = parts.flatMap((s) => s.days);
	const start = days.find(dayHasTime)?.date ?? end;
	const projects = new Map<
		string,
		{ seconds: number; credited: number; ai: number; hasCredited: boolean }
	>();
	for (const part of parts) {
		for (const item of part.projects) {
			const total = projects.get(item.name) ?? {
				seconds: 0,
				credited: 0,
				ai: 0,
				hasCredited: true
			};
			total.seconds += item.seconds;
			if (item.credited_seconds === null) total.hasCredited = false;
			else total.credited += item.credited_seconds;
			total.ai += item.ai_seconds;
			projects.set(item.name, total);
		}
	}
	const rhythm = new Map<string, number>();
	for (const part of parts) {
		for (const bucket of part.coding_rhythm) {
			const key = `${bucket.weekday}:${bucket.hour}`;
			rhythm.set(key, (rhythm.get(key) ?? 0) + bucket.seconds);
		}
	}
	const counted = parts.length > 0 && parts.every((s) => s.credited_labels !== null);
	return {
		start,
		end,
		timezone,
		total_seconds: parts.reduce((sum, s) => sum + s.total_seconds, 0),
		labels: sumLabels(parts.map((s) => s.labels)),
		credited_seconds: counted ? parts.reduce((sum, s) => sum + (s.credited_seconds ?? 0), 0) : null,
		credited_labels: counted ? sumLabels(parts.map((s) => s.credited_labels)) : null,
		multi_device_minutes: counted
			? parts.reduce((sum, s) => sum + (s.multi_device_minutes ?? 0), 0)
			: null,
		projects: [...projects.entries()]
			.map(([name, value]) => ({
				name,
				seconds: value.seconds,
				credited_seconds: value.hasCredited ? value.credited : null,
				ai_seconds: value.ai
			}))
			.sort((a, b) => b.seconds - a.seconds || a.name.localeCompare(b.name)),
		languages: sumNamed(parts.map((s) => s.languages)),
		editors: sumNamed(parts.map((s) => s.editors)),
		ai_editors: sumNamed(parts.map((s) => s.ai_editors ?? [])),
		operating_systems: sumNamed(parts.map((s) => s.operating_systems)),
		categories: sumNamed(parts.map((s) => s.categories)),
		coding_rhythm: Array.from({ length: 7 * 24 }, (_, slot) => {
			const weekday = Math.floor(slot / 24);
			const hour = slot % 24;
			return { weekday, hour, seconds: rhythm.get(`${weekday}:${hour}`) ?? 0 };
		}),
		days: days.filter((d) => d.date >= start)
	};
}
