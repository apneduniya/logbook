import { describe, expect, it } from 'vitest';
import { addDays } from '#lib/format.ts';
import type { Day, Project, Summary, Today } from '#lib/types.ts';
import type { DateRange } from './alltime.ts';
import { PastCache } from './cache.ts';
import { loadHome, type HomeApi } from './data.ts';
import { timelineRanges } from './weeks.ts';

const TODAY = '2026-12-07';
// Days with time: one in the third-to-last week, and today.
const BUSY = new Set(['2026-11-20', TODAY]);
// The timeline's 11 past weeks, which a summary of the past weeks covers.
const PAST = 'summary 2026-09-15 2026-11-30';

function dates(r: DateRange): string[] {
	const out: string[] = [];
	for (let d = r.start; d <= r.end; d = addDays(d, 1)) out.push(d);
	return out;
}

/** Every day from the first past week's start to today. */
const EVERY_DAY = new Set(dates({ start: timelineRanges(TODAY)[0].start, end: TODAY }));

function summaryOf(r: DateRange, credited: boolean, busy: Set<string>, project: string): Summary {
	const days: Day[] = dates(r).map((date) => ({
		date,
		seconds: busy.has(date) ? 600 : 0,
		credited_seconds: credited ? (busy.has(date) ? 540 : 0) : null,
		ai_seconds: busy.has(date) ? 60 : 0
	}));
	const seconds = days.reduce((s, d) => s + d.seconds, 0);
	const ai = days.reduce((s, d) => s + d.ai_seconds, 0);
	return {
		start: r.start,
		end: r.end,
		timezone: 'America/New_York',
		total_seconds: seconds,
		labels: { you: seconds, agent: ai, idle: 0 },
		credited_seconds: credited ? (seconds * 9) / 10 : null,
		credited_labels: credited ? { you: seconds, agent: ai, idle: 0 } : null,
		multi_device_minutes: credited ? 0 : null,
		projects: seconds
			? [
					{
						name: project,
						seconds,
						credited_seconds: credited ? (seconds * 9) / 10 : null,
						ai_seconds: ai
					}
				]
			: [],
		languages: [],
		editors: [],
		operating_systems: [],
		categories: [],
		coding_rhythm: [],
		days
	};
}

/**
 * A fake API that records every call. All the time is the first project's;
 * every project was last active today.
 */
function fakeApi(opts: { credited?: boolean; busy?: Set<string>; projects?: string[] } = {}) {
	const credited = opts.credited ?? true;
	const busy = opts.busy ?? BUSY;
	const names = opts.projects ?? ['tinyfs'];
	const calls: string[] = [];
	const api: HomeApi = {
		today: () => {
			calls.push('today');
			const today: Today = {
				...summaryOf({ start: TODAY, end: TODAY }, credited, busy, names[0]),
				streak: { current: 1, longest: 1 }
			};
			return Promise.resolve(today);
		},
		summary: (q) => {
			calls.push(`summary ${q.start} ${q.end}${q.project === undefined ? '' : ` ${q.project}`}`);
			const mine = q.project === undefined || q.project === names[0];
			return Promise.resolve(summaryOf(q, credited, mine ? busy : new Set(), names[0]));
		},
		projects: () => {
			calls.push('projects');
			return Promise.resolve(
				names.map((name): Project => ({
					name,
					total_seconds: 1200,
					hackatime_seconds: 0,
					logbook_seconds: 1200,
					credited_seconds: credited ? 1080 : null,
					ai_seconds: 0,
					last_activity: '2026-12-07T10:00:00Z',
					languages: [],
					repo_url: '',
					hidden: false,
					archived: false
				}))
			);
		}
	};
	return { api, calls };
}

function clock() {
	let now = 0;
	return { cache: new PastCache(5 * 60_000, () => now), at: (t: number) => (now = t) };
}

describe('loadHome', () => {
	it('asks for the year summaries, the past weeks with time and the current week', async () => {
		const { api, calls } = fakeApi();
		const { cache } = clock();
		const home = await loadHome(api, cache, 'user-1', 'all');
		// The year summaries say which past weeks have time: no summary of them.
		expect(calls.sort()).toEqual(
			[
				'today',
				'projects',
				'summary 2024-01-01 2024-12-31',
				'summary 2025-01-01 2025-12-31',
				'summary 2026-01-01 2026-12-07',
				'summary 2026-11-17 2026-11-23',
				'summary 2026-12-01 2026-12-07'
			].sort()
		);
		expect(home.summary.start).toBe('2026-11-20');
		expect(home.summary.end).toBe(TODAY);
		expect(home.projectTimeline).toHaveLength(12);
		expect(home.projectTimeline.map((w) => w.projects.length)).toEqual([
			0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1
		]);
	});

	// Every week has time but one project does: one summary of that project
	// over the past weeks, instead of one per week.
	it('asks for each active project when that is fewer than the weeks with time', async () => {
		const { api, calls } = fakeApi({ busy: EVERY_DAY });
		const { cache } = clock();
		const home = await loadHome(api, cache, 'user-1', 'all');
		expect(calls.sort()).toEqual(
			[
				'today',
				'projects',
				'summary 2024-01-01 2024-12-31',
				'summary 2025-01-01 2025-12-31',
				'summary 2026-01-01 2026-12-07',
				`${PAST} tinyfs`,
				'summary 2026-12-01 2026-12-07'
			].sort()
		);
		// What a summary of each week would say: 7 days of 600 s, 540 s counted, 60 s of agent time.
		for (const week of home.projectTimeline) {
			expect(week.projects).toEqual([
				{ name: 'tinyfs', seconds: 4200, credited_seconds: 3780, ai_seconds: 420 }
			]);
		}
	});

	it('asks for each week with time when that is fewer than the active projects', async () => {
		const { api, calls } = fakeApi({ projects: ['tinyfs', 'notes', 'site'] });
		const { cache } = clock();
		const home = await loadHome(api, cache, 'user-1', 'all');
		expect(calls).toContain('summary 2026-11-17 2026-11-23');
		expect(calls.filter((c) => c.startsWith(PAST))).toEqual([]);
		expect(calls).toHaveLength(7);
		expect(home.projectTimeline[9].projects.map((p) => p.name)).toEqual(['tinyfs']);
	});

	// Live updates reload the home about once a minute while someone codes.
	it('asks again only for what includes today on a reload', async () => {
		const { api, calls } = fakeApi();
		const { cache, at } = clock();
		await loadHome(api, cache, 'user-1', 'all');
		calls.length = 0;
		at(60_000);
		await loadHome(api, cache, 'user-1', 'all');
		expect(calls.sort()).toEqual(
			['today', 'summary 2026-01-01 2026-12-07', 'summary 2026-12-01 2026-12-07'].sort()
		);
		// After five minutes everything is asked for again.
		calls.length = 0;
		at(5 * 60_000);
		await loadHome(api, cache, 'user-1', 'all');
		expect(calls).toHaveLength(7);
	});

	it('asks for the range, and the past weeks, for the other ranges', async () => {
		const { api, calls } = fakeApi();
		const { cache } = clock();
		const home = await loadHome(api, cache, 'user-1', '30d');
		expect(calls).toContain('summary 2026-11-08 2026-12-07');
		expect(calls).toContain(PAST);
		expect(
			calls.filter((c) => c.startsWith('summary 2024') || c.startsWith('summary 2025'))
		).toEqual([]);
		expect(home.summary.start).toBe('2026-11-08');
		expect(home.range).toBe('30d');
	});

	// The last year's summary says which past weeks have time.
	it('asks for no summary of the past weeks on the last year', async () => {
		const { api, calls } = fakeApi();
		const { cache } = clock();
		await loadHome(api, cache, 'user-1', 'year');
		expect(calls).toContain('summary 2025-12-08 2026-12-07');
		expect(calls.filter((c) => c.startsWith(PAST))).toEqual([]);
	});

	// On Last 7 days the range is the current week.
	it('asks for the current week once on the last 7 days', async () => {
		const { api, calls } = fakeApi();
		const { cache } = clock();
		const home = await loadHome(api, cache, 'user-1', '7d');
		expect(calls.filter((c) => c === 'summary 2026-12-01 2026-12-07')).toHaveLength(1);
		expect(home.summary.start).toBe('2026-12-01');
		expect(home.projectTimeline[11].projects.map((p) => p.name)).toEqual(['tinyfs']);
	});

	it('keeps users apart', async () => {
		const { api, calls } = fakeApi();
		const { cache } = clock();
		await loadHome(api, cache, 'user-1', 'all');
		calls.length = 0;
		await loadHome(api, cache, 'user-2', 'all');
		expect(calls).toHaveLength(7);
	});

	// A user's first device changes every past answer from keyboard time to
	// counted time, so nothing from before it is reused.
	it('asks again for everything once the first device registers', async () => {
		const before = fakeApi({ credited: false });
		const { cache } = clock();
		const first = await loadHome(before.api, cache, 'user-1', 'all');
		expect(first.summary.credited_seconds).toBeNull();
		const after = fakeApi({ credited: true });
		const home = await loadHome(after.api, cache, 'user-1', 'all');
		expect(after.calls).toHaveLength(7);
		expect(home.summary.credited_seconds).not.toBeNull();
	});
});
