<!--
  The maker Admin panel (docs/web.md "/apps/review", ADR 0024): integrity
  reports, bans, OAuth app verification, verified apps (whose verification
  or Fraud Squad access can be revoked) and Fraud Squad applications. Every
  action asks once inline before it acts (ConfirmButton), and a ban, a
  dismissal and a revocation ask for their reason the same way
  (ReasonConfirm); a failure shows by the action that made it. While one
  action of a row asks, the row's other actions step aside.
-->
<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { app } from '#lib/app.svelte.ts';
	import { ApiError } from '#lib/api.ts';
	import { accountQuery, mismatchRows, type AccountKind } from '#lib/review.ts';
	import ConfirmButton from '#lib/components/ConfirmButton.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import ReasonConfirm from '#lib/components/ReasonConfirm.svelte';
	import Segmented from '#lib/components/Segmented.svelte';
	import type { BanTarget, OAuthAppReview } from '#lib/types.ts';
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
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	let notes = $state<Record<string, string>>({});
	/** The action that is asking, as "<kind>:<id>"; the rest of its row steps aside. */
	let asking = $state<string | null>(null);
	let manualKind = $state<AccountKind>('username');
	let manualAccount = $state('');

	const KINDS: { value: AccountKind; label: string }[] = [
		{ value: 'username', label: 'Username' },
		{ value: 'slack_id', label: 'Slack ID' }
	];
	const REASON_HINT = 'Shown to the account holder on their restriction notice.';
	const OWNER_HINT = 'Shown to the app’s owner.';

	function opened(key: string) {
		return (open: boolean) => {
			asking = open ? key : asking === key ? null : asking;
		};
	}

	function shown(key: string, row: string): boolean {
		return asking === null || asking === key || !asking.endsWith(`:${row}`);
	}

	async function ban(target: BanTarget, reason: string) {
		await app.api.banUser(target, reason);
		await invalidateAll();
	}

	async function banManual({ reason }: { reason: string }) {
		const q = accountQuery(manualKind, manualAccount);
		if (q.error !== null) throw new ApiError(400, q.error);
		await ban(q.query, reason);
		manualAccount = '';
	}

	async function dismiss(id: string, note: string) {
		await app.api.dismissIntegrityReport(id, note);
		await invalidateAll();
	}

	async function unban(username: string) {
		await app.api.unbanUser({ username });
		await invalidateAll();
	}

	async function decideApp(item: OAuthAppReview, status: 'verified' | 'rejected') {
		try {
			await app.api.decideOAuthApp(item.id, status, notes[item.id] ?? '', item.version);
		} catch (err) {
			// The owner changed what this row showed: show what it says now.
			if (err instanceof ApiError && err.status === 409) {
				await invalidateAll();
				throw new ApiError(409, APP_CHANGED);
			}
			throw err;
		}
		await invalidateAll();
	}

	async function decideFraud(id: string, status: 'approved' | 'rejected') {
		await app.api.decideFraudApplication(id, status, notes[id] ?? '');
		await invalidateAll();
	}

	async function revokeVerification(id: string, note: string) {
		await app.api.revokeOAuthAppVerification(id, note);
		await invalidateAll();
	}

	async function revokeFraud(id: string, note: string) {
		await app.api.revokeFraudAccess(id, note);
		await invalidateAll();
	}

	const day = (instant: string) => new Date(instant).toLocaleDateString();
</script>

<svelte:head><title>Admin panel · Logbook</title></svelte:head>

<div class="head">
	<a class="link lbl" href={resolve('/apps')}>← Apps</a>
	<h1 class="px">Admin panel</h1>
	<p class="hint">
		Review account integrity reports, manage bans, verify OAuth apps or take a verification back,
		and decide Fraud Squad access.
	</p>
</div>

<div class="stack">
	<Panel title="Integrity inbox" meta={String(data.integrityReports.length)} padded={false}>
		{#if data.integrityReports.length === 0}
			<p class="empty hint">No server replay mismatches are waiting for review.</p>
		{:else}
			<ul class="items">
				{#each data.integrityReports as item (item.id)}
					{@const rows = mismatchRows(item.mismatches)}
					<li class="item">
						<div class="itemhead">
							<div>
								<h2>{item.username} · {item.project}</h2>
								<p class="lbl">
									{item.slack_id ? `Slack ID ${item.slack_id}` : 'No Slack ID linked'}
								</p>
							</div>
							<time class="lbl" datetime={item.created_at}>{day(item.created_at)}</time>
						</div>
						<p>{findingSummary(item)}.</p>
						<div class="evidence">
							<p class="hint">{reportSubmission(item)}</p>
							{#if item.failure}
								<p><span class="lbl">The check said</span> {item.failure}</p>
							{/if}
							{#if rows.length}
								<table class="minutes">
									<caption class="hint">
										{rows.length < item.mismatch_minutes
											? `The newest ${rows.length} of the minutes that differ`
											: 'The minutes that differ'}
									</caption>
									<thead class="lbl">
										<tr>
											<th scope="col">Minute (UTC)</th>
											<th scope="col">Device said</th>
											<th scope="col">Server got</th>
										</tr>
									</thead>
									<tbody>
										{#each rows as m, i (i)}
											<tr>
												<td class="mono">{m.when}</td>
												<td class="mono">{m.device}</td>
												<td class="mono">{m.server}</td>
											</tr>
										{/each}
									</tbody>
								</table>
							{/if}
							{#if item.review_url}
								<a
									class="link"
									href={item.review_url}
									target="_blank"
									rel="external noopener noreferrer"
								>
									Open the review, as program reviewers see it →
								</a>
							{:else}
								<p class="hint">Withdrawn by the submitter: there is no review to open.</p>
							{/if}
						</div>
						<p class="hint">
							A review flag, not a finding of misconduct: honest devices can disagree with the
							server too. Ban only when the evidence shows a modified client.
						</p>
						<div class="actions">
							{#if shown(`ban:${item.id}`, item.id)}
								<ReasonConfirm
									label="Ban account"
									ask={banAsk(item.username)}
									confirm="Ban"
									reasonHint={REASON_HINT}
									run={({ reason }: { reason: string }) => ban({ report_id: item.id }, reason)}
									onopenchange={opened(`ban:${item.id}`)}
								/>
							{/if}
							{#if shown(`dismiss:${item.id}`, item.id)}
								<ReasonConfirm
									label="Dismiss"
									ask="Dismiss this report? The account stays as it is."
									confirm="Dismiss"
									reasonHint="Why no action is needed. Kept in the audit log."
									run={({ reason }: { reason: string }) => dismiss(item.id, reason)}
									onopenchange={opened(`dismiss:${item.id}`)}
								/>
							{/if}
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	</Panel>

	<Panel title="Ban an account" meta="by username or Slack ID" padded>
		<p class="hint">
			A ban restricts the account’s session and revokes its API keys and the access it gave apps
			(grants, tokens and unused sign-in codes) for good, which stops its agent and those apps. Apps
			it owns keep working. Unbanning lifts the ban but doesn’t restore what it revoked.
		</p>
		<div class="manual">
			<Segmented
				options={KINDS}
				value={manualKind}
				label="Name the account by"
				onchange={(v: AccountKind) => (manualKind = v)}
			/>
			<label class="grid gap-1.5">
				<span class="lbl">
					{manualKind === 'username' ? 'Logbook username' : 'Slack member ID'}
				</span>
				<input
					class="field"
					bind:value={manualAccount}
					autocomplete="off"
					autocapitalize="off"
					spellcheck="false"
					placeholder={manualKind === 'username' ? 'orpheus' : 'U0123ABCD45'}
				/>
			</label>
			<ReasonConfirm
				label="Ban account"
				ask={banAsk(manualAccount.trim() || 'this account')}
				confirm="Ban"
				reasonHint={REASON_HINT}
				run={banManual}
			/>
		</div>
	</Panel>

	<Panel title="Active bans" meta={String(data.bannedAccounts.length)} padded={false}>
		{#if data.bannedAccounts.length === 0}
			<p class="empty hint">No Logbook accounts are banned.</p>
		{:else}
			<ul class="items">
				{#each data.bannedAccounts as account (account.id)}
					<li class="item ban-row">
						<div>
							<h2>{accountName(account)}</h2>
							<p class="hint">{account.ban_reason}</p>
							{#if account.banned_at}
								<p class="lbl">
									Banned <time datetime={account.banned_at}>{day(account.banned_at)}</time>
								</p>
							{/if}
						</div>
						<ConfirmButton
							label="Unban"
							ask={unbanAsk(account.username)}
							confirm="Unban"
							name={`Unban ${account.username}`}
							run={() => unban(account.username)}
						/>
					</li>
				{/each}
			</ul>
		{/if}
	</Panel>

	<Panel title="OAuth app verification" meta={String(data.apps.length)} padded={false}>
		{#if data.apps.length === 0}
			<p class="empty hint">No OAuth apps are waiting for verification.</p>
		{:else}
			<ul class="items">
				{#each data.apps as item (item.id)}
					<li class="item">
						<div class="itemhead">
							<div>
								<h2>{item.name}</h2>
								<p class="lbl">{item.slug} · owned by {item.owner_username} ({item.owner_email})</p>
							</div>
							<time class="lbl" datetime={item.created_at}>{day(item.created_at)}</time>
						</div>
						{#if item.rejected_at}
							<p>{rejectedBefore(day(item.rejected_at), item.verification_note)}</p>
						{/if}
						<p class="hint">Requested scopes: {item.scopes.join(', ')}</p>
						<p class="hint">Homepage: {item.homepage_url || 'none'}</p>
						<div class="uris">
							<span class="lbl">Redirect URIs</span>
							{#each item.redirect_uris as uri (uri)}<code>{uri}</code>{/each}
						</div>
						<label class="mt-4 grid gap-1.5">
							<span class="lbl">Reviewer note</span>
							<textarea class="field" rows="2" maxlength="1000" bind:value={notes[item.id]}
							></textarea>
						</label>
						<div class="actions">
							{#if shown(`verify:${item.id}`, item.id)}
								<ConfirmButton
									label="Verify app"
									ask={appAsk(item.name, 'verified')}
									confirm="Verify"
									align="start"
									run={() => decideApp(item, 'verified')}
									onopenchange={opened(`verify:${item.id}`)}
								/>
							{/if}
							{#if shown(`reject:${item.id}`, item.id)}
								<ConfirmButton
									label="Reject"
									ask={appAsk(item.name, 'rejected')}
									confirm="Reject"
									align="start"
									name={`Reject ${item.name}`}
									run={() => decideApp(item, 'rejected')}
									onopenchange={opened(`reject:${item.id}`)}
								/>
							{/if}
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	</Panel>

	<Panel title="Verified apps" meta={String(data.verifiedApps.length)} padded={false}>
		{#if data.verifiedApps.length === 0}
			<p class="empty hint">No OAuth apps are verified.</p>
		{:else}
			<ul class="items">
				{#each data.verifiedApps as item (item.id)}
					<li class="item">
						<div>
							<h2>{item.name}</h2>
							<p class="lbl">{item.slug} · owned by {item.owner_username} ({item.owner_email})</p>
						</div>
						<p class="hint">Scopes: {item.scopes.join(', ')}</p>
						<p class="hint">Homepage: {item.homepage_url || 'none'}</p>
						<div class="uris">
							<span class="lbl">Redirect URIs</span>
							{#each item.redirect_uris as uri (uri)}<code>{uri}</code>{/each}
						</div>
						{#if item.fraud_slack_ids.length > 0}
							<div class="ids">
								<span class="lbl">Fraud Squad roster</span>
								{#each item.fraud_slack_ids as id (id)}<code>{id}</code>{/each}
							</div>
						{/if}
						<div class="actions">
							{#if shown(`unverify:${item.id}`, item.id)}
								<ReasonConfirm
									label="Revoke verification"
									ask={revokeVerificationAsk(item.name)}
									confirm="Revoke"
									reasonHint={OWNER_HINT}
									run={({ reason }: { reason: string }) => revokeVerification(item.id, reason)}
									onopenchange={opened(`unverify:${item.id}`)}
								/>
							{/if}
							{#if hasFraudAccess(item) && shown(`unfraud:${item.id}`, item.id)}
								<ReasonConfirm
									label="End Fraud Squad access"
									ask={revokeFraudAsk(item.name, item.fraud_slack_ids.length)}
									confirm="End access"
									reasonHint={OWNER_HINT}
									run={({ reason }: { reason: string }) => revokeFraud(item.id, reason)}
									onopenchange={opened(`unfraud:${item.id}`)}
								/>
							{/if}
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	</Panel>

	<Panel
		title="Fraud Squad applications"
		meta={String(data.fraudApplications.length)}
		padded={false}
	>
		{#if data.fraudApplications.length === 0}
			<p class="empty hint">No Fraud Squad applications are waiting for review.</p>
		{:else}
			<ul class="items">
				{#each data.fraudApplications as item (item.id)}
					<li class="item">
						<div class="itemhead">
							<div>
								<h2>{item.organization} · {item.app_name}</h2>
								<p class="lbl">
									{item.app_slug} · submitted by {item.applicant_username} ({item.applicant_email})
								</p>
							</div>
							<time class="lbl" datetime={item.created_at}>{day(item.created_at)}</time>
						</div>
						<p class="purpose">{item.purpose}</p>
						<div class="ids">
							<span class="lbl">Slack IDs requested</span>
							{#each item.slack_ids as id (id)}<code>{id}</code>{/each}
						</div>
						<label class="mt-4 grid gap-1.5">
							<span class="lbl">Decision note</span>
							<textarea class="field" rows="2" maxlength="1000" bind:value={notes[item.id]}
							></textarea>
						</label>
						<div class="actions">
							{#if shown(`approve:${item.id}`, item.id)}
								<ConfirmButton
									label="Approve and enable access"
									ask={fraudAsk(item.organization, item.slack_ids.length, 'approved')}
									confirm="Approve"
									align="start"
									run={() => decideFraud(item.id, 'approved')}
									onopenchange={opened(`approve:${item.id}`)}
								/>
							{/if}
							{#if shown(`refuse:${item.id}`, item.id)}
								<ConfirmButton
									label="Reject"
									ask={fraudAsk(item.organization, item.slack_ids.length, 'rejected')}
									confirm="Reject"
									align="start"
									name={`Reject ${item.organization}’s application`}
									run={() => decideFraud(item.id, 'rejected')}
									onopenchange={opened(`refuse:${item.id}`)}
								/>
							{/if}
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	</Panel>
</div>

<style>
	.head {
		display: grid;
		gap: 8px;
		padding: 12px 0 20px;
	}
	h1 {
		font-weight: 400;
		font-size: var(--text-xl);
		letter-spacing: -0.01em;
	}
	h2 {
		font-size: var(--text-base);
		font-weight: 600;
	}
	.stack {
		display: grid;
		gap: 16px;
		max-width: 960px;
		padding-bottom: 32px;
	}
	.empty {
		padding: 20px 16px;
	}
	.items {
		list-style: none;
		padding: 0;
		margin: 0;
	}
	.item {
		display: grid;
		gap: 10px;
		padding: 18px;
		border-bottom: 1px solid var(--color-rule);
	}
	.itemhead {
		display: flex;
		justify-content: space-between;
		gap: 18px;
		align-items: start;
	}
	.uris,
	.ids {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px;
	}
	.uris code,
	.ids code {
		overflow-wrap: anywhere;
		padding: 3px 7px;
		border: 1px solid var(--color-rule);
	}
	.purpose {
		white-space: pre-wrap;
	}
	.evidence {
		display: grid;
		gap: 8px;
		justify-items: start;
	}
	.minutes {
		border-collapse: collapse;
		text-align: left;
	}
	.minutes caption {
		text-align: left;
		padding-bottom: 4px;
	}
	.minutes th,
	.minutes td {
		padding: 4px 14px 4px 0;
		border-bottom: 1px solid var(--color-rule);
		overflow-wrap: anywhere;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: start;
		gap: 10px;
	}
	/* An action asking for its reason takes the row's width. */
	.actions > :global(form) {
		flex: 1 1 100%;
	}
	.manual {
		display: grid;
		gap: 12px;
		justify-items: start;
		margin-top: 16px;
	}
	.manual label {
		width: min(100%, 360px);
	}
	.ban-row {
		grid-template-columns: minmax(0, 1fr) auto;
		align-items: center;
	}
	@media (max-width: 640px) {
		.itemhead,
		.ban-row {
			display: grid;
		}
	}
</style>
