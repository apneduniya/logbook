import { describe, expect, it } from 'vitest';
import type { Project, Range, Summary } from '#lib/types.ts';
import {
	editorTotals,
	importedSeconds,
	needsAgent,
	osName,
	rhythmLookup,
	timelineRows,
	todayIntro,
	totalSeconds,
	trackedSeconds
} from './dashboard.ts';

function summary(over: Partial<Summary> = {}): Summary {
	return {
		start: '2026-12-01',
		end: '2026-12-07',
		timezone: 'UTC',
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
		days: [],
		...over
	};
}

function project(name: string, over: Partial<Project> = {}): Project {
	return {
		name,
		total_seconds: 0,
		credited_seconds: 0,
		ai_seconds: 0,
		last_activity: null,
		languages: [],
		repo_url: '',
		hidden: false,
		archived: false,
		...over
	};
}

describe('trackedSeconds', () => {
	it.each<[string, Partial<Summary>, number]>([
		[
			// Two minutes labelled you, one of them cut: it counts 0.
			'counted time, not the minutes labelled you',
			{ credited_seconds: 60, credited_labels: { you: 120, agent: 0, idle: 0 } },
			60
		],
		[
			'plus the minutes the agent worked alone',
			{ credited_seconds: 60, credited_labels: { you: 60, agent: 180, idle: 300 } },
			240
		],
		[
			'time at the keyboard without a device',
			{ total_seconds: 900, credited_seconds: null, credited_labels: null },
			900
		]
	])('%s', (_, over, want) => {
		expect(trackedSeconds(summary(over))).toBe(want);
	});
});

describe('importedSeconds and totalSeconds', () => {
	// Each project's hackatime_seconds counts only minutes no Logbook
	// heartbeat reaches; its keyboard total_seconds includes them, and its
	// logbook_seconds are the minutes Logbook tracked, already counted.
	const projects = [
		project('tinyfs', {
			total_seconds: 7200,
			hackatime_seconds: 3600,
			logbook_seconds: 3600,
			credited_seconds: 3000
		}),
		project('bot', { total_seconds: 600, hackatime_seconds: 600, logbook_seconds: 0 }),
		project('new', { total_seconds: 60 })
	];
	const counted = summary({
		total_seconds: 7860,
		credited_seconds: 3000,
		credited_labels: { you: 3600, agent: 120, idle: 0 }
	});

	it.each<[Range, number]>([
		['all', 3000 + 120 + 4200],
		['7d', 3120],
		['30d', 3120],
		['year', 3120]
	])('on %s', (range, want) => {
		expect(totalSeconds(range, counted, projects)).toBe(want);
	});

	it('adds only the imported minutes, never keyboard or Logbook time', () => {
		expect(importedSeconds('all', counted, projects)).toBe(4200);
	});

	it('adds nothing without a device: keyboard time already has the import', () => {
		const raw = summary({ total_seconds: 7860, credited_seconds: null, credited_labels: null });
		expect(importedSeconds('all', raw, projects)).toBe(0);
		expect(totalSeconds('all', raw, projects)).toBe(7860);
	});

	it('adds nothing when the server has no Hackatime split', () => {
		expect(importedSeconds('all', counted, [project('tinyfs')])).toBe(0);
	});
});

describe('todayIntro', () => {
	const named = (...names: string[]) => names.map((name) => ({ name, seconds: 60 }));

	it.each<[string, number, string[], string[], string]>([
		[
			'names three languages and the editor',
			3960,
			['TypeScript', 'Rust', 'Go', 'HTML'],
			['vscode'],
			'Today, you’ve logged 1h 06m across TypeScript, Rust, Go using VS Code.'
		],
		[
			// The PR's own screenshot read "across , HTML, YAML".
			'leaves out a language without a name',
			840,
			['', 'HTML', 'YAML'],
			['vscode'],
			'Today, you’ve logged 14m across HTML, YAML using VS Code.'
		],
		[
			'leaves out Unknown and blank names, editors too',
			840,
			['Unknown', '  ', 'Go'],
			['', 'neovim'],
			'Today, you’ve logged 14m across Go using Neovim.'
		],
		['names nothing when nothing has a name', 60, ['Unknown'], [''], 'Today, you’ve logged 1m.'],
		[
			'asks for time when there is none',
			0,
			['Go'],
			['vscode'],
			'No time logged today... but you can change that!'
		]
	])('%s', (_, tracked, languages, editors, want) => {
		expect(todayIntro(tracked, named(...languages), named(...editors))).toBe(want);
	});
});

describe('needsAgent', () => {
	// A new account lands on the dashboard; without a device it must still
	// be told how to install the agent.
	it.each<[string, Partial<Summary>, boolean]>([
		['no device ever', { credited_seconds: null, credited_labels: null }, true],
		['a device, nothing counted yet', { credited_seconds: 0 }, false],
		['a device and counted time', { credited_seconds: 600 }, false]
	])('%s', (_, over, want) => {
		expect(needsAgent(summary(over))).toBe(want);
	});
});

// The timeline and the rhythm show their numbers only on hover; their hidden
// tables read every cell from these.
describe('timelineRows', () => {
	const p = (name: string, seconds: number) => ({
		name,
		seconds,
		credited_seconds: null,
		ai_seconds: 0
	});

	it('gives every week a value for each legend project, in legend order', () => {
		const got = timelineRows([
			{ start: '2026-11-24', end: '2026-11-30', projects: [p('b', 60)] },
			{ start: '2026-12-01', end: '2026-12-07', projects: [p('a', 600), p('b', 120)] }
		]);
		expect(got.names).toEqual(['a', 'b']);
		expect(got.rows.map((w) => w.segments.map((s) => [s.name, s.seconds]))).toEqual([
			[
				['a', 0],
				['b', 60]
			],
			[
				['a', 600],
				['b', 120]
			]
		]);
		expect(got.rows.map((w) => w.total)).toEqual([60, 720]);
	});

	it('keeps the seven largest projects', () => {
		const projects = Array.from({ length: 9 }, (_, i) => p(`p${i}`, (i + 1) * 60));
		const got = timelineRows([{ start: '2026-12-01', end: '2026-12-07', projects }]);
		expect(got.names).toEqual(['p8', 'p7', 'p6', 'p5', 'p4', 'p3', 'p2']);
		expect(got.rows[0].segments).toHaveLength(7);
	});

	// A week's summary can list a project whose minutes all count 0.
	it('leaves out projects with no time', () => {
		const got = timelineRows([
			{ start: '2026-12-01', end: '2026-12-07', projects: [p('a', 60), p('empty', 0)] }
		]);
		expect(got.names).toEqual(['a']);
	});
});

describe('rhythmLookup', () => {
	it('answers every weekday and hour, 0 where nothing was sent', () => {
		const got = rhythmLookup([
			{ weekday: 0, hour: 19, seconds: 3240 },
			{ weekday: 6, hour: 0, seconds: 60 }
		]);
		expect(got.seconds(0, 19)).toBe(3240);
		expect(got.seconds(6, 0)).toBe(60);
		expect(got.seconds(3, 12)).toBe(0);
		expect(got.max).toBe(3240);
	});
});

describe('editorTotals', () => {
	it('adds keyboard and agent time under the name people know', () => {
		expect(
			editorTotals([
				{ name: 'vscode', seconds: 3000 },
				{ name: 'code', seconds: 60 },
				{ name: 'cursor', seconds: 600 },
				{ name: 'claude-code', seconds: 300 },
				{ name: 'cursor', seconds: 120 },
				{ name: 'zed', seconds: 0 }
			])
		).toEqual([
			{ name: 'VS Code', seconds: 3060 },
			{ name: 'Cursor', seconds: 720 },
			{ name: 'Claude Code', seconds: 300 }
		]);
	});
});

describe('osName', () => {
	// The server sends lowercase names (linux, macos, windows, ...) and Unknown.
	it.each([
		['macos', 'macOS'],
		['darwin', 'macOS'],
		['linux', 'Linux'],
		['windows', 'Windows'],
		['Windows', 'Windows'],
		['wsl', 'WSL'],
		['ios', 'iOS'],
		['android', 'Android'],
		['chromeos', 'ChromeOS'],
		['Unknown', 'Unknown'],
		['freebsd', 'freebsd']
	])('%s is %s', (name, want) => {
		expect(osName(name)).toBe(want);
	});
});
