import { describe, expect, it } from 'vitest';
import type { Day } from '#lib/types.ts';
import { dailyBars, weeklyBars } from './bars.ts';

const days: Day[] = [
	{ date: '2026-11-30', seconds: 600, credited_seconds: 300, ai_seconds: 120 },
	{ date: '2026-12-01', seconds: 0, credited_seconds: null, ai_seconds: 0 }
];

describe('dailyBars', () => {
	it('counts tracked time as counted plus agent alone', () => {
		expect(dailyBars(days).map((b) => [b.keyboard, b.tracked, b.today])).toEqual([
			[600, 420, false],
			[0, 0, true]
		]);
	});

	// A server from before the dashboard sends days without ai_seconds.
	it('reads a day without agent time as none', () => {
		const old = [{ date: '2026-11-30', seconds: 600, credited_seconds: 300 }] as unknown as Day[];
		expect(dailyBars(old)[0].tracked).toBe(300);
		expect(weeklyBars(old)[0].tracked).toBe(300);
	});
});

describe('weeklyBars', () => {
	it('sums seven days back from the last', () => {
		const week = Array.from({ length: 8 }, (_, i) => ({
			date: `2026-12-0${i + 1}`,
			seconds: 60,
			credited_seconds: 60,
			ai_seconds: 60
		}));
		expect(weeklyBars(week).map((b) => [b.key, b.keyboard, b.tracked])).toEqual([
			['2026-12-01', 60, 120],
			['2026-12-02', 420, 840]
		]);
	});
});
