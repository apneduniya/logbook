import { describe, expect, it } from 'vitest';
import { addDays, parseDate } from '#lib/format.ts';
import type { Day, Summary } from '#lib/types.ts';
import { allTimeRanges, HISTORY_START, mergeSummaries } from './alltime.ts';

const day = (date: string, seconds = 0, credited: number | null = 0, ai = 0): Day => ({
	date,
	seconds,
	credited_seconds: credited,
	ai_seconds: ai
});

function summary(start: string, end: string, over: Partial<Summary> = {}): Summary {
	return {
		start,
		end,
		timezone: 'America/New_York',
		total_seconds: 0,
		labels: { you: 0, agent: 0, idle: 0 },
		credited_seconds: 0,
		credited_labels: { you: 0, agent: 0, idle: 0 },
		multi_device_minutes: 0,
		projects: [],
		languages: [],
		editors: [],
		operating_systems: [],
		categories: [],
		coding_rhythm: [],
		days: [day(start), day(end)],
		...over
	};
}

const days = (r: { start: string; end: string }) =>
	(parseDate(r.end).getTime() - parseDate(r.start).getTime()) / 86_400_000 + 1;

describe('allTimeRanges', () => {
	it.each([
		[
			'2026-12-07',
			[
				['2024-01-01', '2024-12-31'],
				['2025-01-01', '2025-12-31'],
				['2026-01-01', '2026-12-07']
			]
		],
		[
			'2027-01-01',
			[
				['2024-01-01', '2024-12-31'],
				['2025-01-01', '2025-12-31'],
				['2026-01-01', '2026-12-31'],
				['2027-01-01', '2027-01-01']
			]
		],
		[HISTORY_START, [[HISTORY_START, HISTORY_START]]],
		// A clock before Logbook's history: still one range, never none.
		['2023-06-01', [['2023-06-01', '2023-06-01']]]
	])('today %s', (end, want) => {
		expect(allTimeRanges(end).map((r) => [r.start, r.end])).toEqual(want);
	});

	// The API caps a summary at 366 days; 2024 is a leap year.
	it('keeps every range within 366 days, back to back', () => {
		const ranges = allTimeRanges('2028-12-31');
		for (const r of ranges) expect(days(r)).toBeLessThanOrEqual(366);
		for (let i = 1; i < ranges.length; i++)
			expect(ranges[i].start).toBe(addDays(ranges[i - 1].end, 1));
		expect(ranges[0].start).toBe(HISTORY_START);
		expect(ranges.at(-1)?.end).toBe('2028-12-31');
	});

	// The start used to be the account's creation date in UTC, which can be
	// after the user's local today: no ranges, and the home crashed. The
	// ranges now depend on today alone.
	it('covers today for an account created after its local today', () => {
		expect(allTimeRanges('2026-12-07').at(-1)).toEqual({
			start: '2026-01-01',
			end: '2026-12-07'
		});
	});
});

describe('mergeSummaries', () => {
	it('answers an empty summary for no parts instead of throwing', () => {
		const got = mergeSummaries([], '2026-12-07', 'UTC');
		expect(got.start).toBe('2026-12-07');
		expect(got.end).toBe('2026-12-07');
		expect(got.total_seconds).toBe(0);
		expect(got.credited_seconds).toBeNull();
		expect(got.days).toEqual([]);
	});

	// Imported history from 2024 stays in All Time whatever the Hackatime
	// link or the account's age says, and the range starts where the data
	// does.
	it('starts on the first day with time', () => {
		const old = summary('2024-01-01', '2024-12-31', {
			days: [day('2024-01-01'), day('2024-03-05', 600, 0), day('2024-12-31')]
		});
		const now = summary('2025-01-01', '2025-02-01', {
			days: [day('2025-01-01'), day('2025-02-01', 0, 0, 60)]
		});
		const got = mergeSummaries([old, now], '2025-02-01', 'UTC');
		expect(got.start).toBe('2024-03-05');
		expect(got.end).toBe('2025-02-01');
		expect(got.days.map((d) => d.date)).toEqual([
			'2024-03-05',
			'2024-12-31',
			'2025-01-01',
			'2025-02-01'
		]);
	});

	it('starts today when there is no time at all', () => {
		const got = mergeSummaries([summary('2026-01-01', '2026-12-07')], '2026-12-07', 'UTC');
		expect(got.start).toBe('2026-12-07');
	});

	it('adds up totals, labels, projects, breakdowns and rhythm', () => {
		const a = summary('2025-01-01', '2025-12-31', {
			total_seconds: 100,
			labels: { you: 100, agent: 0, idle: 0 },
			credited_seconds: 50,
			credited_labels: { you: 60, agent: 120, idle: 60 },
			multi_device_minutes: 1,
			projects: [
				{ name: 'tinyfs', seconds: 100, credited_seconds: 50, ai_seconds: 0 },
				{ name: 'bot', seconds: 0, credited_seconds: 0, ai_seconds: 120 }
			],
			languages: [{ name: 'Go', seconds: 100 }],
			editors: [{ name: 'vscode', seconds: 100 }],
			ai_editors: [{ name: 'claude-code', seconds: 120 }],
			operating_systems: [{ name: 'linux', seconds: 100 }],
			categories: [{ name: 'coding', seconds: 100 }],
			coding_rhythm: [{ weekday: 0, hour: 9, seconds: 100 }]
		});
		const b = summary('2026-01-01', '2026-12-07', {
			total_seconds: 300,
			labels: { you: 300, agent: 0, idle: 0 },
			credited_seconds: 240,
			credited_labels: { you: 240, agent: 60, idle: 0 },
			multi_device_minutes: 2,
			projects: [{ name: 'tinyfs', seconds: 300, credited_seconds: 240, ai_seconds: 60 }],
			languages: [
				{ name: 'Rust', seconds: 200 },
				{ name: 'Go', seconds: 100 }
			],
			editors: [{ name: 'vscode', seconds: 300 }],
			operating_systems: [{ name: 'linux', seconds: 300 }],
			categories: [{ name: 'coding', seconds: 300 }],
			coding_rhythm: [
				{ weekday: 0, hour: 9, seconds: 200 },
				{ weekday: 6, hour: 23, seconds: 100 }
			]
		});
		const got = mergeSummaries([a, b], '2026-12-07', 'UTC');
		expect(got.total_seconds).toBe(400);
		expect(got.labels).toEqual({ you: 400, agent: 0, idle: 0 });
		expect(got.credited_seconds).toBe(290);
		expect(got.credited_labels).toEqual({ you: 300, agent: 180, idle: 60 });
		expect(got.multi_device_minutes).toBe(3);
		expect(got.projects).toEqual([
			{ name: 'tinyfs', seconds: 400, credited_seconds: 290, ai_seconds: 60 },
			{ name: 'bot', seconds: 0, credited_seconds: 0, ai_seconds: 120 }
		]);
		expect(got.languages).toEqual([
			{ name: 'Go', seconds: 200 },
			{ name: 'Rust', seconds: 200 }
		]);
		expect(got.editors).toEqual([{ name: 'vscode', seconds: 400 }]);
		expect(got.ai_editors).toEqual([{ name: 'claude-code', seconds: 120 }]);
		expect(got.coding_rhythm).toHaveLength(168);
		expect(got.coding_rhythm[9]).toEqual({ weekday: 0, hour: 9, seconds: 300 });
		expect(got.coding_rhythm[167]).toEqual({ weekday: 6, hour: 23, seconds: 100 });
		expect(got.timezone).toBe('UTC');
	});

	it('keeps credited fields null without a device', () => {
		const none = (start: string, end: string) =>
			summary(start, end, {
				credited_seconds: null,
				credited_labels: null,
				multi_device_minutes: null,
				projects: [{ name: 'tinyfs', seconds: 60, credited_seconds: null, ai_seconds: 0 }]
			});
		const got = mergeSummaries(
			[none('2025-01-01', '2025-12-31'), none('2026-01-01', '2026-12-07')],
			'2026-12-07',
			'UTC'
		);
		expect(got.credited_seconds).toBeNull();
		expect(got.credited_labels).toBeNull();
		expect(got.multi_device_minutes).toBeNull();
		expect(got.projects).toEqual([
			{ name: 'tinyfs', seconds: 120, credited_seconds: null, ai_seconds: 0 }
		]);
	});
});
