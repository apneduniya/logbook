<script lang="ts">
	import { app } from '#lib/app.svelte.ts';
	import { ApiError } from '#lib/api.ts';
	import Panel from '#lib/components/Panel.svelte';
	import type { AppMember, FraudApplication } from '#lib/types.ts';

	interface Props {
		appId: string;
		members: AppMember[];
		initial: FraudApplication | null;
	}

	let { appId, members, initial }: Props = $props();
	let application = $state<FraudApplication | null>(null);
	let organization = $state('');
	let purpose = $state('');
	let slackIDsText = $state('');
	let busy = $state(false);
	let errorMessage = $state<string | null>(null);
	let saved = $state<string | null>(null);

	const eligible = $derived(members.filter((member) => member.slack_id));
	const waiting = $derived(application?.status === 'pending');
	const requestedIDs = $derived(
		[...new Set(slackIDsText.split(/[\s,]+/).map((id) => id.trim().toUpperCase()).filter(Boolean))]
	);
	const eligibleIDs = $derived(new Set(eligible.map((member) => member.slack_id)));
	const invalidIDs = $derived(
		requestedIDs.filter((id) => !/^U[A-Z0-9]{8,12}$/.test(id) || !eligibleIDs.has(id))
	);

	$effect(() => {
		application = initial;
		organization = initial?.organization ?? '';
		purpose = initial?.purpose ?? '';
		slackIDsText = initial?.slack_ids ? initial.slack_ids.join('\n') : '';
	});

	function toggle(id: string, checked: boolean) {
		const next = checked
			? [...new Set([...requestedIDs, id])]
			: requestedIDs.filter((item) => item !== id);
		slackIDsText = next.join('\n');
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		busy = true;
		errorMessage = null;
		saved = null;
		try {
			const result = await app.api.submitFraudApplication(appId, {
				organization: organization.trim(),
				purpose: purpose.trim(),
				slack_ids: requestedIDs
			});
			application = result.application;
			saved = 'Application sent for review.';
		} catch (err) {
			errorMessage = err instanceof ApiError ? err.userMessage : 'The application could not be sent. Try again.';
		} finally {
			busy = false;
		}
	}
</script>

<Panel title="Fraud Squad access">
	{#if application}
		<div class="status">
			<strong>Status: {application.status}</strong>
			{#if application.decision_note}<p class="hint">Reviewer note: {application.decision_note}</p>{/if}
		</div>
	{/if}
	<p class="hint">
		Apply separately for Fraud Squad access. Staff approval enables the <code>fraud_review</code> scope
		for only the linked Slack accounts you request here. Ordinary program reviews keep submitter identity
		and Hackatime trust details private.
	</p>
	{#if application?.status === 'approved'}
		<p class="hint mt-3">
			To change the roster, submit an updated request for maker-admin approval. The current approved roster
			stays active until the update is approved.
		</p>
	{:else if application?.status === 'rejected'}
		<p class="hint mt-3">You can edit the details and send a new request for review.</p>
	{/if}

	{#if waiting}
		<p class="hint mt-4">
			This application is waiting for review. Its requested changes take effect only after approval. You
			can edit the request after it is decided; an existing approved roster stays active while an update waits.
		</p>
	{:else}
		<form class="form" onsubmit={submit}>
			<label class="grid gap-1.5">
				<span class="lbl">Organization</span>
				<input class="field" maxlength="120" bind:value={organization} required />
			</label>
			<label class="grid gap-1.5">
				<span class="lbl">Why does your organization need Fraud Squad access?</span>
				<textarea class="field" rows="4" maxlength="2000" bind:value={purpose} required></textarea>
			</label>
			<fieldset class="members">
				<legend class="lbl">People to request</legend>
				<p class="hint">
					Enter one Slack ID per line or separate IDs with commas. Each ID must belong to a current app
					member who linked Slack through Hack Club Auth; add them to the app first.
				</p>
				<textarea
					class="field mono"
					rows="4"
					bind:value={slackIDsText}
					placeholder="U0123456789"
					aria-label="Slack IDs to request for Fraud Squad access"
					required
				></textarea>
				{#if invalidIDs.length}
					<p class="hint err" role="status">
						These IDs must be valid Slack IDs for current app members with linked Slack accounts:
						<code>{invalidIDs.join(', ')}</code>
					</p>
				{/if}
				<p class="lbl">Or choose from linked app members</p>
				{#if eligible.length === 0}
					<p class="hint">
						Add a Logbook app member who has linked Hack Club Auth with the <code>slack_id</code> scope.
					</p>
				{:else}
					{#each eligible as member (member.slack_id)}
						<label class="person">
							<input
								type="checkbox"
								checked={requestedIDs.includes(member.slack_id)}
								onchange={(e) => toggle(member.slack_id, e.currentTarget.checked)}
							/>
							<span>{member.username}</span>
							<code>{member.slack_id}</code>
						</label>
					{/each}
				{/if}
			</fieldset>
			<div class="actions">
				<button class="btn" type="submit" disabled={busy || requestedIDs.length === 0 || invalidIDs.length > 0}>
					{busy ? 'Sending…' : application ? 'Send updated application' : 'Apply for Fraud Squad access'}
				</button>
				{#if saved}<span class="hint" role="status">{saved}</span>{/if}
			</div>
			{#if errorMessage}<p class="hint err" role="alert">{errorMessage}</p>{/if}
		</form>
	{/if}
</Panel>

<style>
	.status { margin-bottom: 12px; padding: 10px; border: 1px solid var(--color-rule); }
	.form { display: grid; gap: 16px; margin-top: 18px; }
	.members { display: grid; gap: 8px; margin: 0; padding: 0; border: 0; }
	.person { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; gap: 10px; align-items: center; }
	input[type='checkbox'] { accent-color: var(--color-ink); }
	.actions { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; }
	.err { color: var(--color-ink); }
</style>
