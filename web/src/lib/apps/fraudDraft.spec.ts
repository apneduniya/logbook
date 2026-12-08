import { describe, expect, it } from 'vitest';
import { DraftSource, draftOf, invalidSlackIDs, parseSlackIDs } from './fraudDraft.ts';
import type { FraudApplication } from '#lib/types.ts';

const pending: FraudApplication = {
	id: 'f1',
	app_id: 'a1',
	app_name: 'Stardance',
	app_slug: 'stardance',
	organization: 'Fraud Squad',
	purpose: 'Checking hours',
	slack_ids: ['U0123456789', 'U0987654321'],
	status: 'pending',
	decision_note: '',
	created_at: '2026-12-01T00:00:00Z'
};

describe('DraftSource', () => {
	it('fills the form once, then keeps what was typed across reloads of the same application', () => {
		const source = new DraftSource();
		expect(source.next(null)).toEqual({ organization: '', purpose: '', slackIDs: '' });
		// The page reloads after a reviewer is added: still no application.
		expect(source.next(null)).toBeNull();

		expect(source.next(pending)).toEqual(draftOf(pending));
		// The same application again, as a new object: keep the form.
		expect(source.next({ ...pending })).toBeNull();
	});

	it('refills the form when the application is decided or replaced', () => {
		const source = new DraftSource();
		source.next(pending);
		const approved: FraudApplication = { ...pending, status: 'approved', decision_note: 'ok' };
		expect(source.next(approved)).toEqual(draftOf(approved));
		const next: FraudApplication = { ...pending, id: 'f2', organization: 'HQ' };
		expect(source.next(next)?.organization).toBe('HQ');
	});
});

describe('draftOf', () => {
	it('puts one Slack ID on each line', () => {
		expect(draftOf(pending).slackIDs).toBe('U0123456789\nU0987654321');
	});
});

describe('Slack IDs', () => {
	it('splits, upper-cases and dedupes what was typed', () => {
		expect(parseSlackIDs(' u0123456789,U0123456789\n\nU0987654321 ')).toEqual([
			'U0123456789',
			'U0987654321'
		]);
	});

	it('flags what is not a Slack member ID', () => {
		expect(invalidSlackIDs(['U0123456789', 'W0123456789', 'U12', 'hello'])).toEqual([
			'W0123456789',
			'U12',
			'hello'
		]);
	});
});
