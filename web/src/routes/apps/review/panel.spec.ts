import { describe, expect, it } from 'vitest';
import { accountName, appAsk, banAsk, findingSummary, fraudAsk, unbanAsk } from './panel.ts';

describe('findingSummary', () => {
	it('counts the minutes that differ', () => {
		expect(findingSummary({ finding: 'minute_mismatch', mismatch_minutes: 1 })).toMatch(
			/^1 counted minute came out differently/
		);
		expect(findingSummary({ finding: 'minute_mismatch', mismatch_minutes: 1200 })).toMatch(
			/^1,200 counted minutes came out differently/
		);
	});

	it('says a part didn’t match its signed records', () => {
		expect(findingSummary({ finding: 'signed_evidence_mismatch', mismatch_minutes: 0 })).toBe(
			'The evidence sent didn’t match the device’s signed records'
		);
	});
});

describe('accountName', () => {
	it('adds the Slack ID only when the account linked one', () => {
		expect(accountName({ username: 'orpheus', slack_id: 'U0123ABCD45' })).toBe(
			'orpheus · U0123ABCD45'
		);
		expect(accountName({ username: 'orpheus', slack_id: '' })).toBe('orpheus');
	});
});

describe('confirmations', () => {
	it('names the account a ban is for and says it can’t be undone', () => {
		const ask = banAsk('orpheus');
		expect(ask).toMatch(/^Ban orpheus\?/);
		expect(ask).toMatch(/revoked for good/);
		expect(ask).toMatch(/an unban doesn’t restore them/);
	});

	it('says an unban leaves the revoked credentials revoked', () => {
		expect(unbanAsk('orpheus')).toMatch(/^Unban orpheus\? .*new API keys/);
	});

	it('says what verifying and rejecting an app do', () => {
		expect(appAsk('Stardance', 'verified')).toMatch(/^Verify Stardance\? It can then ask/);
		expect(appAsk('Stardance', 'rejected')).toMatch(/^Reject Stardance\? Every grant and token/);
	});

	it('counts the people a Fraud Squad approval lets in', () => {
		expect(fraudAsk('Fraud Squad', 1, 'approved')).toMatch(/1 person can then read/);
		expect(fraudAsk('Fraud Squad', 3, 'approved')).toMatch(/3 people can then read/);
		expect(fraudAsk('Fraud Squad', 3, 'rejected')).toBe('Reject Fraud Squad’s application?');
	});
});
