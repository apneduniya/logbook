<!--
  The submitter check (ADR 0023, docs/web.md "Review page"): a program
  member asks whether this submission is the applicant's, by Logbook
  username or Slack member ID, and sees only yes or no, or can't tell for
  a Slack ID the submitter hasn't linked. Reviews stay
  anonymous; the server records every check and limits how many anyone
  makes. A failure, a 401 included, shows here and never signs the member
  out, so the review link stays open. Used on the review page's rail and
  under an inbox row.

  Props: token (the review link's token); autofocus moves focus to the
  field when it appears (the inbox opens it on a click).
-->
<script lang="ts">
	import { app } from '#lib/app.svelte.ts';
	import {
		accountQuery,
		submitterAnswer,
		submitterCheckError,
		type AccountKind
	} from '#lib/review.ts';
	import Segmented from './Segmented.svelte';

	let { token, autofocus = false }: { token: string; autofocus?: boolean } = $props();

	const id = $props.id();
	const KINDS: { value: AccountKind; label: string }[] = [
		{ value: 'username', label: 'Username' },
		{ value: 'slack_id', label: 'Slack ID' }
	];
	let kind = $state<AccountKind>('username');
	let text = $state('');
	let busy = $state(false);
	let answer = $state<{ text: string; match: boolean | null } | null>(null);
	let error = $state<string | null>(null);
	let input = $state<HTMLInputElement | null>(null);

	$effect(() => {
		if (autofocus) input?.focus();
	});

	function reset() {
		answer = null;
		error = null;
	}

	async function submit(e: SubmitEvent) {
		e.preventDefault();
		reset();
		const q = accountQuery(kind, text);
		if (q.error !== null) {
			error = q.error;
			input?.focus();
			return;
		}
		busy = true;
		try {
			const match = await app.api.checkSubmitter(token, q.query);
			answer = { text: submitterAnswer(q.query, match), match };
		} catch (err) {
			error = submitterCheckError(err);
		} finally {
			busy = false;
		}
	}
</script>

<form class="check" onsubmit={submit} novalidate aria-describedby="{id}-why">
	<p id="{id}-why" class="hint">
		Reviews don’t show who submitted. To tie this link to an applicant, check their Logbook username
		or Slack ID: you only learn yes or no (or, for a Slack ID they haven’t linked to Logbook, can’t
		tell), and each check is recorded.
	</p>
	<Segmented
		options={KINDS}
		value={kind}
		label="Check by"
		onchange={(v: AccountKind) => {
			kind = v;
			reset();
		}}
	/>
	<div class="fieldset">
		<label for="{id}-v">{kind === 'username' ? 'Logbook username' : 'Slack member ID'}</label>
		<div class="row">
			<input
				bind:this={input}
				bind:value={text}
				id="{id}-v"
				class="field"
				type="text"
				autocomplete="off"
				autocapitalize="off"
				spellcheck="false"
				placeholder={kind === 'username' ? 'orpheus' : 'U0123ABCD45'}
				aria-invalid={error !== null}
				aria-describedby="{id}-out"
				oninput={reset}
			/>
			<button class="btn" type="submit" disabled={busy}>{busy ? 'Checking…' : 'Check'}</button>
		</div>
	</div>
	<div id="{id}-out" aria-live="polite">
		{#if error}
			<p class="hint bad" role="alert">{error}</p>
		{:else if answer}
			<p class="answer" class:yes={answer.match === true}>{answer.text}</p>
		{/if}
	</div>
</form>

<style>
	.check {
		display: grid;
		gap: 12px;
		justify-items: start;
	}
	.fieldset {
		display: grid;
		gap: 6px;
		width: 100%;
	}
	.fieldset > label {
		color: var(--color-ink);
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	.row .field {
		flex: 1 1 12rem;
		min-width: 0;
	}
	.answer {
		color: var(--color-ink-2);
	}
	/* A match is the answer a reviewer acts on: full ink, never a colour. */
	.answer.yes {
		color: var(--color-ink);
	}
	.bad {
		color: var(--color-ink);
	}
</style>
