import { page } from '$app/state';
import { app, ME } from '#lib/app.svelte.ts';
import { addDays } from '#lib/format.ts';
import type { Range, Summary } from '#lib/types.ts';
import { loadFailed } from '#lib/load.ts';
import type { PageLoad } from './$types';

function parseRange(v: string | null): Range {
	return v === '7d' || v === '30d' || v === 'year' ? v : 'all';
}

// The last home this tab showed, so a failed background reload (app.reload:
// live updates, import progress) can keep it on screen instead of replacing
// it with the error page. Keyed by user and URL, so it is never someone
// else's data or another range.
let last: { key: string; data: Awaited<ReturnType<typeof dashboard>> } | null = null;

export const load: PageLoad = async ({ url, depends, parent }) => {
	depends(ME);
	// The layout's load checks the session; loads run in parallel unless they wait.
	await parent();
	if (!app.session) {
		last = null;
		return { kind: 'signed-out' as const };
	}
	const key = `${app.session.user.username} ${url.search}`;
	try {
		const data = await dashboard(url);
		last = { key, data };
		// Fresh data, however it was loaded (navigation, reload): not stale.
		app.stale = false;
		return data;
	} catch (err) {
		// Only a background reload of the page already on screen keeps it; a
		// navigation here (even during a background reload elsewhere) never
		// gets old data instead of an error.
		const onScreen = page.url.pathname === url.pathname && page.url.search === url.search;
		if (app.background && onScreen && last?.key === key) {
			app.reloadFailed = true;
			return last.data;
		}
		loadFailed(err);
	}
};

async function dashboard(url: URL) {
	const api = app.api;
	const range = parseRange(url.searchParams.get('range'));
	const today = await api.today();
	const end = today.end;
	// The year (365 days) feeds the year grid, the 14-day streak strip and the
	// previous period's totals; the range summary has the per-range breakdowns.
	// It also tells a user with no device yet whether they have history to see.
	const yearStart = addDays(end, -364);
	const rangeStart = range === '30d' ? addDays(end, -29) : addDays(end, -6);
	const [year, hackatime] = await Promise.all([
		api.summary({ start: yearStart, end }),
		api.hackatime()
	]);

	const signedInUser = app.session?.user;
	if (!signedInUser) throw new Error('Your session ended. Sign in again.');
	const firstSeen = signedInUser.created_at.slice(0, 10);
	const importStart = hackatime.linked ? hackatime.import?.from_date : undefined;
	const allTimeStart = importStart && importStart < firstSeen ? importStart : firstSeen;
	const rangeRequest =
		range === 'year'
			? Promise.resolve(null)
			: range === 'all'
				? allTimeSummary(api, allTimeStart, end)
				: api.summary({ start: rangeStart, end });
	const [projects, rangeSummary, projectTimeline] = await Promise.all([
		api.projects(),
		rangeRequest,
		loadProjectTimeline(api, end)
	]);
	const summary = rangeSummary ?? year;

	for (const p of projects) app.sawActivity(p.last_activity);
	// Live refreshes reload this; keep the agent status in the header current too.
	void app.loadDevices();

	return { kind: 'dashboard' as const, range, today, year, summary, projects, projectTimeline };
}

async function loadProjectTimeline(api: typeof app.api, end: string) {
	const starts = Array.from({ length: 12 }, (_, index) => addDays(end, -83 + index * 7));
	return Promise.all(
		starts.map(async (start) => {
			const weekEnd = addDays(start, 6);
			const week = await api.summary({ start, end: weekEnd });
			return { start, end: weekEnd, projects: week.projects };
		})
	);
}

// The API caps one summary query at 366 days. All Time is assembled from
// those bounded responses, retaining the server's exact per-minute totals.
async function allTimeSummary(api: typeof app.api, first: string, end: string) {
	const chunks: Promise<Summary>[] = [];
	for (let start = first; start <= end;) {
		const candidate = addDays(start, 365);
		const chunkEnd = candidate < end ? candidate : end;
		chunks.push(api.summary({ start, end: chunkEnd }));
		start = addDays(chunkEnd, 1);
	}
	const summaries = await Promise.all(chunks);
	const firstSummary = summaries[0];
	const lastSummary = summaries[summaries.length - 1];
	const sumNamed = (key: 'languages' | 'editors' | 'operating_systems' | 'categories') => {
		const totals = new Map<string, number>();
		for (const summary of summaries) {
			for (const item of summary[key])
				totals.set(item.name, (totals.get(item.name) ?? 0) + item.seconds);
		}
		return [...totals.entries()]
			.map(([name, seconds]) => ({ name, seconds }))
			.sort((a, b) => b.seconds - a.seconds || a.name.localeCompare(b.name));
	};
	const projects = new Map<
		string,
		{ seconds: number; credited: number; ai: number; hasCredited: boolean }
	>();
	for (const summary of summaries) {
		for (const item of summary.projects) {
			const total = projects.get(item.name) ?? {
				seconds: 0,
				credited: 0,
				ai: 0,
				hasCredited: true
			};
			total.seconds += item.seconds;
			if (item.credited_seconds === null) total.hasCredited = false;
			else total.credited += item.credited_seconds;
			total.ai += item.ai_seconds;
			projects.set(item.name, total);
		}
	}
	const days = summaries.flatMap((summary) => summary.days);
	const rhythm = new Map<string, number>();
	for (const summary of summaries) {
		for (const bucket of summary.coding_rhythm) {
			const key = `${bucket.weekday}:${bucket.hour}`;
			rhythm.set(key, (rhythm.get(key) ?? 0) + bucket.seconds);
		}
	}
	const codingRhythm = Array.from({ length: 7 * 24 }, (_, slot) => {
		const weekday = Math.floor(slot / 24);
		const hour = slot % 24;
		return { weekday, hour, seconds: rhythm.get(`${weekday}:${hour}`) ?? 0 };
	});
	const creditedSeconds = summaries.every((summary) => summary.credited_seconds !== null)
		? summaries.reduce((sum, summary) => sum + (summary.credited_seconds ?? 0), 0)
		: null;
	const creditedLabels = summaries.every((summary) => summary.credited_labels !== null)
		? summaries.reduce(
				(sum, summary) => ({
					you: sum.you + (summary.credited_labels?.you ?? 0),
					agent: sum.agent + (summary.credited_labels?.agent ?? 0),
					idle: sum.idle + (summary.credited_labels?.idle ?? 0)
				}),
				{ you: 0, agent: 0, idle: 0 }
			)
		: null;
	const multiDeviceMinutes = summaries.every((summary) => summary.multi_device_minutes !== null)
		? summaries.reduce((sum, summary) => sum + (summary.multi_device_minutes ?? 0), 0)
		: null;
	return {
		start: firstSummary.start,
		end: lastSummary.end,
		timezone: firstSummary.timezone,
		total_seconds: summaries.reduce((sum, summary) => sum + summary.total_seconds, 0),
		labels: summaries.reduce(
			(sum, summary) => ({
				you: sum.you + summary.labels.you,
				agent: sum.agent + summary.labels.agent,
				idle: sum.idle + summary.labels.idle
			}),
			{ you: 0, agent: 0, idle: 0 }
		),
		credited_seconds: creditedSeconds,
		credited_labels: creditedLabels,
		multi_device_minutes: multiDeviceMinutes,
		projects: [...projects.entries()]
			.map(([name, value]) => ({
				name,
				seconds: value.seconds,
				credited_seconds: value.hasCredited ? value.credited : null,
				ai_seconds: value.ai
			}))
			.sort((a, b) => b.seconds - a.seconds || a.name.localeCompare(b.name)),
		languages: sumNamed('languages'),
		editors: sumNamed('editors'),
		operating_systems: sumNamed('operating_systems'),
		categories: sumNamed('categories'),
		coding_rhythm: codingRhythm,
		days
	};
}
