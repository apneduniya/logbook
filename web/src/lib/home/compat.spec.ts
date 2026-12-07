import { describe, expect, it } from 'vitest';
import type { Project, Summary, Today } from '#lib/types.ts';
import { mergeSummaries } from './alltime.ts';
import { withProjectDefaults, withSummaryDefaults } from './compat.ts';
import { pieRows, projectRows, rhythmLookup, timelineRows } from './dashboard.ts';

// GET /api/v1/me/summary as main (9ba9e3a) answers it: no operating_systems,
// coding_rhythm or ai_seconds.
const oldSummary = {
	start: '2026-11-14',
	end: '2026-11-20',
	timezone: 'Asia/Kolkata',
	total_seconds: 12345,
	labels: { you: 12345, agent: 0, idle: 0 },
	credited_seconds: 9876,
	credited_labels: { you: 11400, agent: 4200, idle: 300 },
	multi_device_minutes: 0,
	projects: [{ name: 'logbook', seconds: 10000, credited_seconds: 8000 }],
	languages: [{ name: 'Go', seconds: 9000 }],
	editors: [{ name: 'vscode', seconds: 12345 }],
	categories: [{ name: 'coding', seconds: 12000 }],
	days: [
		{ date: '2026-11-14', seconds: 0, credited_seconds: 0 },
		{ date: '2026-11-15', seconds: 1800, credited_seconds: 1500 }
	]
} as unknown as Summary;

// GET /api/v1/me/projects on main: no ai_seconds or Hackatime split.
const oldProject = {
	name: 'logbook',
	total_seconds: 36000,
	credited_seconds: 30000,
	last_activity: '2026-11-20T10:31:00Z',
	languages: [{ name: 'Go', seconds: 30000 }],
	repo_url: '',
	hidden: false,
	archived: false
} as unknown as Project;

describe('withSummaryDefaults', () => {
	it('fills in what an older server leaves out', () => {
		const got = withSummaryDefaults(oldSummary);
		expect(got.operating_systems).toEqual([]);
		expect(got.coding_rhythm).toEqual([]);
		expect(got.ai_editors).toEqual([]);
		expect(got.projects).toEqual([
			{ name: 'logbook', seconds: 10000, credited_seconds: 8000, ai_seconds: 0 }
		]);
		expect(got.days.map((d) => d.ai_seconds)).toEqual([0, 0]);
		expect(got.total_seconds).toBe(12345);
	});

	it('keeps what the current server sends', () => {
		const current: Summary = {
			...withSummaryDefaults(oldSummary),
			operating_systems: [{ name: 'linux', seconds: 60 }],
			coding_rhythm: [{ weekday: 1, hour: 9, seconds: 60 }],
			projects: [{ name: 'logbook', seconds: 60, credited_seconds: 60, ai_seconds: 120 }]
		};
		expect(withSummaryDefaults(current)).toEqual(current);
	});

	it('keeps the streak of today', () => {
		const today: Today = { ...oldSummary, streak: { current: 3, longest: 9 } };
		expect(withSummaryDefaults(today).streak).toEqual({ current: 3, longest: 9 });
	});

	// Deploying the web before the server must not crash the home: every
	// panel's rows come out of an older server's answers.
	it('lets every panel be built from an older server', () => {
		const summary = withSummaryDefaults(oldSummary);
		const projects = [withProjectDefaults(oldProject)];
		const all = mergeSummaries([summary, summary], '2026-11-20', 'Asia/Kolkata');
		expect(projectRows(all, projects, '', 'all')[0]).toMatchObject({
			name: 'logbook',
			total: 16000,
			imported: 0
		});
		expect(pieRows(all.operating_systems).rows).toEqual([]);
		expect(rhythmLookup(all.coding_rhythm).max).toBe(1);
		expect(
			timelineRows([{ start: '2026-11-14', end: '2026-11-20', projects: summary.projects }]).rows[0]
				.total
		).toBe(10000);
	});
});

describe('withProjectDefaults', () => {
	it('gives a project without agent time 0', () => {
		expect(withProjectDefaults(oldProject).ai_seconds).toBe(0);
		expect(withProjectDefaults(oldProject).hackatime_seconds).toBeUndefined();
	});
});
