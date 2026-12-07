import { describe, expect, it } from 'vitest';
import type { Project, Range, Summary } from '#lib/types.ts';
import {
	importedSeconds,
	needsAgent,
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
