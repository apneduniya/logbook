<script lang="ts">
	import { page } from '$app/state';
	import DocsSectionArticle from '#lib/docs/DocsSectionArticle.svelte';
	const section = $derived(page.params.section ?? '');
</script>

<DocsSectionArticle {section} />
