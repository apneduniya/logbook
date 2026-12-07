<script lang="ts">
	import { invalidateAll } from '$app/navigation';
	import { app } from '#lib/app.svelte.ts';
	import { ApiError } from '#lib/api.ts';
	import Panel from '#lib/components/Panel.svelte';
	import type { FraudApplication, OAuthAppReview } from '#lib/types.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	let busy = $state<string | null>(null);
	let errorMessage = $state<string | null>(null);
	let notes = $state<Record<string, string>>({});
	let reportSlackIDs = $state<Record<string, string>>({});
	let reportReviewerNotes = $state<Record<string, string>>({});
	let manualSlackID = $state('');
	let manualBanReason = $state('');

	function failure(err: unknown): string {
		return err instanceof ApiError
			? err.userMessage
			: 'That decision could not be saved. Try again.';
	}

	function findingSummary(item: (typeof data.integrityReports)[number]): string {
		if (item.finding === 'minute_mismatch')
			return `${item.mismatch_minutes} counted minute${item.mismatch_minutes === 1 ? '' : 's'} differed on server replay`;
		if (item.finding === 'signed_evidence_mismatch')
			return 'Signed activity evidence did not pass server verification';
		return 'Submitted totals did not match the server recount';
	}

	async function decideApp(item: OAuthAppReview, status: 'verified' | 'rejected') {
		busy = item.id;
		errorMessage = null;
		try {
			await app.api.decideOAuthApp(item.id, status, notes[item.id] ?? '');
			await invalidateAll();
		} catch (err) {
			errorMessage = failure(err);
		} finally {
			busy = null;
		}
	}

	async function decideFraud(item: FraudApplication, status: 'approved' | 'rejected') {
		busy = item.id;
		errorMessage = null;
		try {
			await app.api.decideFraudApplication(item.id, status, notes[item.id] ?? '');
			await invalidateAll();
		} catch (err) {
			errorMessage = failure(err);
		} finally {
			busy = null;
		}
	}

	async function banAccount(slackID: string, reason: string, reportID?: string) {
		busy = reportID ? `ban:${reportID}` : 'ban:manual';
		errorMessage = null;
		try {
			await app.api.banUser(slackID, reason, reportID);
			if (!reportID) {
				manualSlackID = '';
				manualBanReason = '';
			}
			await invalidateAll();
		} catch (err) {
			errorMessage = failure(err);
		} finally {
			busy = null;
		}
	}

	async function dismissReport(id: string) {
		busy = `dismiss:${id}`;
		errorMessage = null;
		try {
			await app.api.dismissIntegrityReport(id, reportReviewerNotes[id] ?? '');
			await invalidateAll();
		} catch (err) {
			errorMessage = failure(err);
		} finally {
			busy = null;
		}
	}

	async function unbanAccount(slackID: string) {
		busy = `unban:${slackID}`;
		errorMessage = null;
		try {
			await app.api.unbanUser(slackID);
			await invalidateAll();
		} catch (err) {
			errorMessage = failure(err);
		} finally {
			busy = null;
		}
	}
</script>

<svelte:head><title>Admin panel · Logbook</title></svelte:head>

<div class="head">
	<a class="link lbl" href="/apps">← Apps</a>
	<h1 class="px">Admin panel</h1>
	<p class="hint">
		Review account integrity reports, manage restrictions, verify OAuth apps, and decide Fraud Squad
		access.
	</p>
</div>

{#if errorMessage}<p class="hint err" role="alert">{errorMessage}</p>{/if}

<div class="stack">
	<Panel title="Integrity inbox" meta={String(data.integrityReports.length)} padded={false}>
		{#if data.integrityReports.length === 0}
			<p class="empty hint">No server replay mismatches are waiting for review.</p>
		{:else}
			<ul class="items">
				{#each data.integrityReports as item (item.id)}
					<li class="item">
						<div class="itemhead">
							<div>
								<h2>{item.username} · {item.project}</h2>
								<p class="lbl">Slack ID {item.slack_id || 'not linked'} · {findingSummary(item)}</p>
							</div>
							<time class="lbl" datetime={item.created_at}>
								{new Date(item.created_at).toLocaleDateString()}
							</time>
						</div>
						<p class="hint">
							This is a review flag, not a ban. Confirm the account and decide whether any action is
							warranted.
						</p>
						<div class="ban-fields">
							<label class="grid gap-1.5">
								<span class="lbl">Slack ID to restrict</span>
								<input
									class="field"
									value={reportSlackIDs[item.id] ?? item.slack_id}
									oninput={(event) => (reportSlackIDs[item.id] = event.currentTarget.value)}
									placeholder="U…"
								/>
							</label>
							<label class="grid gap-1.5">
								<span class="lbl">Reason shown to the account holder</span>
								<input
									class="field"
									maxlength="500"
									value={notes[`ban:${item.id}`] ?? ''}
									oninput={(event) => (notes[`ban:${item.id}`] = event.currentTarget.value)}
									placeholder="Reason for restricting this account"
								/>
							</label>
						</div>
						<label class="grid gap-1.5">
							<span class="lbl">Dismissal note</span>
							<textarea
								class="field"
								rows="2"
								maxlength="500"
								bind:value={reportReviewerNotes[item.id]}
								placeholder="Why this report needs no account action"></textarea>
						</label>
						<div class="actions">
							<button
								class="btn danger"
								disabled={busy !== null || !(notes[`ban:${item.id}`] ?? '').trim()}
								onclick={() =>
									banAccount(
										reportSlackIDs[item.id] ?? item.slack_id,
										notes[`ban:${item.id}`] ?? '',
										item.id
									)}
							>
								{busy === `ban:${item.id}` ? 'Restricting…' : 'Ban by Slack ID'}
							</button>
							<button
								class="btn secondary"
								disabled={busy !== null || !(reportReviewerNotes[item.id] ?? '').trim()}
								onclick={() => dismissReport(item.id)}
							>
								{busy === `dismiss:${item.id}` ? 'Saving…' : 'Dismiss report'}
							</button>
						</div>
					</li>
				{/each}
			</ul>
		{/if}
	</Panel>

	<Panel title="Ban an account" meta="Slack ID" padded>
		<p class="hint">
			Enter the person’s Slack ID and a reason. Bans block sign-in features and tracking; they can
			be reversed below.
		</p>
		<div class="ban-fields manual">
			<label class="grid gap-1.5">
				<span class="lbl">Slack ID</span>
				<input class="field" bind:value={manualSlackID} placeholder="U…" autocomplete="off" />
			</label>
			<label class="grid gap-1.5">
				<span class="lbl">Reason</span>
				<input
					class="field"
					bind:value={manualBanReason}
					maxlength="500"
					placeholder="Reason shown on the restriction notice"
				/>
			</label>
		</div>
		<div class="actions">
			<button
				class="btn danger"
				disabled={busy !== null || !manualSlackID.trim() || !manualBanReason.trim()}
				onclick={() => banAccount(manualSlackID, manualBanReason)}
			>
				{busy === 'ban:manual' ? 'Restricting…' : 'Ban account'}
			</button>
		</div>
	</Panel>

	<Panel title="Active bans" meta={String(data.bannedAccounts.length)} padded={false}>
		{#if data.bannedAccounts.length === 0}
			<p class="empty hint">No Logbook accounts are currently banned.</p>
		{:else}
			<ul class="items">
				{#each data.bannedAccounts as account (account.id)}
					<li class="item ban-row">
						<div>
							<h2>{account.username} · {account.slack_id}</h2>
							<p class="hint">{account.ban_reason}</p>
						</div>
						<button
							class="btn secondary"
							disabled={busy !== null}
							onclick={() => unbanAccount(account.slack_id)}
						>
							{busy === `unban:${account.slack_id}` ? 'Restoring…' : 'Unban'}
						</button>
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
							<time class="lbl" datetime={item.created_at}>
								{new Date(item.created_at).toLocaleDateString()}
							</time>
						</div>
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
							<button
								class="btn"
								disabled={busy !== null}
								onclick={() => decideApp(item, 'verified')}
							>
								{busy === item.id ? 'Saving…' : 'Verify app'}
							</button>
							<button
								class="btn secondary"
								disabled={busy !== null}
								onclick={() => decideApp(item, 'rejected')}
							>
								Reject
							</button>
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
							<time class="lbl" datetime={item.created_at}>
								{new Date(item.created_at).toLocaleDateString()}
							</time>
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
							<button
								class="btn"
								disabled={busy !== null}
								onclick={() => decideFraud(item, 'approved')}
							>
								{busy === item.id ? 'Saving…' : 'Approve and enable access'}
							</button>
							<button
								class="btn secondary"
								disabled={busy !== null}
								onclick={() => decideFraud(item, 'rejected')}
							>
								Reject
							</button>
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
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 10px;
	}
	.btn.secondary {
		color: var(--color-ink-2);
		background: transparent;
		border-color: var(--color-rule);
	}
	.ban-fields {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 12px;
	}
	.ban-fields.manual {
		margin: 16px 0;
	}
	.ban-row {
		grid-template-columns: minmax(0, 1fr) auto;
		align-items: center;
	}
	.btn.danger {
		background: #b4233a;
		border-color: #b4233a;
		color: #fff;
	}
	.btn.danger:hover {
		background: #921a2d;
	}
	.err {
		color: var(--color-ink);
		padding-bottom: 10px;
	}
	@media (max-width: 640px) {
		.itemhead,
		.ban-row {
			display: grid;
		}
		.ban-fields {
			grid-template-columns: 1fr;
		}
	}
</style>
