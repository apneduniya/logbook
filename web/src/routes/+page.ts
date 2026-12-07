import { page } from '$app/state';
import { app, ME } from '#lib/app.svelte.ts';
import { loadFailed } from '#lib/load.ts';
import { PastCache } from '#lib/home/cache.ts';
import { loadHome } from '#lib/home/data.ts';
import { parseRange } from '#lib/home/range.ts';
import type { PageLoad } from './$types';

/** How long the home reuses summaries of past dates and the project list. */
const PAST_TTL_MS = 5 * 60 * 1000;
const past = new PastCache(PAST_TTL_MS);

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
		past.clear();
		return { kind: 'signed-out' as const };
	}
	const key = `${app.session.user.username} ${url.search}`;
	try {
		const data = await dashboard(url, app.session.user.id);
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

async function dashboard(url: URL, user: string) {
	const home = await loadHome(app.api, past, user, parseRange(url.searchParams.get('range')));
	for (const p of home.projects) app.sawActivity(p.last_activity);
	// Live refreshes reload this; keep the agent status in the header current too.
	void app.loadDevices();
	return { kind: 'dashboard' as const, ...home };
}
