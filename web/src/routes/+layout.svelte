<script lang="ts">
	import { onMount } from 'svelte';
	import './layout.css';
	import { page } from '$app/state';
	import { app } from '#lib/app.svelte.ts';
	import { ago } from '#lib/format.ts';
	import { applyAppearance, readAppearance, APPEARANCE_STORAGE_KEY } from '#lib/appearance.ts';
	import Header from '#lib/components/Header.svelte';
	import LiveBadge from '#lib/components/LiveBadge.svelte';
	import PublicHeader from '#lib/components/PublicHeader.svelte';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	$effect(() => app.startLive());
	onMount(() => {
		const syncAppearance = () => applyAppearance(readAppearance());
		const media = window.matchMedia('(prefers-color-scheme: dark)');
		const onSystemChange = () => {
			if (readAppearance().mode === 'system') syncAppearance();
		};
		syncAppearance();
		const onStorage = (event: StorageEvent) => {
			if (event.key === APPEARANCE_STORAGE_KEY) syncAppearance();
		};
		window.addEventListener('storage', onStorage);
		media.addEventListener('change', onSystemChange);
		return () => {
			window.removeEventListener('storage', onStorage);
			media.removeEventListener('change', onSystemChange);
		};
	});

	const lastSeen = $derived(app.agentLastSeen);
	// The consent page shows only the wordmark, so the choice is all there is.
	const bare = $derived(page.route.id === '/oauth/authorize' || page.route.id === '/banned');
	const docsMode = $derived(page.url.pathname.startsWith('/docs'));
</script>

<svelte:head>
	<title>Logbook</title>
	<meta
		name="description"
		content="Logbook counts the hours you actually worked, with or without AI, and shows a reviewer why each minute counted."
	/>
</svelte:head>

<a class="skip" href="#main">Skip to content</a>

<div
	class="wrap"
	class:authenticated={!!app.session && !bare && !docsMode}
	class:docs-mode={docsMode}
>
	{#if !docsMode}
		{#if bare}
			<PublicHeader bare />
		{:else if app.session}
			<Header>
				{#snippet status()}
					{#if app.live}
						<LiveBadge />
					{:else if app.devices && app.devices.every((d) => d.revoked_at)}
						<span class="lbl status">Agent not connected</span>
					{:else if lastSeen}
						<span class="lbl status">Agent seen {ago(lastSeen, new Date(app.now))}</span>
					{/if}
				{/snippet}
			</Header>
		{:else}
			<PublicHeader />
		{/if}
	{/if}

	{#if app.sessionError && !docsMode}
		<p class="lbl banner" role="alert">{app.sessionError}</p>
	{/if}

	<main id="main" class:docs-main={docsMode}>
		{@render children()}
	</main>
</div>

<style>
	.wrap {
		max-width: 1440px;
		margin: 0 auto;
		padding: 16px 28px 0;
		display: flex;
		flex-direction: column;
		min-height: 100dvh;
	}
	.wrap.authenticated {
		max-width: none;
		min-height: 100dvh;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: 280px minmax(0, 1fr);
		grid-template-rows: auto minmax(0, 1fr);
		background: var(--color-ground);
		color: var(--color-ink);
	}
	.wrap.authenticated > :global(.hdr) {
		grid-column: 1;
		grid-row: 1 / 3;
	}
	.wrap.authenticated > .banner {
		grid-column: 2;
		grid-row: 1;
		margin: 0;
		padding: 10px 36px;
		background: var(--color-surface);
	}
	.wrap.authenticated main {
		grid-column: 2;
		grid-row: 2;
		width: min(100%, 1440px);
		padding: 30px clamp(22px, 4vw, 56px) 24px;
		margin: 0 auto;
	}
	.wrap.docs-mode {
		max-width: none;
		min-height: 100dvh;
		margin: 0;
		padding: 0;
		display: block;
		background: var(--color-ground);
		color: var(--color-ink);
	}
	.wrap.docs-mode main {
		width: 100%;
		max-width: none;
		min-height: 100dvh;
		margin: 0;
		padding: 0;
		display: block;
	}
	main {
		flex: 1;
		display: flex;
		flex-direction: column;
		padding-top: 12px;
	}
	.skip {
		position: absolute;
		left: 8px;
		top: -40px;
		padding: 6px 10px;
		background: var(--color-ink);
		color: var(--color-ground);
		z-index: 10;
	}
	.skip:focus {
		top: 8px;
	}
	.banner {
		padding: 10px 0;
		border-bottom: 1px solid var(--color-rule);
		color: var(--color-ink);
	}
	@media (max-width: 720px) {
		.wrap {
			padding: 14px 16px 0;
		}
		.wrap.authenticated {
			grid-template-columns: 1fr;
			grid-template-rows: auto auto minmax(0, 1fr);
		}
		.wrap.authenticated.docs-mode {
			display: block;
			min-height: 100dvh;
		}
		.wrap.authenticated > :global(.hdr) {
			grid-column: 1;
			grid-row: 1;
		}
		.wrap.authenticated > .banner {
			grid-column: 1;
			grid-row: 2;
			padding-inline: 16px;
		}
		.wrap.authenticated main {
			grid-column: 1;
			grid-row: 3;
			padding: 22px 16px 18px;
		}
		.wrap.authenticated.docs-mode main {
			width: 100%;
			min-height: 100dvh;
			padding: 0;
		}
	}
	@media (min-width: 721px) and (max-width: 900px) {
		.wrap.authenticated {
			grid-template-columns: 74px minmax(0, 1fr);
		}
		.wrap.authenticated main {
			padding-inline: 22px;
		}
	}
</style>
