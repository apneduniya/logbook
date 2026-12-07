import { describe, expect, it } from 'vitest';
import {
	appearanceTokens,
	contrast,
	DEFAULT_APPEARANCE,
	luminance,
	THEMES,
	type AppearanceMode
} from './appearance.ts';

const MODES: AppearanceMode[] = ['dark', 'light'];
const everyPalette = THEMES.flatMap((theme) => MODES.map((mode) => ({ id: theme.id, mode })));

describe('appearanceTokens', () => {
	it('defaults to the slate palette in dark mode', () => {
		const { theme, scheme, tokens } = appearanceTokens(DEFAULT_APPEARANCE, false);
		expect(theme.id).toBe('t3-code');
		expect(scheme).toBe('dark');
		expect(tokens['--color-ground']).toBe('#171b23');
		expect(tokens['--color-accent']).toBe('#78b7f5');
	});

	it.each([
		{ theme: 't3-code', mode: 'dark', systemDark: false, scheme: 'dark' },
		{ theme: 't3-code', mode: 'light', systemDark: true, scheme: 'light' },
		{ theme: 't3-code', mode: 'system', systemDark: true, scheme: 'dark' },
		{ theme: 't3-code', mode: 'system', systemDark: false, scheme: 'light' },
		// A light palette stays light in dark mode, so the page is light.
		{ theme: 'github-light', mode: 'dark', systemDark: true, scheme: 'light' },
		{ theme: 'no-such-palette', mode: 'dark', systemDark: false, scheme: 'dark' }
	] as const)('$theme in $mode mode is $scheme', ({ theme, mode, systemDark, scheme }) => {
		expect(appearanceTokens({ theme, mode }, systemDark).scheme).toBe(scheme);
	});

	it.each(everyPalette)('$id in $mode mode keeps accent text readable', ({ id, mode }) => {
		const { tokens } = appearanceTokens({ theme: id, mode }, false);
		const accent = tokens['--color-accent'];
		expect(contrast(accent, tokens['--color-ground'])).toBeGreaterThanOrEqual(4.5);
		expect(contrast(tokens['--color-accent-contrast'], accent)).toBeGreaterThanOrEqual(4.5);
		expect(contrast(tokens['--dash-eyebrow'], tokens['--color-ground'])).toBeGreaterThanOrEqual(
			4.5
		);
	});

	it.each(THEMES.filter((theme) => luminance(theme.colors.ground) < 0.5))(
		'$id keeps its own accent in dark mode',
		(theme) => {
			const { tokens } = appearanceTokens({ theme: theme.id, mode: 'dark' }, false);
			expect(tokens['--color-accent']).toBe(theme.colors.accent);
		}
	);
});

describe('contrast', () => {
	it.each([
		{ a: '#000000', b: '#ffffff', ratio: 21 },
		{ a: '#ffffff', b: '#ffffff', ratio: 1 },
		{ a: '#767676', b: '#ffffff', ratio: 4.54 }
	])('$a on $b is $ratio', ({ a, b, ratio }) => {
		expect(contrast(a, b)).toBeCloseTo(ratio, 2);
	});
});
