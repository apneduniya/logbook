<!--
  The header for signed-out visitors: wordmark, reading links, sign in.
  `bare` keeps only the wordmark, for pages where one choice should be the
  only thing on screen (the OAuth consent page), signed in or not.
-->
<script lang="ts">
	import { resolve } from '$app/paths';
	import { app } from '#lib/app.svelte.ts';
	import { REPO_URL } from '#lib/links.ts';

	let { bare = false }: { bare?: boolean } = $props();
</script>

<header class="hdr" class:bare>
	<a class="mark" href={resolve('/')} aria-label="Logbook home">
		<span class="mark-symbol" aria-hidden="true">L</span><span>LOGBOOK</span>
	</a>
	{#if !bare}
		<nav aria-label="Site">
			<a class="link hide-narrow" href={resolve('/') + '#philosophy'}>Philosophy</a>
			<a class="link" href={resolve('/') + '#features'}>Features</a>
			<a class="link hide-narrow" href={resolve('/') + '#integrations'}>Integrations</a>
			<a class="link hide-narrow" href={resolve('/') + '#faq'}>FAQ</a>
			<a class="link" href={REPO_URL} rel="external">GitHub</a>
			<button class="signin" type="button" onclick={() => app.signIn()}>Sign in</button>
		</nav>
	{/if}
</header>

<style>
	.hdr {
		display: flex;
		justify-content: space-between;
		align-items: center;
		position: sticky;
		top: 0;
		z-index: 30;
		box-sizing: border-box;
		width: 100vw;
		height: 78px;
		margin-inline: calc(50% - 50vw);
		padding-inline: max(24px, calc((100vw - 1320px) / 2));
		border-bottom: 1px solid var(--color-rule);
		background: color-mix(in srgb, var(--dash-ground) 94%, transparent);
		backdrop-filter: blur(12px);
	}
	.hdr.bare {
		height: 62px;
	}
	.mark {
		display: inline-flex;
		align-items: center;
		gap: 10px;
		color: var(--color-ink);
		text-decoration: none;
	}
	.mark > span:last-child {
		font-size: 21px;
		font-weight: 760;
		letter-spacing: -0.035em;
	}
	.mark-symbol {
		display: grid;
		place-items: center;
		width: 34px;
		height: 34px;
		border-radius: 10px;
		background: var(--dash-accent);
		color: var(--color-accent-contrast);
		font-size: 19px;
		font-weight: 800;
	}
	nav {
		display: flex;
		gap: clamp(15px, 2.1vw, 30px);
		align-items: center;
	}
	.link {
		color: var(--color-ink-2);
		font-size: 14px;
		font-weight: 650;
		text-decoration: none;
		transition: color 150ms ease;
	}
	.link:hover {
		color: var(--color-ink);
	}
	.signin {
		font: inherit;
		font-size: 14px;
		font-weight: 700;
		color: var(--color-accent-contrast);
		background: var(--dash-accent);
		border: 1px solid transparent;
		border-radius: 9px;
		padding: 10px 17px;
		cursor: pointer;
		transition: filter 150ms ease-out;
	}
	.signin:hover {
		filter: brightness(1.08);
	}
	@media (max-width: 680px) {
		.hdr {
			height: 68px;
			padding-inline: 16px;
		}
		.mark > span:last-child {
			font-size: 17px;
		}
		.mark-symbol {
			width: 30px;
			height: 30px;
		}
		nav {
			gap: 12px;
		}
		.link {
			font-size: 12px;
		}
		.hide-narrow {
			display: none;
		}
		.signin {
			padding: 8px 12px;
			font-size: 12px;
		}
	}
</style>
