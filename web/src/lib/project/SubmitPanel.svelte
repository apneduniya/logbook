<!--
  "Submit these hours" on a project page (docs/web.md, "Submissions"):

  - the `logbook submit …` command, always, with the project and a range
    filled in. It works with every agent and in every browser;
  - when the Logbook agent on this computer says it takes submissions from
    the website (v0.3.0 and later), the same submission from the page
    (docs/agent/submit.md, "From the website"): the agent shows what the
    upload holds, then uploads exactly that when the user confirms. Each
    step carries a single-use grant from the server (#lib/project/agent.ts),
    so no other program on the computer can start one;
  - the review link that comes back is copied, never printed.

  The range defaults to the 30 UTC days ending yesterday, the latest day the
  agent accepts. Safari can't reach the agent from a website, so it gets the
  command only.

  Props:
  - project: the project's name.
  - counted: its counted seconds of all time, null when nothing is counted.
  - programs: the public programs, or null when the list couldn't load.
-->
<script lang="ts">
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { app } from '#lib/app.svelte.ts';
	import { ApiError } from '#lib/api.ts';
	import { defaultSubmitRange, lastSealedDay, rangeProblem, submitCommand } from '#lib/submit.ts';
	import type { PublicProgram } from '#lib/types.ts';
	import CopyField from '#lib/components/CopyField.svelte';
	import Panel from '#lib/components/Panel.svelte';
	import {
		AgentError,
		MIN_AGENT_VERSION,
		canReachAgent,
		checkAgent,
		confirmOnAgent,
		loopbackPermission,
		previewOnAgent,
		sentence,
		type AgentPreview,
		type AgentResult,
		type AgentState,
		type SubmitRequest
	} from './agent.ts';

	interface Props {
		project: string;
		counted: number | null;
		programs: PublicProgram[] | null;
	}
	let { project, counted, programs }: Props = $props();

	type Step = 'preview' | 'confirm';

	const shell = navigator.userAgent.includes('Windows') ? 'windows' : 'unix';
	const last = lastSealedDay();
	const start = defaultSubmitRange();
	// Called as a plain function, so `this` stays the window.
	const send: typeof fetch = (input, init) => fetch(input, init);

	let from = $state(start.from);
	let to = $state(start.to);
	let program = $state('');
	// The range's problem shows once a day has been changed or left, not mid-typing.
	let touched = $state(false);

	let agent = $state<AgentState>(
		canReachAgent(navigator.userAgent) ? { kind: 'unchecked' } : { kind: 'unsupported' }
	);
	// A preview and an upload's answer belong to the request they were made
	// for: changing the days, the program or the project puts them away.
	let previewed = $state<{ req: SubmitRequest; preview: AgentPreview } | null>(null);
	let sent = $state<{ req: SubmitRequest; result: AgentResult } | null>(null);
	let busy = $state<Step | null>(null);
	let error = $state<{ step: Step; text: string } | null>(null);

	const problem = $derived(rangeProblem(from, to));
	const request = $derived<SubmitRequest>({ project, from, to, program: program.trim() });
	const command = $derived(submitCommand(request, shell));
	const shown = $derived(previewed && same(previewed.req, request) ? previewed.preview : null);
	const result = $derived(sent && same(sent.req, request) ? sent.result : null);
	const touch = () => (touched = true);

	function same(a: SubmitRequest, b: SubmitRequest): boolean {
		return a.project === b.project && a.from === b.from && a.to === b.to && a.program === b.program;
	}

	// Look for the agent at once only when the browser won't ask the user
	// first: a permission prompt nobody asked for would be a surprise.
	onMount(() => {
		if (agent.kind !== 'unchecked') return;
		void loopbackPermission().then((p) => {
			if (agent.kind !== 'unchecked') return;
			if (p === 'granted') void check();
			else if (p === 'denied') agent = { kind: 'blocked' };
		});
	});

	async function check() {
		agent = { kind: 'checking' };
		error = null;
		agent = await checkAgent(send, () => loopbackPermission());
	}

	async function step(kind: Step, run: () => Promise<void>) {
		busy = kind;
		error = null;
		try {
			await run();
		} catch (err) {
			// The agent stopped answering: say so where the button was.
			if (err instanceof AgentError && err.status === 0) agent = { kind: 'unreachable' };
			else error = { step: kind, text: failure(err) };
		} finally {
			busy = null;
		}
	}

	function failure(err: unknown): string {
		if (err instanceof ApiError) return err.userMessage;
		if (err instanceof AgentError) return sentence(err.message);
		return 'Something went wrong. Try again.';
	}

	function preview() {
		if (problem) {
			touched = true;
			document.getElementById('submit-from')?.focus();
			return;
		}
		const req = request;
		void step('preview', async () => {
			const { grant } = await app.api.submissionGrant({ action: 'preview', ...req });
			previewed = { req, preview: await previewOnAgent(send, grant, req) };
		});
	}

	function confirm() {
		if (!previewed || !shown) return;
		const { req, preview: p } = previewed;
		void step('confirm', async () => {
			const { grant } = await app.api.submissionGrant({ action: 'confirm', ...req });
			sent = { req, result: await confirmOnAgent(send, grant, p.preview_id, req) };
			previewed = null;
		});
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
							disabled={busy !== null}
							bind:value={from}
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
							disabled={busy !== null}
							bind:value={to}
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
					<label for="submit-program-slug">Program <span class="mute">optional</span></label>
					<div class="grid gap-1.5">
						<input
							id="submit-program-slug"
							class="field mono"
							bind:value={program}
							disabled={busy !== null}
							placeholder="program-name"
							autocomplete="off"
							spellcheck="false"
						/>
						<span class="hint">
							The list of programs didn’t load. Enter a program’s short name to send it to its
							reviewers, or leave it blank and share the review link yourself.
						</span>
					</div>
				</div>
			{:else if programs.length}
				<div class="row">
					<label for="submit-program">Program</label>
					<div class="grid gap-1.5">
						<select id="submit-program" class="field" bind:value={program} disabled={busy !== null}>
							<option value="">No program</option>
							{#each programs as p (p.slug)}<option value={p.slug}>{p.name}</option>{/each}
						</select>
						<span class="hint">
							Its reviewers get the submission. Without one, you share the review link yourself.
						</span>
					</div>
				</div>
			{/if}
			<div class="row">
				<span>Command</span>
				<div class="grid min-w-0 gap-1.5">
					<CopyField value={command} label="Submit command" />
					<span class="hint">
						Run it on the computer you worked on. It lists what it will upload and asks before
						sending. The review link then shows under
						<a class="link underline underline-offset-2" href={resolve('/submissions')}>
							Submissions
						</a>.
					</span>
				</div>
			</div>
			<div class="row">
				<span>In this browser</span>
				<div class="here">
					{#if agent.kind === 'unsupported'}
						<p class="warn">
							Safari can’t reach apps on this computer from a website. Use the command above, or
							open this page in Chrome, Edge or Firefox.
						</p>
					{:else if agent.kind === 'ready'}
						<button class="btn" type="button" onclick={preview} disabled={busy !== null}>
							{busy === 'preview' ? 'Preparing preview…' : 'Preview submission'}
						</button>
						<span class="hint">
							The Logbook agent on this computer{agent.version ? ` (${agent.version})` : ''} builds the
							evidence here and uploads nothing until you confirm.
						</span>
						{#if error?.step === 'preview'}<p class="warn" role="alert">{error.text}</p>{/if}
					{:else}
						<button class="btn" type="button" onclick={check} disabled={agent.kind === 'checking'}>
							{agent.kind === 'checking'
								? 'Looking for the agent…'
								: agent.kind === 'unchecked'
									? 'Use the agent on this computer'
									: 'Check again'}
						</button>
						<div role="status">
							{#if agent.kind === 'unchecked' || agent.kind === 'checking'}
								<span class="hint">
									Your browser may ask to let this site reach apps on this computer.
								</span>
							{:else if agent.kind === 'old'}
								<!-- Also true before agent v0.3.0 is released: it doesn't say reinstalling updates the agent. -->
								<p class="warn">
									The Logbook agent on this computer can’t take submissions from this website: that
									needs agent {MIN_AGENT_VERSION} or later, signed in to this Logbook.
									<span class="mono">logbook status</span> shows its version and, from {MIN_AGENT_VERSION},
									what’s missing. Use the command above instead.
								</p>
							{:else if agent.kind === 'unreachable'}
								<p class="warn">
									Couldn’t reach the Logbook agent on this computer. Check that it’s running (<span
										class="mono"
									>
										logbook status
									</span>), or use the command above.
								</p>
							{:else if agent.kind === 'blocked'}
								<p class="warn">
									Your browser blocked this site from reaching apps on this computer. Allow local
									network access for it in the browser’s site settings, or use the command above.
								</p>
							{/if}
						</div>
					{/if}
				</div>
			</div>
			{#if shown}
				<section class="box" aria-labelledby="submit-preview">
					<h3 id="submit-preview">What will be sent</h3>
					<pre>{shown.summary}</pre>
					<p class="hint">
						Check the days, the minutes and what the evidence reveals. Confirming uploads exactly
						this.
					</p>
					<button class="btn" type="button" onclick={confirm} disabled={busy !== null}>
						{busy === 'confirm' ? 'Sending…' : 'Confirm and submit'}
					</button>
					{#if error?.step === 'confirm'}<p class="warn" role="alert">{error.text}</p>{/if}
				</section>
			{/if}
			{#if result}
				<section class="box" aria-labelledby="submit-sent">
					<h3 id="submit-sent">Submitted</h3>
					<p class="hint" role="status">
						Logbook is checking it now. Follow it under
						<a class="link underline underline-offset-2" href={resolve('/submissions')}>
							Submissions
						</a>{result.review_url ? ', or copy its review link:' : '.'}
					</p>
					{#if result.review_url}
						<CopyField bare value={result.review_url} label="Review link" button="Copy link" />
					{/if}
					{#if result.add_command}
						<p class="hint">Your other computers with minutes in these days add their part with:</p>
						<div class="w-full min-w-0">
							<CopyField value={result.add_command} label="Add command" />
						</div>
					{/if}
				</section>
			{/if}
		</div>
	{/if}
</Panel>

<style>
	.form {
		display: grid;
		gap: 18px;
		/* Wider than the settings form below: a command with a program fits on one line. */
		max-width: 900px;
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
	.here {
		display: grid;
		justify-items: start;
		gap: 8px;
		min-width: 0;
	}
	/* A preview to confirm, or what the upload got back. */
	.box {
		display: grid;
		justify-items: start;
		gap: 10px;
		min-width: 0;
		padding: 14px;
		border: 1px solid var(--color-rule);
		border-radius: 10px;
	}
	.box h3 {
		font-weight: 600;
	}
	/* The whole summary, unscrolled: it is what the user agrees to send. */
	.box pre {
		width: 100%;
		padding: 12px 14px;
		border-radius: 8px;
		background: var(--color-fill);
		white-space: pre-wrap;
		overflow-wrap: anywhere;
		font: var(--text-sm) / 1.55 var(--font-mono);
		color: var(--color-ink-2);
	}
	/* Warnings are sentences with a rule on their left, never a colour. */
	.warn {
		border-left: 2px solid var(--color-ink);
		padding-left: 12px;
		max-width: 60ch;
		font-size: var(--text-sm);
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
