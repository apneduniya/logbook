<!-- Hackatime-style app navigation, with Logbook's real routes and account. -->
<script lang="ts">
	import { resolve } from '$app/paths';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import type { Snippet } from 'svelte';
	import { app } from '#lib/app.svelte.ts';
	import Identicon from './Identicon.svelte';

	const user = $derived(app.user!);
	const avatarUrl = $derived(
		user.avatar_url ||
			(user.slack_id
				? `https://cachet.dunkirk.sh/users/${encodeURIComponent(user.slack_id)}/r`
				: '')
	);
	let failedAvatarUrl = $state('');
	const profileHref = $derived(
		resolve('/u/[username]', { username: encodeURIComponent(user.username) })
	);
	const tabs = $derived([
		{ href: resolve('/'), label: 'Home', icon: '⌂', match: (p: string) => p === '/' },
		{
			href: resolve('/projects'),
			label: 'Projects',
			icon: '▦',
			match: (p: string) => p.startsWith('/projects')
		},
		{
			href: resolve('/docs'),
			label: 'Docs',
			icon: '▤',
			match: (p: string) => p.startsWith('/docs')
		},
		{
			href: resolve('/settings'),
			label: 'Settings',
			icon: '⚙',
			match: (p: string) => p.startsWith('/settings')
		},
		...(app.session?.admin_panel_access
			? [
					{
						href: resolve('/apps/review'),
						label: 'Admin',
						icon: '✓',
						match: (p: string) => p.startsWith('/apps/review')
					}
				]
			: []),
		{
			href: resolve('/apps'),
			label: 'My OAuth Apps',
			icon: '⌘',
			match: (p: string) => p.startsWith('/apps')
		}
	]);

	let { status }: { status?: Snippet } = $props();
	let signingOut = $state(false);
	let error = $state<string | null>(null);

	async function signOut() {
		signingOut = true;
		error = null;
		try {
			await app.signOut();
			await goto(resolve('/'), { refreshAll: true });
		} catch {
			error = 'Couldn’t sign out. Try again.';
		} finally {
			signingOut = false;
		}
	}
</script>

<header class="hdr">
	<a class="user-card" href={profileHref} title="Open your public profile">
		{#if avatarUrl && failedAvatarUrl !== avatarUrl}
			<img class="avatar" src={avatarUrl} alt="" onerror={() => (failedAvatarUrl = avatarUrl)} />
		{:else}
			<Identicon seed={user.username} size={42} />
		{/if}
		<span class="username">{user.username}</span>
	</a>

	<nav class="tabs" aria-label="Sections">
		{#each tabs as tab (tab.href)}
			{@const current = tab.match(page.url.pathname)}
			<a
				class="tab"
				class:external={'external' in tab && tab.external}
				href={tab.href}
				title={tab.label}
				aria-current={current ? 'page' : undefined}
				target={'external' in tab && tab.external ? '_blank' : undefined}
				rel={'external' in tab && tab.external ? 'noreferrer' : undefined}
			>
				<span class="nav-icon" aria-hidden="true">{tab.icon}</span>
				<span class="nav-text">{tab.label}</span>
			</a>
		{/each}
	</nav>

	<div class="account">
		<div class="agent-status">{@render status?.()}</div>
		<button class="logout" type="button" onclick={signOut} disabled={signingOut}>
			<span class="nav-icon" aria-hidden="true">↪</span>
			<span>{signingOut ? 'Logging out…' : 'Logout'}</span>
		</button>
		{#if error}<p class="lbl err" role="alert">{error}</p>{/if}
	</div>
</header>

<style>
	.hdr {
		position: sticky;
		top: 0;
		z-index: 20;
		display: flex;
		flex-direction: column;
		min-width: 0;
		height: 100dvh;
		padding: 16px 15px 14px;
		background: var(--color-surface);
		border-right: 1px solid var(--color-rule);
	}
	.user-card {
		display: flex;
		align-items: center;
		gap: 12px;
		min-height: 70px;
		margin-bottom: 18px;
		padding: 0 15px;
		border: 0;
		border-radius: 14px;
		color: var(--color-ink);
		text-decoration: none;
	}
	.user-card:hover {
		background: var(--color-surface-raised);
	}
	.avatar {
		width: 40px;
		height: 40px;
		flex: none;
		border-radius: 50%;
		object-fit: cover;
	}
	.username {
		overflow: hidden;
		font-size: 14px;
		font-weight: 700;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.tabs {
		display: grid;
		gap: 5px;
	}
	.tab,
	.logout {
		display: flex;
		align-items: center;
		gap: 11px;
		min-height: 46px;
		padding: 0 13px;
		border: 1px solid transparent;
		border-radius: 10px;
		color: var(--color-ink-2);
		font-size: 14px;
		font-weight: 570;
		text-decoration: none;
		transition:
			background 140ms ease-out,
			color 140ms ease-out;
	}
	.tab:not([aria-current]):hover,
	.logout:hover:not(:disabled) {
		background: var(--color-surface-raised);
		color: var(--color-ink);
	}
	.tab[aria-current] {
		background: var(--color-accent);
		border-color: var(--color-accent);
		color: var(--color-accent-contrast);
	}
	.nav-icon {
		display: inline-grid;
		width: 20px;
		flex: none;
		place-items: center;
		font-size: 17px;
	}
	.account {
		display: grid;
		gap: 10px;
		margin-top: auto;
		padding: 13px 2px 0;
		border-top: 1px solid var(--color-rule);
	}
	.agent-status {
		min-height: 17px;
		padding: 0 8px;
	}
	.logout {
		width: 100%;
		background: none;
		text-align: left;
		cursor: pointer;
	}
	.logout:disabled {
		cursor: progress;
		opacity: 0.6;
	}
	.err {
		padding: 0 8px;
		color: var(--color-accent-strong);
	}
	@media (max-width: 900px) {
		.hdr {
			align-items: center;
			padding-inline: 9px;
		}
		.user-card {
			justify-content: center;
			width: 100%;
			min-height: 58px;
			margin-bottom: 16px;
			padding: 0;
		}
		.username,
		.nav-text,
		.agent-status,
		.logout span:not(.nav-icon) {
			display: none;
		}
		.tabs {
			width: 100%;
		}
		.tab,
		.logout {
			justify-content: center;
			padding-inline: 0;
		}
		.account {
			width: 100%;
			justify-items: center;
		}
	}
	@media (max-width: 680px) {
		.hdr {
			position: sticky;
			height: auto;
			padding: 8px 12px;
			border-right: 0;
			border-bottom: 1px solid var(--color-rule);
		}
		.user-card {
			justify-content: flex-start;
			width: auto;
			min-height: 40px;
			margin: 0;
			padding: 0;
			border: 0;
		}
		.username {
			display: inline;
		}
		.tabs {
			display: flex;
			order: 3;
			gap: 4px;
			width: 100%;
			margin-top: 8px;
			overflow-x: auto;
			scrollbar-width: none;
		}
		.tabs::-webkit-scrollbar {
			display: none;
		}
		.tab {
			flex: 0 0 auto;
			justify-content: flex-start;
			gap: 7px;
			min-height: 36px;
			padding: 0 10px;
		}
		.nav-text {
			display: inline;
			font-size: 12px;
		}
		.nav-icon {
			width: auto;
			font-size: 14px;
		}
		.account {
			position: absolute;
			top: 8px;
			right: 12px;
			width: auto;
			margin: 0;
			padding: 0;
			border: 0;
		}
		.logout {
			min-height: 36px;
			padding: 4px 8px;
		}
		.logout span:not(.nav-icon) {
			display: inline;
		}
	}
</style>
