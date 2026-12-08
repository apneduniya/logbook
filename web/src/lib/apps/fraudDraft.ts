// The Fraud Squad application form on an app's page (FraudApplicationPanel):
// which application it was filled from, and the Slack IDs typed into it.

import type { FraudApplication } from '#lib/types.ts';

/** The fields of the form. */
export interface FraudDraft {
	organization: string;
	purpose: string;
	/** One Slack ID per line. */
	slackIDs: string;
}

/** The form filled from an application, or empty for none. */
export function draftOf(a: FraudApplication | null): FraudDraft {
	return {
		organization: a?.organization ?? '',
		purpose: a?.purpose ?? '',
		slackIDs: a?.slack_ids.join('\n') ?? ''
	};
}

/**
 * Remembers which application the form was last filled from. The app page
 * loads the application again whenever it reloads (adding a reviewer,
 * saving the app), each time as a new object: refilling the form then would
 * wipe what the owner is typing. next(a) is the draft to fill the form with
 * when a is a different application, or the same one with a new status (it
 * was decided), and null when the form should be left as it is.
 */
export class DraftSource {
	#key: string | undefined;

	next(a: FraudApplication | null): FraudDraft | null {
		const key = a ? `${a.id}:${a.status}` : '';
		if (key === this.#key) return null;
		this.#key = key;
		return draftOf(a);
	}
}

/** The distinct Slack IDs in text, split on spaces, commas and lines, in upper case. */
export function parseSlackIDs(text: string): string[] {
	return [
		...new Set(
			text
				.split(/[\s,]+/)
				.map((id) => id.trim().toUpperCase())
				.filter(Boolean)
		)
	];
}

/** The ids that aren't Slack member IDs: U and 8 to 12 letters or digits. */
export function invalidSlackIDs(ids: string[]): string[] {
	return ids.filter((id) => !/^U[A-Z0-9]{8,12}$/.test(id));
}
