import { describe, expect, it } from 'vitest';
import { NO_PROJECT, projectHref, projectName } from './name.ts';

describe('project names', () => {
	it.each([
		{ name: 'logbook', shown: 'logbook', href: '/projects/logbook' },
		{ name: 'a/b c', shown: 'a/b c', href: '/projects/a%2Fb%20c' },
		{ name: 'Unknown', shown: 'Unknown', href: '/projects/Unknown' },
		// Agent time with no folder open: no name, and no page.
		{ name: '', shown: NO_PROJECT, href: null }
	])('$name reads $shown and links $href', ({ name, shown, href }) => {
		expect(projectName(name)).toBe(shown);
		expect(projectHref(name)).toBe(href);
	});
});
