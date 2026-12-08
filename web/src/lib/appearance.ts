export type AppearanceMode = 'system' | 'light' | 'dark';

export type AppearancePreference = {
	theme: string;
	mode: AppearanceMode;
};

type ThemeColors = {
	ground: string;
	surface: string;
	raised: string;
	text: string;
	muted: string;
	faint: string;
	rule: string;
	feature: string;
	secondary: string;
	accent: string;
};

export type ThemeOption = {
	id: string;
	name: string;
	description: string;
	group: 'Hackatime' | 'T3';
	colors: ThemeColors;
};

const theme = (
	id: string,
	name: string,
	description: string,
	group: ThemeOption['group'],
	colors: ThemeColors
): ThemeOption => ({ id, name, description, group, colors });

export const THEMES: ThemeOption[] = [
	theme('t3-code', 'Default', 'The default slate-blue palette.', 'T3', {
		ground: '#171b23',
		surface: '#1e2430',
		raised: '#2b3443',
		text: '#e5e9f0',
		muted: '#bdc7d7',
		faint: '#929fb3',
		rule: '#374354',
		feature: '#202c3a',
		secondary: '#9bd4bb',
		accent: '#78b7f5'
	}),
	theme('t3-chat', 'Chat', 'Deep plum with an expressive violet accent.', 'T3', {
		ground: '#181522',
		surface: '#201b2d',
		raised: '#30283f',
		text: '#f1eafa',
		muted: '#c8bdd9',
		faint: '#9b8eaf',
		rule: '#3e344f',
		feature: '#2b2139',
		secondary: '#89dceb',
		accent: '#bd93f9'
	}),
	theme('grove', 'Grove', 'Forest greens with a fresh mint accent.', 'T3', {
		ground: '#111a17',
		surface: '#17231e',
		raised: '#24352c',
		text: '#e2f0e7',
		muted: '#b5cbbb',
		faint: '#849c8b',
		rule: '#34483b',
		feature: '#1b2a22',
		secondary: '#9bcf85',
		accent: '#77d6a3'
	}),
	theme('ocean', 'Ocean', 'Deep ocean blue with a bright aqua accent.', 'T3', {
		ground: '#101923',
		surface: '#152231',
		raised: '#203248',
		text: '#e2edf8',
		muted: '#b5c8dc',
		faint: '#869eb7',
		rule: '#30445a',
		feature: '#192b3a',
		secondary: '#58c5d8',
		accent: '#66aaf5'
	}),
	theme('ember', 'Ember', 'Warm charcoal with ember orange highlights.', 'T3', {
		ground: '#1b1715',
		surface: '#241d19',
		raised: '#352922',
		text: '#f5e9df',
		muted: '#d3bca9',
		faint: '#a78e7b',
		rule: '#49372d',
		feature: '#30231d',
		secondary: '#e5bc62',
		accent: '#ff9c66'
	}),
	theme('iris', 'Iris', 'Indigo shadows with a bright iris accent.', 'T3', {
		ground: '#171725',
		surface: '#1e1e31',
		raised: '#2b2a43',
		text: '#ececff',
		muted: '#c0c0df',
		faint: '#9494b7',
		rule: '#3b3b59',
		feature: '#27243d',
		secondary: '#87d7cf',
		accent: '#a99bff'
	}),
	theme('classic', 'Classic', 'Hackatime pink with a warm purple canvas.', 'Hackatime', {
		ground: '#1a1723',
		surface: '#1e1b29',
		raised: '#292637',
		text: '#f3f0fb',
		muted: '#b5b0c9',
		faint: '#837d97',
		rule: '#343041',
		feature: '#2b202b',
		secondary: '#b894e4',
		accent: '#ee6b98'
	}),
	theme('midnight', 'Midnight', 'Cool charcoal with bright pink and cyan.', 'Hackatime', {
		ground: '#12151b',
		surface: '#171b22',
		raised: '#242b36',
		text: '#e7eaf0',
		muted: '#a2adbd',
		faint: '#7c8ba1',
		rule: '#303846',
		feature: '#1b2532',
		secondary: '#62c9e7',
		accent: '#ff4f72'
	}),
	theme('neon', 'Neon', 'Near-black with a lime green accent.', 'Hackatime', {
		ground: '#090b0a',
		surface: '#111412',
		raised: '#1a201a',
		text: '#f0f7e8',
		muted: '#b3c3a3',
		faint: '#819075',
		rule: '#293329',
		feature: '#111a14',
		secondary: '#66e2d1',
		accent: '#d4ff75'
	}),
	theme(
		'catppuccin-mocha',
		'Catppuccin Mocha',
		'Soft lavender and mauve on deep plum.',
		'Hackatime',
		{
			ground: '#1e1e2e',
			surface: '#242436',
			raised: '#313147',
			text: '#cdd6f4',
			muted: '#bac2de',
			faint: '#9399b2',
			rule: '#45455d',
			feature: '#30283d',
			secondary: '#89b4fa',
			accent: '#f38ba8'
		}
	),
	theme(
		'catppuccin-latte',
		'Catppuccin Latte',
		'A calm, light palette with blue and mauve.',
		'Hackatime',
		{
			ground: '#eff0f6',
			surface: '#f7f7fb',
			raised: '#e5e6ef',
			text: '#343446',
			muted: '#626279',
			faint: '#818198',
			rule: '#d4d5e1',
			feature: '#eee6ee',
			secondary: '#1e66f5',
			accent: '#d20f39'
		}
	),
	theme(
		'gruvbox-dark',
		'Gruvbox Dark',
		'Retro warm neutrals with golden highlights.',
		'Hackatime',
		{
			ground: '#1d2021',
			surface: '#242827',
			raised: '#323a36',
			text: '#ebdbb2',
			muted: '#d5c4a1',
			faint: '#a89984',
			rule: '#454d47',
			feature: '#2c2921',
			secondary: '#83a598',
			accent: '#fabd2f'
		}
	),
	theme('github-dark', 'GitHub Dark', 'GitHub charcoal with familiar blue accents.', 'Hackatime', {
		ground: '#0d1117',
		surface: '#161b22',
		raised: '#21262d',
		text: '#e6edf3',
		muted: '#b1bac4',
		faint: '#8b949e',
		rule: '#30363d',
		feature: '#1c2530',
		secondary: '#3fb950',
		accent: '#58a6ff'
	}),
	theme('github-light', 'GitHub Light', 'A crisp light palette with GitHub blue.', 'Hackatime', {
		ground: '#f6f8fa',
		surface: '#ffffff',
		raised: '#eaeef2',
		text: '#1f2328',
		muted: '#59636e',
		faint: '#737f8c',
		rule: '#d1d9e0',
		feature: '#eaf2fb',
		secondary: '#1a7f37',
		accent: '#0969da'
	}),
	theme('nord', 'Nord', 'Arctic blue-gray contrast.', 'Hackatime', {
		ground: '#242933',
		surface: '#2e3440',
		raised: '#3b4252',
		text: '#eceff4',
		muted: '#d8dee9',
		faint: '#aeb8c8',
		rule: '#434c5e',
		feature: '#313b49',
		secondary: '#88c0d0',
		accent: '#81a1c1'
	}),
	theme('rose-pine', 'Rose Pine', 'Muted rose and teal on a dusky canvas.', 'Hackatime', {
		ground: '#191724',
		surface: '#1f1d2e',
		raised: '#26233a',
		text: '#e0def4',
		muted: '#c4a7e7',
		faint: '#908caa',
		rule: '#393552',
		feature: '#2a2438',
		secondary: '#9ccfd8',
		accent: '#eb6f92'
	}),
	theme('rose-pine-dawn', 'Rose Pine Dawn', 'A soft, warm light Rose Pine palette.', 'Hackatime', {
		ground: '#faf4ed',
		surface: '#fffaf3',
		raised: '#f2e9e1',
		text: '#575279',
		muted: '#797593',
		faint: '#9893a5',
		rule: '#dfdad9',
		feature: '#f4e8e4',
		secondary: '#56949f',
		accent: '#b4637a'
	}),
	theme('amoled', 'AMOLED', 'True black with vivid cyan and pink.', 'Hackatime', {
		ground: '#000000',
		surface: '#050505',
		raised: '#151515',
		text: '#f5f5f5',
		muted: '#bcbcbc',
		faint: '#888888',
		rule: '#292929',
		feature: '#101010',
		secondary: '#32d6ee',
		accent: '#ff4da6'
	})
];

export const DEFAULT_APPEARANCE: AppearancePreference = { theme: 't3-code', mode: 'dark' };
export const APPEARANCE_STORAGE_KEY = 'logbook.appearance.v2';

/**
 * The preference saved in this browser, or the default when there is none,
 * it doesn't parse, or the browser refuses storage. Reading `localStorage`
 * itself throws when site data is blocked, so that is inside the try too.
 */
export function readAppearance(): AppearancePreference {
	try {
		if (typeof localStorage === 'undefined') return DEFAULT_APPEARANCE;
		const value = JSON.parse(localStorage.getItem(APPEARANCE_STORAGE_KEY) ?? 'null') as {
			theme?: string;
			mode?: string;
		} | null;
		return {
			theme: THEMES.some((option) => option.id === value?.theme)
				? value!.theme!
				: DEFAULT_APPEARANCE.theme,
			mode:
				value?.mode === 'system' || value?.mode === 'light' || value?.mode === 'dark'
					? value.mode
					: DEFAULT_APPEARANCE.mode
		};
	} catch {
		return DEFAULT_APPEARANCE;
	}
}

/**
 * Saves the preference in this browser. False when the browser refused it:
 * site data blocked, or storage full.
 */
export function saveAppearance(preference: AppearancePreference): boolean {
	try {
		if (typeof localStorage === 'undefined') return false;
		localStorage.setItem(APPEARANCE_STORAGE_KEY, JSON.stringify(preference));
		return true;
	} catch {
		return false;
	}
}

/** Whether the page is light or dark. */
export type Scheme = 'light' | 'dark';

/** Light mode's neutrals, shared by every palette; only the accent changes. */
const LIGHT = {
	ground: '#f4f2ed',
	ink: '#26232c',
	ink2: '#625e69',
	ink3: '#817b87',
	rule: '#d9d5dc',
	fill: '#ebe8e2',
	surface: '#fffefa',
	raised: '#f1eee8',
	feature: '#f0e8eb',
	soft: '#d5c8ea',
	hover: '#e6e0e8'
};

/** Text on an accent fill: whichever of these reads better. */
const ON_ACCENT = ['#17131c', '#ffffff'];

/** WCAG AA for body text. */
const READABLE = 4.5;

/**
 * The tokens a preference sets on :root, and whether the page ends up light or
 * dark. Dark mode uses the palette's own colours, so a light palette (GitHub
 * Light) stays light; light mode uses LIGHT with the palette's accent. The
 * accent is made darker on a light ground, or lighter on a dark one, until text
 * in it reads, and text on it takes the better of ON_ACCENT.
 */
export function appearanceTokens(
	preference: AppearancePreference,
	systemDark: boolean
): { theme: ThemeOption; scheme: Scheme; tokens: Record<string, string> } {
	const theme = THEMES.find((option) => option.id === preference.theme) ?? THEMES[0];
	const dark = preference.mode === 'system' ? systemDark : preference.mode === 'dark';
	const c = theme.colors;
	const ground = dark ? c.ground : LIGHT.ground;
	const accent = readableOn(c.accent, ground);
	const onAccent = ON_ACCENT.reduce((best, text) =>
		contrast(text, accent) > contrast(best, accent) ? text : best
	);
	const tokens = {
		'--color-ground': ground,
		'--color-ink': dark ? c.text : LIGHT.ink,
		'--color-ink-2': dark ? c.muted : LIGHT.ink2,
		'--color-ink-3': dark ? c.faint : LIGHT.ink3,
		'--color-rule': dark ? c.rule : LIGHT.rule,
		'--color-fill': dark ? c.raised : LIGHT.fill,
		'--color-surface': dark ? c.surface : LIGHT.surface,
		'--color-surface-raised': dark ? c.raised : LIGHT.raised,
		'--color-accent': accent,
		'--color-accent-strong': accent,
		'--color-accent-contrast': onAccent,
		'--dash-ground': ground,
		'--dash-text': dark ? c.text : LIGHT.ink,
		'--dash-title': dark ? c.text : LIGHT.ink,
		'--dash-muted': dark ? c.muted : LIGHT.ink2,
		'--dash-muted-2': dark ? c.muted : LIGHT.ink2,
		'--dash-faint': dark ? c.faint : LIGHT.ink3,
		'--dash-border': dark ? c.rule : LIGHT.rule,
		'--dash-surface': dark ? c.surface : LIGHT.surface,
		'--dash-raised': dark ? c.raised : LIGHT.fill,
		'--dash-feature': dark ? c.feature : LIGHT.feature,
		'--dash-accent': accent,
		'--dash-accent-soft': dark ? c.secondary : LIGHT.soft,
		'--dash-eyebrow': dark ? readableOn(c.secondary, ground) : accent,
		'--dash-hover': dark ? c.raised : LIGHT.hover,
		'--dash-tooltip': dark ? c.raised : LIGHT.surface,
		'--dash-veil': dark ? '#ffffff20' : '#17121f20',
		'--dash-chart-ring': dark ? '#ffffff12' : '#17121f18'
	};
	return { theme, scheme: luminance(ground) > 0.5 ? 'light' : 'dark', tokens };
}

export function applyAppearance(preference: AppearancePreference): void {
	if (typeof document === 'undefined') return;
	const root = document.documentElement;
	const systemDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
	const { theme, scheme, tokens } = appearanceTokens(preference, systemDark);
	root.dataset.theme = theme.id;
	root.dataset.themeMode = preference.mode;
	// What the page looks like, for native controls and for CSS that must
	// match it (editor guide screenshots).
	root.dataset.colorMode = scheme;
	root.style.colorScheme = scheme;
	for (const [name, value] of Object.entries(tokens)) root.style.setProperty(name, value);
	document.querySelectorAll('meta[name="theme-color"]').forEach((meta) => {
		meta.setAttribute('content', tokens['--color-ground']);
	});
}

/** WCAG relative luminance of a #rrggbb colour. */
export function luminance(hex: string): number {
	const [r, g, b] = channels(hex).map((v) => {
		const s = v / 255;
		return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
	});
	return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

/** WCAG contrast ratio of two #rrggbb colours, from 1 to 21. */
export function contrast(a: string, b: string): number {
	const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
	return (hi + 0.05) / (lo + 0.05);
}

/** `color`, or the first step from it towards black or white that reads on `ground`. */
function readableOn(color: string, ground: string): string {
	const toward = luminance(ground) > 0.5 ? [0, 0, 0] : [255, 255, 255];
	const from = channels(color);
	for (let step = 0; step <= 20; step++) {
		const t = step / 20;
		const mixed = hex(from.map((v, i) => v + (toward[i] - v) * t));
		if (contrast(mixed, ground) >= READABLE) return mixed;
	}
	return hex(toward);
}

function channels(color: string): number[] {
	const n = parseInt(color.slice(1, 7), 16);
	return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
}

function hex(rgb: number[]): string {
	return '#' + rgb.map((v) => Math.round(v).toString(16).padStart(2, '0')).join('');
}
