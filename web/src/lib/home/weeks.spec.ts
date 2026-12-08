import { describe, expect, it } from 'vitest';
import type { Day, Project } from '#lib/types.ts';
import { activeSince, projectWeek, timelineRanges, weeksWithTime } from './weeks.ts';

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

describe('activeSince', () => {
	const project = (name: string, last: string | null): Project => ({
		name,
		total_seconds: 0,
		hackatime_seconds: 0,
		logbook_seconds: 0,
		credited_seconds: null,
		ai_seconds: 0,
		last_activity: last,
		languages: [],
		repo_url: '',
		hidden: false,
		archived: false
	});

	it('keeps the projects last active on the day or later, a day early for time zones', () => {
		const got = activeSince(
			[
				project('today', '2026-12-07T10:00:00Z'),
				// 14 September in UTC is already the 15th east of it.
				project('east', '2026-09-14T15:00:00Z'),
				project('before', '2026-09-13T23:59:00Z'),
				project('settings only', null),
				project('', '2026-11-20T08:00:00Z')
			],
			'2026-09-15'
		);
		expect(got).toEqual(['today', 'east', '']);
	});
});

describe('projectWeek', () => {
	const week = { start: '2026-11-24', end: '2026-11-30' };
	const day = (date: string, seconds: number, credited: number | null, ai: number): Day => ({
		date,
		seconds,
		credited_seconds: credited,
		ai_seconds: ai
	});

	it('adds up the days in the week', () => {
		const days = [
			day('2026-11-23', 600, 540, 60),
			day('2026-11-24', 600, 540, 0),
			day('2026-11-30', 0, 0, 120),
			day('2026-12-01', 600, 600, 0)
		];
		expect(projectWeek('notes', days, week)).toEqual({
			name: 'notes',
			seconds: 600,
			credited_seconds: 540,
			ai_seconds: 120
		});
	});

	it('keeps counted time null without a device', () => {
		expect(projectWeek('', [day('2026-11-25', 300, null, 0)], week)).toEqual({
			name: '',
			seconds: 300,
			credited_seconds: null,
			ai_seconds: 0
		});
	});

	it('is null for a week with no time', () => {
		expect(projectWeek('notes', [day('2026-11-25', 0, 0, 0)], week)).toBeNull();
		expect(projectWeek('notes', [day('2026-12-02', 600, 600, 0)], week)).toBeNull();
	});
});
