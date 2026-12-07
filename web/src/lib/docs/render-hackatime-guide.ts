const HACKATIME_DOCS = 'https://hackatime.hackclub.com/docs';

/** Convert the upstream MDX editor pages into safe, renderable Markdown. */
export function prepareHackatimeGuide(markdown: string, slug: string): string {
	let body = markdown.replace(/^---\s*\r?\n[\s\S]*?\r?\n---\s*\r?\n/, '');
	const preservedNames = new Map([
		['Hackatime Time Tracker', '__LOGBOOK_SOURCE_PLUGIN__'],
		['Hackatime API Key', '__LOGBOOK_SOURCE_API_KEY__'],
		['Hackatime Dashboard', '__LOGBOOK_SOURCE_DASHBOARD__'],
		['Hackatime logo', '__LOGBOOK_SOURCE_LOGO__'],
		['#hackatime-help', '__LOGBOOK_SOURCE_HELP__']
	]);
	for (const [name, token] of preservedNames) body = body.replaceAll(name, token);
	const imports = [...body.matchAll(/^import\s+(\w+)\s+from\s+["']([^"']+)["'];?\s*$/gm)];
	for (const [, name, path] of imports) {
		const filename = path.split('/').at(-1);
		if (filename) {
			body = body.replaceAll(`{${name}.src}`, `/hackatime-docs/docs/editors/images/${filename}`);
		}
	}
	body = body.replace(/^import\s+\w+\s+from\s+["'][^"']+["'];?\s*\r?\n/gm, '');
	body = body.replaceAll('../../public/images/editor-icons/', '/hackatime-docs/public/images/editor-icons/');
	body = body.replace(/width=\{(\d+)\}/g, 'width="$1"');
	body = body.replace(/\sdata-docs-theme="(?:light|dark)"/g, '');
	body = body.replace(/<Panel\s+title="([^"]*)">/g, '\n> **$1**\n');
	body = body.replace(/<AccordionItem\s+title="([^"]*)">/g, '\n### $1\n');
	body = body.replace(/<Expandable\s+title="([^"]*)">/g, '\n### $1\n');
	body = body.replace(/<Tooltip\b[^>]*>([\s\S]*?)<\/Tooltip>/g, '$1');
	body = body.replace(/<\/?(?:Accordion|AccordionItem|Expandable|Panel)>/g, '\n');
	body = body.replace(/\]\((\.{1,2}\/[^)]+)\)/g, (_match, path: string) => {
		const target = new URL(path, `${HACKATIME_DOCS}/editors/${slug}`).toString();
		return `](${target})`;
	});
	body = body.replace(/## Step 1: (?:Make a Hackatime account|Log into Hackatime)/g, '## Step 1: Sign in to Logbook');
	body = body.replace(/Go to \[Hackatime\]\(https:\/\/hackatime\.hackclub\.com\) and make an account\. Then log in\./g, 'Create a Logbook account, then sign in.');
	body = body.replace(/Make sure you have a \[Hackatime account\]\(https:\/\/hackatime\.hackclub\.com\) and are logged in\./g, 'Make sure you have a Logbook account and are signed in.');
	body = body.replaceAll('https://hackatime.hackclub.com/my/settings/setup', '/settings#devices');
	body = body.replaceAll('https://hackatime.hackclub.com/my/settings', '/settings');
	body = body.replaceAll('https://hackatime.hackclub.com/setup', '/settings#devices');
	body = body.replace(/https:\/\/hackatime\.hackclub\.com(?=[)\s]|$)/g, '/');
	body = body.replaceAll('Hackatime', 'Logbook');
	body = body.replace(
		/(^|\n)(## Step \d+:)/m,
		'\n> **Logbook setup:** Install the [Logbook agent from Settings → Computers](/settings#devices) first. If a step asks for a Hackatime API key or server URL, use the Logbook agent setup instead; some original screenshots may still show Hackatime.\n\n$2'
	);
	for (const [name, token] of preservedNames) body = body.replaceAll(token, name);
	return body.trim();
}

