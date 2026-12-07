import { describe, expect, it } from 'vitest';
import type { Range } from '#lib/types.ts';
import { parseRange, rangeSearch } from './range.ts';

describe('rangeSearch', () => {
	it.each<[Range, string]>([
		['all', ''],
		['7d', '?range=7d'],
		['30d', '?range=30d'],
		['year', '?range=year']
	])('%s is %j', (range, want) => {
		expect(rangeSearch(range)).toBe(want);
	});

	// Choosing a range navigates to its query string, and the load parses it
	// back: each range must come back as itself (Last 7 days once came back
	// as All Time).
	it.each<Range>(['all', '7d', '30d', 'year'])('%s survives the round trip', (range) => {
		const url = new URL(`https://logbook.example/${rangeSearch(range)}`);
		expect(parseRange(url.searchParams.get('range'))).toBe(range);
	});
});

describe('parseRange', () => {
	it.each<[string | null, Range]>([
		[null, 'all'],
		['', 'all'],
		['all', 'all'],
		['7d', '7d'],
		['30d', '30d'],
		['year', 'year'],
		['90d', 'all'],
		['YEAR', 'all']
	])('%j is %s', (value, want) => {
		expect(parseRange(value)).toBe(want);
	});
});
