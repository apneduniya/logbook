import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import {
	AGENT_ORIGIN,
	AgentError,
	canReachAgent,
	checkAgent,
	confirmOnAgent,
	loopbackPermission,
	MIN_AGENT_VERSION,
	previewOnAgent,
	sentence
} from './agent.ts';

type Call = { url: string; init?: RequestInit };

/** A fetch that answers each call with the next of `answers` (a Response, or an error to throw). */
function fakeFetch(...answers: (Response | Error)[]) {
	const calls: Call[] = [];
	const fn: typeof fetch = (input, init) => {
		const url = typeof input === 'string' ? input : input instanceof URL ? input.href : input.url;
		calls.push({ url, init });
		const a = answers.shift();
		if (!a) return Promise.reject(new Error('unexpected call'));
		return a instanceof Error ? Promise.reject(a) : Promise.resolve(a);
	};
	return { fn, calls };
}

const json = (body: unknown, status = 200) =>
	new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

const req = { project: 'app', from: '2026-11-01', to: '2026-11-30', program: 'terra' };

describe('canReachAgent', () => {
	it.each([
		[
			'Chrome',
			'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Safari/537.36',
			true
		],
		[
			'Edge',
			'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Safari/537.36 Edg/142.0.0.0',
			true
		],
		['Firefox', 'Mozilla/5.0 (X11; Linux x86_64; rv:153.0) Gecko/20100101 Firefox/153.0', true],
		[
			'Safari',
			'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.1 Safari/605.1.15',
			false
		],
		[
			'Chrome on iOS',
			'Mozilla/5.0 (iPhone; CPU iPhone OS 26_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/142.0.0.0 Mobile/15E148 Safari/604.1',
			false
		]
	])('%s', (_, ua, want) => {
		expect(canReachAgent(ua)).toBe(want);
	});
});

describe('loopbackPermission', () => {
	it('tries the current name, then the first one', async () => {
		const asked: string[] = [];
		const permissions = {
			query: ({ name }: { name: string }) => {
				asked.push(name);
				return name === 'local-network-access'
					? Promise.resolve({ state: 'granted' })
					: Promise.reject(new TypeError('unknown permission'));
			}
		} as unknown as Permissions;
		expect(await loopbackPermission(permissions)).toBe('granted');
		expect(asked).toEqual(['loopback-network', 'local-network-access']);
	});
	it('is null when the browser does not say', async () => {
		const permissions = {
			query: () => Promise.reject(new TypeError('unknown permission'))
		} as unknown as Permissions;
		expect(await loopbackPermission(permissions)).toBeNull();
		expect(await loopbackPermission(undefined)).toBeNull();
	});
});

describe('checkAgent', () => {
	const allowed = () => Promise.resolve<PermissionState | null>('granted');

	it('is ready when the agent lists browser_submit', async () => {
		const f = fakeFetch(json({ version: 'v0.3.0', capabilities: ['browser_submit'] }));
		expect(await checkAgent(f.fn, allowed)).toEqual({ kind: 'ready', version: 'v0.3.0' });
		expect(f.calls[0].url).toBe(`${AGENT_ORIGIN}/local/v1/status`);
	});
	it('is old when the agent answers without the capability', async () => {
		const f = fakeFetch(json({ version: 'v0.2.9', capabilities: [] }));
		expect(await checkAgent(f.fn, allowed)).toEqual({ kind: 'old' });
	});
	it('is old when the agent refuses this site, as v0.2.0 does', async () => {
		// The CORS failure is a TypeError; the no-cors request still gets an
		// answer (opaque in a browser; any Response stands in for it).
		const f = fakeFetch(new TypeError('Failed to fetch'), new Response(null));
		expect(await checkAgent(f.fn, allowed)).toEqual({ kind: 'old' });
		expect(f.calls[1].init?.mode).toBe('no-cors');
	});
	it('is unreachable when nothing answers', async () => {
		const f = fakeFetch(new TypeError('Failed to fetch'), new TypeError('Failed to fetch'));
		expect(await checkAgent(f.fn, allowed)).toEqual({ kind: 'unreachable' });
	});
	it('is blocked when the browser denies local network access', async () => {
		const f = fakeFetch();
		expect(await checkAgent(f.fn, () => Promise.resolve('denied'))).toEqual({ kind: 'blocked' });
		expect(f.calls).toHaveLength(0);
	});
	it('is blocked when the user blocks the prompt the check caused', async () => {
		const states: (PermissionState | null)[] = ['prompt', 'denied'];
		const f = fakeFetch(new TypeError('Failed to fetch'));
		const asked = () => Promise.resolve(states.shift() ?? null);
		expect(await checkAgent(f.fn, asked)).toEqual({ kind: 'blocked' });
	});
});

describe('sentence', () => {
	it.each([
		[
			'the range is 120 days; submit at most 92 days at a time',
			'The range is 120 days; submit at most 92 days at a time.'
		],
		['Already a sentence.', 'Already a sentence.'],
		['  is this one?  ', 'Is this one?'],
		['', '']
	])('%j', (input, want) => {
		expect(sentence(input)).toBe(want);
	});
});

describe('steps', () => {
	it('sends the grant and the request, and returns the answer', async () => {
		const f = fakeFetch(
			json({ preview_id: 'p1', summary: 'Submitting app' }),
			json({ id: 's1', status: 'verifying', review_url: 'https://logbook.example/r/tok' })
		);
		expect(await previewOnAgent(f.fn, 'g1', req)).toEqual({
			preview_id: 'p1',
			summary: 'Submitting app'
		});
		const res = await confirmOnAgent(f.fn, 'g2', 'p1', req);
		expect(res.review_url).toBe('https://logbook.example/r/tok');
		expect(f.calls.map((c) => c.url)).toEqual([
			`${AGENT_ORIGIN}/local/v1/submissions/preview`,
			`${AGENT_ORIGIN}/local/v1/submissions/confirm`
		]);
		const headers = f.calls[1].init?.headers as Record<string, string>;
		expect(headers['X-Logbook-Grant']).toBe('g2');
		expect(JSON.parse(f.calls[1].init?.body as string)).toEqual({ ...req, preview_id: 'p1' });
	});
	it('passes the agent’s reason on', async () => {
		const f = fakeFetch(json({ error: 'not every device has sealed the range yet' }, 422));
		const err = await previewOnAgent(f.fn, 'g', req).catch((e: unknown) => e);
		expect(err).toBeInstanceOf(AgentError);
		expect(err).toMatchObject({
			status: 422,
			message: 'not every device has sealed the range yet'
		});
	});
	it('says when the agent can’t be reached', async () => {
		const f = fakeFetch(new TypeError('Failed to fetch'));
		const err = await confirmOnAgent(f.fn, 'g', 'p', req).catch((e: unknown) => e);
		expect(err).toMatchObject({ status: 0 });
	});
	it('says what an answer without a reason was', async () => {
		const f = fakeFetch(new Response('oops', { status: 500 }));
		const err = await previewOnAgent(f.fn, 'g', req).catch((e: unknown) => e);
		expect(err).toMatchObject({ status: 500, message: 'The Logbook agent answered 500.' });
	});
});

// The web deploys before agent v0.3.0 is released, and until then the
// install command installs v0.2.0 again (docs/deploy.md, step 6).
describe('the panel’s too-old state', () => {
	const panel = readFileSync(new URL('./SubmitPanel.svelte', import.meta.url), 'utf8');
	// What the user reads in that state: its markup, without comments, on one line.
	const old = panel
		.slice(
			panel.indexOf("{:else if agent.kind === 'old'}"),
			panel.indexOf("{:else if agent.kind === 'unreachable'}")
		)
		.replace(/<!--[\s\S]*?-->/g, '')
		.replace(/\s+/g, ' ');

	it('says which agent it needs and where to check', () => {
		expect(MIN_AGENT_VERSION).toBe('v0.3.0');
		expect(old).toContain('needs agent {MIN_AGENT_VERSION} or later');
		expect(old).toContain('logbook status');
		expect(old).toContain('Use the command above instead.');
	});

	it('doesn’t say reinstalling updates the agent', () => {
		expect(old).not.toMatch(/install|update/i);
	});
});
