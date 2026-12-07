const sourceModules = import.meta.glob<string>('./hackatime/editors/*.{md,mdx}', {
	eager: true,
	query: '?raw',
	import: 'default'
});

export type EditorGuide = {
	slug: string;
	title: string;
	source: string;
	markdown: string;
};

function titleFrom(markdown: string, slug: string): string {
	const frontmatter = markdown.match(/^---\s*\r?\n([\s\S]*?)\r?\n---/);
	const title = frontmatter?.[1].match(/^title:\s*["']?(.+?)["']?\s*$/m)?.[1];
	if (title) return title;
	return slug
		.replace(/\+/g, ' plus ')
		.split('-')
		.map((part) => (part ? part[0].toUpperCase() + part.slice(1) : ''))
		.join(' ');
}

export const EDITOR_GUIDES: EditorGuide[] = Object.entries(sourceModules)
	.map(([path, markdown]) => {
		const file = path.split('/').at(-1) ?? '';
		const slug = file.replace(/\.mdx?$/, '');
		return {
			slug,
			title: titleFrom(markdown, slug),
			source: `https://github.com/hackclub/hackatime/blob/bc3ba238b8f88769432e69bc630966d166a2609a/docs/editors/${file}`,
			markdown
		};
	})
	.sort((a, b) => a.title.localeCompare(b.title));

export function editorGuidePath(slug: string): string {
	return `/docs/editors/${encodeURIComponent(slug)}`;
}
