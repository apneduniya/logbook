import { describe, expect, it } from 'vitest';
import { currentSection, sections } from './sections.ts';

describe('sections', () => {
	it('lists Submissions after Projects', () => {
		expect(sections(false).map((s) => s.label)).toEqual([
			'Home',
			'Projects',
			'Submissions',
			'Docs',
			'Settings',
			'My OAuth Apps'
		]);
	});

	it('shows Admin to maker admins only', () => {
		expect(sections(true).map((s) => s.label)).toContain('Admin');
		expect(sections(false).map((s) => s.label)).not.toContain('Admin');
	});
});

describe('currentSection', () => {
	it.each([
		{ pathname: '/', admin: false, label: 'Home' },
		{ pathname: '/projects', admin: false, label: 'Projects' },
		{ pathname: '/projects/logbook', admin: false, label: 'Projects' },
		{ pathname: '/submissions', admin: false, label: 'Submissions' },
		{ pathname: '/docs/editors/vs-code', admin: false, label: 'Docs' },
		{ pathname: '/settings', admin: false, label: 'Settings' },
		{ pathname: '/apps', admin: true, label: 'My OAuth Apps' },
		{ pathname: '/apps/6f1c', admin: true, label: 'My OAuth Apps' },
		{ pathname: '/apps/review', admin: true, label: 'Admin' },
		{ pathname: '/u/orpheus', admin: false, label: undefined },
		{ pathname: '/projectsx', admin: false, label: undefined }
	])('$pathname is in $label', ({ pathname, admin, label }) => {
		expect(currentSection(sections(admin), pathname)?.label).toBe(label);
	});
});
