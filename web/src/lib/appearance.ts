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
		ground: '#171b23', surface: '#1e2430', raised: '#2b3443', text: '#e5e9f0', muted: '#bdc7d7', faint: '#929fb3', rule: '#374354', feature: '#202c3a', secondary: '#9bd4bb', accent: '#78b7f5'
	}),
	theme('t3-chat', 'Chat', 'Deep plum with an expressive violet accent.', 'T3', {
		ground: '#181522', surface: '#201b2d', raised: '#30283f', text: '#f1eafa', muted: '#c8bdd9', faint: '#9b8eaf', rule: '#3e344f', feature: '#2b2139', secondary: '#89dceb', accent: '#bd93f9'
	}),
	theme('grove', 'Grove', 'Forest greens with a fresh mint accent.', 'T3', {
		ground: '#111a17', surface: '#17231e', raised: '#24352c', text: '#e2f0e7', muted: '#b5cbbb', faint: '#849c8b', rule: '#34483b', feature: '#1b2a22', secondary: '#9bcf85', accent: '#77d6a3'
	}),
	theme('ocean', 'Ocean', 'Deep ocean blue with a bright aqua accent.', 'T3', {
		ground: '#101923', surface: '#152231', raised: '#203248', text: '#e2edf8', muted: '#b5c8dc', faint: '#869eb7', rule: '#30445a', feature: '#192b3a', secondary: '#58c5d8', accent: '#66aaf5'
	}),
	theme('ember', 'Ember', 'Warm charcoal with ember orange highlights.', 'T3', {
		ground: '#1b1715', surface: '#241d19', raised: '#352922', text: '#f5e9df', muted: '#d3bca9', faint: '#a78e7b', rule: '#49372d', feature: '#30231d', secondary: '#e5bc62', accent: '#ff9c66'
	}),
	theme('iris', 'Iris', 'Indigo shadows with a bright iris accent.', 'T3', {
		ground: '#171725', surface: '#1e1e31', raised: '#2b2a43', text: '#ececff', muted: '#c0c0df', faint: '#9494b7', rule: '#3b3b59', feature: '#27243d', secondary: '#87d7cf', accent: '#a99bff'
	}),
	theme('classic', 'Classic', 'Hackatime pink with a warm purple canvas.', 'Hackatime', {
		ground: '#1a1723', surface: '#1e1b29', raised: '#292637', text: '#f3f0fb', muted: '#b5b0c9', faint: '#837d97', rule: '#343041', feature: '#2b202b', secondary: '#b894e4', accent: '#ee6b98'
	}),
	theme('midnight', 'Midnight', 'Cool charcoal with bright pink and cyan.', 'Hackatime', {
		ground: '#12151b', surface: '#171b22', raised: '#242b36', text: '#e7eaf0', muted: '#a2adbd', faint: '#7c8ba1', rule: '#303846', feature: '#1b2532', secondary: '#62c9e7', accent: '#ff4f72'
	}),
	theme('neon', 'Neon', 'Near-black with a lime green accent.', 'Hackatime', {
		ground: '#090b0a', surface: '#111412', raised: '#1a201a', text: '#f0f7e8', muted: '#b3c3a3', faint: '#819075', rule: '#293329', feature: '#111a14', secondary: '#66e2d1', accent: '#d4ff75'
	}),
	theme('catppuccin-mocha', 'Catppuccin Mocha', 'Soft lavender and mauve on deep plum.', 'Hackatime', {
		ground: '#1e1e2e', surface: '#242436', raised: '#313147', text: '#cdd6f4', muted: '#bac2de', faint: '#9399b2', rule: '#45455d', feature: '#30283d', secondary: '#89b4fa', accent: '#f38ba8'
	}),
	theme('catppuccin-latte', 'Catppuccin Latte', 'A calm, light palette with blue and mauve.', 'Hackatime', {
		ground: '#eff0f6', surface: '#f7f7fb', raised: '#e5e6ef', text: '#343446', muted: '#626279', faint: '#818198', rule: '#d4d5e1', feature: '#eee6ee', secondary: '#1e66f5', accent: '#d20f39'
	}),
	theme('gruvbox-dark', 'Gruvbox Dark', 'Retro warm neutrals with golden highlights.', 'Hackatime', {
		ground: '#1d2021', surface: '#242827', raised: '#323a36', text: '#ebdbb2', muted: '#d5c4a1', faint: '#a89984', rule: '#454d47', feature: '#2c2921', secondary: '#83a598', accent: '#fabd2f'
	}),
	theme('github-dark', 'GitHub Dark', 'GitHub charcoal with familiar blue accents.', 'Hackatime', {
		ground: '#0d1117', surface: '#161b22', raised: '#21262d', text: '#e6edf3', muted: '#b1bac4', faint: '#8b949e', rule: '#30363d', feature: '#1c2530', secondary: '#3fb950', accent: '#58a6ff'
	}),
	theme('github-light', 'GitHub Light', 'A crisp light palette with GitHub blue.', 'Hackatime', {
		ground: '#f6f8fa', surface: '#ffffff', raised: '#eaeef2', text: '#1f2328', muted: '#59636e', faint: '#737f8c', rule: '#d1d9e0', feature: '#eaf2fb', secondary: '#1a7f37', accent: '#0969da'
	}),
	theme('nord', 'Nord', 'Arctic blue-gray contrast.', 'Hackatime', {
		ground: '#242933', surface: '#2e3440', raised: '#3b4252', text: '#eceff4', muted: '#d8dee9', faint: '#aeb8c8', rule: '#434c5e', feature: '#313b49', secondary: '#88c0d0', accent: '#81a1c1'
	}),
	theme('rose-pine', 'Rose Pine', 'Muted rose and teal on a dusky canvas.', 'Hackatime', {
		ground: '#191724', surface: '#1f1d2e', raised: '#26233a', text: '#e0def4', muted: '#c4a7e7', faint: '#908caa', rule: '#393552', feature: '#2a2438', secondary: '#9ccfd8', accent: '#eb6f92'
	}),
	theme('rose-pine-dawn', 'Rose Pine Dawn', 'A soft, warm light Rose Pine palette.', 'Hackatime', {
		ground: '#faf4ed', surface: '#fffaf3', raised: '#f2e9e1', text: '#575279', muted: '#797593', faint: '#9893a5', rule: '#dfdad9', feature: '#f4e8e4', secondary: '#56949f', accent: '#b4637a'
	}),
	theme('amoled', 'AMOLED', 'True black with vivid cyan and pink.', 'Hackatime', {
		ground: '#000000', surface: '#050505', raised: '#151515', text: '#f5f5f5', muted: '#bcbcbc', faint: '#888888', rule: '#292929', feature: '#101010', secondary: '#32d6ee', accent: '#ff4da6'
	})
];

export const DEFAULT_APPEARANCE: AppearancePreference = { theme: 't3-code', mode: 'dark' };
export const APPEARANCE_STORAGE_KEY = 'logbook.appearance.v2';

export function readAppearance(): AppearancePreference {
	if (typeof localStorage === 'undefined') return DEFAULT_APPEARANCE;
	try {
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

export function saveAppearance(preference: AppearancePreference): void {
	if (typeof localStorage === 'undefined') return;
	localStorage.setItem(APPEARANCE_STORAGE_KEY, JSON.stringify(preference));
}

export function applyAppearance(preference: AppearancePreference): void {
	if (typeof document === 'undefined') return;
	const root = document.documentElement;
	const selected = THEMES.find((option) => option.id === preference.theme) ?? THEMES[0];
	const mode = preference.mode === 'system'
		? window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
		: preference.mode;
	const dark = mode === 'dark';
	const colors = selected.colors;
	const palette = {
		'--color-ground': dark ? colors.ground : '#f4f2ed',
		'--color-ink': dark ? colors.text : '#26232c',
		'--color-ink-2': dark ? colors.muted : '#625e69',
		'--color-ink-3': dark ? colors.faint : '#817b87',
		'--color-rule': dark ? colors.rule : '#d9d5dc',
		'--color-fill': dark ? colors.raised : '#ebe8e2',
		'--color-surface': dark ? colors.surface : '#fffefa',
		'--color-surface-raised': dark ? colors.raised : '#f1eee8',
		'--color-accent': colors.accent,
		'--color-accent-strong': colors.accent,
		'--color-accent-contrast': dark ? '#17131c' : '#ffffff',
		'--dash-ground': dark ? colors.ground : '#f4f2ed',
		'--dash-text': dark ? colors.text : '#26232c',
		'--dash-title': dark ? colors.text : '#26232c',
		'--dash-muted': dark ? colors.muted : '#625e69',
		'--dash-muted-2': dark ? colors.muted : '#625e69',
		'--dash-faint': dark ? colors.faint : '#817b87',
		'--dash-border': dark ? colors.rule : '#d9d5dc',
		'--dash-surface': dark ? colors.surface : '#fffefa',
		'--dash-raised': dark ? colors.raised : '#ebe8e2',
		'--dash-feature': dark ? colors.feature : '#f0e8eb',
		'--dash-accent': colors.accent,
		'--dash-accent-soft': dark ? colors.secondary : '#d5c8ea',
		'--dash-eyebrow': dark ? colors.secondary : colors.accent,
		'--dash-hover': dark ? colors.raised : '#e6e0e8',
		'--dash-tooltip': dark ? colors.raised : '#fffefa',
		'--dash-veil': dark ? '#ffffff20' : '#17121f20',
		'--dash-chart-ring': dark ? '#ffffff12' : '#17121f18'
	};

	root.dataset.theme = selected.id;
	root.dataset.themeMode = preference.mode;
	root.style.colorScheme = mode;
	for (const [name, value] of Object.entries(palette)) root.style.setProperty(name, value);
	document.querySelectorAll('meta[name="theme-color"]').forEach((meta) => {
		meta.setAttribute('content', palette['--color-ground']);
	});
}
