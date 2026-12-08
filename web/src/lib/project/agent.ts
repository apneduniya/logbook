// The Logbook agent on this computer, as the project page's "Submit these
// hours" panel reaches it (docs/agent/submit.md, "From the website"):
// whether this browser can reach it, whether it takes submissions from the
// website, and the two steps. Each step carries a grant the page got from
// the server; the agent redeems it with its own API key before it runs.
// The key and the evidence stay on the computer: the page gets only the
// summary of what an upload holds, and the server's answer to it. `fetch`
// is passed in so the logic is tested without a browser.

/**
 * The agent's default loopback address (docs/agent/core.md). The build's CSP
 * allows only this one; an agent on another port gets the command only.
 * Requests need no `targetAddressSpace`: a literal 127.0.0.1 is known to be
 * loopback before connecting, and isn't mixed content in Chromium or Firefox.
 */
export const AGENT_ORIGIN = 'http://127.0.0.1:47231';

/** In the agent's status capabilities when it takes submissions from the website. */
export const BROWSER_SUBMIT = 'browser_submit';

/** The first agent release that takes submissions from the website. */
export const MIN_AGENT_VERSION = 'v0.3.0';

/** Long enough for the user to answer the browser's local network prompt. */
const CHECK_TIMEOUT_MS = 60_000;

type Fetch = typeof fetch;

/** What `logbook submit` takes: a project, its UTC days and a program's slug ('' for none). */
export interface SubmitRequest {
	project: string;
	from: string;
	to: string;
	program: string;
}

/** The agent's preview: what the upload holds and reveals, as `logbook submit` prints it. */
export interface AgentPreview {
	preview_id: string;
	summary: string;
}

/** The server's answer to the upload, through the agent. */
export interface AgentResult {
	id: string;
	status: string;
	/** A credential: the page copies it and never prints it. */
	review_url?: string;
	/** What each other device with minutes in the range runs to add its part. */
	add_command?: string;
}

/** What the page knows about the agent on this computer. */
export type AgentState =
	| { kind: 'unchecked' }
	| { kind: 'checking' }
	| { kind: 'ready'; version: string }
	/**
	 * It answers but doesn't take submissions from this site: older than
	 * v0.3.0, not signed in, or paired with another server.
	 */
	| { kind: 'old' }
	/** Nothing answered, or the browser blocked the request without saying so. */
	| { kind: 'unreachable' }
	/** The browser says this site may not reach apps on this computer. */
	| { kind: 'blocked' }
	/** Safari and every iOS browser treat http://127.0.0.1 as mixed content on an https page. */
	| { kind: 'unsupported' };

/**
 * Whether this browser can reach the loopback agent from an https page at
 * all. WebKit blocks it (WebKit bug 171934); Chromium and Firefox allow it,
 * behind their local network permission.
 */
export function canReachAgent(userAgent: string): boolean {
	return !/AppleWebKit/i.test(userAgent) || /(Chrome|Chromium)\//i.test(userAgent);
}

/**
 * The browser's local network permission for this site, or null when it
 * doesn't say. Chromium calls it 'loopback-network' (first
 * 'local-network-access'); other browsers may not know either name.
 */
export async function loopbackPermission(
	permissions: Permissions | undefined = globalThis.navigator?.permissions
): Promise<PermissionState | null> {
	if (!permissions) return null;
	for (const name of ['loopback-network', 'local-network-access']) {
		try {
			const status = await permissions.query({ name } as unknown as PermissionDescriptor);
			return status.state;
		} catch {
			// Not a permission this browser knows; try the next name.
		}
	}
	return null;
}

/**
 * Asks the agent's status whether it takes submissions from this site.
 * `permission` reads the local network permission, before the check and
 * again after a failure, which the browser's prompt may have caused.
 */
export async function checkAgent(
	fetchFn: Fetch,
	permission: () => Promise<PermissionState | null>
): Promise<AgentState> {
	if ((await permission()) === 'denied') return { kind: 'blocked' };
	const url = `${AGENT_ORIGIN}/local/v1/status`;
	try {
		const res = await fetchFn(url, {
			cache: 'no-store',
			signal: AbortSignal.timeout(CHECK_TIMEOUT_MS)
		});
		const body: unknown = await res.json().catch(() => null);
		if (res.ok && hasCapability(body)) {
			return { kind: 'ready', version: versionOf(body) };
		}
		return { kind: 'old' };
	} catch {
		// Either nothing answered, or an agent answered without allowing this
		// site (one older than v0.3.0, or paired with another server), which
		// fails the same way. A no-cors request gets an opaque answer from any
		// server that answers, so it tells them apart.
		if ((await permission()) === 'denied') return { kind: 'blocked' };
		try {
			await fetchFn(url, {
				mode: 'no-cors',
				cache: 'no-store',
				signal: AbortSignal.timeout(CHECK_TIMEOUT_MS)
			});
			return { kind: 'old' };
		} catch {
			return { kind: 'unreachable' };
		}
	}
}

function hasCapability(body: unknown): boolean {
	if (!body || typeof body !== 'object' || !('capabilities' in body)) return false;
	const caps = body.capabilities;
	return Array.isArray(caps) && caps.includes(BROWSER_SUBMIT);
}

function versionOf(body: unknown): string {
	return body && typeof body === 'object' && 'version' in body && typeof body.version === 'string'
		? body.version
		: '';
}

/**
 * A message from the agent or the server ("the range is 120 days; submit at
 * most 92 days at a time") as a sentence for the page: a capital first
 * letter and a full stop.
 */
export function sentence(message: string): string {
	const s = message.trim();
	if (!s) return s;
	const first = s[0].toUpperCase() + s.slice(1);
	return /[.!?…]$/.test(first) ? first : `${first}.`;
}

/** A step the agent refused, or couldn't be reached for (status 0). */
export class AgentError extends Error {
	readonly status: number;

	constructor(status: number, message: string) {
		super(message);
		this.name = 'AgentError';
		this.status = status;
	}
}

async function post<T>(fetchFn: Fetch, path: string, grant: string, body: unknown): Promise<T> {
	let res: Response;
	try {
		res = await fetchFn(`${AGENT_ORIGIN}${path}`, {
			method: 'POST',
			headers: { 'Content-Type': 'application/json', 'X-Logbook-Grant': grant },
			body: JSON.stringify(body),
			cache: 'no-store'
		});
	} catch {
		throw new AgentError(
			0,
			'Couldn’t reach the Logbook agent on this computer. Check it’s running, then try again.'
		);
	}
	const data: unknown = await res.json().catch(() => null);
	if (res.ok) return data as T;
	const message =
		data && typeof data === 'object' && 'error' in data && typeof data.error === 'string'
			? data.error
			: `The Logbook agent answered ${res.status}.`;
	throw new AgentError(res.status, message);
}

/** Asks the agent to build the part and say what it would upload. Nothing is sent. */
export function previewOnAgent(
	fetchFn: Fetch,
	grant: string,
	req: SubmitRequest
): Promise<AgentPreview> {
	return post(fetchFn, '/local/v1/submissions/preview', grant, req);
}

/** Asks the agent to upload exactly what preview `previewId` showed. */
export function confirmOnAgent(
	fetchFn: Fetch,
	grant: string,
	previewId: string,
	req: SubmitRequest
): Promise<AgentResult> {
	return post(fetchFn, '/local/v1/submissions/confirm', grant, { ...req, preview_id: previewId });
}
