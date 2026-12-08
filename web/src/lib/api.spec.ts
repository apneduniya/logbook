import { afterEach, describe, expect, it, vi } from 'vitest';
import { Api } from './api.ts';

describe('a signed-in call refused with 403', () => {
	afterEach(() => {
		vi.unstubAllGlobals();
	});

	// A ban refuses every call of the account with 403 while its tab is
	// still open; the app then reads the session and shows the ban notice
	// (r2-integrity-ban-stale-tab).
	it('tells the app, which checks whether the account was banned', async () => {
		vi.stubGlobal(
			'fetch',
			vi.fn(() =>
				Promise.resolve(
					Response.json({ error: 'this Logbook account is restricted' }, { status: 403 })
				)
			)
		);
		const ended = vi.fn();
		const refused = vi.fn();
		const api = new Api('https://api.test', ended, refused);
		await expect(api.mySubmissions()).rejects.toMatchObject({ status: 403 });
		expect(refused).toHaveBeenCalledOnce();
		expect(ended).not.toHaveBeenCalled();
		// Calls that handle their own errors in place don't.
		await expect(api.mySubmissions(undefined, true)).rejects.toMatchObject({ status: 403 });
		expect(refused).toHaveBeenCalledOnce();
	});

	it('isn’t reported for the session check itself', async () => {
		vi.stubGlobal(
			'fetch',
			vi.fn(() => Promise.resolve(Response.json({ error: 'forbidden' }, { status: 403 })))
		);
		const refused = vi.fn();
		const api = new Api('https://api.test', vi.fn(), refused);
		await expect(api.session()).rejects.toMatchObject({ status: 403 });
		expect(refused).not.toHaveBeenCalled();
	});
});
