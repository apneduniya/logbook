// How a project's name reads, and where it links. Time that no project was
// named for (an AI tool working with no folder open) comes back from the
// API as the project "". It has no page: the route needs a name, so
// SvelteKit's resolve() throws on "".

import { resolve } from '$app/paths';

/** What the project "" reads as. */
export const NO_PROJECT = 'No project';

/** A project's name as the page shows it. */
export function projectName(name: string): string {
	return name === '' ? NO_PROJECT : name;
}

/** The project's page, or null for "", which has none. */
export function projectHref(name: string): string | null {
	return name === '' ? null : resolve('/projects/[name]', { name: encodeURIComponent(name) });
}
