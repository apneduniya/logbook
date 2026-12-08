// The home's date range, which lives in the address bar: no ?range= is All
// Time, the default.

import type { Range } from '#lib/types.ts';

/** The range a ?range= value asks for; anything else is All Time. */
export function parseRange(value: string | null): Range {
	return value === '7d' || value === '30d' || value === 'year' ? value : 'all';
}

/** The query string that asks for a range: "" for All Time, else "?range=7d". */
export function rangeSearch(range: Range): '' | `?range=${Exclude<Range, 'all'>}` {
	return range === 'all' ? '' : `?range=${range}`;
}
