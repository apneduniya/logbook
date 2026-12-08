// The maker Admin panel's words (docs/web.md, "/apps/review"; ADR 0024):
// how a report reads, how an account is named, and what each action asks
// before it acts. Pure, so it is unit-tested; the page makes the calls.

import { dateRange } from '#lib/format.ts';
import type { IntegrityReport, OAuthAppReview } from '#lib/types.ts';

/** A report's finding in plain words, without the detector's details. */
export function findingSummary(r: Pick<IntegrityReport, 'finding' | 'mismatch_minutes'>): string {
	if (r.finding === 'minute_mismatch') {
		const n = r.mismatch_minutes;
		return `${n.toLocaleString('en-US')} counted ${n === 1 ? 'minute' : 'minutes'} came out differently when the server replayed the device’s signed log`;
	}
	return 'The evidence sent didn’t match the device’s signed records';
}

const SUBMISSION_STATUS: Record<IntegrityReport['submission_status'], string> = {
	ready: 'ready for review',
	failed: 'failed its check',
	verifying: 'being checked again after a new part',
	withdrawn: 'withdrawn by the submitter'
};

/** A report's submission in one line: its days, program and status now. */
export function reportSubmission(
	r: Pick<IntegrityReport, 'from' | 'to' | 'program' | 'submission_status'>
): string {
	return [
		`${dateRange(r.from, r.to)}, UTC days`,
		r.program ? `sent to ${r.program}` : 'sent to no program',
		SUBMISSION_STATUS[r.submission_status]
	].join(' · ');
}

/** An account as the panel names it: "orpheus", or "orpheus · U0123ABCD45". */
export function accountName(a: { username: string; slack_id: string }): string {
	return a.slack_id ? `${a.username} · ${a.slack_id}` : a.username;
}

/** What a ban asks before it acts: it names the account and what can't be undone. */
export function banAsk(account: string): string {
	return `Ban ${account}? Their API keys and the access they gave apps (grants, tokens and unused sign-in codes) are revoked for good; an unban doesn’t restore them.`;
}

/** What an unban asks before it acts. */
export function unbanAsk(account: string): string {
	return `Unban ${account}? They can use Logbook again, but must make new API keys and allow their apps again.`;
}

/**
 * What a decision on an app says when the app changed after the panel
 * loaded it (409): the page has reloaded, so the row shows what it says now.
 */
export const APP_CHANGED =
	'The owner changed this app after the panel loaded it. Its details above are up to date now: review them again.';

/**
 * What a pending app a maker admin rejected before says: when, why, and
 * that it stays stopped until it is verified.
 */
export function rejectedBefore(day: string, note: string): string {
	return `Rejected ${day}${note ? `: ${note}` : ''}. Nobody can sign in with it until it is verified.`;
}

/** What verifying or rejecting an app asks before it acts. */
export function appAsk(name: string, status: 'verified' | 'rejected'): string {
	return status === 'verified'
		? `Verify ${name}? It can then ask people for read access, and take submissions if it is public.`
		: `Reject ${name}? Every grant and token it holds is revoked, and nobody can sign in with it until a maker admin verifies it.`;
}

/** Whether a verified app has Fraud Squad access that a maker admin can end. */
export function hasFraudAccess(a: Pick<OAuthAppReview, 'scopes'>): boolean {
	return a.scopes.includes('fraud_review');
}

/** What revoking an app's verification asks before it acts. */
export function revokeVerificationAsk(name: string): string {
	return `Revoke ${name}’s verification? Every grant, code and token it holds stops working, its client credentials and Fraud Squad access included, until it is verified again.`;
}

/** What ending an app's Fraud Squad access asks before it acts. */
export function revokeFraudAsk(name: string, people: number): string {
	const who = `${people.toLocaleString('en-US')} ${people === 1 ? 'person' : 'people'}`;
	return `End ${name}’s Fraud Squad access? Its tokens with investigation access stop working for the ${who} on its roster. The app keeps its verification and its users’ other access.`;
}

/** What deciding a Fraud Squad application asks before it acts. */
export function fraudAsk(
	organization: string,
	people: number,
	status: 'approved' | 'rejected'
): string {
	return status === 'approved'
		? `Approve ${organization}? ${people.toLocaleString('en-US')} ${people === 1 ? 'person' : 'people'} can then read investigation data through this app, each after consenting.`
		: `Reject ${organization}’s application?`;
}
