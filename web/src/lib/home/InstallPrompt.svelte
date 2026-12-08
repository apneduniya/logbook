<!--
  Shown on the home until the account's first device registers: how to
  install the agent, with the install command (InstallCommand). The key
  lives only in this component (docs/web.md, Security). It stays mounted
  across live reloads, so the key does too; once a key exists, it waits for
  the agent's first upload, and the reload that follows removes it.
-->
<script lang="ts">
	import InstallCommand from '#lib/components/InstallCommand.svelte';
	import DashPanel from './DashPanel.svelte';
	import { waitForDevice } from './setup.ts';

	let key = $state<string | null>(null);
	$effect(() => {
		if (key !== null) return waitForDevice();
	});
</script>

<DashPanel title="Install the agent" meta="to count your time" class="rd-install">
	<p class="rd-install-lede">
		One install and you’re done: Logbook’s agent counts while you work, with nothing to start or
		stop. Your WakaTime and Hackatime plugins keep working.
	</p>
	<InstallCommand bind:key />
	{#if key}
		<p class="rd-install-wait" role="status">Waiting for the agent’s first upload…</p>
	{/if}
</DashPanel>
