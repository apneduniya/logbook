/**
 * The signed-in app's sections, in the sidebar's order (Header.svelte), and
 * which one a page belongs to. At most one section is current.
 */

export type SectionPath =
	'/' | '/projects' | '/submissions' | '/docs' | '/settings' | '/apps/review' | '/apps';

export type Section = { path: SectionPath; label: string; icon: string };

/** The sections a user sees. Admin is only for maker admins. */
export function sections(adminPanel: boolean): Section[] {
	return [
		{ path: '/', label: 'Home', icon: '⌂' },
		{ path: '/projects', label: 'Projects', icon: '▦' },
		{ path: '/submissions', label: 'Submissions', icon: '⇡' },
		{ path: '/docs', label: 'Docs', icon: '▤' },
		{ path: '/settings', label: 'Settings', icon: '⚙' },
		...(adminPanel ? [{ path: '/apps/review' as const, label: 'Admin', icon: '✓' }] : []),
		{ path: '/apps', label: 'My OAuth Apps', icon: '⌘' }
	];
}

/**
 * The section a pathname is in: the longest path that is it or a parent of it,
 * so /apps/review is Admin's, not My OAuth Apps'. Home is `/` only.
 */
export function currentSection(list: Section[], pathname: string): Section | undefined {
	return list
		.filter((s) =>
			s.path === '/' ? pathname === '/' : pathname === s.path || pathname.startsWith(`${s.path}/`)
		)
		.sort((a, b) => b.path.length - a.path.length)[0];
}
