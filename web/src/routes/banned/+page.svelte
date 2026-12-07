<script lang="ts">
	import { dev } from '$app/env';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { app } from '#lib/app.svelte.ts';
	import type { PageProps } from './$types';

	let { data: _data }: PageProps = $props();
	let signingOut = $state(false);
	let signOutError = $state('');
	const preview = $derived(dev && page.url.searchParams.get('preview') === '1');
	const banned = $derived(Boolean(app.session?.user.banned));
	const reason = $derived(
		app.session?.user.ban_reason || 'The Logbook team has restricted this account.'
	);

	async function signOut() {
		signingOut = true;
		signOutError = '';
		try {
			await app.signOut();
			await goto(resolve('/'), { refreshAll: true });
		} catch {
			signOutError = 'Could not sign out. Try again.';
		} finally {
			signingOut = false;
		}
	}
</script>

<svelte:head>
	<title>Account restricted · Logbook</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<section class="notice-wrap" aria-labelledby="notice-title">
	<div class="eyebrow lbl">ACCOUNT STATUS <span>·</span> LOGBOOK</div>
	<div class="notice" role="alert">
		<div class="mark" aria-hidden="true">!</div>
		<div class="copy">
			<p class="kicker lbl">
				{preview && !banned ? 'ACCOUNT RESTRICTION PREVIEW' : 'ACCESS RESTRICTED'}
			</p>
			<h1 id="notice-title">This Logbook account is banned.</h1>
			<p class="lead">
				Logbook has restricted this account. Its agent and API keys can no longer send coding
				activity.
			</p>
			<div class="reason">
				<span class="lbl">Reason from the Logbook administrator</span>
				<p>{reason}</p>
			</div>
			<p class="help">
				If you think this is a mistake, contact the Logbook administrator who manages this instance.
			</p>
			{#if signOutError}<p class="error" role="alert">{signOutError}</p>{/if}
			<div class="actions">
				{#if app.session && banned}
					<button type="button" class="signout" onclick={signOut} disabled={signingOut}>
						{signingOut ? 'Signing out…' : 'Sign out'}
					</button>
				{:else}
					<a class="signout" href={resolve('/')}>Back to Logbook</a>
				{/if}
				<span class="lbl">{app.session?.user.slack_id || 'Logbook account'}</span>
			</div>
		</div>
	</div>
	<footer class="foot lbl">LOGBOOK <span>·</span> COUNT THE HOURS YOU ACTUALLY WORKED</footer>
</section>

<style>
	.notice-wrap {
		width: min(100%, 860px);
		margin: auto;
		padding: clamp(30px, 8vh, 90px) 0;
	}
	.eyebrow,
	.kicker,
	.foot {
		font-family: var(--font-mono);
		letter-spacing: 0.12em;
	}
	.eyebrow {
		margin-bottom: 14px;
		color: var(--color-ink-3);
	}
	.eyebrow span,
	.foot span {
		color: var(--color-ink-3);
		padding: 0 5px;
	}
	.notice {
		display: grid;
		grid-template-columns: 52px minmax(0, 1fr);
		gap: 22px;
		padding: clamp(24px, 5vw, 48px);
		border: 1px solid #a52d41;
		border-top: 5px solid #d9435a;
		border-radius: 16px;
		background: color-mix(in srgb, #7c1e30 16%, var(--color-surface));
		box-shadow: 0 20px 70px #05040a55;
	}
	.mark {
		display: grid;
		place-items: center;
		width: 48px;
		height: 48px;
		border-radius: 50%;
		background: #d9435a;
		color: white;
		font-size: 29px;
		font-weight: 800;
	}
	.copy {
		min-width: 0;
	}
	.kicker {
		margin: 1px 0 12px;
		color: #ff8997;
		font-size: 11px;
	}
	h1 {
		max-width: 680px;
		margin: 0;
		font-size: clamp(28px, 5vw, 46px);
		line-height: 1.08;
		letter-spacing: -0.045em;
	}
	.lead {
		max-width: 650px;
		margin: 18px 0 26px;
		color: var(--color-ink-2);
		font-size: 17px;
		line-height: 1.6;
	}
	.reason {
		padding: 16px 18px;
		border-left: 3px solid #d9435a;
		background: color-mix(in srgb, #d9435a 8%, var(--color-ground));
	}
	.reason > span {
		color: var(--color-ink-3);
		font-size: 11px;
		text-transform: uppercase;
		letter-spacing: 0.08em;
	}
	.reason p {
		margin: 7px 0 0;
		line-height: 1.55;
	}
	.help {
		max-width: 650px;
		margin: 22px 0;
		color: var(--color-ink-2);
		line-height: 1.6;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 16px;
		align-items: center;
		margin-top: 27px;
	}
	.actions .lbl {
		color: var(--color-ink-3);
	}
	.signout {
		display: inline-flex;
		justify-content: center;
		align-items: center;
		min-height: 42px;
		padding: 0 18px;
		border: 1px solid #b9364b;
		border-radius: 9px;
		background: #b9364b;
		color: white;
		font: inherit;
		font-weight: 700;
		text-decoration: none;
		cursor: pointer;
	}
	.signout:hover {
		background: #98283a;
	}
	.signout:disabled {
		opacity: 0.65;
		cursor: wait;
	}
	.error {
		color: #ff8997;
	}
	.foot {
		margin-top: 20px;
		color: var(--color-ink-3);
		font-size: 10px;
	}
	@media (max-width: 560px) {
		.notice-wrap {
			padding: 24px 0;
		}
		.notice {
			grid-template-columns: 1fr;
			gap: 14px;
		}
		.mark {
			width: 40px;
			height: 40px;
			font-size: 24px;
		}
	}
</style>
