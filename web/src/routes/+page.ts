import { page } from '$app/state';
import type { Api, SummaryQuery } from '#lib/api.ts';
import { app, ME } from '#lib/app.svelte.ts';
import { addDays } from '#lib/format.ts';
import { loadFailed } from '#lib/load.ts';
import { allTimeRanges, mergeSummaries } from '#lib/home/alltime.ts';
import { withProjectDefaults, withSummaryDefaults } from '#lib/home/compat.ts';
import { parseRange } from '#lib/home/range.ts';
import type { PageLoad } from './$types';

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

/** The calls the home makes, with what older servers leave out filled in. */
function homeApi(api: Api) {
	return {
		today: async () => withSummaryDefaults(await api.today()),
		summary: async (q: SummaryQuery) => withSummaryDefaults(await api.summary(q)),
		projects: async () => (await api.projects()).map(withProjectDefaults)
	};
}
type HomeApi = ReturnType<typeof homeApi>;

async function dashboard(url: URL) {
	const api = homeApi(app.api);
	const range = parseRange(url.searchParams.get('range'));
	const today = await api.today();
	const end = today.end;
	// The year (365 days) is the Last year range's summary.
	const yearStart = addDays(end, -364);
	const rangeStart = range === '30d' ? addDays(end, -29) : addDays(end, -6);
	const year = await api.summary({ start: yearStart, end });
	const rangeRequest =
		range === 'year'
			? Promise.resolve(null)
			: range === 'all'
				? allTimeSummary(api, end, today.timezone)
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

async function loadProjectTimeline(api: HomeApi, end: string) {
	const starts = Array.from({ length: 12 }, (_, index) => addDays(end, -83 + index * 7));
	return Promise.all(
		starts.map(async (start) => {
			const weekEnd = addDays(start, 6);
			const week = await api.summary({ start, end: weekEnd });
			return { start, end: weekEnd, projects: week.projects };
		})
	);
}

// All Time: one summary per calendar year since Logbook's history starts
// (the API caps a summary at 366 days), merged. It starts where the data
// does, whatever the Hackatime link or the account's creation date say.
async function allTimeSummary(api: HomeApi, end: string, timezone: string) {
	const parts = await Promise.all(allTimeRanges(end).map((r) => api.summary(r)));
	return mergeSummaries(parts, end, timezone);
}
