<script lang="ts">
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { goto, invalidate } from '$app/navigation';
	import { page } from '$app/state';
	import { app, ME } from '#lib/app.svelte.ts';
	import { ApiError } from '#lib/api.ts';
	import { ago, dayLabel, todayIn } from '#lib/format.ts';
	import { grantsSentence, scopeWords } from '#lib/grants.ts';
	import {
		appearanceTokens,
		applyAppearance,
		DEFAULT_APPEARANCE,
		readAppearance,
		saveAppearance,
		THEMES,
		type AppearanceMode,
		type ThemeOption
	} from '#lib/appearance.ts';
	import Panel from '#lib/components/Panel.svelte';
	import ConfirmButton from '#lib/components/ConfirmButton.svelte';
	import HackatimeStatus from '#lib/components/HackatimeStatus.svelte';
	import Identicon from '#lib/components/Identicon.svelte';
	import InstallCommand from '#lib/components/InstallCommand.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	const OS: Record<string, string> = { darwin: 'macOS', linux: 'Linux', windows: 'Windows' };
	const zones = Intl.supportedValuesOf('timeZone');
	const browserZone = Intl.DateTimeFormat().resolvedOptions().timeZone;
	const now = $derived(new Date(app.now));
	const day = (t: string) => dayLabel(todayIn(app.timezone, new Date(t)));

	// Profile form: edits a copy that resets when the profile reloads.
	let displayName = $derived(data.profile.display_name);
	let timezone = $derived(data.profile.timezone);
	let isPublic = $derived(data.profile.profile_public);
	let saving = $state(false);
	let profileMsg = $state<{ ok: boolean; text: string } | null>(null);
	let selectedTheme = $state(DEFAULT_APPEARANCE.theme);
	let selectedMode = $state<AppearanceMode>(DEFAULT_APPEARANCE.mode);
	let appearanceMsg = $state('Changes save automatically on this browser.');
	onMount(() => {
		const saved = readAppearance();
		selectedTheme = saved.theme;
		selectedMode = saved.mode;
		applyAppearance(saved);
	});

	function updateAppearance(preference: { theme: string; mode: AppearanceMode }) {
		selectedTheme = preference.theme;
		selectedMode = preference.mode;
		// Shown first: a browser that refuses storage still gets the look.
		applyAppearance(preference);
		appearanceMsg = saveAppearance(preference)
			? 'Saved for this browser.'
			: 'This browser didn’t let Logbook save it, so it lasts until you reload.';
	}

	function previewTheme(id: string) {
		updateAppearance({ theme: id, mode: selectedMode });
	}

	function previewMode(mode: AppearanceMode) {
		updateAppearance({ theme: selectedTheme, mode });
	}

	// Each card previews the palette with the colours it would really get.
	function previewStyle(option: ThemeOption): string {
		const systemDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
		const { tokens } = appearanceTokens({ theme: option.id, mode: selectedMode }, systemDark);
		return [
			`--preview-ground:${tokens['--color-ground']}`,
			`--preview-surface:${tokens['--color-surface']}`,
			`--preview-raised:${tokens['--color-fill']}`,
			`--preview-text:${tokens['--color-ink']}`,
			`--preview-muted:${tokens['--color-ink-2']}`,
			`--preview-rule:${tokens['--color-rule']}`,
			`--preview-accent:${tokens['--color-accent']}`,
			`--preview-secondary:${tokens['--dash-accent-soft']}`
		].join(';');
	}

	async function saveProfile(e: SubmitEvent) {
		e.preventDefault();
		const patch = {
			display_name:
				displayName.trim() !== data.profile.display_name ? displayName.trim() : undefined,
			timezone: timezone !== data.profile.timezone ? timezone : undefined,
			profile_public: isPublic !== data.profile.profile_public ? isPublic : undefined
		};
		if (Object.values(patch).every((v) => v === undefined)) {
			profileMsg = { ok: true, text: 'Nothing changed.' };
			return;
		}
		saving = true;
		profileMsg = null;
		try {
			await app.api.updateProfile(patch);
			await app.loadSession();
			await invalidate(ME);
			profileMsg = { ok: true, text: 'Saved.' };
		} catch (err) {
			profileMsg = { ok: false, text: message(err) };
		} finally {
			saving = false;
		}
	}

	function message(err: unknown): string {
		return err instanceof ApiError ? err.userMessage : 'Something went wrong. Try again.';
	}
	// A row action (revoke, disconnect, unlink). Errors go back to its
	// ConfirmButton, which shows them by the row.
	async function act(fn: () => Promise<void>) {
		await fn();
		await invalidate(ME);
	}

	const activeDevices = $derived(data.devices.filter((d) => !d.revoked_at));
	const hackatimeNotice = $derived(
		{
			linked: 'Hackatime is linked. Your history is being imported.',
			denied: 'Hackatime linking was cancelled.'
		}[page.url.searchParams.get('hackatime') ?? ''] ?? null
	);

	let signingOut = $state(false);
	let signOutError = $state<string | null>(null);
	async function signOut() {
		signingOut = true;
		signOutError = null;
		try {
			await app.signOut();
			await goto(resolve('/'), { refreshAll: true });
		} catch (err) {
			signOutError = message(err);
		} finally {
			signingOut = false;
		}
	}
</script>

<svelte:head><title>Settings · Logbook</title></svelte:head>

<h1 class="sr-only">Settings</h1>
<div class="stack">
	<Panel title="Appearance" meta="Saved on this browser">
		<p class="mute max-w-[64ch]">
			Choose a palette and how it appears. System follows this device; Light and Dark stay fixed
			even if you use Logbook on another operating system.
		</p>
		<div class="mode-picker" role="group" aria-label="Appearance mode">
			{#each [{ id: 'system', label: 'System' }, { id: 'light', label: 'Light' }, { id: 'dark', label: 'Dark' }] as mode (mode.id)}
				<button
					type="button"
					class:chosen={selectedMode === mode.id}
					aria-pressed={selectedMode === mode.id}
					onclick={() => previewMode(mode.id as AppearanceMode)}
				>
					{mode.label}
				</button>
			{/each}
		</div>
		{#each ['T3', 'Hackatime'] as group (group)}
			{#if group === 'Hackatime'}<h2 class="theme-group-title">Hackatime palettes</h2>{/if}
			<div class="theme-grid">
				{#each THEMES.filter((option) => option.group === group) as option (option.id)}
					<button
						type="button"
						class="theme-option"
						class:chosen={selectedTheme === option.id}
						aria-pressed={selectedTheme === option.id}
						style={previewStyle(option)}
						onclick={() => previewTheme(option.id)}
					>
						<span class="theme-option-head">
							<strong>{option.name}</strong>
							{#if selectedTheme === option.id}<span class="theme-selected">Selected</span>{/if}
						</span>
						<span class="theme-description">{option.description}</span>
						<span class="theme-preview" aria-hidden="true">
							<span class="theme-preview-head">
								<strong>Dashboard</strong><small>2h 14m</small>
							</span>
							<span class="theme-preview-bar"><i></i><b></b></span>
							<span class="theme-preview-chips"><i></i><i></i><i></i></span>
						</span>
					</button>
				{/each}
			</div>
		{/each}
		<p class="hint mt-4" role="status">{appearanceMsg}</p>
	</Panel>

	<Panel title="Profile">
		<div class="row mb-5">
			<span>Slack ID</span>
			<div class="grid gap-1.5">
				<code class="mono">{app.user?.slack_id || 'Not shared by Hack Club Auth'}</code>
				<span class="hint">
					Hack Club Auth shares it when you sign in. It links you to Fraud Squad rosters and
					maker-admin access; only you and maker admins see it. Give it to an app owner who asks for
					Fraud Squad access. Missing? Sign out and in again.
				</span>
			</div>
		</div>
		<form class="form" onsubmit={saveProfile}>
			<div class="row">
				<label for="dn">Display name</label>
				<div class="grid gap-1.5">
					<input
						id="dn"
						class="field"
						maxlength="64"
						autocomplete="name"
						bind:value={displayName}
						placeholder={app.user?.username}
					/>
					<span class="hint">
						Shown on your public profile. Your username, {app.user?.username}, never changes.
					</span>
				</div>
			</div>
			<div class="row">
				<label for="tz">Time zone</label>
				<div class="grid gap-1.5">
					<select id="tz" class="field" bind:value={timezone}>
						{#if !zones.includes(timezone)}<option value={timezone}>{timezone}</option>{/if}
						{#each zones as z (z)}<option value={z}>{z}</option>{/each}
					</select>
					<span class="hint">
						Days and streaks start at midnight here.
						{#if browserZone && browserZone !== timezone}
							This browser is in {browserZone}.
							<button
								type="button"
								class="inline underline underline-offset-2"
								onclick={() => (timezone = browserZone)}
							>
								Use it
							</button>
						{/if}
					</span>
				</div>
			</div>
			<div class="row">
				<span>Public profile</span>
				<div class="grid gap-1.5">
					<label class="check">
						<input type="checkbox" bind:checked={isPublic} /> Anyone can see my profile at /u/{app
							.user?.username}
					</label>
					<span class="hint">
						It shows totals, top projects and languages. Never your email, code or prompts. Hidden
						projects are left out.
					</span>
				</div>
			</div>
			<div class="row">
				<span></span>
				<div class="flex items-center gap-4">
					<button class="btn" type="submit" disabled={saving}>
						{saving ? 'Saving…' : 'Save profile'}
					</button>
					{#if profileMsg}<span class="hint" class:text-ink={!profileMsg.ok} role="status">
							{profileMsg.text}
						</span>{/if}
				</div>
			</div>
		</form>
	</Panel>

	<Panel title="Install keys" meta="{data.keys.length} of 20" anchor="install">
		<p class="mute max-w-[64ch]">
			Each computer gets its own key. The agent and your editor plugins use it to send time to
			Logbook. Revoke a key when you stop using that computer.
		</p>
		{#if data.keys.length}
			<ul class="list mt-4">
				{#each data.keys as k (k.id)}
					<li>
						<div class="min-w-0">
							<div class="truncate">{k.name}</div>
							<div class="lbl">
								<span class="mono">{k.prefix}…</span> · made {day(k.created_at)} · {k.last_used_at
									? `used ${ago(k.last_used_at, now)}`
									: 'never used'}
							</div>
						</div>
						<ConfirmButton
							label="Revoke"
							name="Revoke the key {k.name}"
							ask="Revoke {k.name}? Its computer stops sending time."
							confirm="Revoke"
							run={() => act(() => app.api.revokeApiKey(k.id))}
						/>
					</li>
				{/each}
			</ul>
		{/if}
		<h2 class="sub">Install on another computer</h2>
		<InstallCommand onCreated={() => void invalidate(ME)} />
	</Panel>

	<Panel title="Computers" meta="{activeDevices.length} connected" anchor="devices">
		{#if data.devices.length === 0}
			<p class="mute">No computer has connected yet. Install the agent with a key above.</p>
		{:else}
			<ul class="list">
				{#each data.devices as d (d.id)}
					<li class:revoked={!!d.revoked_at}>
						<div class="min-w-0">
							<div class="truncate">{d.name}</div>
							<div class="lbl">
								{OS[d.os] ?? d.os} · key <span class="mono">{d.key_fingerprint}</span> ·
								{#if d.revoked_at}revoked {day(d.revoked_at)}{:else}{d.last_seen_at
										? `uploaded ${ago(d.last_seen_at, now)}`
										: 'no upload yet'}{/if}
							</div>
						</div>
						{#if !d.revoked_at}
							<ConfirmButton
								label="Disconnect"
								name="Disconnect {d.name}"
								ask="Disconnect {d.name}? Its counted time stays."
								confirm="Disconnect"
								run={() => act(() => app.api.revokeDevice(d.id))}
							/>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</Panel>

	<Panel title="Hackatime">
		{#if hackatimeNotice}<p class="hint mb-3 text-ink" role="status">{hackatimeNotice}</p>{/if}
		<HackatimeStatus link={data.hackatime} />
		{#if data.hackatime.linked}
			<div class="mt-4 flex flex-wrap items-center gap-4">
				<span class="hint">
					Linked to {data.hackatime.hackatime_username
						? `@${data.hackatime.hackatime_username}`
						: `Hackatime account ${data.hackatime.hackatime_user_id}`}.
				</span>
				{#if data.hackatime.trust_level !== 'red'}
					<ConfirmButton
						label="Unlink"
						ask="Unlink Hackatime? Imported history stays."
						confirm="Unlink"
						run={() => act(() => app.api.unlinkHackatime())}
					/>
				{/if}
			</div>
		{/if}
	</Panel>

	<Panel title="Apps with access" meta={String(data.grants.length)} anchor="apps">
		<p class="mute">{grantsSentence(data.grants.length)}</p>
		{#if data.grants.length}
			<ul class="list mt-4">
				{#each data.grants as g (g.app_id)}
					<li>
						<div class="app">
							<Identicon seed={g.app_slug} size={24} />
							<div class="min-w-0">
								<div class="truncate">{g.app_name}</div>
								<div class="lbl">
									by {g.owner_username} · reads your {scopeWords(g.scopes)} ·
									<span class="whitespace-nowrap">since {day(g.created_at)}</span>
								</div>
							</div>
						</div>
						<ConfirmButton
							label="Revoke"
							name="Revoke {g.app_name}"
							ask="Revoke {g.app_name}’s access? It stops working at once."
							confirm="Revoke"
							run={() => act(() => app.api.revokeGrant(g.app_id))}
						/>
					</li>
				{/each}
			</ul>
		{:else}
			<p class="hint mt-1.5">
				When you sign in to a program with Logbook, it shows up here, and you can take its access
				back at any time.
			</p>
		{/if}
	</Panel>

	<Panel title="Session">
		<div class="flex flex-wrap items-center justify-between gap-4">
			<p class="mute">Signed in with Hack Club as {app.user?.username}.</p>
			<div class="grid justify-items-end gap-1.5">
				<button class="btn" type="button" onclick={signOut} disabled={signingOut}>
					{signingOut ? 'Signing out…' : 'Sign out'}
				</button>
				{#if signOutError}<span class="hint text-ink" role="alert">{signOutError}</span>{/if}
			</div>
		</div>
	</Panel>
</div>

<style>
	.stack {
		display: grid;
		gap: 12px;
		/* The page's 8-column line (DESIGN.md); full width on narrow screens. */
		max-width: calc((100% - 12px) * 8 / 12);
		padding-bottom: 32px;
	}
	.form {
		display: grid;
		gap: 18px;
	}
	.row {
		display: grid;
		grid-template-columns: 160px minmax(0, 1fr);
		gap: 16px;
		align-items: baseline;
	}
	.row .field {
		max-width: 420px;
	}
	.mode-picker {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		margin-top: 18px;
	}
	.mode-picker button {
		padding: 8px 14px;
		border: 1px solid var(--color-rule);
		border-radius: 7px;
		background: var(--color-surface);
		color: var(--color-ink-2);
		font: inherit;
		cursor: pointer;
	}
	.mode-picker button.chosen {
		border-color: var(--color-accent);
		background: color-mix(in srgb, var(--color-accent) 13%, var(--color-surface));
		color: var(--color-ink);
	}
	.theme-group-title {
		margin: 22px 0 10px;
		font-size: var(--text-base);
		font-weight: 600;
	}
	.theme-grid {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 12px;
	}
	.theme-option {
		display: grid;
		gap: 5px;
		min-width: 0;
		padding: 14px;
		border: 1px solid var(--color-rule);
		border-radius: 10px;
		background: var(--color-surface);
		color: var(--color-ink);
		text-align: left;
		font: inherit;
		cursor: pointer;
		transition:
			border-color 120ms ease,
			background-color 120ms ease;
	}
	.theme-option.chosen {
		border-color: var(--color-accent);
		box-shadow: 0 0 0 1px color-mix(in srgb, var(--color-accent) 35%, transparent);
	}
	.theme-option-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
	}
	.theme-selected {
		padding: 3px 8px;
		border-radius: 999px;
		background: color-mix(in srgb, var(--color-accent) 18%, transparent);
		color: var(--color-accent);
		font-size: 11px;
	}
	.theme-description {
		min-height: 20px;
		color: var(--color-ink-2);
		font-size: 12px;
	}
	.theme-preview {
		display: grid;
		gap: 8px;
		margin-top: 8px;
		padding: 10px;
		border: 1px solid var(--preview-rule);
		border-radius: 8px;
		background: var(--preview-ground);
		color: var(--preview-text);
	}
	.theme-preview-head {
		display: flex;
		justify-content: space-between;
		padding: 6px 8px;
		border-radius: 6px;
		background: var(--preview-surface);
		font-size: 11px;
	}
	.theme-preview-head small {
		color: var(--preview-muted);
	}
	.theme-preview-bar {
		display: flex;
		gap: 8px;
		height: 8px;
	}
	.theme-preview-bar i,
	.theme-preview-bar b,
	.theme-preview-chips i {
		display: block;
		border-radius: 999px;
	}
	.theme-preview-bar i {
		flex: 1;
		background: var(--preview-accent);
	}
	.theme-preview-bar b {
		width: 12%;
		background: var(--preview-raised);
	}
	.theme-preview-chips {
		display: flex;
		gap: 6px;
	}
	.theme-preview-chips i {
		width: 22px;
		height: 6px;
		background: var(--preview-secondary);
	}
	.theme-preview-chips i:nth-child(2) {
		background: var(--preview-accent);
	}
	.theme-preview-chips i:nth-child(3) {
		background: var(--preview-muted);
	}
	.check {
		display: flex;
		gap: 10px;
		align-items: center;
	}
	input[type='checkbox'] {
		accent-color: var(--color-ink);
	}
	.list {
		list-style: none;
		padding: 0;
	}
	.list:not(:first-child) {
		border-top: 1px solid var(--color-rule);
	}
	.list:first-child li:first-child {
		padding-top: 0;
	}
	.list li {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 16px;
		padding: 12px 0;
		border-bottom: 1px solid var(--color-rule);
	}
	.app {
		display: flex;
		align-items: center;
		gap: 12px;
		min-width: 0;
	}
	.list li.revoked {
		color: var(--color-ink-3);
	}
	.sub {
		font-weight: 400;
		font-size: var(--text-base);
		margin-top: 22px;
	}
	button.inline {
		background: none;
		border: 0;
		padding: 0;
		font: inherit;
		color: var(--color-ink-2);
		cursor: pointer;
	}
	@media (max-width: 900px) {
		.stack {
			max-width: none;
		}
	}
	@media (max-width: 560px) {
		.theme-grid {
			grid-template-columns: 1fr;
		}
		.row {
			grid-template-columns: 1fr;
			gap: 8px;
		}
		.list li {
			flex-direction: column;
			align-items: flex-start;
		}
	}
</style>
