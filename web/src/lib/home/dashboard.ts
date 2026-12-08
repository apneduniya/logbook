// The home dashboard's pure logic: chart rows, colours and totals. The
// components in this folder only lay these out (docs/web.md, "Pages").

import { duration, editorName } from '#lib/format.ts';
import type { Named, Project, Range, RhythmBucket, Summary } from '#lib/types.ts';

/** A summary's project entry. */
export type SummaryProject = Summary['projects'][number];

/** One week of the project timeline: local dates, inclusive. */
export interface Week {
	start: string;
	end: string;
	projects: SummaryProject[];
}

/** Slice colours of the pie charts, in order. */
export const PIE_COLORS = [
	'#713da0',
	'#e94e27',
	'#f2dd53',
	'#3784d1',
	'#184eaa',
	'#377fa2',
	'#eb6b98',
	'#4aaf88'
];
/** The colour of a pie's "Other" slice (everything past the first seven). */
export const OTHER_COLOR = '#667085';
/** Project colours of the timeline, in order. */
export const PROJECT_COLORS = [
	'#61a5fa',
	'#ec6b9a',
	'#fd9b42',
	'#f4c629',
	'#40c988',
	'#33c8dd',
	'#bb78e9'
];

/** Operating system names as people write them; others (Unknown, freebsd) as sent. */
export function osName(name: string): string {
	const known: Record<string, string> = {
		android: 'Android',
		chromeos: 'ChromeOS',
		darwin: 'macOS',
		ios: 'iOS',
		linux: 'Linux',
		macos: 'macOS',
		windows: 'Windows',
		wsl: 'WSL'
	};
	return known[name.toLowerCase()] ?? name;
}

/**
 * The time a summary counts, each minute once: counted time (credited by
 * the agent) plus the minutes the agent worked alone. Without a device ever
 * (credited fields null), time at the keyboard. Cut minutes keep their
 * label but count 0, so this reads credited_seconds, not the labels.
 */
export function trackedSeconds(s: Summary): number {
	if (s.credited_seconds === null || s.credited_labels === null) return s.total_seconds;
	return s.credited_seconds + s.credited_labels.agent;
}

/**
 * Imported Hackatime history to add on All Time: the project list's
 * hackatime_seconds, which count only minutes that Hackatime's heartbeats
 * alone reach, so a minute Logbook tracked is never added again. Without a
 * device, keyboard time already includes the import, and other ranges have
 * no imported figure from the API, so both add 0.
 */
export function importedSeconds(range: Range, s: Summary, projects: Project[]): number {
	if (range !== 'all' || s.credited_seconds === null) return 0;
	return projects.reduce((sum, p) => sum + (p.hackatime_seconds ?? 0), 0);
}

/**
 * Whether the account has never had a device, so nothing is counted yet and
 * the home asks for the agent's install (credited fields are null).
 */
export function needsAgent(today: Summary): boolean {
	return today.credited_seconds === null;
}

/** "Total time": tracked time plus, on All Time, imported Hackatime history. */
export function totalSeconds(range: Range, s: Summary, projects: Project[]): number {
	return trackedSeconds(s) + importedSeconds(range, s, projects);
}

/** A project's tracked time: counted (or at the keyboard, without a device) plus agent alone. */
export function projectSeconds(p: SummaryProject): number {
	return (p.credited_seconds ?? p.seconds) + p.ai_seconds;
}

/** A project's time in one timeline week: the larger of counted and keyboard time, plus agent alone. */
export function timelineProjectSeconds(p: SummaryProject): number {
	return Math.max(p.credited_seconds ?? p.seconds, p.seconds) + p.ai_seconds;
}

/**
 * Where a tooltip of width × height goes for a pointer at (x, y): 14 px
 * below and right of it, kept 8 px inside the viewport.
 */
export function tooltipPosition(
	x: number,
	y: number,
	width: number,
	height: number,
	viewport = { width: window.innerWidth, height: window.innerHeight }
): { left: number; top: number } {
	return {
		left: Math.max(8, Math.min(x + 14, viewport.width - width - 8)),
		top: Math.max(8, Math.min(y + 14, viewport.height - height - 8))
	};
}

/** Names a breakdown shows: blank names read "Unknown". */
export function displayName(name: string): string {
	return name.trim() || 'Unknown';
}

/** A pie slice and its legend row. Percentages run 0 to 100 from the top, clockwise. */
export interface PieRow {
	/** Unique within a pie. */
	key: string;
	name: string;
	seconds: number;
	color: string;
	start: number;
	end: number;
	/** The "Other" slice that sums everything past the first seven. */
	rest: boolean;
}

/**
 * The slices of a breakdown pie: the seven largest items, then "Other" for
 * the rest, and the conic gradient that draws them. Items that read the same
 * ("" and "Unknown") are one slice. Slices other than `selected` are dimmed
 * while one is selected.
 */
export function pieRows(items: Named[], selected = ''): { rows: PieRow[]; background: string } {
	const merged = new Map<string, number>();
	for (const item of items) {
		if (item.seconds <= 0) continue;
		const name = displayName(item.name);
		merged.set(name, (merged.get(name) ?? 0) + item.seconds);
	}
	// Largest first; the sort is stable, so ties keep the order given.
	const visible = [...merged.entries()]
		.map(([name, seconds]) => ({ name, seconds }))
		.sort((a, b) => b.seconds - a.seconds);
	const head = visible.slice(0, 7).map((item, i) => ({
		...item,
		key: item.name,
		color: PIE_COLORS[i % PIE_COLORS.length],
		rest: false
	}));
	const rest = visible.slice(7).reduce((sum, item) => sum + item.seconds, 0);
	// The key can't be a name: no name is empty once displayName has run.
	if (rest) head.push({ key: '', name: 'Other', seconds: rest, color: OTHER_COLOR, rest: true });
	const total = head.reduce((sum, item) => sum + item.seconds, 0);
	let stop = 0;
	const rows = head.map((item) => {
		const start = stop;
		stop += total > 0 ? (item.seconds / total) * 100 : 0;
		return { ...item, start, end: stop };
	});
	const background = rows.length
		? `conic-gradient(${rows
				.map((row) => {
					const color =
						selected && selected !== row.name
							? `color-mix(in srgb, ${row.color} 28%, #292a35)`
							: row.color;
					return `${color} ${row.start}% ${row.end}%`;
				})
				.join(', ')})`
		: '#292a35';
	return { rows, background };
}

/** The SVG path of a pie sector from start to end percent, in a 220 × 220 box. */
export function pieSectorPath(start: number, end: number): string {
	const startAngle = (start * 3.6 - 90) * (Math.PI / 180);
	const endAngle = (end * 3.6 - 90) * (Math.PI / 180);
	const point = (angle: number) => [110 + 110 * Math.cos(angle), 110 + 110 * Math.sin(angle)];
	const [x1, y1] = point(startAngle);
	const [x2, y2] = point(endAngle);
	const largeArc = end - start > 50 ? 1 : 0;
	if (end - start >= 99.999) {
		return 'M 110 110 L 110 0 A 110 110 0 1 1 110 220 A 110 110 0 1 1 110 0 Z';
	}
	return `M 110 110 L ${x1} ${y1} A 110 110 0 ${largeArc} 1 ${x2} ${y2} Z`;
}

/**
 * Editors by the name people know them by ("vscode" and "code" are both VS
 * Code), largest first, without empty ones. The home passes keyboard time
 * per editor and agent time per AI tool together, so Claude Code's minutes
 * show beside the editors.
 */
export function editorTotals(editors: Named[]): Named[] {
	const names = new Map<string, number>();
	for (const editor of editors) {
		const name = editorName(editor.name);
		names.set(name, (names.get(name) ?? 0) + editor.seconds);
	}
	return [...names.entries()]
		.filter(([, seconds]) => seconds > 0)
		.map(([name, seconds]) => ({ name, seconds }))
		.sort((a, b) => b.seconds - a.seconds || a.name.localeCompare(b.name));
}

/** A row of "Project durations". */
export interface ProjectRowData {
	name: string;
	total: number;
	credited: number | null;
	ai: number;
	/** Imported Hackatime time on All Time; 0 otherwise. */
	imported: number;
}

/**
 * The ten largest projects of the range (or only `selected`), by tracked
 * time. On All Time, a project with counted time also gets its imported
 * Hackatime time from the project list (`hackatime_seconds`).
 */
export function projectRows(
	summary: Summary,
	projects: Project[],
	selected: string,
	range: Range
): ProjectRowData[] {
	const imported = new Map(projects.map((p) => [p.name, p.hackatime_seconds ?? 0]));
	return summary.projects
		.filter((p) => !selected || p.name === selected)
		.map((p) => {
			const extra =
				range === 'all' && p.credited_seconds !== null ? (imported.get(p.name) ?? 0) : 0;
			return {
				name: p.name,
				total: projectSeconds(p) + extra,
				credited: p.credited_seconds,
				ai: p.ai_seconds,
				imported: extra
			};
		})
		.sort((a, b) => b.total - a.total)
		.slice(0, 10);
}

/** A project's share of one timeline week. */
export interface Segment {
	name: string;
	color: string;
	seconds: number;
}

/** One week's stacked bar. */
export interface TimelineWeek {
	start: string;
	end: string;
	segments: Segment[];
	total: number;
}

/**
 * The timeline's seven projects (largest over all the weeks first, leaving
 * out projects with no time) and one stacked bar per week.
 */
export function timelineRows(weeks: Week[]): { names: string[]; rows: TimelineWeek[] } {
	const totals = new Map<string, number>();
	for (const week of weeks)
		for (const p of week.projects)
			totals.set(p.name, (totals.get(p.name) ?? 0) + timelineProjectSeconds(p));
	const names = [...totals.entries()]
		.filter(([, total]) => total > 0)
		.sort((a, b) => b[1] - a[1])
		.slice(0, 7)
		.map(([name]) => name);
	const rows = weeks.map((week) => {
		const segments = names.map((name, i) => {
			const project = week.projects.find((p) => p.name === name);
			return {
				name,
				color: PROJECT_COLORS[i % PROJECT_COLORS.length],
				seconds: project ? timelineProjectSeconds(project) : 0
			};
		});
		return {
			start: week.start,
			end: week.end,
			segments,
			total: segments.reduce((s, item) => s + item.seconds, 0)
		};
	});
	return { names, rows };
}

const weekDay = new Intl.DateTimeFormat('en-IN', {
	month: 'short',
	day: 'numeric',
	timeZone: 'UTC'
});

/** "15 Sept": a YYYY-MM-DD date as the timeline labels it. */
export function weekLabel(date: string): string {
	return weekDay.format(new Date(`${date}T00:00:00Z`));
}

/** Weekday names of the coding rhythm, Monday first (the API's weekday 0). */
export const RHYTHM_DAYS = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];
export const RHYTHM_FULL_DAYS = [
	'Monday',
	'Tuesday',
	'Wednesday',
	'Thursday',
	'Friday',
	'Saturday',
	'Sunday'
];

/** "12 AM", "1 PM"; 24 wraps to "12 AM". */
export function hourLabel(hour: number): string {
	const normalized = hour % 24;
	return `${normalized % 12 || 12} ${normalized < 12 ? 'AM' : 'PM'}`;
}

/** The rhythm grid's column labels: every third hour, "12AM" to "9PM". */
export function rhythmHourHeads(): string[] {
	return Array.from({ length: 8 }, (_, i) => i * 3).map((hour) =>
		hour === 0 ? '12AM' : hour < 12 ? `${hour}AM` : hour === 12 ? '12PM' : `${hour - 12}PM`
	);
}

/** Seconds per "weekday:hour" key, and the largest bucket (at least 1). */
export function rhythmLookup(buckets: RhythmBucket[]): {
	seconds: (weekday: number, hour: number) => number;
	max: number;
} {
	const lookup = new Map(buckets.map((b) => [`${b.weekday}:${b.hour}`, b.seconds]));
	return {
		seconds: (weekday, hour) => lookup.get(`${weekday}:${hour}`) ?? 0,
		max: Math.max(1, ...buckets.map((b) => b.seconds))
	};
}

/** A rhythm cell's opacity: faint when empty, else growing with the square root of its share. */
export function rhythmOpacity(seconds: number, max: number): number {
	return seconds === 0 ? 0.12 : 0.22 + 0.78 * Math.sqrt(seconds / max);
}

/** The names of a breakdown that say something: not blank and not "Unknown". */
function knownNames(items: Named[]): string[] {
	return items
		.map((item) => item.name.trim())
		.filter((name) => name !== '' && name.toLowerCase() !== 'unknown');
}

/**
 * "Today, you've logged 1h 06m across TypeScript, Rust using VS Code." It
 * names today's three largest languages and largest editor, leaving out
 * unnamed ones, which the server sends as "" or "Unknown".
 */
export function todayIntro(tracked: number, languages: Named[], editors: Named[]): string {
	if (tracked <= 0) return 'No time logged today... but you can change that!';
	const names = knownNames(languages).slice(0, 3);
	const [editor] = knownNames(editors);
	return `Today, you’ve logged ${duration(tracked)}${names.length ? ` across ${names.join(', ')}` : ''}${editor ? ` using ${editorName(editor)}` : ''}.`;
}
