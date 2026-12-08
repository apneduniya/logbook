import { describe, expect, it } from 'vitest';
import {
	accountName,
	APP_CHANGED,
	appAsk,
	banAsk,
	findingSummary,
	fraudAsk,
	hasFraudAccess,
	rejectedBefore,
	reportSubmission,
	revokeFraudAsk,
	revokeVerificationAsk,
	unbanAsk
} from './panel.ts';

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

describe('reportSubmission', () => {
	it('says the days, the program and what became of the submission', () => {
		const line = reportSubmission({
			from: '2026-11-18',
			to: '2026-11-20',
			program: 'Terra',
			submission_status: 'failed'
		});
		expect(line).toMatch(/, UTC days · sent to Terra · failed its check$/);
		expect(
			reportSubmission({
				from: '2026-11-18',
				to: '2026-11-18',
				program: '',
				submission_status: 'withdrawn'
			})
		).toMatch(/sent to no program · withdrawn by the submitter$/);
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

	it('says when and why a pending app was rejected before', () => {
		expect(rejectedBefore('12/8/2026', 'Impersonates Stardance')).toBe(
			'Rejected 12/8/2026: Impersonates Stardance. Nobody can sign in with it until it is verified.'
		);
		expect(rejectedBefore('12/8/2026', '')).toBe(
			'Rejected 12/8/2026. Nobody can sign in with it until it is verified.'
		);
	});

	it('sends the maker admin back to an app that changed under them', () => {
		expect(APP_CHANGED).toMatch(/changed this app after the panel loaded it/);
		expect(APP_CHANGED).toMatch(/review them again\.$/);
	});

	it('counts the people a Fraud Squad approval lets in', () => {
		expect(fraudAsk('Fraud Squad', 1, 'approved')).toMatch(/1 person can then read/);
		expect(fraudAsk('Fraud Squad', 3, 'approved')).toMatch(/3 people can then read/);
		expect(fraudAsk('Fraud Squad', 3, 'rejected')).toBe('Reject Fraud Squad’s application?');
	});

	it('says revoking a verification ends everything issued through the app', () => {
		const ask = revokeVerificationAsk('Stardance');
		expect(ask).toMatch(/^Revoke Stardance’s verification\?/);
		expect(ask).toMatch(/client credentials and Fraud Squad access included/);
	});

	it('says ending Fraud Squad access leaves the app verified', () => {
		expect(revokeFraudAsk('Stardance', 1)).toMatch(
			/^End Stardance’s Fraud Squad access\? .* 1 person on/
		);
		expect(revokeFraudAsk('Stardance', 2)).toMatch(
			/2 people on its roster\. The app keeps its verification/
		);
	});
});

describe('hasFraudAccess', () => {
	it('is the fraud_review scope, which Fraud Squad approval adds', () => {
		expect(hasFraudAccess({ scopes: ['profile', 'read', 'fraud_review'] })).toBe(true);
		expect(hasFraudAccess({ scopes: ['profile', 'read'] })).toBe(false);
	});
});
