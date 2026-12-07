import { describe, expect, it } from 'vitest';
import type { Day } from '#lib/types.ts';
import { timelineRanges, weeksWithTime } from './weeks.ts';

describe('timelineRanges', () => {
	it('is 12 weeks back to back, the last ending today', () => {
		const weeks = timelineRanges('2026-12-07');
		expect(weeks).toHaveLength(12);
		expect(weeks[0]).toEqual({ start: '2026-09-15', end: '2026-09-21' });
		expect(weeks[11]).toEqual({ start: '2026-12-01', end: '2026-12-07' });
		for (let i = 1; i < 12; i++) expect(weeks[i].start > weeks[i - 1].end).toBe(true);
	});
});

describe('weeksWithTime', () => {
	const weeks = [
		{ start: '2026-11-17', end: '2026-11-23' },
		{ start: '2026-11-24', end: '2026-11-30' },
		{ start: '2026-12-01', end: '2026-12-07' }
	];
	const day = (date: string, seconds: number, credited: number | null, ai: number): Day => ({
		date,
		seconds,
		credited_seconds: credited,
		ai_seconds: ai
	});

	it.each<[string, Day[], boolean[]]>([
		['no time anywhere', [day('2026-11-20', 0, 0, 0)], [false, false, false]],
		['time at the keyboard', [day('2026-11-23', 60, null, 0)], [true, false, false]],
		['counted time', [day('2026-11-24', 0, 60, 0)], [false, true, false]],
		['agent time alone', [day('2026-12-07', 0, 0, 60)], [false, false, true]],
		['a day outside every week', [day('2026-11-16', 600, 600, 600)], [false, false, false]]
	])('%s', (_, days, want) => {
		expect(weeksWithTime(days, weeks)).toEqual(want);
	});
});
