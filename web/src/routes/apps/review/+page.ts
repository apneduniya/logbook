import { error, redirect } from '@sveltejs/kit';
import { app } from '#lib/app.svelte.ts';
import { loadFailed } from '#lib/load.ts';
import type { PageLoad } from './$types';

export const load: PageLoad = async ({ parent }) => {
	await parent();
	if (!app.session) redirect(307, '/?next=%2Fapps%2Freview');
	if (!app.session.admin_panel_access) error(403, 'This account cannot access the admin panel.');
	try {
		const [apps, verifiedApps, fraudApplications, integrityReports, bannedAccounts] =
			await Promise.all([
				app.api.reviewOAuthApps(),
				app.api.verifiedOAuthApps(),
				app.api.reviewFraudApplications(),
				app.api.integrityReports(),
				app.api.bannedAccounts()
			]);
		return { apps, verifiedApps, fraudApplications, integrityReports, bannedAccounts };
	} catch (err) {
		loadFailed(err);
	}
};
