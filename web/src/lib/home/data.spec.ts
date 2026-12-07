import { describe, expect, it } from 'vitest';
import { addDays } from '#lib/format.ts';
import type { Day, Project, Summary, Today } from '#lib/types.ts';
import type { DateRange } from './alltime.ts';
import { PastCache } from './cache.ts';
import { loadHome, type HomeApi } from './data.ts';

const TODAY = '2026-12-07';
// Days with time: one in the third-to-last week, and today.
const BUSY = new Set(['2026-11-20', TODAY]);

function dates(r: DateRange): string[] {
	const out: string[] = [];
	for (let d = r.start; d <= r.end; d = addDays(d, 1)) out.push(d);
	return out;
}

function summaryOf(r: DateRange, credited: boolean): Summary {
	const days: Day[] = dates(r).map((date) => ({
		date,
		seconds: BUSY.has(date) ? 600 : 0,
		credited_seconds: credited ? (BUSY.has(date) ? 540 : 0) : null,
		ai_seconds: 0
	}));
	const seconds = days.reduce((s, d) => s + d.seconds, 0);
	return {
		start: r.start,
		end: r.end,
		timezone: 'America/New_York',
		total_seconds: seconds,
		labels: { you: seconds, agent: 0, idle: 0 },
		credited_seconds: credited ? (seconds * 9) / 10 : null,
		credited_labels: credited ? { you: seconds, agent: 0, idle: 0 } : null,
		multi_device_minutes: credited ? 0 : null,
		projects: seconds
			? [
					{
						name: 'tinyfs',
						seconds,
						credited_seconds: credited ? (seconds * 9) / 10 : null,
						ai_seconds: 0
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

/** A fake API that records every call. */
function fakeApi(opts: { credited?: boolean } = {}) {
	const credited = opts.credited ?? true;
	const calls: string[] = [];
	const api: HomeApi = {
		today: () => {
			calls.push('today');
			const today: Today = {
				...summaryOf({ start: TODAY, end: TODAY }, credited),
				streak: { current: 1, longest: 1 }
			};
			return Promise.resolve(today);
		},
		summary: (q) => {
			calls.push(`summary ${q.start} ${q.end}`);
			return Promise.resolve(summaryOf(q, credited));
		},
		projects: () => {
			calls.push('projects');
			const project: Project = {
				name: 'tinyfs',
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
			};
			return Promise.resolve([project]);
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
		expect(calls.sort()).toEqual(
			[
				'today',
				'projects',
				'summary 2024-01-01 2024-12-31',
				'summary 2025-01-01 2025-12-31',
				'summary 2026-01-01 2026-12-07',
				// The 11 past weeks of the timeline, then the one of them with time.
				'summary 2026-09-15 2026-11-30',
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
		expect(calls).toHaveLength(8);
	});

	it('asks for one summary for the other ranges', async () => {
		const { api, calls } = fakeApi();
		const { cache } = clock();
		const home = await loadHome(api, cache, 'user-1', '30d');
		expect(calls).toContain('summary 2026-11-08 2026-12-07');
		expect(
			calls.filter((c) => c.startsWith('summary 2024') || c.startsWith('summary 2025'))
		).toEqual([]);
		expect(home.summary.start).toBe('2026-11-08');
		expect(home.range).toBe('30d');
	});

	it('keeps users apart', async () => {
		const { api, calls } = fakeApi();
		const { cache } = clock();
		await loadHome(api, cache, 'user-1', 'all');
		calls.length = 0;
		await loadHome(api, cache, 'user-2', 'all');
		expect(calls).toHaveLength(8);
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
		expect(after.calls).toHaveLength(8);
		expect(home.summary.credited_seconds).not.toBeNull();
	});
});
