import { describe, expect, it } from 'vitest';
import { PastCache } from './cache.ts';

function setup() {
	let now = 0;
	const cache = new PastCache(1000, () => now);
	let calls = 0;
	const fetch = (v: string) => () => {
		calls++;
		return Promise.resolve(v);
	};
	return {
		cache,
		fetch,
		calls: () => calls,
		at: (t: number) => (now = t)
	};
}

describe('PastCache', () => {
	it('reuses an answer until it is ttl old', async () => {
		const c = setup();
		expect(await c.cache.get('a', c.fetch('one'))).toBe('one');
		c.at(999);
		expect(await c.cache.get('a', c.fetch('two'))).toBe('one');
		c.at(1000);
		expect(await c.cache.get('a', c.fetch('three'))).toBe('three');
		expect(c.calls()).toBe(2);
	});

	it('keeps keys apart', async () => {
		const c = setup();
		expect(await c.cache.get('a', c.fetch('a'))).toBe('a');
		expect(await c.cache.get('b', c.fetch('b'))).toBe('b');
		expect(c.calls()).toBe(2);
	});

	it('shares one request between overlapping calls', async () => {
		const c = setup();
		const [x, y] = await Promise.all([
			c.cache.get('a', c.fetch('one')),
			c.cache.get('a', c.fetch('two'))
		]);
		expect([x, y]).toEqual(['one', 'one']);
		expect(c.calls()).toBe(1);
	});

	it('forgets a failed fetch', async () => {
		const c = setup();
		await expect(c.cache.get('a', () => Promise.reject(new Error('offline')))).rejects.toThrow(
			'offline'
		);
		expect(await c.cache.get('a', c.fetch('back'))).toBe('back');
	});

	it('forgets everything on clear', async () => {
		const c = setup();
		await c.cache.get('a', c.fetch('one'));
		c.cache.clear();
		expect(await c.cache.get('a', c.fetch('two'))).toBe('two');
	});
});
