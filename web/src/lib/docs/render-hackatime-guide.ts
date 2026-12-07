/**
 * The editor guides in ./hackatime/editors are Hackatime's MDX pages, already
 * adapted for Logbook (see ./hackatime/README.md). This turns one into
 * Markdown that marked can render. It changes only the structure: imports
 * become image paths, MDX components become Markdown, and relative links point
 * at Logbook's own pages and files. It never rewrites the guides' words, so
 * credits to plugin authors stay as their authors wrote them.
 */

/** Where web/static/hackatime-docs is served. */
const STATIC = '/hackatime-docs';
const SCREENSHOTS = `${STATIC}/docs/editors/images/`;
const ICONS = `${STATIC}/public/images/editor-icons/`;

export function prepareHackatimeGuide(markdown: string): string {
	let body = markdown.replace(/^---\s*\r?\n[\s\S]*?\r?\n---\s*\r?\n/, '');

	// `import shot from "./images/x.png"` and `src={shot.src}` become the served file.
	for (const [, name, path] of body.matchAll(/^import\s+(\w+)\s+from\s+["']([^"']+)["'];?\s*$/gm)) {
		const file = path.split('/').at(-1);
		if (file) body = body.replaceAll(`{${name}.src}`, `"${SCREENSHOTS}${file}"`);
	}
	body = body.replace(/^import\s+\w+\s+from\s+["'][^"']+["'];?\s*\r?\n/gm, '');

	// Relative links: icons, screenshots and other guides are served by Logbook.
	body = body.replaceAll('](../../public/images/editor-icons/', `](${ICONS}`);
	body = body.replaceAll('](./images/', `](${SCREENSHOTS}`);
	body = body.replace(/\]\(\.\/([a-z0-9+-]+)\)/g, '](/docs/editors/$1)');

	// Screenshots come in light and dark pairs; data-docs-theme stays so the
	// page shows only the one that matches the theme, and lazy loading keeps the
	// hidden one from downloading.
	body = body.replace(/width=\{(\d+)\}/g, 'width="$1"');
	body = body.replace(/<img\s/g, '<img loading="lazy" ');

	body = dedentComponents(body);
	// A panel is a note: a quote with its title in bold.
	body = body.replace(
		/<Panel\s+title="([^"]*)">\n([\s\S]*?)\n<\/Panel>/g,
		(_panel, title: string, content: string) =>
			['', `> **${title}**`, '>', ...content.split('\n').map((l) => (l ? `> ${l}` : '>')), ''].join(
				'\n'
			)
	);
	body = body.replace(/<AccordionItem\s+title="([^"]*)">/g, '\n### $1\n');
	body = body.replace(/<Expandable\s+title="([^"]*)">/g, '\n### $1\n');
	body = body.replace(/<Tooltip\b[^>]*>([\s\S]*?)<\/Tooltip>/g, '$1');
	body = body.replace(/<\/?(?:Accordion|AccordionItem|Expandable|Panel)>/g, '\n');
	return body.trim();
}

const COMPONENT = /^<\/?(?:Accordion|AccordionItem|Expandable|Panel)\b/;

/**
 * MDX indents what is inside a component by 2 spaces per level. In Markdown, 4
 * spaces would start a code block, so the indentation goes, except what a
 * line has beyond it (a list item's own indentation stays).
 */
function dedentComponents(body: string): string {
	let depth = 0;
	return body
		.split('\n')
		.map((line) => {
			const trimmed = line.trim();
			if (COMPONENT.test(trimmed)) {
				if (trimmed.startsWith('</')) depth = Math.max(0, depth - 1);
				else if (!trimmed.endsWith('/>')) depth++;
				return trimmed;
			}
			const indent = line.length - line.trimStart().length;
			return line.slice(Math.min(indent, 2 * depth));
		})
		.join('\n');
}
