// Answers the home reuses for a few minutes: summaries of past dates and
// the project list. Live updates reload the home about once a minute while
// someone codes, and past dates only change through late uploads or a
// Hackatime import, so a reload asks again only for what includes today.

export class PastCache {
	readonly #ttl: number;
	readonly #now: () => number;
	readonly #entries = new Map<string, { at: number; value: Promise<unknown> }>();

	/**
	 * @param ttl how long an answer is reused, in ms
	 * @param now the clock, for tests
	 */
	constructor(ttl: number, now: () => number = Date.now) {
		this.#ttl = ttl;
		this.#now = now;
	}

	/**
	 * The answer fetch gave for key in the last ttl ms, or a new fetch. Calls
	 * that overlap share one request. A failed fetch is forgotten, so the
	 * next call asks again.
	 */
	get<T>(key: string, fetch: () => Promise<T>): Promise<T> {
		const now = this.#now();
		for (const [k, entry] of this.#entries) {
			if (now - entry.at >= this.#ttl) this.#entries.delete(k);
		}
		const hit = this.#entries.get(key);
		if (hit) return hit.value as Promise<T>;
		const value = fetch();
		this.#entries.set(key, { at: now, value });
		void value.catch(() => {
			if (this.#entries.get(key)?.value === value) this.#entries.delete(key);
		});
		return value;
	}

	/** Forgets everything (sign-out). */
	clear(): void {
		this.#entries.clear();
	}
}
