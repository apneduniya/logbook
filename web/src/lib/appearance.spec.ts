import { afterEach, describe, expect, it } from 'vitest';
import {
	APPEARANCE_STORAGE_KEY,
	appearanceTokens,
	contrast,
	DEFAULT_APPEARANCE,
	luminance,
	readAppearance,
	saveAppearance,
	THEMES,
	type AppearanceMode
} from './appearance.ts';

// The page's own global, as a browser defines it: reading it can throw.
const original = Object.getOwnPropertyDescriptor(globalThis, 'localStorage');

function setStorage(get: () => unknown) {
	Object.defineProperty(globalThis, 'localStorage', { get, configurable: true });
}

function memoryStorage(opts: { full?: boolean } = {}): Storage {
	const items = new Map<string, string>();
	return {
		get length() {
			return items.size;
		},
		clear: () => items.clear(),
		getItem: (key) => items.get(key) ?? null,
		key: (i) => [...items.keys()][i] ?? null,
		removeItem: (key) => void items.delete(key),
		setItem: (key, value) => {
			if (opts.full) throw new DOMException('The quota has been exceeded.', 'QuotaExceededError');
			items.set(key, value);
		}
	};
}

describe('appearance storage', () => {
	afterEach(() => {
		if (original) Object.defineProperty(globalThis, 'localStorage', original);
		else Reflect.deleteProperty(globalThis, 'localStorage');
	});

	it('saves and reads a preference', () => {
		const storage = memoryStorage();
		setStorage(() => storage);
		expect(saveAppearance({ theme: 'grove', mode: 'light' })).toBe(true);
		expect(readAppearance()).toEqual({ theme: 'grove', mode: 'light' });
	});

	it('reads the default for a preference that is missing or broken', () => {
		const storage = memoryStorage();
		setStorage(() => storage);
		expect(readAppearance()).toEqual(DEFAULT_APPEARANCE);
		storage.setItem(APPEARANCE_STORAGE_KEY, '{not json');
		expect(readAppearance()).toEqual(DEFAULT_APPEARANCE);
		storage.setItem(APPEARANCE_STORAGE_KEY, JSON.stringify({ theme: 'gone', mode: 'dim' }));
		expect(readAppearance()).toEqual(DEFAULT_APPEARANCE);
	});

	// Blocked site data: the browser throws as soon as the page reads localStorage.
	it('falls back to the default, and says it didn’t save, when the browser refuses storage', () => {
		setStorage(() => {
			throw new DOMException('Access is denied for this document.', 'SecurityError');
		});
		expect(readAppearance()).toEqual(DEFAULT_APPEARANCE);
		expect(saveAppearance({ theme: 'grove', mode: 'light' })).toBe(false);
	});

	it('says it didn’t save when storage is full', () => {
		const storage = memoryStorage({ full: true });
		setStorage(() => storage);
		expect(saveAppearance({ theme: 'grove', mode: 'light' })).toBe(false);
		expect(readAppearance()).toEqual(DEFAULT_APPEARANCE);
	});
});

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
