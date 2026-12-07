<!--
  Browser flow for an evidence-backed project submission. The local agent
  builds a preview first; the user reviews what will be sent and confirms.

  Props:
  - project: the project's name.
  - counted: its counted seconds of all time, null when nothing is counted.
  - programs: the public programs, or null when the list couldn't load.
-->
<script lang="ts">
	import { resolve } from '$app/paths';
	import { defaultSubmitRange, lastSealedDay, rangeProblem } from '#lib/submit.ts';
	import type { PublicProgram } from '#lib/types.ts';
	import Panel from '#lib/components/Panel.svelte';

	interface Props {
		project: string;
		counted: number | null;
		programs: PublicProgram[] | null;
	}
	let { project, counted, programs }: Props = $props();

	const last = lastSealedDay();
	const start = defaultSubmitRange();

	let from = $state(start.from);
	let to = $state(start.to);
	let program = $state('');
	let preview = $state<string | null>(null);
	let submittedSummary = $state<string | null>(null);
	let busy = $state(false);
	let message = $state<string | null>(null);
	let error = $state<string | null>(null);
	// The range's problem shows once a day has been changed or left, not mid-typing.
	let touched = $state(false);

	const problem = $derived(rangeProblem(from, to));
	const touch = () => (touched = true);
	function changed() {
		preview = null;
		submittedSummary = null;
		message = null;
		error = null;
	}
	async function localRequest(action: 'preview' | 'confirm') {
		busy = true;
		message = null;
		error = null;
		if (action === 'preview') submittedSummary = null;
		try {
			const response = await fetch(`http://127.0.0.1:47231/local/v1/submissions/${action}`, {
				method: 'POST',
				headers: { 'Content-Type': 'application/json', 'X-Logbook-Intent': 'user-action' },
				body: JSON.stringify({ project, from, to, program })
			});
			const result = (await response.json().catch(() => ({}))) as { summary?: string; error?: string };
			if (response.status === 404) {
				throw new Error('Update and restart the Logbook agent to enable browser submissions.');
			}
			if (!response.ok) throw new Error(result.error || 'The local agent could not submit these hours.');
			if (action === 'preview') preview = result.summary || 'No preview was returned.';
			else {
				preview = null;
				submittedSummary = result.summary || 'Submission sent.';
				message = 'Submission sent. The review link is also available under Submissions.';
			}
		} catch (err) {
			error = err instanceof TypeError
				? 'Could not reach the Logbook agent on this computer. Start the agent and try again.'
				: err instanceof Error
					? err.message
					: 'The local agent could not submit these hours.';
		} finally {
			busy = false;
		}
	}
</script>

<Panel title="Submit these hours" meta="days in UTC" anchor="submit">
	{#if !counted}
		<p class="hint">
			There are no credited minutes to submit yet. AI activity is tracked separately; only minutes
			that pass Logbook’s crediting rules can be included in a review submission. Check the AI and
			credited breakdown above.
		</p>
	{:else}
		<div class="form">
			<div class="row">
				<span id="submit-days">Days</span>
				<div class="grid gap-1.5">
					<div class="range" role="group" aria-labelledby="submit-days">
						<label class="sr-only" for="submit-from">First day</label>
						<input
							id="submit-from"
							class="field"
							type="date"
							max={last}
							disabled={busy}
							bind:value={from}
							oninput={changed}
							onchange={touch}
							onblur={touch}
							aria-invalid={touched && !!problem}
							aria-describedby="submit-days-help"
						/>
						<span class="mute">to</span>
						<label class="sr-only" for="submit-to">Last day</label>
						<input
							id="submit-to"
							class="field"
							type="date"
							max={last}
							disabled={busy}
							bind:value={to}
							oninput={changed}
							onchange={touch}
							onblur={touch}
							aria-invalid={touched && !!problem}
							aria-describedby="submit-days-help"
						/>
					</div>
					<span id="submit-days-help" class="hint" class:text-ink={touched && !!problem}>
						{touched && problem
							? problem
							: 'Both days count. Yesterday is the latest: a day’s hours are sealed after midnight UTC.'}
					</span>
				</div>
			</div>
			{#if programs === null}
				<div class="row">
					<label for="submit-program-slug">Program slug <span class="mute">optional</span></label>
					<div class="grid gap-1.5">
					<input
						id="submit-program-slug"
						class="field mono"
						bind:value={program}
						oninput={changed}
						disabled={busy}
						placeholder="program-name"
					/>
					<span class="hint">
						The program list didn’t load. Enter its slug to send this to its reviewers, or leave blank
						for a private link.
					</span>
					</div>
				</div>
			{:else if programs.length}
				<div class="row">
					<label for="submit-program">Program</label>
					<div class="grid gap-1.5">
						<select
							id="submit-program"
							class="field"
							bind:value={program}
							onchange={changed}
							disabled={busy}
						>
							<option value="">No program</option>
							{#each programs as p (p.slug)}<option value={p.slug}>{p.name}</option>{/each}
						</select>
						<span class="hint">Its reviewers get the submission. Leave blank for a private review link.</span>
					</div>
				</div>
			{/if}
			<div class="actions">
				<button
					class="btn"
					type="button"
					onclick={() => localRequest('preview')}
					disabled={busy || !!problem}
				>
					{busy && !preview ? 'Preparing preview…' : 'Preview submission'}
				</button>
				<span class="hint">
					The local agent checks your signed evidence on this computer. It uploads nothing until you confirm.
				</span>
			</div>
			{#if preview}
				<div class="preview" aria-live="polite">
					<h3>Review what will be sent</h3>
					<pre>{preview}</pre>
					<p class="hint">
						Check the dates, minutes, and evidence details. Confirming uploads this submission to Logbook.
					</p>
					<button class="btn" type="button" onclick={() => localRequest('confirm')} disabled={busy}>
						{busy ? 'Sending…' : 'Confirm and submit'}
					</button>
				</div>
			{/if}
			{#if message}
				<p class="hint" role="status">
					{message}
					<a class="link underline underline-offset-2" href={resolve('/submissions')}>Open Submissions</a>.
				</p>
			{/if}
			{#if submittedSummary}
				<pre class="result" aria-live="polite">{submittedSummary}</pre>
			{/if}
			{#if error}<p class="hint text-ink" role="alert">{error}</p>{/if}
		</div>
	{/if}
</Panel>

<style>
	.form {
		display: grid;
		gap: 18px;
		/* Keep the date range and program picker comfortable on desktop. */
		max-width: 900px;
	}
	.actions,
	.preview {
		display: grid;
		justify-items: start;
		gap: 10px;
	}
	.preview {
		padding: 14px;
		border: 1px solid var(--color-line);
		border-radius: 10px;
		background: var(--color-surface);
	}
	.preview h3 {
		font-weight: 600;
	}
	.preview pre {
		max-width: 100%;
		white-space: pre-wrap;
		font: var(--text-sm) var(--font-mono);
		color: var(--color-subtle);
	}
	.result {
		max-width: 100%;
		white-space: pre-wrap;
		font: var(--text-sm) var(--font-mono);
		color: var(--color-subtle);
	}
	.row {
		display: grid;
		grid-template-columns: 180px minmax(0, 1fr);
		gap: 16px;
		align-items: baseline;
	}
	.range {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px 10px;
	}
	select.field {
		max-width: 320px;
	}
	.field[aria-invalid='true'] {
		border-color: var(--color-ink);
	}
	@media (max-width: 900px) {
		.form {
			max-width: none;
		}
	}
	@media (max-width: 560px) {
		.row {
			grid-template-columns: 1fr;
			gap: 8px;
		}
	}
</style>
